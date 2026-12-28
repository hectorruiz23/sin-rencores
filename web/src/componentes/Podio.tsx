import type { PodioEntrada } from '../cliente/protocolo'
import { Avatar } from './Avatar'

const reacciones = {
  palazo: 'golpe',
  curacion: 'carino',
  ninguna: null,
} as const

export interface PodioProps {
  pregunta: string
  entradas: PodioEntrada[]
  className?: string
  animar?: boolean
}

/**
 * Revelación pública del podio: solo la pregunta y las entradas agregadas que
 * envía el servidor (nombre, avatar y porcentaje). Respeta el orden y los
 * empates recibidos, no recalcula nada y deja el avance en manos del anfitrión.
 */
export function Podio({ pregunta, entradas, className, animar }: PodioProps) {
  const niveles = [...new Set(entradas.map((entrada) => entrada.porcentaje))]
  const ganadorUnico = entradas.length === 3 && entradas[0]?.porcentaje !== entradas[1]?.porcentaje
  return (
    <section
      className={['podio', className].filter(Boolean).join(' ')}
      data-revelar={animar && entradas.length > 0 ? true : undefined}
      data-centrar={ganadorUnico || undefined}
      aria-label="Podio"
      aria-live="polite"
    >
      <p className="pregunta-activa podio__pregunta" data-larga={pregunta.length > 95}>
        {pregunta}
      </p>
      {entradas.length === 0 ? (
        <p className="podio__vacio">Nadie votó en esta ronda.</p>
      ) : (
        <ul className="podio__lista" aria-label="Podio">
          {entradas.map((entrada, indice) => (
            <li
              key={`${entrada.nombre}-${indice}`}
              className="podio__entrada"
              data-nivel={niveles.indexOf(entrada.porcentaje)}
            >
              <Avatar
                avatar={entrada.avatar}
                aspecto={entrada.aspecto}
                reaccion={animar ? reacciones[entrada.reaccion] : null}
                nombre={entrada.nombre}
                className="podio__avatar"
              />
              <span className="podio__nombre">{entrada.nombre}</span>
              <span className="podio__porcentaje">{entrada.porcentaje} %</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
