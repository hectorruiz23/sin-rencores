export function formatearTiempo(restanteMs: number | null): string {
  if (restanteMs === null || !Number.isFinite(restanteMs)) return 'Sin límite'
  const totalSegundos = Math.max(0, Math.ceil(restanteMs / 1000))
  const minutos = Math.floor(totalSegundos / 60)
  const segundos = totalSegundos % 60
  return `${String(minutos).padStart(2, '0')}:${String(segundos).padStart(2, '0')}`
}

export interface TemporizadorProps {
  restanteMs: number | null
  ilimitado?: boolean
  congelado?: boolean
  cerrando?: boolean
  etiqueta?: string
  className?: string
}

export function Temporizador({
  restanteMs,
  ilimitado = false,
  congelado = false,
  cerrando = false,
  etiqueta = 'Tiempo restante',
  className,
}: TemporizadorProps) {
  const sinLimite = ilimitado || restanteMs === null
  const texto = sinLimite
    ? 'Sin límite'
    : cerrando
      ? 'Cerrando…'
      : formatearTiempo(restanteMs)
  const etiquetaAccesible = sinLimite
    ? `${etiqueta}: Sin límite`
    : cerrando
      ? 'Cerrando la ronda'
      : `${etiqueta}: ${texto}${congelado ? ' (congelado)' : ''}`

  return (
    <span
      className={['temporizador', className].filter(Boolean).join(' ')}
      role="timer"
      aria-label={etiquetaAccesible}
      aria-live="off"
      data-congelado={congelado || undefined}
    >
      {congelado && !sinLimite && (
        <span className="temporizador__prefijo">Tiempo congelado</span>
      )}
      {congelado && !sinLimite && (
        <span className="temporizador__icono" aria-hidden="true">
          ⏸
        </span>
      )}
      <span className="temporizador__valor">{texto}</span>
    </span>
  )
}
