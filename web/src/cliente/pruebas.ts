import type { AlmacenSesion } from './almacen'
import type { Snapshot } from './protocolo'
import type { ConstructorWebSocket, WebSocketLike } from './sesion'

export class WebSocketFalso implements WebSocketLike {
  static instancias: WebSocketFalso[] = []
  readonly url: string
  readyState = 0
  onopen: ((evento: unknown) => void) | null = null
  onmessage: ((evento: { data: unknown }) => void) | null = null
  onerror: ((evento: unknown) => void) | null = null
  onclose: ((evento: { code?: number }) => void) | null = null
  enviados: string[] = []

  constructor(url: string) {
    this.url = url
    WebSocketFalso.instancias.push(this)
  }

  static reiniciar(): void {
    WebSocketFalso.instancias = []
  }

  static get Constructor(): ConstructorWebSocket {
    return WebSocketFalso as unknown as ConstructorWebSocket
  }

  send(datos: string): void {
    if (this.readyState !== 1) {
      throw new Error('WebSocket no abierto')
    }
    this.enviados.push(datos)
  }

  close(): void {
    if (this.readyState === 3) return
    this.readyState = 3
    this.onclose?.({ code: 1000 })
  }

  abrir(): void {
    this.readyState = 1
    this.onopen?.({})
  }

  recibir(mensaje: unknown): void {
    const data = typeof mensaje === 'string' ? mensaje : JSON.stringify(mensaje)
    this.onmessage?.({ data })
  }

  enviadosJSON(): unknown[] {
    return this.enviados.map((texto) => JSON.parse(texto) as unknown)
  }

  cerrarDesdeServidor(codigo: number): void {
    this.readyState = 3
    this.onclose?.({ code: codigo })
  }

  fallarRed(): void {
    this.readyState = 3
    this.onerror?.({})
    this.onclose?.({ code: 1006 })
  }
}

export interface PeticionHTTP {
  url: string
  init?: RequestInit
}

export interface RespuestaPreparada {
  estado?: number
  cuerpo: unknown
}

export function respuestaJSON(cuerpo: unknown, estado = 200): Response {
  return {
    ok: estado >= 200 && estado < 300,
    status: estado,
    json: async () => cuerpo,
  } as unknown as Response
}

export function crearFetchFalso(respuestas: Array<RespuestaPreparada | Error> = []) {
  const peticiones: PeticionHTTP[] = []
  const pendientes = [...respuestas]
  const fetchFalso = async (entrada: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const url =
      typeof entrada === 'string'
        ? entrada
        : entrada instanceof URL
          ? entrada.toString()
          : entrada.url
    peticiones.push({ url, init })
    const siguiente = pendientes.shift()
    if (!siguiente) {
      throw new Error(`sin respuesta preparada para ${url}`)
    }
    if (siguiente instanceof Error) throw siguiente
    return respuestaJSON(siguiente.cuerpo, siguiente.estado ?? 200)
  }
  return {
    fetch: fetchFalso as unknown as typeof fetch,
    peticiones,
    respuestas: pendientes,
  }
}

export function fetchSinRed(): typeof fetch {
  return (async () => {
    throw new Error('sin red')
  }) as unknown as typeof fetch
}

export function crearStorageFalso() {
  const datos = new Map<string, string>()
  return {
    datos,
    getItem(clave: string): string | null {
      return datos.get(clave) ?? null
    },
    setItem(clave: string, valor: string): void {
      datos.set(clave, valor)
    },
    removeItem(clave: string): void {
      datos.delete(clave)
    },
  }
}

export function almacenDePrueba(storage: ReturnType<typeof crearStorageFalso>): AlmacenSesion {
  return {
    leer: (pin) => storage.getItem(`sin-rencores:sesion:${pin}`),
    guardar: (pin, credencial) => storage.setItem(`sin-rencores:sesion:${pin}`, credencial),
    borrar: (pin) => storage.removeItem(`sin-rencores:sesion:${pin}`),
  }
}

export function clonar<T>(valor: T): T {
  return JSON.parse(JSON.stringify(valor)) as T
}

export function conRevision(snapshot: Snapshot, revision: number): Snapshot {
  const copia = clonar(snapshot)
  copia.revision = revision
  return copia
}
