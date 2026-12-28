import type { ReactNode } from 'react'
import { Boton } from './Boton'

export interface EstadoCargandoProps {
  texto: string
  className?: string
}

export function EstadoCargando({ texto, className }: EstadoCargandoProps) {
  return (
    <div
      className={['estado-cargando', className].filter(Boolean).join(' ')}
      role="status"
      aria-busy="true"
      aria-live="polite"
    >
      <span className="esqueleto" aria-hidden="true" />
      <p className="estado-cargando__texto">{texto}</p>
    </div>
  )
}

export type TonoAviso = 'info' | 'error' | 'exito'

export interface AvisoProps {
  children: ReactNode
  tono?: TonoAviso
  titulo?: string
  onReintentar?: () => void
  textoReintentar?: string
  className?: string
}

export function Aviso({
  children,
  tono = 'info',
  titulo,
  onReintentar,
  textoReintentar = 'Reintentar ahora',
  className,
}: AvisoProps) {
  const icono = tono === 'error' ? '!' : tono === 'exito' ? '✓' : 'i'
  return (
    <div
      className={['aviso', `aviso--${tono}`, className]
        .filter(Boolean)
        .join(' ')}
      role={tono === 'error' ? 'alert' : 'status'}
      aria-live={tono === 'error' ? 'assertive' : 'polite'}
    >
      <span className="aviso__icono" aria-hidden="true">
        {icono}
      </span>
      <div className="aviso__cuerpo">
        {titulo && <p className="aviso__titulo">{titulo}</p>}
        <p className="aviso__texto">{children}</p>
        {onReintentar && (
          <Boton variante="secundario" onClick={onReintentar}>
            {textoReintentar}
          </Boton>
        )}
      </div>
    </div>
  )
}

export interface BannerSinConexionProps {
  visible: boolean
  onReintentar?: () => void
}

export function BannerSinConexion({
  visible,
  onReintentar,
}: BannerSinConexionProps) {
  if (!visible) return null
  return (
    <Aviso
      tono="error"
      className="banner-sin-conexion"
      onReintentar={onReintentar}
    >
      Sin conexión. Reconectando…
    </Aviso>
  )
}

export interface EstadoVacioProps {
  titulo: string
  descripcion?: ReactNode
  className?: string
}

export function EstadoVacio({
  titulo,
  descripcion,
  className,
}: EstadoVacioProps) {
  return (
    <div
      className={['estado-vacio', className].filter(Boolean).join(' ')}
      role="status"
    >
      <p className="estado-vacio__titulo">{titulo}</p>
      {descripcion && (
        <p className="estado-vacio__descripcion">{descripcion}</p>
      )}
    </div>
  )
}
