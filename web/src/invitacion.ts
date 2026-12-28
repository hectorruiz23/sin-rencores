/**
 * URL pública de invitación a partir de la ruta relativa `/j/{pin}` que
 * entrega el servidor. El QR debe poder escanearse desde otro dispositivo, por
 * eso incorpora el origen actual; nunca añade credenciales, query ni hash.
 */
export function urlInvitacionCompleta(
  urlPublica: string,
  origen?: string,
): string {
  if (/^https?:\/\//i.test(urlPublica)) return urlPublica
  const base =
    origen ??
    (typeof window !== 'undefined' && window.location
      ? window.location.origin
      : '')
  if (!base) return urlPublica
  try {
    const url = new URL(urlPublica, base)
    url.search = ''
    url.hash = ''
    return url.toString()
  } catch {
    return urlPublica
  }
}

/** Copia texto al portapapeles con respaldo manual si la API no está disponible. */
export async function copiarTexto(texto: string): Promise<boolean> {
  try {
    if (
      typeof navigator !== 'undefined' &&
      navigator.clipboard &&
      typeof navigator.clipboard.writeText === 'function'
    ) {
      await navigator.clipboard.writeText(texto)
      return true
    }
  } catch {
    // Se intenta el método clásico con un textarea temporal.
  }
  if (typeof document === 'undefined') return false
  const area = document.createElement('textarea')
  area.value = texto
  area.setAttribute('readonly', '')
  area.style.position = 'fixed'
  area.style.top = '0'
  area.style.left = '0'
  area.style.opacity = '0'
  document.body.appendChild(area)
  area.select()
  let copiado = false
  try {
    copiado = document.execCommand('copy')
  } catch {
    copiado = false
  }
  area.remove()
  return copiado
}
