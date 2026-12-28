import type { PodioEntrada, Reaccion } from '../cliente/protocolo'
import { Avatar, type ReaccionAvatar } from './Avatar'

const REACCION_AVATAR: Record<Reaccion, ReaccionAvatar | null> = {
  palazo: 'golpe',
  curacion: 'carino',
  ninguna: null,
}

const DESCRIPCION_REACCION: Record<Reaccion, string | null> = {
  palazo: 'Recibe un palazo.',
  curacion: 'Recibe una muestra de cariño.',
  ninguna: null,
}

export interface PodioProps {
  pregunta: string
  entradas: PodioEntrada[]
  className?: string
  animar?: boolean
  rondaId?: string
}

/**
 * Revelación pública del podio: solo la pregunta y las entradas agregadas que
 * envía el servidor (nombre, avatar, porcentaje, aspecto y reacción). Respeta
 * el orden y los empates recibidos, no recalcula nada y deja el avance en
 * manos del anfitrión. La reacción de un solo uso se dibuja únicamente sobre
 * las entradas que la reciben al revelar; al reconectar permanece el aspecto
 * resultante sin repetir el golpe. La reacción se describe en texto accesible
 * sin cifras ni magnitudes.
 */
export function Podio({
  pregunta,
  entradas,
  className,
  animar = false,
  rondaId,
}: PodioProps) {
  const niveles = [...new Set(entradas.map((entrada) => entrada.porcentaje))]
  const ganadorUnico =
    entradas.length === 3 &&
    entradas[0]?.porcentaje !== entradas[1]?.porcentaje
  return (
    <section
      className={['podio', className].filter(Boolean).join(' ')}
      data-revelar={animar && entradas.length > 0 ? true : undefined}
      data-centrar={ganadorUnico || undefined}
      aria-label="Podio"
      aria-live="polite"
    >
      <p
        className="pregunta-activa podio__pregunta"
        data-larga={pregunta.length > 95}
      >
        {pregunta}
      </p>
      {entradas.length === 0 ? (
        <p className="podio__vacio">Nadie votó en esta ronda.</p>
      ) : (
        <ul className="podio__lista" aria-label="Podio">
          {entradas.map((entrada, indice) => {
            const reaccion = animar
              ? (REACCION_AVATAR[entrada.reaccion] ?? null)
              : null
            const descripcion =
              DESCRIPCION_REACCION[entrada.reaccion] ?? null
            const consenso =
              reaccion && entrada.porcentaje >= 75 ? 'alto' : undefined
            return (
              <li
                key={`${entrada.nombre}-${indice}`}
                className="podio__entrada"
                data-nivel={niveles.indexOf(entrada.porcentaje)}
                data-consenso={consenso}
              >
                <Avatar
                  avatar={entrada.avatar}
                  nombre={entrada.nombre}
                  className="podio__avatar"
                  aspecto={entrada.aspecto}
                  reaccion={reaccion}
                  claveReaccion={rondaId}
                />
                <span className="podio__nombre">{entrada.nombre}</span>
                <span className="podio__porcentaje">
                  {entrada.porcentaje} %
                </span>
                {descripcion && (
                  <span className="podio__reaccion solo-lectores">
                    {descripcion}
                  </span>
                )}
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}
