import {
  type RespuestaReanudar,
  type RespuestaSesion,
  type Snapshot,
  type TemporizadorS,
  leerCuerpoErrorHTTP,
  leerRespuestaReanudar,
  leerRespuestaSesion,
} from './protocolo'

export interface PerfilSolicitud {
  nombre: string
  avatar: string
}

export type PreguntasSolicitud =
  | { fuente: 'catalogo' }
  | { fuente: 'propias'; propias: string }
  | { fuente: 'mezcla'; propias: string }

export type SolicitudCrearSala =
  | {
      modalidad: 'anfitrion_jugador'
      temporizador_s?: TemporizadorS
      perfil: PerfilSolicitud
      preguntas?: PreguntasSolicitud
    }
  | {
      modalidad: 'anfitrion_director'
      temporizador_s?: TemporizadorS
      perfil?: null
      preguntas?: PreguntasSolicitud
    }

export interface SolicitudAltaJugador {
  nombre: string
  avatar: string
}

/** Error uniforme de una petición HTTP del contrato. */
export class ErrorHTTP extends Error {
  readonly codigo: string
  readonly mensaje: string
  readonly estado: number
  readonly reintentable: boolean

  constructor(codigo: string, mensaje: string, estado: number, reintentable: boolean) {
    super(mensaje)
    this.name = 'ErrorHTTP'
    this.codigo = codigo
    this.mensaje = mensaje
    this.estado = estado
    this.reintentable = reintentable
  }
}

export interface OpcionesClienteHTTP {
  fetch?: typeof fetch
  baseUrl?: string
}

function sinBarrasFinales(base: string): string {
  return base.replace(/\/+$/, '')
}

async function leerJSON(respuesta: Response): Promise<unknown> {
  try {
    return await respuesta.json()
  } catch {
    throw new ErrorHTTP(
      'formato_invalido',
      'El servidor devolvió una respuesta que no se pudo leer.',
      respuesta.status || 502,
      false,
    )
  }
}

/**
 * Cliente HTTP tipado para creación, alta y reanudación.
 * La credencial solo viaja en el cuerpo de la respuesta de creación/alta o en
 * la cabecera Authorization de `reanudar`; nunca en la URL.
 */
export class ClienteHTTP {
  private readonly fetchImpl: typeof fetch
  private readonly baseUrl: string

  constructor(opciones: OpcionesClienteHTTP = {}) {
    this.fetchImpl = opciones.fetch ?? ((...args) => fetch(...args))
    this.baseUrl = sinBarrasFinales(opciones.baseUrl ?? '')
  }

  private url(ruta: string): string {
    return `${this.baseUrl}${ruta}`
  }

  private async peticion<T>(
    ruta: string,
    init: RequestInit,
    estadoEsperado: number,
    leer: (cuerpo: unknown) => T,
  ): Promise<T> {
    let respuesta: Response
    try {
      respuesta = await this.fetchImpl(this.url(ruta), init)
    } catch {
      throw new ErrorHTTP(
        'red',
        'No se pudo conectar con el servidor. Reintenta cuando haya conexión.',
        0,
        true,
      )
    }

    if (!respuesta.ok) {
      let cuerpo: unknown
      try {
        cuerpo = await respuesta.json()
      } catch {
        throw new ErrorHTTP(
          'formato_invalido',
          'El servidor devolvió un error que no se pudo leer.',
          respuesta.status,
          false,
        )
      }
      try {
        const { error } = leerCuerpoErrorHTTP(cuerpo, 'respuesta.error')
        throw new ErrorHTTP(error.codigo, error.mensaje, respuesta.status, error.reintentable)
      } catch (error) {
        if (error instanceof ErrorHTTP) {
          throw error
        }
        throw new ErrorHTTP(
          'formato_invalido',
          'El servidor devolvió un error con formato inválido.',
          respuesta.status,
          false,
        )
      }
    }

    if (respuesta.status !== estadoEsperado) {
      throw new ErrorHTTP(
        'formato_invalido',
        'El servidor devolvió un estado inesperado.',
        respuesta.status,
        false,
      )
    }

    const cuerpo = await leerJSON(respuesta)
    try {
      return leer(cuerpo)
    } catch {
      throw new ErrorHTTP(
        'formato_invalido',
        'El servidor devolvió una respuesta con formato inválido.',
        respuesta.status,
        false,
      )
    }
  }

  async crearSala(solicitud: SolicitudCrearSala): Promise<RespuestaSesion> {
    return this.peticion(
      '/api/salas',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(solicitud),
      },
      201,
      (cuerpo) => leerRespuestaSesion(cuerpo, 'respuesta'),
    )
  }

  async altaJugador(pin: string, solicitud: SolicitudAltaJugador): Promise<RespuestaSesion> {
    return this.peticion(
      `/api/salas/${encodeURIComponent(pin)}/jugadores`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nombre: solicitud.nombre,
          avatar: solicitud.avatar,
        }),
      },
      201,
      (cuerpo) => leerRespuestaSesion(cuerpo, 'respuesta'),
    )
  }

  async altaObservador(pin: string): Promise<RespuestaSesion> {
    return this.peticion(
      `/api/salas/${encodeURIComponent(pin)}/observadores`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{}',
      },
      201,
      (cuerpo) => leerRespuestaSesion(cuerpo, 'respuesta'),
    )
  }

  async reanudar(pin: string, credencial: string, signal?: AbortSignal): Promise<Snapshot> {
    const respuesta: RespuestaReanudar = await this.peticion(
      `/api/salas/${encodeURIComponent(pin)}/reanudar`,
      {
        method: 'POST',
        headers: { Authorization: `Bearer ${credencial}` },
        ...(signal ? { signal } : {}),
      },
      200,
      (cuerpo) => leerRespuestaReanudar(cuerpo, 'respuesta'),
    )
    return respuesta.snapshot
  }
}
