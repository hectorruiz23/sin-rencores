import {
  forwardRef,
  useId,
  type InputHTMLAttributes,
  type ReactNode,
  type TextareaHTMLAttributes,
} from 'react'
import { AVATARES } from '../avatares'
import { Avatar } from './Avatar'

function idDescripcion(
  ayudaId: string,
  errorId: string,
  ayuda: ReactNode | undefined,
  error: string | null | undefined,
): string | undefined {
  const ids = [ayuda ? ayudaId : null, error ? errorId : null].filter(Boolean)
  return ids.length > 0 ? ids.join(' ') : undefined
}

export interface CampoTextoProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, 'id'> {
  etiqueta: string
  id?: string
  ayuda?: ReactNode
  error?: string | null
}

export const CampoTexto = forwardRef<HTMLInputElement, CampoTextoProps>(
  function CampoTexto(
    { etiqueta, id, ayuda, error, className, ...rest },
    ref,
  ) {
    const generado = useId()
    const campoId = id ?? generado
    const ayudaId = `${campoId}-ayuda`
    const errorId = `${campoId}-error`
    const describedBy = idDescripcion(ayudaId, errorId, ayuda, error)
    return (
      <div className="campo">
        <label className="campo__etiqueta" htmlFor={campoId}>
          {etiqueta}
        </label>
        <input
          {...rest}
          ref={ref}
          id={campoId}
          className={['campo__control', className].filter(Boolean).join(' ')}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy}
        />
        {ayuda && (
          <p id={ayudaId} className="campo__ayuda">
            {ayuda}
          </p>
        )}
        {error && (
          <p id={errorId} className="campo__error" role="alert">
            {error}
          </p>
        )}
      </div>
    )
  },
)

export interface CampoAreaProps
  extends Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'id'> {
  etiqueta: string
  id?: string
  ayuda?: ReactNode
  error?: string | null
}

export const CampoArea = forwardRef<HTMLTextAreaElement, CampoAreaProps>(
  function CampoArea(
    { etiqueta, id, ayuda, error, className, ...rest },
    ref,
  ) {
    const generado = useId()
    const campoId = id ?? generado
    const ayudaId = `${campoId}-ayuda`
    const errorId = `${campoId}-error`
    const describedBy = idDescripcion(ayudaId, errorId, ayuda, error)
    return (
      <div className="campo">
        <label className="campo__etiqueta" htmlFor={campoId}>
          {etiqueta}
        </label>
        <textarea
          {...rest}
          ref={ref}
          id={campoId}
          className={['campo__control', 'campo__area', className]
            .filter(Boolean)
            .join(' ')}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy}
        />
        {ayuda && (
          <p id={ayudaId} className="campo__ayuda">
            {ayuda}
          </p>
        )}
        {error && (
          <p id={errorId} className="campo__error" role="alert">
            {error}
          </p>
        )}
      </div>
    )
  },
)

export interface GrupoOpcionesOpcion {
  valor: string
  titulo: string
  descripcion?: string
}

export interface GrupoOpcionesProps {
  leyenda: string
  nombre: string
  valor: string
  onChange: (valor: string) => void
  opciones: readonly GrupoOpcionesOpcion[]
  ayuda?: ReactNode
  disposicion?: 'lista' | 'fila'
  disabled?: boolean
}

export function GrupoOpciones({
  leyenda,
  nombre,
  valor,
  onChange,
  opciones,
  ayuda,
  disposicion = 'lista',
  disabled = false,
}: GrupoOpcionesProps) {
  const baseId = useId()
  const ayudaId = `${baseId}-ayuda`
  return (
    <fieldset
      className="grupo-campo"
      aria-describedby={ayuda ? ayudaId : undefined}
    >
      <legend className="campo__etiqueta">{leyenda}</legend>
      <div
        className={[
          'grupo-opciones',
          disposicion === 'fila' ? 'grupo-opciones--fila' : '',
        ]
          .filter(Boolean)
          .join(' ')}
      >
        {opciones.map((opcion, indice) => {
          const tituloId = `${baseId}-${indice}-titulo`
          const descripcionId = `${baseId}-${indice}-descripcion`
          const seleccionada = valor === opcion.valor
          return (
            <label
              key={opcion.valor}
              className="opcion-radio"
              data-seleccionado={seleccionada || undefined}
            >
              <input
                type="radio"
                name={nombre}
                value={opcion.valor}
                checked={seleccionada}
                onChange={() => onChange(opcion.valor)}
                aria-labelledby={tituloId}
                aria-describedby={
                  opcion.descripcion ? descripcionId : undefined
                }
                disabled={disabled}
              />
              <span className="opcion-radio__cuerpo">
                <span id={tituloId} className="opcion-radio__titulo">
                  {opcion.titulo}
                </span>
                {opcion.descripcion && (
                  <span
                    id={descripcionId}
                    className="opcion-radio__descripcion"
                  >
                    {opcion.descripcion}
                  </span>
                )}
              </span>
            </label>
          )
        })}
      </div>
      {ayuda && (
        <p id={ayudaId} className="campo__ayuda">
          {ayuda}
        </p>
      )}
    </fieldset>
  )
}

export interface SelectorAvatarProps {
  valor: string
  onChange: (valor: string) => void
  error?: string | null
  disabled?: boolean
}

export function SelectorAvatar({
  valor,
  onChange,
  error,
  disabled = false,
}: SelectorAvatarProps) {
  const grupoId = useId()
  const errorId = `${grupoId}-error`
  return (
    <fieldset
      className="grupo-campo"
      aria-describedby={error ? errorId : undefined}
    >
      <legend className="campo__etiqueta">Avatar</legend>
      <div className="selector-avatar">
        {AVATARES.map((opcion) => {
          const seleccionado = valor === opcion.id
          return (
            <label
              key={opcion.id}
              className="avatar-opcion"
              data-seleccionado={seleccionado || undefined}
            >
              <input
                type="radio"
                name={grupoId}
                value={opcion.id}
                checked={seleccionado}
                onChange={() => onChange(opcion.id)}
                disabled={disabled}
              />
              <Avatar avatar={opcion.id} nombre={opcion.etiqueta} />
              <span className="avatar-opcion__etiqueta">{opcion.etiqueta}</span>
            </label>
          )
        })}
      </div>
      {error && (
        <p id={errorId} className="campo__error" role="alert">
          {error}
        </p>
      )}
    </fieldset>
  )
}
