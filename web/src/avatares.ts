export interface OpcionAvatar {
  id: string
  etiqueta: string
}

/**
 * Colección de avatares de la interfaz. Los identificadores cumplen
 * `[a-z0-9_-]{1,32}` y se envían tal cual al servidor; la etiqueta es solo para
 * mostrar y nombrar el control.
 */
export const AVATARES: readonly OpcionAvatar[] = [
  { id: 'zorro', etiqueta: 'Zorro' },
  { id: 'gato', etiqueta: 'Gato' },
  { id: 'buho', etiqueta: 'Búho' },
  { id: 'osa', etiqueta: 'Osa' },
  { id: 'lobo', etiqueta: 'Lobo' },
  { id: 'conejo', etiqueta: 'Conejo' },
  { id: 'pato', etiqueta: 'Pato' },
  { id: 'rana', etiqueta: 'Rana' },
  { id: 'zebra', etiqueta: 'Zebra' },
  { id: 'pulpo', etiqueta: 'Pulpo' },
  { id: 'aguila', etiqueta: 'Águila' },
  { id: 'tortuga', etiqueta: 'Tortuga' },
  { id: 'lechuza', etiqueta: 'Lechuza' },
  { id: 'delfin', etiqueta: 'Delfín' },
  { id: 'panda', etiqueta: 'Panda' },
  { id: 'koala', etiqueta: 'Koala' },
]

export const AVATAR_POR_DEFECTO_ANFITRION = 'zorro'
export const AVATAR_POR_DEFECTO_INVITADO = 'gato'

export function etiquetaAvatar(id: string): string {
  return AVATARES.find((opcion) => opcion.id === id)?.etiqueta ?? id
}
