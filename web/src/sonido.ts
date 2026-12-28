export type SonidoComico = 'golpe' | 'carino'

export const CLAVE_SONIDO = 'sin-rencores:sonido'

export interface AlmacenSonido {
  getItem(clave: string): string | null
  setItem(clave: string, valor: string): void
}

type VentanaConAudio = Window & {
  AudioContext?: typeof AudioContext
  webkitAudioContext?: typeof AudioContext
}

let contextoCompartido: AudioContext | null = null

function almacenLocal(): AlmacenSonido | null {
  try {
    return typeof window !== 'undefined' ? window.localStorage : null
  } catch {
    return null
  }
}

export function leerSonidoActivo(
  almacen: AlmacenSonido | null = almacenLocal(),
): boolean {
  if (!almacen) return true
  try {
    return almacen.getItem(CLAVE_SONIDO) !== 'silencio'
  } catch {
    return true
  }
}

export function guardarSonidoActivo(
  activo: boolean,
  almacen: AlmacenSonido | null = almacenLocal(),
): void {
  if (!almacen) return
  try {
    almacen.setItem(CLAVE_SONIDO, activo ? 'activo' : 'silencio')
  } catch {
    // El almacenamiento restringido no impide silenciar durante la sesión.
  }
}

function obtenerContexto(): AudioContext | null {
  if (contextoCompartido && contextoCompartido.state !== 'closed') {
    return contextoCompartido
  }
  if (typeof window === 'undefined') return null
  const ventana = window as VentanaConAudio
  const Constructor = ventana.AudioContext ?? ventana.webkitAudioContext
  if (!Constructor) return null
  try {
    contextoCompartido = new Constructor()
    return contextoCompartido
  } catch {
    contextoCompartido = null
    return null
  }
}

interface Tono {
  onda: OscillatorType
  desde: number
  hasta: number
  inicio: number
  duracion: number
  volumen: number
}

function programarTono(contexto: AudioContext, tono: Tono): void {
  const inicio = contexto.currentTime + tono.inicio
  const oscilador = contexto.createOscillator()
  const ganancia = contexto.createGain()
  oscilador.type = tono.onda
  oscilador.frequency.setValueAtTime(tono.desde, inicio)
  oscilador.frequency.exponentialRampToValueAtTime(
    Math.max(1, tono.hasta),
    inicio + tono.duracion,
  )
  ganancia.gain.setValueAtTime(0.0001, inicio)
  ganancia.gain.exponentialRampToValueAtTime(
    tono.volumen,
    inicio + 0.012,
  )
  ganancia.gain.exponentialRampToValueAtTime(
    0.0001,
    inicio + tono.duracion,
  )
  oscilador.connect(ganancia)
  ganancia.connect(contexto.destination)
  oscilador.start(inicio)
  oscilador.stop(inicio + tono.duracion + 0.02)
}

function programarGolpe(contexto: AudioContext, retraso: number): void {
  programarTono(contexto, {
    onda: 'square',
    desde: 120,
    hasta: 55,
    inicio: retraso,
    duracion: 0.12,
    volumen: 0.05,
  })
  programarTono(contexto, {
    onda: 'triangle',
    desde: 190,
    hasta: 70,
    inicio: retraso,
    duracion: 0.22,
    volumen: 0.16,
  })
  programarTono(contexto, {
    onda: 'sine',
    desde: 560,
    hasta: 190,
    inicio: retraso + 0.09,
    duracion: 0.2,
    volumen: 0.11,
  })
}

function programarCarino(contexto: AudioContext): void {
  const notas = [660, 880, 1320]
  notas.forEach((frecuencia, indice) => {
    programarTono(contexto, {
      onda: 'sine',
      desde: frecuencia,
      hasta: frecuencia * 1.02,
      inicio: indice * 0.09,
      duracion: 0.16,
      volumen: 0.1,
    })
  })
}

export interface OpcionesSonido {
  activo?: boolean
  retraso?: number
  crearContexto?: () => AudioContext | null
}

/**
 * Reproduce un efecto cómico sintetizado con Web Audio, sin recursos externos.
 * Si el audio está bloqueado o no existe, devuelve false sin lanzar errores ni
 * interrumpir la animación.
 */
export function reproducirSonido(
  tipo: SonidoComico,
  opciones: OpcionesSonido = {},
): boolean {
  if (opciones.activo === false) return false
  let contexto: AudioContext | null = null
  try {
    contexto = opciones.crearContexto
      ? opciones.crearContexto()
      : obtenerContexto()
  } catch {
    return false
  }
  if (!contexto) return false
  try {
    if (contexto.state === 'suspended') {
      const reanudacion = contexto.resume?.()
      if (reanudacion && typeof reanudacion.catch === 'function') {
        void reanudacion.catch(() => {})
      }
    }
    if (tipo === 'golpe') {
      programarGolpe(contexto, opciones.retraso ?? 0)
    } else {
      programarCarino(contexto)
    }
    return true
  } catch {
    return false
  }
}

export function reproducirSonidoPortada(
  tipo: SonidoComico,
  opciones: OpcionesSonido & { almacen?: AlmacenSonido | null } = {},
): boolean {
  const activo = opciones.activo ?? leerSonidoActivo(opciones.almacen)
  return reproducirSonido(tipo, {
    activo,
    crearContexto: opciones.crearContexto,
    retraso: opciones.retraso,
  })
}
