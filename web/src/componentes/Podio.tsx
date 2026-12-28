import type { PodioEntrada } from '../cliente/protocolo'
import { Avatar } from './Avatar'

export interface PodioProps {
  pregunta: string
  entradas: PodioEntrada[]
  className?: string
}

/**
 * Revelación pública del podio: solo la pregunta y las entradas agregadas que
 * envía el servidor (nombre, avatar y porcentaje). Respeta el orden y los
 * empates recibidos, no recalcula nada y deja el avance en manos del anfitrión.
 */
export function Podio({ pregunta, entradas, className }: PodioProps) {
  return (
    <section
      className={['podio', className].filter(Boolean).join(' ')}
      aria-label="Podio"
      aria-live="polite"
    >
      <p className="pregunta-activa podio__pregunta">{pregunta}</p>
      {entradas.length === 0 ? (
        <p className="podio__vacio">Nadie votó en esta ronda.</p>
      ) : (
        <ul className="podio__lista" aria-label="Podio">
          {entradas.map((entrada, indice) => (
            <li
              key={`${entrada.nombre}-${indice}`}
              className="podio__entrada"
            >
              <Avatar
                avatar={entrada.avatar}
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
