import { describe, expect, it } from 'vitest'
import altaJson from '../../../testdata/protocol/alta.json'
import cambioJson from '../../../testdata/protocol/cambio.json'
import errorJson from '../../../testdata/protocol/error.json'
import finalJson from '../../../testdata/protocol/final.json'
import pausaJson from '../../../testdata/protocol/pausa.json'
import resultadoJson from '../../../testdata/protocol/resultado.json'
import votoJson from '../../../testdata/protocol/voto.json'
import {
  esFixtureWS,
  leerAutenticacion,
  leerComando,
  leerCuerpoErrorHTTP,
  leerFixture,
  leerMensajeServidor,
  leerRespuestaReanudar,
  leerRespuestaSesion,
  leerSnapshot,
  type Fixture,
  type Snapshot,
} from './protocolo'

const FIXTURES: Record<string, unknown> = {
  alta: altaJson,
  voto: votoJson,
  cambio: cambioJson,
  pausa: pausaJson,
  error: errorJson,
  resultado: resultadoJson,
  final: finalJson,
}

describe('protocolo compartido con los JSON de Go', () => {
  it('acepta los siete fixtures con la misma validación estricta que usa el cliente', () => {
    for (const [caso, valor] of Object.entries(FIXTURES)) {
      const fixture: Fixture = leerFixture(valor, caso)
      expect(fixture.version).toBe(1)
      expect(fixture.caso).toBe(caso)
      const bruto = valor as {
        entrada: { transporte: string; ruta: string; mensaje?: unknown }
        salida: { cuerpo?: unknown; mensajes?: unknown[] }
      }
      if (bruto.entrada.transporte === 'http') {
        if (caso === 'alta') {
          const respuesta = leerRespuestaSesion(bruto.salida.cuerpo, caso)
          expect(respuesta.snapshot).toEqual(
            leerSnapshot(
              (bruto.salida.cuerpo as { snapshot: unknown }).snapshot,
              'alta.snapshot',
            ),
          )
        }
      } else {
        for (const mensaje of bruto.salida.mensajes ?? []) {
          const parseado = leerMensajeServidor(mensaje, caso)
          expect(parseado.tipo).toBe((mensaje as { tipo: string }).tipo)
          if (parseado.tipo === 'snapshot') {
            expect(parseado.snapshot).toEqual(
              leerSnapshot(mensaje, `${caso}.snapshot`),
            )
          }
        }
        const entrada = bruto.entrada.mensaje as { tipo?: string }
        if (entrada.tipo === 'comando') {
          const comando = leerComando(entrada, caso)
          expect(comando).toEqual(leerComando(entrada, caso))
        }
      }
    }
  })

  it('valida las respuestas HTTP y los frames de autenticación del cliente', () => {
    const alta = leerRespuestaSesion(altaJson.salida.cuerpo, 'alta')
    expect(alta.credencial).toBe(altaJson.salida.cuerpo.credencial)
    expect(alta.snapshot.fase).toBe('lobby')

    const fixtureVoto = leerFixture(votoJson, 'voto')
    if (!esFixtureWS(fixtureVoto)) throw new Error('voto debe ser WS')
    const mensajeSnapshot = fixtureVoto.salida.mensajes.find(
      (mensaje) => mensaje.tipo === 'snapshot',
    )
    if (!mensajeSnapshot || mensajeSnapshot.tipo !== 'snapshot') {
      throw new Error('falta el snapshot del fixture voto')
    }
    const snapshotVoto: Snapshot = leerSnapshot(mensajeSnapshot.snapshot, 'voto.snapshot')
    expect(leerRespuestaReanudar({ snapshot: snapshotVoto }, 'reanudar').snapshot).toEqual(
      snapshotVoto,
    )

    expect(
      leerAutenticacion(
        { tipo: 'autenticar', credencial: altaJson.salida.cuerpo.credencial },
        'autenticar',
      ),
    ).toEqual({
      tipo: 'autenticar',
      credencial: altaJson.salida.cuerpo.credencial,
    })

    expect(
      leerCuerpoErrorHTTP(
        {
          error: {
            codigo: 'sala_llena',
            mensaje: 'La sala ya está completa.',
            reintentable: true,
          },
        },
        'error',
      ).error.codigo,
    ).toBe('sala_llena')
  })

  it('acepta el lobby vacío del anfitrión director recién creado', () => {
    const base = altaJson.salida.cuerpo.snapshot
    const controles = {
      iniciar: false,
      pausar: false,
      reanudar: false,
      saltar: false,
      cerrar_ronda: false,
      siguiente: false,
      finalizar: false,
    }
    const director = {
      ...base,
      sala: { ...base.sala, modalidad: 'anfitrion_director', temporizador_s: null },
      lobby: { jugadores: [] },
      tu: {
        ...base.tu,
        rol: 'anfitrion_director',
        jugador: null,
        controles,
      },
    }
    expect(leerSnapshot(director, 'director').lobby?.jugadores).toEqual([])
    expect(() =>
      leerSnapshot(
        {
          ...director,
          sala: { ...director.sala, modalidad: 'anfitrion_jugador' },
        },
        'x',
      ),
    ).toThrow()
  })

  it('confía en el servidor para iniciar con jugadores desconectados y para validar aportes vacíos', () => {
    const base = altaJson.salida.cuerpo.snapshot
    const primero = base.lobby.jugadores[0]
    if (!primero) throw new Error('el fixture de alta debe tener jugadores')
    const conHost = {
      ...base,
      tu: {
        ...base.tu,
        rol: 'anfitrion_jugador',
        jugador: {
          id: primero.id,
          nombre: primero.nombre,
          avatar: primero.avatar,
          aspecto: primero.aspecto,
        },
        controles: {
          iniciar: false,
          pausar: false,
          reanudar: false,
          saltar: false,
          cerrar_ronda: false,
          siguiente: false,
          finalizar: false,
        },
      },
    }
    // Cinco identidades en lobby pero el servidor decide que no hay tres activos.
    expect(leerSnapshot(conHost, 'inactivos').tu.controles?.iniciar).toBe(false)
    expect(
      leerComando(
        {
          tipo: 'comando',
          id: 'cmd-vacio',
          nombre: 'aportar_pregunta',
          ronda_id: null,
          version: 1,
          datos: { texto: '' },
        },
        'comando',
      ).datos,
    ).toEqual({ texto: '' })
  })

  it('valida el progreso agregado solo en la ronda activa y coherente con los candidatos', () => {
    const turno = votoJson.salida.mensajes.find(
      (mensaje) => mensaje.tipo === 'snapshot',
    )
    if (!turno || turno.tipo !== 'snapshot') {
      throw new Error('falta snapshot de voto')
    }
    expect(leerSnapshot(turno, 'turno').progreso).toEqual({ emitidos: 1, total: 5 })
    expect(() =>
      leerSnapshot({ ...turno, progreso: null }, 'sin-progreso'),
    ).toThrow()
    expect(() =>
      leerSnapshot(
        { ...turno, progreso: { emitidos: 1, total: 4 } },
        'progreso-incoherente',
      ),
    ).toThrow()
    expect(() =>
      leerSnapshot(
        { ...turno, progreso: { emitidos: 6, total: 5 } },
        'progreso-excedido',
      ),
    ).toThrow()
    expect(() =>
      leerSnapshot(
        { ...altaJson.salida.cuerpo.snapshot, progreso: { emitidos: 0, total: 1 } },
        'progreso-en-lobby',
      ),
    ).toThrow()
  })

  it('valida aspecto y reacción cerrados sin admitir etiquetas ni cifras del cliente', () => {
    const base = resultadoJson.salida.mensajes[1]
    if (!base || base.tipo !== 'snapshot') throw new Error('falta snapshot de resultado')
    const resultadoBase = base.resultado
    if (!resultadoBase) throw new Error('falta resultado en el fixture')
    const conPalazo = {
      ...base,
      resultado: {
        ...resultadoBase,
        ronda_id: 'r-7',
        podio: resultadoBase.podio.map((entrada, indice) => ({
          ...entrada,
          aspecto: indice === 0 ? 'tirita' : 'feliz',
          reaccion: indice === 0 ? 'palazo' : 'ninguna',
        })),
      },
    }
    expect(leerSnapshot(conPalazo, 'palazo').resultado?.podio[0]).toEqual({
      nombre: 'María',
      avatar: 'lechuza',
      porcentaje: 60,
      aspecto: 'tirita',
      reaccion: 'palazo',
    })
    const conCuracion = {
      ...base,
      resultado: {
        ...resultadoBase,
        podio: resultadoBase.podio.map((entrada) => ({
          ...entrada,
          reaccion: 'curacion',
        })),
      },
    }
    expect(leerSnapshot(conCuracion, 'curacion').resultado?.podio[0]?.reaccion).toBe('curacion')
    expect(() =>
      leerSnapshot(
        {
          ...base,
          resultado: {
            ...resultadoBase,
            podio: [{ ...resultadoBase.podio[0], reaccion: 'empujon' }],
          },
        },
        'reaccion-invalida',
      ),
    ).toThrow()
    expect(() =>
      leerSnapshot(
        {
          ...base,
          resultado: {
            ...resultadoBase,
            podio: [{ ...resultadoBase.podio[0], aspecto: 'roto' }],
          },
        },
        'aspecto-invalido',
      ),
    ).toThrow()
    expect(() =>
      leerSnapshot(
        {
          ...base,
          resultado: {
            ...resultadoBase,
            podio: [{ ...resultadoBase.podio[0], ego: 30 }],
          },
        },
        'ego-numerico',
      ),
    ).toThrow()
    const turno = votoJson.salida.mensajes[1]
    if (!turno || turno.tipo !== 'snapshot' || !turno.ronda) {
      throw new Error('falta snapshot de voto')
    }
    const rondaBase = turno.ronda
    expect(() =>
      leerSnapshot(
        {
          ...turno,
          ronda: {
            ...rondaBase,
            candidatos: [{ ...rondaBase.candidatos[0], reaccion: 'palazo' }],
          },
        },
        'reaccion-anticipada',
      ),
    ).toThrow()
  })

  it('rechaza campos desconocidos, tipos incorrectos, comandos entrantes y secretos mal formados', () => {
    expect(() => leerSnapshot({ ...altaJson.salida.cuerpo.snapshot, campo_extra: 1 }, 'x')).toThrow()
    expect(() =>
      leerMensajeServidor(votoJson.entrada.mensaje, 'x'),
    ).toThrow()
    expect(() => leerMensajeServidor({ tipo: 'desconocido' }, 'x')).toThrow()
    expect(() => leerRespuestaSesion({ ...altaJson.salida.cuerpo, credencial: 'no-secreta' }, 'x')).toThrow()
    expect(() =>
      leerAutenticacion({ tipo: 'autenticar', credencial: 'no-secreta' }, 'x'),
    ).toThrow()
    expect(() => leerAutenticacion({ tipo: 'autenticar', credencial: 'sr_corto' }, 'x')).toThrow()
    expect(() =>
      leerComando(
        {
          ...votoJson.entrada.mensaje,
          datos: { candidato_id: 'j-maria', extra: true },
        },
        'x',
      ),
    ).toThrow()
  })
})
