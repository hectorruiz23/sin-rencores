import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type MouseEvent as ReactMouseEvent,
  type PointerEvent as ReactPointerEvent,
} from 'react'
import { Avatar, normalizarAspecto } from '../componentes/Avatar'
import {
  guardarSonidoActivo,
  leerSonidoActivo,
  reproducirSonidoPortada,
} from '../sonido'

const MASCOTAS = ['zorro', 'gato', 'rana'] as const
type Mascota = (typeof MASCOTAS)[number]

interface EstadoPortada {
  toques: number
  golpes: Record<Mascota, number>
  ultimo: Mascota | null
}

const ESTADO_INICIAL: EstadoPortada = {
  toques: 0,
  golpes: { zorro: 0, gato: 0, rana: 0 },
  ultimo: null,
}

const UMBRAL_TOQUE = 12
const SELECTOR_EXCLUIDO = [
  'a',
  'area',
  'button',
  'input',
  'select',
  'textarea',
  'label',
  'summary',
  'details',
  '[role="button"]',
  '[role="link"]',
  '[role="checkbox"]',
  '[role="radio"]',
  '[role="switch"]',
  '[role="menuitem"]',
  '[role="tab"]',
  '[contenteditable="true"]',
  '[data-sin-toque]',
].join(', ')

interface GestoFondo {
  pointerId: number
  x: number
  y: number
}

function estaExcluido(objetivo: EventTarget | null): boolean {
  if (typeof Element === 'undefined' || !(objetivo instanceof Element)) {
    return false
  }
  return objetivo.closest(SELECTOR_EXCLUIDO) !== null
}

function puntuacionTitulo(toques: number): string {
  if (toques <= 0) return ''
  if (toques >= 4) return '...?'
  return '.'.repeat(toques)
}

function IconoSonido({ activo }: { activo: boolean }) {
  return (
    <svg
      className="portada__sonido-icono"
      viewBox="0 0 24 24"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M4 9H8L13 5V19L8 15H4Z"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinejoin="round"
      />
      {activo ? (
        <path
          d="M16 9Q19 12 16 15M18 6Q23 12 18 18"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
        />
      ) : (
        <path
          d="M16 9L21 15M21 9L16 15"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
        />
      )}
    </svg>
  )
}

export function Inicio() {
  const [sonidoActivo, setSonidoActivo] = useState(() => leerSonidoActivo())
  const [estado, setEstado] = useState<EstadoPortada>(ESTADO_INICIAL)
  const gestoRef = useRef<GestoFondo | null>(null)
  const clickTrasPunteroRef = useRef(false)

  useEffect(() => {
    const cancelarGesto = () => {
      gestoRef.current = null
    }
    window.addEventListener('scroll', cancelarGesto, true)
    document.addEventListener('scroll', cancelarGesto, true)
    window.addEventListener('wheel', cancelarGesto, {
      capture: true,
      passive: true,
    })
    return () => {
      window.removeEventListener('scroll', cancelarGesto, true)
      document.removeEventListener('scroll', cancelarGesto, true)
      window.removeEventListener('wheel', cancelarGesto, true)
    }
  }, [])

  const registrarToque = useCallback(() => {
    setEstado((actual) => {
      const mascota =
        MASCOTAS[actual.toques % MASCOTAS.length] ?? MASCOTAS[0]
      return {
        toques: actual.toques + 1,
        golpes: {
          ...actual.golpes,
          [mascota]: actual.golpes[mascota] + 1,
        },
        ultimo: mascota,
      }
    })
    reproducirSonidoPortada('golpe', {
      activo: sonidoActivo,
      retraso: window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 0 : 0.15,
    })
  }, [sonidoActivo])

  const alternarSonido = () => {
    const siguiente = !sonidoActivo
    setSonidoActivo(siguiente)
    guardarSonidoActivo(siguiente)
    if (siguiente) reproducirSonidoPortada('golpe')
  }

  const alPulsarFondo = (evento: ReactPointerEvent<HTMLDivElement>) => {
    if (evento.defaultPrevented) return
    if (evento.isPrimary === false) return
    if (typeof evento.button === 'number' && evento.button !== 0) return
    clickTrasPunteroRef.current = true
    if (gestoRef.current) {
      gestoRef.current = null
      return
    }
    if (estaExcluido(evento.target)) return
    gestoRef.current = {
      pointerId: evento.pointerId,
      x: evento.clientX,
      y: evento.clientY,
    }
  }

  const alMoverFondo = (evento: ReactPointerEvent<HTMLDivElement>) => {
    const gesto = gestoRef.current
    if (!gesto || gesto.pointerId !== evento.pointerId) return
    const distancia = Math.hypot(
      evento.clientX - gesto.x,
      evento.clientY - gesto.y,
    )
    if (distancia > UMBRAL_TOQUE) gestoRef.current = null
  }

  const alSoltarFondo = (evento: ReactPointerEvent<HTMLDivElement>) => {
    const gesto = gestoRef.current
    if (!gesto || gesto.pointerId !== evento.pointerId) return
    gestoRef.current = null
    if (evento.defaultPrevented) return
    if (evento.isPrimary === false) return
    if (typeof evento.button === 'number' && evento.button !== 0) return
    if (estaExcluido(evento.target)) return
    const distancia = Math.hypot(
      evento.clientX - gesto.x,
      evento.clientY - gesto.y,
    )
    if (Number.isFinite(distancia) && distancia > UMBRAL_TOQUE) return
    registrarToque()
  }

  const alCancelarFondo = (evento: ReactPointerEvent<HTMLDivElement>) => {
    if (
      !gestoRef.current ||
      gestoRef.current.pointerId === evento.pointerId
    ) {
      gestoRef.current = null
    }
  }

  const alSalirFondo = (evento: ReactPointerEvent<HTMLDivElement>) => {
    if (evento.pointerType !== 'touch') gestoRef.current = null
  }

  const alHacerClick = (evento: ReactMouseEvent<HTMLDivElement>) => {
    if (evento.defaultPrevented) return
    if (clickTrasPunteroRef.current) {
      clickTrasPunteroRef.current = false
      return
    }
    if (estaExcluido(evento.target)) return
    registrarToque()
  }

  const desconfianza = estado.toques >= 4
  const mostrarQueja = estado.toques >= 5
  const titulo = `Sin Rencores${puntuacionTitulo(estado.toques)}`

  return (
    <div
      className="portada-escena"
      onPointerDown={alPulsarFondo}
      onPointerMove={alMoverFondo}
      onPointerUp={alSoltarFondo}
      onPointerCancel={alCancelarFondo}
      onPointerLeave={alSalirFondo}
      onClick={alHacerClick}
    >
      <main className="shell portada">
        <header>
          <p className="portada__sello">El juego de la votación anónima</p>
          <div className="portada__titulo">
            <span className="portada__titulo-medida" aria-hidden="true">
              Sin Rencores...?
            </span>
            <h1>{titulo}</h1>
          </div>
          <div
            className="pandilla"
            aria-hidden="true"
            data-desconfianza={desconfianza ? 'true' : undefined}
          >
            {MASCOTAS.map((mascota) => (
              <Avatar
                key={mascota}
                avatar={mascota}
                aspecto={normalizarAspecto(estado.golpes[mascota])}
                reaccion={estado.ultimo === mascota ? 'golpe' : null}
                golpeDesde={
                  estado.golpes[mascota] > 0
                    ? normalizarAspecto(estado.golpes[mascota] - 1)
                    : undefined
                }
                claveReaccion={estado.golpes[mascota]}
                desconfianza={desconfianza}
              />
            ))}
          </div>
          <div className="portada__queja-hueco">
            {mostrarQueja ? (
              <p className="portada__queja" role="status">
                ¿Pero tú qué problema tienes?
              </p>
            ) : null}
          </div>
        </header>
        <nav className="accesos" aria-label="Elige cómo entrar">
          <a className="boton boton--principal" href="/crear">
            Crear una sala
          </a>
          <a className="boton" href="/entrar">
            Entrar en la partida
          </a>
          <a className="boton acceso-tv" href="/tv">
            Ver la partida en la televisión
          </a>
        </nav>
        <p className="portada__pie">
          Un móvil por persona. La tele es opcional.
        </p>
        <button
          type="button"
          className="boton boton--texto portada__sonido"
          aria-pressed={sonidoActivo}
          onClick={alternarSonido}
        >
          <IconoSonido activo={sonidoActivo} />
          <span>
            Sonido cómico: {sonidoActivo ? 'activado' : 'silenciado'}
          </span>
        </button>
      </main>
    </div>
  )
}
