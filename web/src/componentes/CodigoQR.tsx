import { useMemo } from 'react'
import { create as crearQR } from 'qrcode'

export interface CodigoQRProps {
  texto: string
  etiqueta: string
  className?: string
}

interface MatrizQR {
  vista: number
  ruta: string
}

/** Genera la matriz y la ruta SVG del QR íntegramente en el navegador. */
export function matrizQR(texto: string): MatrizQR {
  const qr = crearQR(texto, { errorCorrectionLevel: 'M' })
  const margen = 4
  const modulos = qr.modules
  const tamaño = modulos.size
  const vista = tamaño + margen * 2
  let ruta = ''
  for (let fila = 0; fila < tamaño; fila += 1) {
    for (let columna = 0; columna < tamaño; columna += 1) {
      if (modulos.get(fila, columna)) {
        ruta += `M${columna + margen} ${fila + margen}h1v1h-1z`
      }
    }
  }
  return { vista, ruta }
}

/**
 * Código QR local sin peticiones de red: dibuja los módulos como SVG sobre
 * fondo blanco con margen de silencio para que sea legible en pantalla o al
 * imprimirlo. El texto codificado nunca debe contener credenciales.
 */
export function CodigoQR({ texto, etiqueta, className }: CodigoQRProps) {
  const { vista, ruta } = useMemo(() => matrizQR(texto), [texto])
  return (
    <svg
      className={['codigo-qr', className].filter(Boolean).join(' ')}
      viewBox={`0 0 ${vista} ${vista}`}
      role="img"
      aria-label={etiqueta}
      shapeRendering="crispEdges"
    >
      <rect width={vista} height={vista} fill="#ffffff" />
      <path d={ruta} fill="#111318" />
    </svg>
  )
}
