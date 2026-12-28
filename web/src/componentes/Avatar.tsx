const ilustraciones = import.meta.glob<string>('../ilustraciones/*.svg', {
  eager: true,
  query: '?url',
  import: 'default',
})

export interface AvatarProps {
  avatar: string
  nombre?: string
  tamano?: 'normal' | 'grande'
  className?: string
}

/**
 * Avatar decorativo: el nombre siempre se muestra en texto junto a él, por eso
 * se oculta a lectores de pantalla (igual que un `alt=""`).
 */
export function Avatar({
  avatar,
  nombre,
  tamano = 'normal',
  className,
}: AvatarProps) {
  const limpio = avatar.trim()
  const imagen = ilustraciones[`../ilustraciones/${limpio}.svg`]
  const inicial = (limpio[0] ?? nombre?.trim()[0] ?? '?').toUpperCase()
  const clases = ['avatar', `avatar--${tamano}`, className]
    .filter(Boolean)
    .join(' ')

  return (
    <span className={clases} data-avatar={limpio} aria-hidden="true">
      {imagen ? <img src={imagen} alt="" draggable={false} /> : inicial}
    </span>
  )
}
