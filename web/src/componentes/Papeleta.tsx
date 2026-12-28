import { useId } from 'react'
import type { Jugador, Progreso, Voto } from '../cliente/protocolo'
import { Avatar } from './Avatar'
import { Progreso as BarraProgreso } from './Progreso'

export interface ProgresoVotosProps {
  progreso: Progreso
  className?: string
}

/**
 * Progreso agregado de participación: cuántos votantes congelados de la ronda
 * ya emitieron su voto. Nunca identifica quién votó ni a quién.
 */
export function ProgresoVotos({ progreso, className }: ProgresoVotosProps) {
  const texto = `${progreso.emitidos} de ${progreso.total} han votado`
  return (
    <div
      className={['progreso-votos', className].filter(Boolean).join(' ')}
      aria-label="Progreso de la votación"
    >
      <p className="progreso-votos__texto">{texto}</p>
      <BarraProgreso
        valor={progreso.emitidos}
        max={progreso.total}
        etiqueta="Votos recibidos"
        textoValor={texto}
      />
    </div>
  )
}

export interface PapeletaProps {
  rondaId: string
  candidatos: Jugador[]
  votoPropio: Voto | null
  puedeVotar: boolean
  deshabilitado?: boolean
  pendienteCandidatoId: string | null
  propioId: string | null
  onVotar: (candidatoId: string) => void
}

/**
 * Papeleta táctil del jugador y del anfitrión jugador. Los candidatos son
 * botones de un grupo etiquetado; el estado seleccionado se pinta únicamente a
 * partir del `tu.voto` confirmado por el servidor. Mientras un voto está
 * pendiente de acuse no se marca ninguna elección como confirmada.
 */
export function Papeleta({
  rondaId,
  candidatos,
  votoPropio,
  puedeVotar,
  deshabilitado = false,
  pendienteCandidatoId,
  propioId,
  onVotar,
}: PapeletaProps) {
  const tituloId = useId()
  const seleccionadoId =
    votoPropio !== null && votoPropio.ronda_id === rondaId
      ? votoPropio.candidato_id
      : null
  const bloqueado =
    !puedeVotar || deshabilitado || pendienteCandidatoId !== null

  return (
    <section className="papeleta" aria-labelledby={tituloId}>
      <p id={tituloId} className="papeleta__titulo">
        Elige a una persona
      </p>
      <div
        className="papeleta__candidatos"
        role="group"
        aria-label="Elige a una persona"
        aria-busy={pendienteCandidatoId !== null || undefined}
      >
        {candidatos.map((candidato) => {
          const seleccionado = seleccionadoId === candidato.id
          return (
            <button
              key={candidato.id}
              type="button"
              className="papeleta__candidato"
              aria-pressed={seleccionado}
              data-candidato-id={candidato.id}
              data-seleccionado={seleccionado || undefined}
              disabled={bloqueado}
              onClick={() => {
                if (seleccionado) return
                onVotar(candidato.id)
              }}
            >
              <Avatar
                avatar={candidato.avatar}
                nombre={candidato.nombre}
                aspecto={candidato.aspecto}
                tamano="normal"
              />
              <span className="papeleta__nombre">
                {candidato.nombre}
                {propioId === candidato.id && (
                  <span className="papeleta__propio">Tú</span>
                )}
              </span>
              {seleccionado && (
                <span className="papeleta__marca" aria-hidden="true">
                  ✓
                </span>
              )}
            </button>
          )
        })}
      </div>
    </section>
  )
}

export interface ListaCandidatosPasivaProps {
  candidatos: Jugador[]
  propioId?: string | null
  className?: string
}

/**
 * Candidatos en solo lectura para la televisión y el anfitrión director:
 * nunca hay botones, marcas de voto ni interacción.
 */
export function ListaCandidatosPasiva({
  candidatos,
  propioId = null,
  className,
}: ListaCandidatosPasivaProps) {
  return (
    <ul
      className={['candidatos-pasivos', className].filter(Boolean).join(' ')}
      aria-label="Candidatos"
    >
      {candidatos.map((candidato) => (
        <li key={candidato.id} className="candidatos-pasivos__elemento">
          <Avatar
            avatar={candidato.avatar}
            nombre={candidato.nombre}
            aspecto={candidato.aspecto}
          />
          <span className="candidatos-pasivos__nombre">
            {candidato.nombre}
            {propioId === candidato.id && (
              <span className="papeleta__propio">Tú</span>
            )}
          </span>
        </li>
      ))}
    </ul>
  )
}
