// @vitest-environment jsdom
import { StrictMode } from 'react'
import { act, cleanup, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import altaJson from '../../../testdata/protocol/alta.json'
import pausaJson from '../../../testdata/protocol/pausa.json'
import votoJson from '../../../testdata/protocol/voto.json'
import { PREFIJO_SESION } from './almacen'
import { leerSnapshot, type Snapshot } from './protocolo'
import { useSesion, type OpcionesUseSesion, type UseSesion } from './useSesion'
import {
  WebSocketFalso,
  almacenDePrueba,
  clonar,
  crearStorageFalso,
  fetchSinRed,
} from './pruebas'

const CREDENCIAL = altaJson.salida.cuerpo.credencial
const PIN = 'K7M2QX'

function snapshotDe(mensajes: unknown[]): Snapshot {
  for (const mensaje of mensajes) {
    if (
      typeof mensaje === 'object' &&
      mensaje !== null &&
      'tipo' in mensaje &&
      mensaje.tipo === 'snapshot'
    ) {
      return leerSnapshot(mensaje, 'fixture.snapshot')
    }
  }
  throw new Error('el fixture no contiene snapshot')
}

const SNAPSHOT_TURNO = snapshotDe(votoJson.salida.mensajes)
const SNAPSHOT_PAUSA = snapshotDe(pausaJson.salida.mensajes)

function snapshotReanudadoTrasPausa(): Snapshot {
  const copia = clonar(SNAPSHOT_PAUSA)
  copia.revision = 10
  copia.fase = 'turno_abierto'
  copia.pausa = { activa: false, desde: null }
  copia.hora_servidor = '2026-11-18T18:00:43.000Z'
  copia.plazo = {
    tipo: 'temporizado',
    vence_en: '2026-11-18T18:00:50.000Z',
    restante_ms: 7000,
  }
  copia.tu.puede_votar = true
  copia.tu.controles = {
    iniciar: false,
    pausar: true,
    reanudar: false,
    saltar: true,
    cerrar_ronda: false,
    siguiente: false,
    finalizar: true,
  }
  return leerSnapshot(copia, 'snapshot.reanudado')
}

let ultima: UseSesion | null = null

function Sonda({ opciones }: { opciones: OpcionesUseSesion }) {
  const sesion = useSesion(opciones)
  ultima = sesion
  return <div data-estado={sesion.estado}>{sesion.estado}</div>
}

function opcionesBase(extra: Partial<OpcionesUseSesion> = {}): OpcionesUseSesion {
  const storage = crearStorageFalso()
  const almacen = almacenDePrueba(storage)
  almacen.guardar(PIN, CREDENCIAL)
  return {
    pin: PIN,
    almacen,
    WebSocket: WebSocketFalso.Constructor,
    fetch: fetchSinRed(),
    ahora: () => 1000,
    generarId: (() => {
      let n = 0
      return () => `cmd-${++n}`
    })(),
    ...extra,
  }
}

async function avanzar(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms)
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  WebSocketFalso.reiniciar()
  ultima = null
  sessionStorage.clear()
  localStorage.clear()
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.restoreAllMocks()
  sessionStorage.clear()
  localStorage.clear()
})

describe('useSesion en StrictMode', () => {
  it('monta doble sin duplicar conexión ni autenticación y limpia al desmontar', async () => {
    const storage = crearStorageFalso()
    const almacen = almacenDePrueba(storage)
    almacen.guardar(PIN, CREDENCIAL)
    const opciones = opcionesBase({ almacen })

    const vista = render(
      <StrictMode>
        <Sonda opciones={opciones} />
      </StrictMode>,
    )
    await avanzar(0)

    expect(WebSocketFalso.instancias).toHaveLength(1)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    await act(async () => {
      ws.abrir()
      ws.recibir(SNAPSHOT_TURNO)
    })
    expect(ws.enviados).toHaveLength(1)
    expect(JSON.parse(ws.enviados[0] ?? '')).toEqual({
      tipo: 'autenticar',
      credencial: CREDENCIAL,
    })
    expect(ultima?.estado).toBe('conectado')
    expect(ultima?.snapshot?.revision).toBe(7)

    vista.unmount()
    expect(ws.readyState).toBe(3)
    await avanzar(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBe(CREDENCIAL)

    const recargada = render(
      <StrictMode>
        <Sonda opciones={opcionesBase({ almacen })} />
      </StrictMode>,
    )
    await avanzar(0)
    expect(WebSocketFalso.instancias).toHaveLength(2)
    const ws2 = WebSocketFalso.instancias[1]
    if (!ws2) throw new Error('falta el WebSocket recargado')
    await act(async () => {
      ws2.abrir()
      ws2.recibir(SNAPSHOT_TURNO)
    })
    expect(ultima?.estado).toBe('conectado')

    await act(async () => {
      ultima?.salir()
    })
    expect(ultima?.estado).toBe('sin_sesion')
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    expect(ws2.readyState).toBe(3)
    await avanzar(10000)
    expect(WebSocketFalso.instancias).toHaveLength(2)
    recargada.unmount()
  })
})

describe('useSesion: red, pausa y tiempo visible', () => {
  it('pierde red, reconecta, congela la pausa y recupera la cuenta atrás sin cerrar en cliente', async () => {
    let reloj = 1000
    let secuencia = 0
    const opciones = opcionesBase({
      ahora: () => reloj,
      generarId: () => `cmd-${++secuencia}`,
    })
    render(<Sonda opciones={opciones} />)
    await avanzar(0)
    const ws0 = WebSocketFalso.instancias[0]
    if (!ws0) throw new Error('falta el WebSocket')
    await act(async () => {
      ws0.abrir()
      ws0.recibir(SNAPSHOT_TURNO)
    })
    expect(ultima?.estado).toBe('conectado')
    expect(ultima?.restanteMs).toBe(28000)
    expect(ultima?.congelado).toBe(false)

    await act(async () => {
      const pendiente = ultima?.enviarComando('votar', { candidato_id: 'j-maria' })
      expect(ws0.enviados).toHaveLength(2)
      const comando = JSON.parse(ws0.enviados[1] ?? '') as Record<string, unknown>
      expect(comando).toMatchObject({
        tipo: 'comando',
        nombre: 'votar',
        ronda_id: 'r-1',
        version: 7,
        datos: { candidato_id: 'j-maria' },
      })
      ws0.recibir({
        tipo: 'confirmacion',
        id: comando.id,
        comando: 'votar',
        ronda_id: 'r-1',
        revision: 8,
      })
      await pendiente
    })
    expect(ultima?.errorComando).toBeNull()

    reloj += 5000
    await avanzar(250)
    expect(ultima?.restanteMs).toBe(23000)

    await act(async () => {
      ws0.fallarRed()
    })
    expect(ultima?.estado).toBe('desconectado')
    expect(ultima?.snapshot?.revision).toBe(7)
    await avanzar(500)
    const ws1 = WebSocketFalso.instancias[1]
    if (!ws1) throw new Error('falta el WebSocket de reconexión')
    await act(async () => {
      ws1.abrir()
      ws1.recibir(SNAPSHOT_PAUSA)
    })
    expect(ultima?.estado).toBe('conectado')
    expect(ultima?.snapshot?.fase).toBe('pausa')
    expect(ultima?.restanteMs).toBe(7000)
    expect(ultima?.congelado).toBe(true)

    reloj += 20000
    await avanzar(20000)
    expect(ultima?.restanteMs).toBe(7000)

    const reanudado = snapshotReanudadoTrasPausa()
    await act(async () => {
      ws1.recibir(reanudado)
    })
    expect(ultima?.snapshot?.fase).toBe('turno_abierto')
    expect(ultima?.restanteMs).toBe(7000)
    expect(ultima?.congelado).toBe(false)

    reloj += 3000
    await avanzar(250)
    expect(ultima?.restanteMs).toBe(4000)

    reloj += 4000
    await avanzar(250)
    expect(ultima?.restanteMs).toBe(0)
    expect(ultima?.cerrando).toBe(true)
    expect(ultima?.snapshot?.fase).toBe('turno_abierto')
    expect(ultima?.snapshot?.tu.puede_votar).toBe(true)
  })
})

describe('useSesion: credencial inválida, expiración y secretos', () => {
  it('muestra credencial inválida, limpia el almacén y no reconecta', async () => {
    const storage = crearStorageFalso()
    const almacen = almacenDePrueba(storage)
    almacen.guardar(PIN, CREDENCIAL)
    render(
      <Sonda
        opciones={opcionesBase({
          almacen,
          fetch: fetchSinRed(),
        })}
      />,
    )
    await avanzar(0)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    await act(async () => {
      ws.abrir()
      ws.recibir({
        tipo: 'error',
        id: null,
        codigo: 'credencial_invalida',
        mensaje: 'Tu sesión ya no es válida.',
        revision: null,
        reintentable: false,
      })
    })
    expect(ultima?.estado).toBe('credencial_invalida')
    expect(ultima?.snapshot).toBeNull()
    expect(ultima?.error).toMatchObject({
      codigo: 'credencial_invalida',
      mensaje: 'Tu sesión ya no es válida.',
    })
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    await avanzar(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('pasa a expirada al recibir 4404 y borra la identidad local', async () => {
    const storage = crearStorageFalso()
    const almacen = almacenDePrueba(storage)
    almacen.guardar(PIN, CREDENCIAL)
    render(<Sonda opciones={opcionesBase({ almacen })} />)
    await avanzar(0)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    await act(async () => {
      ws.abrir()
      ws.cerrarDesdeServidor(4404)
    })
    expect(ultima?.estado).toBe('expirada')
    expect(ultima?.error?.codigo).toBe('sala_no_encontrada')
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    await avanzar(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('guarda la identidad temporal en sessionStorage por PIN sin filtrarla a URL, logs ni historial', async () => {
    const spies = [
      vi.spyOn(console, 'log').mockImplementation(() => {}),
      vi.spyOn(console, 'info').mockImplementation(() => {}),
      vi.spyOn(console, 'warn').mockImplementation(() => {}),
      vi.spyOn(console, 'error').mockImplementation(() => {}),
      vi.spyOn(console, 'debug').mockImplementation(() => {}),
    ]
    sessionStorage.setItem(`${PREFIJO_SESION}${PIN}`, CREDENCIAL)
    const hrefInicial = location.href
    const historialInicial = history.length
    render(
      <Sonda
        opciones={{
          pin: PIN,
          WebSocket: WebSocketFalso.Constructor,
          fetch: fetchSinRed(),
          ahora: () => 1000,
          generarId: () => 'cmd-1',
        }}
      />,
    )
    await avanzar(0)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    await act(async () => {
      ws.abrir()
      ws.recibir(SNAPSHOT_TURNO)
    })

    expect(sessionStorage.getItem(`${PREFIJO_SESION}${PIN}`)).toBe(CREDENCIAL)
    expect(ws.url).not.toContain(CREDENCIAL)
    expect(location.href).toBe(hrefInicial)
    expect(location.href).not.toContain(CREDENCIAL)
    expect(history.length).toBe(historialInicial)
    expect(JSON.stringify(ultima)).not.toContain(CREDENCIAL)
    expect(document.cookie).not.toContain(CREDENCIAL)
    for (const spy of spies) {
      expect(spy).not.toHaveBeenCalled()
    }

    await act(async () => {
      ultima?.salir()
    })
    expect(sessionStorage.getItem(`${PREFIJO_SESION}${PIN}`)).toBeNull()
    expect(ultima?.estado).toBe('sin_sesion')
  })
})
