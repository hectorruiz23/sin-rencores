export interface ProgresoProps {
  valor: number
  etiqueta: string
  max?: number
  textoValor?: string
  mostrarValor?: boolean
  className?: string
}

export function Progreso({
  valor,
  etiqueta,
  max = 100,
  textoValor,
  mostrarValor = false,
  className,
}: ProgresoProps) {
  const maxSeguro = Number.isFinite(max) && max > 0 ? max : 100
  const valorSeguro = Number.isFinite(valor) ? valor : 0
  const valorLimitado = Math.min(maxSeguro, Math.max(0, valorSeguro))
  const porcentaje = Math.round((valorLimitado / maxSeguro) * 100)
  const texto = textoValor ?? `${porcentaje} %`

  return (
    <div
      className={['progreso-bloque', className].filter(Boolean).join(' ')}
    >
      <div
        className="progreso"
        role="progressbar"
        aria-label={etiqueta}
        aria-valuemin={0}
        aria-valuemax={maxSeguro}
        aria-valuenow={valorLimitado}
        aria-valuetext={texto}
      >
        <div
          className="progreso__barra"
          style={{ width: `${porcentaje}%` }}
        />
      </div>
      {mostrarValor && (
        <span className="progreso__valor" aria-hidden="true">
          {texto}
        </span>
      )}
    </div>
  )
}
