import { useEffect, useId, useRef, type ReactNode } from 'react'
import { Boton } from './Boton'

export interface DialogoProps {
  abierto: boolean
  titulo: string
  children?: ReactNode
  textoConfirmar: string
  textoCancelar?: string
  peligro?: boolean
  ocupado?: boolean
  onConfirmar: () => void
  onCancelar: () => void
}

function elementosEnfocables(contenedor: HTMLElement): HTMLElement[] {
  const selector = [
    'button:not([disabled])',
    '[href]',
    'input:not([disabled])',
    'select:not([disabled])',
    'textarea:not([disabled])',
    '[tabindex]:not([tabindex="-1"])',
  ].join(', ')

  return Array.from(
    contenedor.querySelectorAll<HTMLElement>(selector),
  ).filter(
    (elemento) =>
      elemento.getAttribute('aria-hidden') !== 'true' &&
      elemento.tabIndex !== -1,
  )
}

export function Dialogo({
  abierto,
  titulo,
  children,
  textoConfirmar,
  textoCancelar = 'Cancelar',
  peligro = false,
  ocupado = false,
  onConfirmar,
  onCancelar,
}: DialogoProps) {
  const tituloId = useId()
  const descripcionId = useId()
  const contenedorRef = useRef<HTMLDivElement>(null)
  const cancelarRef = useRef<HTMLButtonElement>(null)
  const onCancelarRef = useRef(onCancelar)
  onCancelarRef.current = onCancelar

  useEffect(() => {
    if (!abierto) return
    const focoPrevio =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null

    const cancelar = cancelarRef.current
    if (cancelar) {
      cancelar.focus()
    } else {
      contenedorRef.current?.focus()
    }

    const alPulsarTecla = (evento: KeyboardEvent) => {
      if (evento.key === 'Escape') {
        evento.preventDefault()
        onCancelarRef.current()
        return
      }
      if (evento.key !== 'Tab') return

      const contenedor = contenedorRef.current
      if (!contenedor) return
      const enfocables = elementosEnfocables(contenedor)
      if (enfocables.length === 0) {
        evento.preventDefault()
        contenedor.focus()
        return
      }

      const primero = enfocables[0]
      const ultimo = enfocables[enfocables.length - 1]
      if (!primero || !ultimo) return

      const activo = document.activeElement
      const enfocado = activo instanceof HTMLElement ? activo : null
      if (evento.shiftKey) {
        if (enfocado === primero || !enfocado || !enfocables.includes(enfocado)) {
          evento.preventDefault()
          ultimo.focus()
        }
      } else if (
        enfocado === ultimo ||
        !enfocado ||
        !enfocables.includes(enfocado)
      ) {
        evento.preventDefault()
        primero.focus()
      }
    }

    document.addEventListener('keydown', alPulsarTecla)
    return () => {
      document.removeEventListener('keydown', alPulsarTecla)
      if (focoPrevio && focoPrevio.isConnected) {
        focoPrevio.focus()
      }
    }
  }, [abierto])

  if (!abierto) return null

  return (
    <div className="dialogo-fondo">
      <div
        ref={contenedorRef}
        className="dialogo"
        role="dialog"
        aria-modal="true"
        aria-labelledby={tituloId}
        aria-describedby={children ? descripcionId : undefined}
        tabIndex={-1}
      >
        <h2 id={tituloId} className="dialogo__titulo">
          {titulo}
        </h2>
        {children && (
          <div id={descripcionId} className="dialogo__descripcion">
            {children}
          </div>
        )}
        <div className="dialogo__acciones">
          <Boton
            ref={cancelarRef}
            variante="secundario"
            onClick={() => onCancelarRef.current()}
          >
            {textoCancelar}
          </Boton>
          <Boton
            variante={peligro ? 'peligro' : 'principal'}
            cargando={ocupado}
            onClick={onConfirmar}
          >
            {textoConfirmar}
          </Boton>
        </div>
      </div>
    </div>
  )
}
