export type FuentePreguntasUI = 'catalogo' | 'propias' | 'mezcla'

export const MENSAJE_PIN =
  'El PIN debe tener 6 caracteres: letras de la A a la Z y números.'

const LONGITUD_MAX_NOMBRE = 24
const LONGITUD_MIN_PREGUNTA = 3
const LONGITUD_MAX_PREGUNTA = 200

function contieneControl(texto: string): boolean {
  return /\p{Cc}/u.test(texto)
}

function acortarEspacios(texto: string): string {
  return texto.trim().split(/\s+/).join(' ')
}

function longitudCaracteres(texto: string): number {
  return [...texto].length
}

/** Normaliza el nombre igual que el servidor para poder validar su longitud. */
export function normalizarNombre(valor: string): string {
  return acortarEspacios(valor)
}

export function validarNombre(valor: string): string | null {
  if (contieneControl(valor)) {
    return 'El nombre no puede contener caracteres de control.'
  }
  const normalizado = normalizarNombre(valor)
  if (normalizado === '') {
    return 'Escribe tu nombre.'
  }
  if (longitudCaracteres(normalizado) > LONGITUD_MAX_NOMBRE) {
    return `El nombre puede tener como máximo ${LONGITUD_MAX_NOMBRE} caracteres.`
  }
  return null
}

export function normalizarPin(valor: string): string {
  return valor.trim().toUpperCase()
}

export function validarPin(valor: string): string | null {
  const normalizado = normalizarPin(valor)
  if (!/^[A-Z0-9]{6}$/.test(normalizado)) {
    return MENSAJE_PIN
  }
  return null
}

/**
 * Valida la lista pegada por líneas con las mismas reglas que el servidor:
 * se ignoran las líneas vacías, cada línea no vacía se recorta y colapsa
 * espacios, y debe tener entre 3 y 200 caracteres sin caracteres de control.
 */
export function validarPreguntasPropias(texto: string): string | null {
  const lineas = texto.replaceAll('\r\n', '\n').replaceAll('\r', '\n').split('\n')
  let preguntasValidas = 0
  for (let indice = 0; indice < lineas.length; indice += 1) {
    const linea = lineas[indice] ?? ''
    if (linea.trim() === '') continue
    if (contieneControl(linea)) {
      return `La línea ${indice + 1} contiene caracteres no permitidos.`
    }
    const normalizada = acortarEspacios(linea)
    const longitud = longitudCaracteres(normalizada)
    if (longitud < LONGITUD_MIN_PREGUNTA || longitud > LONGITUD_MAX_PREGUNTA) {
      return `La línea ${indice + 1} debe tener entre ${LONGITUD_MIN_PREGUNTA} y ${LONGITUD_MAX_PREGUNTA} caracteres.`
    }
    preguntasValidas += 1
  }
  if (preguntasValidas === 0) {
    return 'Escribe al menos una pregunta (una por línea).'
  }
  return null
}
