import { describe, expect, it } from 'vitest'
import {
  MENSAJE_PIN,
  normalizarNombre,
  normalizarPin,
  validarNombre,
  validarPin,
  validarPreguntasPropias,
} from './formulario'

describe('validación de formularios', () => {
  it('normaliza nombres y rechaza vacíos, controles o demasiado largos', () => {
    expect(normalizarNombre('  Ana   María ')).toBe('Ana María')
    expect(validarNombre('  Ana   María ')).toBeNull()
    expect(validarNombre('   ')).toBe('Escribe tu nombre.')
    expect(validarNombre('Ana\tMaría')).toBe(
      'El nombre no puede contener caracteres de control.',
    )
    expect(validarNombre('a'.repeat(25))).toBe(
      'El nombre puede tener como máximo 24 caracteres.',
    )
    expect(validarNombre('á'.repeat(24))).toBeNull()
  })

  it('valida el PIN de 6 caracteres alfanuméricos en mayúsculas', () => {
    expect(normalizarPin(' k7m2qx ')).toBe('K7M2QX')
    expect(validarPin('K7M2QX')).toBeNull()
    expect(validarPin('k7m2qx')).toBeNull()
    expect(validarPin('K7M2Q')).toBe(MENSAJE_PIN)
    expect(validarPin('K7M2Q!')).toBe(MENSAJE_PIN)
  })

  it('valida la lista de preguntas ignorando líneas vacías y señalando la línea', () => {
    expect(
      validarPreguntasPropias('¿Quién organiza?\r\n\r\n  ¿Quién   llega? \n'),
    ).toBeNull()
    expect(validarPreguntasPropias('  \n\t\n')).toBe(
      'Escribe al menos una pregunta (una por línea).',
    )
    expect(validarPreguntasPropias('ab\n¿Válida?')).toBe(
      'La línea 1 debe tener entre 3 y 200 caracteres.',
    )
    expect(validarPreguntasPropias('¿Válida?\n' + 'a'.repeat(201))).toBe(
      'La línea 2 debe tener entre 3 y 200 caracteres.',
    )
    expect(validarPreguntasPropias('¿Válida?\n¿Mal\tcontrol?')).toBe(
      'La línea 2 contiene caracteres no permitidos.',
    )
  })
})
