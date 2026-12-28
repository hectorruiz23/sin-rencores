import { describe, expect, it } from 'vitest'
import altaJson from '../../testdata/protocol/alta.json'
import cambioJson from '../../testdata/protocol/cambio.json'
import errorJson from '../../testdata/protocol/error.json'
import finalJson from '../../testdata/protocol/final.json'
import pausaJson from '../../testdata/protocol/pausa.json'
import resultadoJson from '../../testdata/protocol/resultado.json'
import votoJson from '../../testdata/protocol/voto.json'
import {
  cadena,
  esFixtureHTTP,
  esFixtureWS,
  exigirClaves,
  leerFixture,
  leerObjeto,
  leerSnapshot,
  type Comando,
  type Confirmacion,
  type ErrorProtocolo,
  type Mensaje,
  type Snapshot,
} from './cliente/protocolo'

function esComandoMensaje(mensaje: Mensaje): mensaje is { tipo: 'comando'; comando: Comando } {
  return mensaje.tipo === 'comando'
}

function esConfirmacionMensaje(
  mensaje: Mensaje,
): mensaje is { tipo: 'confirmacion'; confirmacion: Confirmacion } {
  return mensaje.tipo === 'confirmacion'
}

function esSnapshotMensaje(mensaje: Mensaje): mensaje is { tipo: 'snapshot'; snapshot: Snapshot } {
  return mensaje.tipo === 'snapshot'
}

function esErrorMensaje(mensaje: Mensaje): mensaje is { tipo: 'error'; error: ErrorProtocolo } {
  return mensaje.tipo === 'error'
}

function exigirComando(mensaje: Mensaje | undefined, donde: string): Comando {
  if (!mensaje || !esComandoMensaje(mensaje)) {
    throw new Error(`${donde}: se esperaba un comando`)
  }
  return mensaje.comando
}

function exigirConfirmacionYSnapshot(
  mensajes: Mensaje[],
  cmd: Comando,
): { confirmacion: Confirmacion; snapshot: Snapshot } {
  if (mensajes.length !== 2) {
    throw new Error('la salida debe tener confirmación y snapshot')
  }
  const primero = mensajes[0]
  const segundo = mensajes[1]
  if (!primero || !segundo || !esConfirmacionMensaje(primero) || !esSnapshotMensaje(segundo)) {
    throw new Error('orden de salida incorrecto')
  }
  const conf = primero.confirmacion
  const snap = segundo.snapshot
  expect(conf.id).toBe(cmd.id)
  expect(conf.comando).toBe(cmd.nombre)
  expect(conf.ronda_id).toBe(cmd.ronda_id)
  expect(conf.revision).toBe(snap.revision)
  expect(snap.revision).toBeGreaterThan(cmd.version)
  return { confirmacion: conf, snapshot: snap }
}

const PROHIBIDAS = [
  'votos',
  'total_votos',
  'abstenciones',
  'distribucion',
  'autor',
  'autores',
  'credencial',
  'secretos',
  'token',
  'pendientes',
  'siguiente_pregunta',
  'ego',
  'dano',
  'daño',
  'delta',
  'deltas',
]

function clavesEn(valor: unknown): string[] {
  if (Array.isArray(valor)) {
    return valor.flatMap(clavesEn)
  }
  if (typeof valor === 'object' && valor !== null) {
    return Object.entries(valor).flatMap(([clave, sub]) => [clave, ...clavesEn(sub)])
  }
  return []
}

function sinClavesProhibidas(valor: unknown, donde: string, prohibidas: string[] = PROHIBIDAS): void {
  const claves = clavesEn(valor)
  for (const prohibida of prohibidas) {
    expect(claves, `${donde} no debe contener la clave ${prohibida}`).not.toContain(prohibida)
  }
}

const casos: Record<string, unknown> = {
  alta: altaJson,
  voto: votoJson,
  cambio: cambioJson,
  pausa: pausaJson,
  error: errorJson,
  resultado: resultadoJson,
  final: finalJson,
}

describe('testdata/protocol', () => {
  it('contiene los siete casos requeridos y todos son JSON válidos con versión 1', () => {
    expect(Object.keys(casos).sort()).toEqual([
      'alta',
      'cambio',
      'error',
      'final',
      'pausa',
      'resultado',
      'voto',
    ])
    for (const [caso, valor] of Object.entries(casos)) {
      const fixture = leerFixture(valor, caso)
      expect(fixture.version).toBe(1)
      expect(fixture.caso).toBe(caso)
    }
  })

  it('alta por HTTP entrega una credencial propia separada del PIN y un snapshot de lobby', () => {
    const fixture = leerFixture(altaJson, 'alta')
    if (!esFixtureHTTP(fixture)) {
      throw new Error('alta debe ser HTTP')
    }
    expect(fixture.entrada.metodo).toBe('POST')
    expect(fixture.entrada.ruta).toMatch(/^\/api\/salas\/[A-Z0-9]{6}\/jugadores$/)
    exigirClaves(fixture.entrada.cuerpo, 'entrada.cuerpo', ['nombre', 'avatar'])
    expect(typeof fixture.entrada.cuerpo.nombre).toBe('string')
    expect(fixture.salida.estado).toBe(201)
    const salida = leerObjeto(fixture.salida.cuerpo, 'salida.cuerpo', ['credencial', 'snapshot'], (obj) => obj)
    const credencial = cadena(salida.credencial, 'credencial')
    expect(credencial.startsWith('sr_')).toBe(true)
    expect(credencial.length).toBeGreaterThanOrEqual(32)
    const snapshot = leerSnapshot(salida.snapshot, 'salida.cuerpo.snapshot')
    expect(credencial).not.toContain(snapshot.sala.pin)
    expect(fixture.entrada.ruta).not.toContain(credencial)
    expect(JSON.stringify(snapshot)).not.toContain(credencial)
    expect(JSON.stringify(snapshot)).not.toContain('sr_')
    expect(snapshot.fase).toBe('lobby')
    expect(snapshot.tu.rol).toBe('jugador')
    expect(snapshot.lobby?.jugadores.length).toBe(5)
    expect(snapshot.tu.jugador?.nombre).toBe(fixture.entrada.cuerpo.nombre)
    expect(snapshot.tu.jugador?.avatar).toBe(fixture.entrada.cuerpo.avatar)
    expect(snapshot.tu.voto).toBeNull()
    expect(snapshot.tu.controles).toBeNull()
    expect(snapshot.tu.puede_votar).toBe(false)
    expect(snapshot.tu.puede_aportar).toBe(true)
    expect(snapshot.progreso).toBeNull()
  })

  it('voto y cambio confirman solo al votante y exponen su propio voto sin votos ajenos', () => {
    for (const [caso, nombre, candidato] of [
      ['voto', 'votar', 'j-maria'],
      ['cambio', 'cambiar_voto', 'j-pablo'],
    ] as const) {
      const fixture = leerFixture(casos[caso], caso)
      if (!esFixtureWS(fixture)) {
        throw new Error(`${caso} debe ser WS`)
      }
      const cmd = exigirComando(fixture.entrada.mensaje, `${caso}.entrada`)
      expect(cmd.nombre).toBe(nombre)
      expect(cmd.datos.candidato_id).toBe(candidato)
      const { snapshot } = exigirConfirmacionYSnapshot(fixture.salida.mensajes, cmd)
      expect(snapshot.fase).toBe('turno_abierto')
      expect(snapshot.tu.rol).toBe('jugador')
      expect(snapshot.tu.voto).toEqual({ ronda_id: 'r-1', candidato_id: candidato })
      expect(snapshot.tu.puede_votar).toBe(true)
      expect(snapshot.tu.controles).toBeNull()
      expect(snapshot.progreso).toEqual({ emitidos: 1, total: 5 })
      expect(snapshot.ronda?.candidatos.some((c) => c.id === candidato)).toBe(true)
      sinClavesProhibidas(fixture.salida, `${caso}.salida`, [
        ...PROHIBIDAS,
        'reaccion',
      ])
      expect(JSON.stringify(fixture.salida)).not.toContain('palazo')
      expect(JSON.stringify(fixture.salida)).not.toContain('curacion')
      expect(JSON.stringify(fixture.salida)).not.toContain('sr_')
    }
  })

  it('pausa congela el plazo en 7000 ms, conserva el voto propio y cambia los controles de host', () => {
    const fixture = leerFixture(pausaJson, 'pausa')
    if (!esFixtureWS(fixture)) {
      throw new Error('pausa debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'pausa.entrada')
    expect(cmd.nombre).toBe('pausar')
    const { snapshot } = exigirConfirmacionYSnapshot(fixture.salida.mensajes, cmd)
    expect(snapshot.fase).toBe('pausa')
    expect(snapshot.pausa.activa).toBe(true)
    expect(snapshot.pausa.desde).toBe(snapshot.hora_servidor)
    expect(snapshot.plazo).toEqual({
      tipo: 'temporizado',
      vence_en: null,
      restante_ms: 7000,
    })
    expect(snapshot.tu.rol).toBe('anfitrion_jugador')
    expect(snapshot.tu.voto).toEqual({ ronda_id: 'r-1', candidato_id: 'j-maria' })
    expect(snapshot.progreso).toEqual({ emitidos: 2, total: 5 })
    expect(snapshot.tu.puede_votar).toBe(false)
    expect(snapshot.tu.controles).toEqual({
      iniciar: false,
      pausar: false,
      reanudar: true,
      saltar: true,
      cerrar_ronda: false,
      siguiente: false,
      finalizar: true,
    })
    sinClavesProhibidas(fixture.salida, 'pausa.salida', [
      ...PROHIBIDAS,
      'reaccion',
    ])
    expect(JSON.stringify(fixture.salida)).not.toContain('palazo')
    expect(JSON.stringify(fixture.salida)).not.toContain('curacion')
    expect(JSON.stringify(fixture.salida)).not.toContain('sr_')
  })

  it('error rechaza sin cambiar revisión y sin filtrar secretos ni votos', () => {
    const fixture = leerFixture(errorJson, 'error')
    if (!esFixtureWS(fixture)) {
      throw new Error('error debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'error.entrada')
    expect(fixture.salida.mensajes.length).toBe(1)
    const mensaje = fixture.salida.mensajes[0]
    if (!mensaje || !esErrorMensaje(mensaje)) {
      throw new Error('error: salida inesperada')
    }
    expect(mensaje.error.id).toBe(cmd.id)
    expect(mensaje.error.codigo).toBe('turno_en_pausa')
    expect(mensaje.error.revision).toBe(cmd.version)
    expect(mensaje.error.reintentable).toBe(true)
    expect(mensaje.error.mensaje.trim()).not.toBe('')
    sinClavesProhibidas(fixture.salida, 'error.salida')
    expect(JSON.stringify(fixture.salida)).not.toContain('sr_')
    expect(JSON.stringify(fixture.salida)).not.toContain('voto')
  })

  it('resultado solo contiene podio agregado: sin votos, distribución, autores, secretos ni puntos', () => {
    const fixture = leerFixture(resultadoJson, 'resultado')
    if (!esFixtureWS(fixture)) {
      throw new Error('resultado debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'resultado.entrada')
    expect(cmd.nombre).toBe('cerrar_ronda')
    const { snapshot } = exigirConfirmacionYSnapshot(fixture.salida.mensajes, cmd)
    expect(snapshot.fase).toBe('resultado')
    expect(snapshot.resultado).toEqual({
      ronda_id: 'r-1',
      pregunta: '¿Quién es más probable que organice el plan del fin de semana?',
      podio: [
        {
          nombre: 'María',
          avatar: 'lechuza',
          porcentaje: 60,
          aspecto: 'feliz',
          reaccion: 'ninguna',
        },
        {
          nombre: 'Héctor',
          avatar: 'zorro',
          porcentaje: 20,
          aspecto: 'feliz',
          reaccion: 'ninguna',
        },
        {
          nombre: 'Pablo',
          avatar: 'oso',
          porcentaje: 20,
          aspecto: 'feliz',
          reaccion: 'ninguna',
        },
      ],
    })
    expect(snapshot.tu.voto).toBeNull()
    expect(snapshot.clasificacion).toBeNull()
    expect(snapshot.ronda).toBeNull()
    expect(snapshot.plazo).toBeNull()
    expect(snapshot.progreso).toBeNull()
    expect(snapshot.tu.controles).toEqual({
      iniciar: false,
      pausar: false,
      reanudar: false,
      saltar: false,
      cerrar_ronda: false,
      siguiente: true,
      finalizar: true,
    })
    sinClavesProhibidas(fixture.salida, 'resultado.salida', [
      ...PROHIBIDAS,
      'puntos',
      'aciertos',
      'ranking',
      'marcador',
    ])
    const texto = JSON.stringify(fixture.salida)
    expect(texto).not.toContain('sr_')
    expect(texto).not.toContain('"votos"')
    expect(texto).not.toContain('total_votos')
    expect(texto).not.toContain('abstenciones')
    expect(texto).not.toContain('distribucion')
  })

  it('final es terminal, muestra la clasificación acordada con empates y sin secretos ni votos', () => {
    const fixture = leerFixture(finalJson, 'final')
    if (!esFixtureWS(fixture)) {
      throw new Error('final debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'final.entrada')
    expect(cmd.nombre).toBe('finalizar')
    expect(cmd.ronda_id).toBeNull()
    if (fixture.salida.mensajes.length !== 2) {
      throw new Error('final debe devolver confirmación y snapshot')
    }
    const primero = fixture.salida.mensajes[0]
    const segundo = fixture.salida.mensajes[1]
    if (!primero || !segundo || !esConfirmacionMensaje(primero) || !esSnapshotMensaje(segundo)) {
      throw new Error('orden de salida de final incorrecto')
    }
    const conf = primero.confirmacion
    const snap = segundo.snapshot
    expect(conf.id).toBe(cmd.id)
    expect(conf.comando).toBe('finalizar')
    expect(conf.ronda_id).toBeNull()
    expect(conf.revision).toBe(snap.revision)
    expect(snap.revision).toBeGreaterThan(cmd.version)
    expect(snap.fase).toBe('finalizado')
    expect(snap.ronda).toBeNull()
    expect(snap.resultado).toBeNull()
    expect(snap.plazo).toBeNull()
    expect(snap.tu.voto).toBeNull()
    expect(snap.progreso).toBeNull()
    expect(snap.tu.puede_votar).toBe(false)
    expect(snap.tu.puede_aportar).toBe(false)
    expect(snap.tu.controles).toEqual({
      iniciar: false,
      pausar: false,
      reanudar: false,
      saltar: false,
      cerrar_ronda: false,
      siguiente: false,
      finalizar: false,
    })
    expect(snap.clasificacion).toEqual([
      { posicion: 1, nombre: 'Héctor', avatar: 'zorro', aspecto: 'feliz', aciertos: 1 },
      { posicion: 1, nombre: 'María', avatar: 'lechuza', aspecto: 'feliz', aciertos: 1 },
      { posicion: 1, nombre: 'Laura', avatar: 'tortuga', aspecto: 'feliz', aciertos: 1 },
      { posicion: 4, nombre: 'Pablo', avatar: 'oso', aspecto: 'feliz', aciertos: 0 },
      { posicion: 4, nombre: 'Carlos', avatar: 'gato', aspecto: 'feliz', aciertos: 0 },
    ])
    sinClavesProhibidas(fixture.salida, 'final.salida', [
      ...PROHIBIDAS,
      'ranking',
      'marcador',
    ])
    const texto = JSON.stringify(fixture.salida)
    expect(texto).not.toContain('sr_')
    expect(texto).not.toContain('"votos"')
    expect(texto).not.toContain('total_votos')
    expect(texto).not.toContain('distribucion')
    expect(texto).not.toContain('"pregunta"')
  })
})
