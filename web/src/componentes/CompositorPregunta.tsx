import { useId, useRef, useState, type FormEvent } from 'react'
import { Boton } from './Boton'
import { CampoArea } from './Campos'

export type ResultadoEnvioPregunta =
  | { ok: true }
  | { ok: false; error: { mensaje: string } }

export interface CompositorPreguntaProps {
  onEnviar: (texto: string) => Promise<ResultadoEnvioPregunta>
  deshabilitado?: boolean
  className?: string
}

/**
 * Compositor reutilizable de preguntas anónimas. Se muestra en lobby, turno
 * abierto, pausa, resultado y espera cuando `tu.puede_aportar` es true. No
 * lista autores, cola ni moderación, y el borrador solo se vacía cuando el
 * servidor confirma el aporte. En TV no se renderiza nunca.
 */
export function CompositorPregunta({
  onEnviar,
  deshabilitado = false,
  className,
}: CompositorPreguntaProps) {
  const [abierto, setAbierto] = useState(false)
  const [texto, setTexto] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [enviada, setEnviada] = useState(false)
  const panelId = useId()
  const areaRef = useRef<HTMLTextAreaElement>(null)

  async function manejarEnvio(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    if (enviando || deshabilitado) return
    setEnviando(true)
    setError(null)
    setEnviada(false)
    const resultado = await onEnviar(texto)
    setEnviando(false)
    if (resultado.ok) {
      setTexto('')
      setEnviada(true)
      return
    }
    setError(resultado.error.mensaje)
    areaRef.current?.focus()
  }

  function abrir() {
    setAbierto((valor) => {
      const siguiente = !valor
      if (siguiente) {
        setError(null)
        setEnviada(false)
      }
      return siguiente
    })
  }

  return (
    <section
      className={['compositor-pregunta', className].filter(Boolean).join(' ')}
      aria-label="Aportar pregunta"
    >
      <Boton
        variante="secundario"
        tamano="grande"
        onClick={abrir}
        aria-expanded={abierto}
        aria-controls={panelId}
        className="boton--bloque"
      >
        Aportar pregunta
      </Boton>

      {abierto && (
        <div id={panelId} className="compositor-pregunta__panel">
          <form className="formulario" onSubmit={manejarEnvio} noValidate>
            <CampoArea
              ref={areaRef}
              etiqueta="Pregunta"
              name="pregunta"
              value={texto}
              onChange={(evento) => setTexto(evento.target.value)}
              ayuda="Tu pregunta se guarda sin tu nombre. Escribe entre 3 y 200 caracteres."
              error={error}
              rows={4}
              disabled={enviando || deshabilitado}
            />
            <Boton
              type="submit"
              variante="principal"
              tamano="grande"
              cargando={enviando}
              textoCargando="Enviando…"
              disabled={deshabilitado}
              className="boton--bloque"
            >
              Enviar pregunta
            </Boton>
            {enviada && (
              <p className="compositor-pregunta__exito" role="status">
                Pregunta enviada
              </p>
            )}
          </form>
        </div>
      )}
    </section>
  )
}
