import { describe, expect, it, vi } from 'vitest'
import {
  CLAVE_SONIDO,
  guardarSonidoActivo,
  leerSonidoActivo,
  reproducirSonido,
  reproducirSonidoPortada,
  type AlmacenSonido,
} from './sonido'

function almacenFalso(valores: Record<string, string> = {}) {
  const datos = new Map(Object.entries(valores))
  const almacen: AlmacenSonido = {
    getItem: (clave) => datos.get(clave) ?? null,
    setItem: (clave, valor) => {
      datos.set(clave, valor)
    },
  }
  return { almacen, datos }
}

interface NodoFalso {
  connect: ReturnType<typeof vi.fn>
  start?: ReturnType<typeof vi.fn>
  stop?: ReturnType<typeof vi.fn>
}

function contextoFalso(estado: AudioContextState = 'running') {
  const osciladores: Array<
    NodoFalso & {
      type: string
      frequency: {
        setValueAtTime: ReturnType<typeof vi.fn>
        exponentialRampToValueAtTime: ReturnType<typeof vi.fn>
      }
    }
  > = []
  const ganancias: Array<
    NodoFalso & {
      gain: {
        setValueAtTime: ReturnType<typeof vi.fn>
        exponentialRampToValueAtTime: ReturnType<typeof vi.fn>
      }
    }
  > = []
  const resume = vi.fn(async () => {})
  const contexto = {
    state: estado,
    currentTime: 0,
    destination: {},
    resume,
    createOscillator: () => {
      const oscilador = {
        type: '',
        frequency: {
          setValueAtTime: vi.fn(),
          exponentialRampToValueAtTime: vi.fn(),
        },
        connect: vi.fn(),
        start: vi.fn(),
        stop: vi.fn(),
      }
      osciladores.push(oscilador)
      return oscilador
    },
    createGain: () => {
      const ganancia = {
        gain: {
          setValueAtTime: vi.fn(),
          exponentialRampToValueAtTime: vi.fn(),
        },
        connect: vi.fn(),
      }
      ganancias.push(ganancia)
      return ganancia
    },
  }
  return {
    contexto: contexto as unknown as AudioContext,
    osciladores,
    ganancias,
    resume,
  }
}

describe('sonido cómico', () => {
  it('lee y guarda la preferencia de silencio con valores por defecto seguros', () => {
    expect(leerSonidoActivo({ ...almacenFalso().almacen })).toBe(true)
    const { almacen, datos } = almacenFalso()
    guardarSonidoActivo(false, almacen)
    expect(datos.get(CLAVE_SONIDO)).toBe('silencio')
    expect(leerSonidoActivo(almacen)).toBe(false)
    guardarSonidoActivo(true, almacen)
    expect(datos.get(CLAVE_SONIDO)).toBe('activo')
    expect(leerSonidoActivo(almacen)).toBe(true)

    const roto: AlmacenSonido = {
      getItem: () => {
        throw new Error('sin almacenamiento')
      },
      setItem: () => {
        throw new Error('sin almacenamiento')
      },
    }
    expect(leerSonidoActivo(roto)).toBe(true)
    expect(() => guardarSonidoActivo(false, roto)).not.toThrow()
    expect(leerSonidoActivo(null)).toBe(true)
    expect(() => guardarSonidoActivo(false, null)).not.toThrow()
  })

  it('no crea audio si está silenciado y respeta el bloqueo sin lanzar errores', () => {
    const crearContexto = vi.fn(() => contextoFalso().contexto)
    expect(
      reproducirSonido('golpe', { activo: false, crearContexto }),
    ).toBe(false)
    expect(crearContexto).not.toHaveBeenCalled()

    expect(
      reproducirSonido('golpe', {
        crearContexto: () => {
          throw new Error('audio bloqueado')
        },
      }),
    ).toBe(false)
    expect(
      reproducirSonido('carino', { crearContexto: () => null }),
    ).toBe(false)
    expect(reproducirSonido('golpe')).toBe(false)
  })

  it('sintetiza golpe y cariño, reanuda un contexto suspendido y tolera fallos', () => {
    const golpe = contextoFalso('suspended')
    expect(
      reproducirSonido('golpe', { crearContexto: () => golpe.contexto }),
    ).toBe(true)
    expect(golpe.resume).toHaveBeenCalledTimes(1)
    expect(golpe.osciladores).toHaveLength(3)
    expect(golpe.ganancias).toHaveLength(3)
    for (const oscilador of golpe.osciladores) {
      expect(oscilador.start).toHaveBeenCalledTimes(1)
      expect(oscilador.stop).toHaveBeenCalledTimes(1)
      expect(
        oscilador.frequency.exponentialRampToValueAtTime,
      ).toHaveBeenCalled()
    }

    const carino = contextoFalso('running')
    expect(
      reproducirSonido('carino', { crearContexto: () => carino.contexto }),
    ).toBe(true)
    expect(carino.resume).not.toHaveBeenCalled()
    expect(carino.osciladores).toHaveLength(3)
    expect(carino.osciladores.map((nodo) => nodo.type)).toEqual([
      'sine',
      'sine',
      'sine',
    ])

    const rechazado = contextoFalso('suspended')
    rechazado.resume.mockRejectedValueOnce(new Error('gesto requerido'))
    expect(
      reproducirSonido('carino', {
        crearContexto: () => rechazado.contexto,
      }),
    ).toBe(true)

    const roto = {
      state: 'running',
      currentTime: 0,
      destination: {},
      createOscillator: () => {
        throw new Error('sin salida de audio')
      },
      createGain: () => {
        throw new Error('sin salida de audio')
      },
      resume: () => Promise.resolve(),
    } as unknown as AudioContext
    expect(reproducirSonido('golpe', { crearContexto: () => roto })).toBe(false)
  })

  it('respeta el silencio de la portada antes de tocar el audio', () => {
    const { almacen } = almacenFalso({ [CLAVE_SONIDO]: 'silencio' })
    const crearContexto = vi.fn(() => contextoFalso().contexto)
    expect(
      reproducirSonidoPortada('golpe', { almacen, crearContexto }),
    ).toBe(false)
    expect(crearContexto).not.toHaveBeenCalled()

    const activo = almacenFalso({ [CLAVE_SONIDO]: 'activo' })
    expect(
      reproducirSonidoPortada('golpe', {
        almacen: activo.almacen,
        crearContexto,
      }),
    ).toBe(true)
    expect(crearContexto).toHaveBeenCalledTimes(1)
  })
})
