import { describe, expect, it } from 'vitest'
import partidasJson from '../../testdata/partidas.json'

type Voto = { votante: string; candidato: string }
type PodioItem = { nombre: string; votos: number; porcentaje: number }
type Esperado = {
  total_votos: number
  abstenciones: string[]
  podio: PodioItem[]
  puntos: number[]
}
type Partida = {
  id: string
  descripcion: string
  pregunta: string
  jugadores: string[]
  votos: Voto[]
  esperado: Esperado
}
type ArchivoPartidas = {
  version: number
  descripcion: string
  partidas: Partida[]
}

const archivo: ArchivoPartidas = partidasJson

function partida(id: string): Partida {
  const encontrada = archivo.partidas.find((p) => p.id === id)
  if (!encontrada) {
    throw new Error(`No existe el ejemplo ${id} en testdata/partidas.json`)
  }
  return encontrada
}

function entradaPodio(podio: PodioItem[], indice: number): PodioItem {
  const entrada = podio[indice]
  if (!entrada) {
    throw new Error(`Falta la entrada ${indice} del podio`)
  }
  return entrada
}

describe('testdata/partidas.json', () => {
  it('es legible desde TypeScript y contiene los ejemplos requeridos', () => {
    expect(archivo.version).toBe(1)
    expect(archivo.descripcion.trim()).not.toBe('')
    const ids = new Set(archivo.partidas.map((p) => p.id))
    for (const requerido of [
      'ejemplo_base',
      'empate_primero',
      'empate_al_corte',
      'abstencion',
      'cero_votos',
      'unanimidad',
      'un_voto_por_candidato',
    ]) {
      expect(ids.has(requerido)).toBe(true)
    }
  })

  it('cumple el ejemplo base de Héctor, María, Pablo, Laura y Carlos', () => {
    const base = partida('ejemplo_base')
    expect(base.jugadores).toEqual(['Héctor', 'María', 'Pablo', 'Laura', 'Carlos'])
    expect(base.votos).toEqual([
      { votante: 'Héctor', candidato: 'María' },
      { votante: 'María', candidato: 'María' },
      { votante: 'Pablo', candidato: 'Héctor' },
      { votante: 'Laura', candidato: 'María' },
      { votante: 'Carlos', candidato: 'Pablo' },
    ])
    expect(base.esperado.total_votos).toBe(5)
    expect(base.esperado.podio).toEqual([
      { nombre: 'María', votos: 3, porcentaje: 60 },
      { nombre: 'Héctor', votos: 1, porcentaje: 20 },
      { nombre: 'Pablo', votos: 1, porcentaje: 20 },
    ])
    expect(base.esperado.puntos).toEqual([1, 1, 0, 1, 0])
    expect(base.esperado.abstenciones).toEqual([])
  })

  it('cubre empate primero, empate al corte, abstención y cero votos', () => {
    const empatePrimero = partida('empate_primero')
    expect(empatePrimero.esperado.podio).toEqual([
      { nombre: 'María', votos: 2, porcentaje: 40 },
      { nombre: 'Pablo', votos: 2, porcentaje: 40 },
      { nombre: 'Héctor', votos: 1, porcentaje: 20 },
    ])
    expect(empatePrimero.esperado.puntos).toEqual([1, 1, 1, 1, 0])

    const empateAlCorte = partida('empate_al_corte')
    expect(empateAlCorte.esperado.total_votos).toBe(12)
    expect(empateAlCorte.esperado.podio).toEqual([
      { nombre: 'Ana', votos: 4, porcentaje: 33 },
      { nombre: 'Bruno', votos: 3, porcentaje: 25 },
      { nombre: 'Carla', votos: 2, porcentaje: 17 },
    ])
    expect(empateAlCorte.esperado.puntos).toEqual([1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0])

    const abstencion = partida('abstencion')
    expect(abstencion.esperado.total_votos).toBe(3)
    expect(abstencion.esperado.abstenciones).toEqual(['Laura', 'Carlos'])
    expect(abstencion.esperado.podio).toEqual([
      { nombre: 'María', votos: 2, porcentaje: 67 },
      { nombre: 'Pablo', votos: 1, porcentaje: 33 },
    ])
    expect(abstencion.esperado.puntos).toEqual([1, 0, 1, 0, 0])

    const ceroVotos = partida('cero_votos')
    expect(ceroVotos.esperado.total_votos).toBe(0)
    expect(ceroVotos.esperado.podio).toEqual([])
    expect(ceroVotos.esperado.abstenciones).toEqual(['Héctor', 'María', 'Pablo', 'Laura', 'Carlos'])
    expect(ceroVotos.esperado.puntos).toEqual([0, 0, 0, 0, 0])
  })

  it('mantiene coherente la estructura de todos los ejemplos', () => {
    const ids = new Set<string>()
    for (const p of archivo.partidas) {
      expect(p.id.trim()).not.toBe('')
      expect(ids.has(p.id)).toBe(false)
      ids.add(p.id)
      expect(p.descripcion.trim()).not.toBe('')
      expect(p.pregunta.trim()).not.toBe('')
      expect(p.jugadores.length).toBeGreaterThanOrEqual(3)
      expect(p.jugadores.length).toBeLessThanOrEqual(20)
      expect(new Set(p.jugadores).size).toBe(p.jugadores.length)

      const votantes = new Set<string>()
      for (const voto of p.votos) {
        expect(p.jugadores).toContain(voto.votante)
        expect(p.jugadores).toContain(voto.candidato)
        expect(votantes.has(voto.votante)).toBe(false)
        votantes.add(voto.votante)
      }
      expect(p.esperado.total_votos).toBe(p.votos.length)
      expect(p.esperado.abstenciones).toEqual(
        p.jugadores.filter((nombre) => !votantes.has(nombre)),
      )
      expect(p.esperado.puntos).toHaveLength(p.jugadores.length)
      expect(p.esperado.puntos.every((puntos) => puntos === 0 || puntos === 1)).toBe(true)
      expect(p.esperado.podio.length).toBeLessThanOrEqual(3)

      for (const entrada of p.esperado.podio) {
        expect(p.jugadores).toContain(entrada.nombre)
        expect(p.esperado.total_votos).toBeGreaterThan(0)
        expect(entrada.porcentaje).toBe(
          Math.round((entrada.votos * 100) / p.esperado.total_votos),
        )
      }
      for (let i = 1; i < p.esperado.podio.length; i += 1) {
        const anterior = entradaPodio(p.esperado.podio, i - 1)
        const actual = entradaPodio(p.esperado.podio, i)
        const posicionAnterior = p.jugadores.indexOf(anterior.nombre)
        const posicionActual = p.jugadores.indexOf(actual.nombre)
        expect(
          anterior.votos > actual.votos ||
            (anterior.votos === actual.votos && posicionAnterior < posicionActual),
        ).toBe(true)
      }
    }
  })
})
