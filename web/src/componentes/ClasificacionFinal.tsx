import type { CSSProperties } from 'react'
import type { ClasificacionEntrada } from '../cliente/protocolo'
import { Avatar } from './Avatar'

export interface ClasificacionFinalProps {
  entradas: ClasificacionEntrada[]
  className?: string
}

function textoAciertos(cantidad: number): string {
  return cantidad === 1 ? '1 acierto' : `${cantidad} aciertos`
}

/**
 * Clasificación final de solo lectura. Presenta las filas en el orden y con
 * las posiciones que decide el servidor, destaca como ganador o ganadores a
 * quienes comparten la posición 1 y no añade votos, porcentajes ni premios.
 */
export function ClasificacionFinal({
  entradas,
  className,
}: ClasificacionFinalProps) {
  const ganadores = entradas.filter((entrada) => entrada.posicion === 1)
  const filas = Math.max(1, Math.ceil(entradas.length / 2))
  const estilo = { '--filas-clasificacion': filas } as CSSProperties

  return (
    <section
      className={['clasificacion-final', className].filter(Boolean).join(' ')}
      aria-label="Clasificación final"
      aria-live="polite"
    >
      <header className="clasificacion-final__cabecera">
        <h2 className="clasificacion-final__titulo">Clasificación final</h2>
        <span className="clasificacion-final__contador">
          {entradas.length} jugadores
        </span>
      </header>
      {ganadores.length > 0 && (
        <p className="clasificacion-final__ganadores">
          {ganadores.length === 1 ? 'Ganador: ' : 'Ganadores: '}
          <strong>{ganadores.map((entrada) => entrada.nombre).join(', ')}</strong>
        </p>
      )}
      <div className="clasificacion-final__desplazamiento">
        <ol
          className="clasificacion-final__lista"
          style={estilo}
          aria-label="Clasificación final"
        >
          {entradas.map((entrada, indice) => {
            const ganador = entrada.posicion === 1
            return (
              <li
                key={`${entrada.posicion}-${entrada.nombre}-${indice}`}
                className={[
                  'clasificacion-final__fila',
                  ganador ? 'clasificacion-final__fila--ganador' : '',
                ]
                  .filter(Boolean)
                  .join(' ')}
                data-ganador={ganador ? 'true' : undefined}
              >
                <span className="clasificacion-final__posicion">
                  {`${entrada.posicion}.º`}
                </span>
                <Avatar
                  avatar={entrada.avatar}
                  aspecto={entrada.aspecto}
                  nombre={entrada.nombre}
                  className="clasificacion-final__avatar"
                />
                <span className="clasificacion-final__nombre">
                  {entrada.nombre}
                </span>
                <span className="clasificacion-final__aciertos">
                  {textoAciertos(entrada.aciertos)}
                </span>
              </li>
            )
          })}
        </ol>
      </div>
    </section>
  )
}
