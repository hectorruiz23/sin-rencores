import { forwardRef, type ButtonHTMLAttributes, type ReactNode } from 'react'

export type VarianteBoton = 'principal' | 'secundario' | 'peligro' | 'texto'
export type TamanoBoton = 'normal' | 'grande'

export interface BotonProps
  extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'children'> {
  variante?: VarianteBoton
  tamano?: TamanoBoton
  cargando?: boolean
  textoCargando?: ReactNode
  children: ReactNode
}

export const Boton = forwardRef<HTMLButtonElement, BotonProps>(function Boton(
  {
    variante = 'secundario',
    tamano = 'normal',
    cargando = false,
    textoCargando,
    disabled,
    className,
    children,
    type = 'button',
    ...rest
  },
  ref,
) {
  const clases = [
    'boton',
    `boton--${variante}`,
    `boton--${tamano}`,
    cargando ? 'boton--cargando' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ')

  return (
    <button
      ref={ref}
      type={type}
      className={clases}
      disabled={disabled || cargando}
      aria-busy={cargando || undefined}
      {...rest}
    >
      {cargando && textoCargando ? textoCargando : children}
    </button>
  )
})
