import { useId, type HTMLAttributes, type ReactNode } from 'react'
import { Avatar, type AspectoAvatar } from './Avatar'

export interface ListaProps
  extends Omit<HTMLAttributes<HTMLElement>, 'title'> {
  titulo?: string
  etiqueta?: string
  contador?: string | number
  ordenada?: boolean
  columnas?: boolean
  desplazable?: boolean
  children: ReactNode
}

export function Lista({
  titulo,
  etiqueta,
  contador,
  ordenada = false,
  columnas = false,
  desplazable = false,
  children,
  className,
  ...rest
}: ListaProps) {
  const tituloId = useId()
  const nombreLista = etiqueta ?? titulo

  const lista = ordenada ? (
    <ol
      className={['lista', columnas ? 'lista--columnas' : '']
        .filter(Boolean)
        .join(' ')}
      aria-label={nombreLista}
    >
      {children}
    </ol>
  ) : (
    <ul
      className={['lista', columnas ? 'lista--columnas' : '']
        .filter(Boolean)
        .join(' ')}
      aria-label={nombreLista}
    >
      {children}
    </ul>
  )

  return (
    <section
      className={['lista-bloque', className].filter(Boolean).join(' ')}
      aria-labelledby={titulo ? tituloId : undefined}
      {...rest}
    >
      {titulo && (
        <header className="lista-bloque__cabecera">
          <h2 id={tituloId} className="lista-bloque__titulo">
            {titulo}
          </h2>
          {contador !== undefined && (
            <span className="lista-bloque__contador">{contador}</span>
          )}
        </header>
      )}
      {desplazable ? (
        <div className="lista-bloque__desplazamiento">{lista}</div>
      ) : (
        lista
      )}
    </section>
  )
}

export interface ElementoListaProps
  extends Omit<HTMLAttributes<HTMLLIElement>, 'title'> {
  avatar?: string
  aspecto?: AspectoAvatar
  nombre?: ReactNode
  detalle?: ReactNode
  marca?: ReactNode
  seleccionado?: boolean
  propio?: boolean
  children?: ReactNode
}

export function ElementoLista({
  avatar,
  aspecto,
  nombre,
  detalle,
  marca,
  seleccionado = false,
  propio = false,
  children,
  className,
  ...rest
}: ElementoListaProps) {
  const clases = [
    'lista__elemento',
    seleccionado ? 'lista__elemento--seleccionado' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ')

  return (
    <li
      className={clases}
      aria-current={propio ? 'true' : undefined}
      data-seleccionado={seleccionado || undefined}
      {...rest}
    >
      {avatar && (
        <Avatar
          avatar={avatar}
          nombre={typeof nombre === 'string' ? nombre : undefined}
          aspecto={aspecto}
        />
      )}
      {(nombre !== undefined || detalle !== undefined) && (
        <span className="lista__texto">
          {nombre !== undefined && (
            <span className="lista__nombre">{nombre}</span>
          )}
          {detalle !== undefined && (
            <span className="lista__detalle">{detalle}</span>
          )}
        </span>
      )}
      {marca !== undefined && <span className="lista__marca">{marca}</span>}
      {children}
    </li>
  )
}
