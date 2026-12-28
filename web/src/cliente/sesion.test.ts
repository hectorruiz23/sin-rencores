// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import altaJson from '../../../testdata/protocol/alta.json'
import finalJson from '../../../testdata/protocol/final.json'
import pausaJson from '../../../testdata/protocol/pausa.json'
import resultadoJson from '../../../testdata/protocol/resultado.json'
import votoJson from '../../../testdata/protocol/voto.json'
import { leerComando, leerSnapshot, type Snapshot } from './protocolo'
import { ClienteSesion, type OpcionesClienteSesion } from './sesion'
import { calcularTiempoVisible } from './tiempo'
import {
  WebSocketFalso,
  almacenDePrueba,
  clonar,
  conRevision,
  crearFetchFalso,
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
const SNAPSHOT_RESULTADO = snapshotDe(resultadoJson.salida.mensajes)
const SNAPSHOT_FINAL = snapshotDe(finalJson.salida.mensajes)

function snapshotConVoto(
  base: Snapshot,
  candidatoId: string | null,
  revision: number,
  rondaId?: string,
): Snapshot {
  const copia = clonar(base)
  copia.revision = revision
  if (rondaId) copia.ronda = copia.ronda ? { ...copia.ronda, id: rondaId } : copia.ronda
  copia.tu.voto =
    candidatoId === null
      ? null
      : { ronda_id: copia.ronda?.id ?? 'r-1', candidato_id: candidatoId }
  return leerSnapshot(copia, 'snapshot.variante')
}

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

function prepararSesion(extra: Partial<OpcionesClienteSesion> = {}) {
  const storage = crearStorageFalso()
  const almacen = almacenDePrueba(storage)
  almacen.guardar(PIN, CREDENCIAL)
  let reloj = 1000
  let secuencia = 0
  const cliente = new ClienteSesion({
    pin: PIN,
    almacen,
    WebSocket: WebSocketFalso.Constructor,
    fetch: fetchSinRed(),
    ahora: () => reloj,
    generarId: () => `cmd-${++secuencia}`,
    ...extra,
  })
  return {
    cliente,
    almacen,
    storage,
    avanzarReloj(ms: number) {
      reloj += ms
    },
    siguienteId: () => `cmd-${secuencia + 1}`,
  }
}

async function activarYConectar(cliente: ClienteSesion): Promise<WebSocketFalso> {
  cliente.activar()
  await vi.advanceTimersByTimeAsync(0)
  const ws = WebSocketFalso.instancias[WebSocketFalso.instancias.length - 1]
  if (!ws) throw new Error('no se creó el WebSocket')
  ws.abrir()
  return ws
}

async function reconectarYAutenticar(
  snapshot: Snapshot,
  esperaMs = 500,
): Promise<WebSocketFalso> {
  await vi.advanceTimersByTimeAsync(esperaMs)
  const ws = WebSocketFalso.instancias[WebSocketFalso.instancias.length - 1]
  if (!ws) throw new Error('no se creó el WebSocket de reconexión')
  ws.abrir()
  ws.recibir(snapshot)
  return ws
}

beforeEach(() => {
  vi.useFakeTimers()
  WebSocketFalso.reiniciar()
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('ClienteSesion: revisiones y eventos', () => {
  it('autentica por el primer frame y descarta snapshots obsoletos o repetidos', async () => {
    const { cliente } = prepararSesion()
    const ws = await activarYConectar(cliente)

    expect(ws.url).toContain(`/api/salas/${PIN}/ws`)
    expect(ws.url).not.toContain(CREDENCIAL)
    expect(ws.enviados).toHaveLength(1)
    expect(JSON.parse(ws.enviados[0] ?? '')).toEqual({
      tipo: 'autenticar',
      credencial: CREDENCIAL,
    })

    ws.recibir(SNAPSHOT_PAUSA)
    expect(cliente.obtenerEstado().estado).toBe('conectado')
    expect(cliente.obtenerEstado().snapshot).toEqual(SNAPSHOT_PAUSA)
    expect(cliente.obtenerEstado().version).toBe(9)
    const aplicado = cliente.obtenerEstado().snapshot

    ws.recibir(SNAPSHOT_TURNO)
    expect(cliente.obtenerEstado().snapshot).toBe(aplicado)
    expect(cliente.obtenerEstado().version).toBe(9)

    ws.recibir(SNAPSHOT_PAUSA)
    expect(cliente.obtenerEstado().snapshot).toBe(aplicado)

    const revision10 = conRevision(SNAPSHOT_TURNO, 10)
    ws.recibir(revision10)
    expect(cliente.obtenerEstado().snapshot).toEqual(revision10)
    expect(cliente.obtenerEstado().version).toBe(10)

    ws.recibir({ ...revision10, campo_extra: 'no permitido' })
    expect(cliente.obtenerEstado().snapshot).toEqual(revision10)
    expect(cliente.obtenerEstado().error?.codigo).toBe('formato_invalido')
  })
})

describe('ClienteSesion: pérdida de red y reconexión', () => {
  it('pasa a desconectado, reintenta con espera creciente y recupera la sesión', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)
    expect(cliente.obtenerEstado().estado).toBe('conectado')

    ws0.fallarRed()
    expect(cliente.obtenerEstado().estado).toBe('desconectado')
    expect(cliente.obtenerEstado().snapshot).toEqual(SNAPSHOT_TURNO)

    await vi.advanceTimersByTimeAsync(499)
    expect(WebSocketFalso.instancias).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(1)
    expect(WebSocketFalso.instancias).toHaveLength(2)

    const ws1 = WebSocketFalso.instancias[1]
    if (!ws1) throw new Error('falta el segundo WebSocket')
    ws1.fallarRed()
    await vi.advanceTimersByTimeAsync(999)
    expect(WebSocketFalso.instancias).toHaveLength(2)
    await vi.advanceTimersByTimeAsync(1)
    expect(WebSocketFalso.instancias).toHaveLength(3)

    const ws2 = WebSocketFalso.instancias[2]
    if (!ws2) throw new Error('falta el tercer WebSocket')
    ws2.abrir()
    ws2.recibir(SNAPSHOT_PAUSA)
    expect(cliente.obtenerEstado().estado).toBe('conectado')
    expect(cliente.obtenerEstado().snapshot).toEqual(SNAPSHOT_PAUSA)
    expect(ws2.enviados[0]).toContain('"tipo":"autenticar"')
  })

  it('rehidrata por HTTP reanudar si el WebSocket no está disponible, sin meter la credencial en la URL', async () => {
    const { fetch, peticiones } = crearFetchFalso([
      { estado: 200, cuerpo: { snapshot: SNAPSHOT_TURNO } },
    ])
    const { cliente } = prepararSesion({ fetch })
    cliente.activar()
    await vi.advanceTimersByTimeAsync(0)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    ws.fallarRed()
    await vi.advanceTimersByTimeAsync(0)

    expect(cliente.obtenerEstado().estado).toBe('desconectado')
    expect(cliente.obtenerEstado().snapshot).toEqual(SNAPSHOT_TURNO)
    expect(peticiones).toHaveLength(1)
    expect(peticiones[0]?.url).toBe(`/api/salas/${PIN}/reanudar`)
    expect(peticiones[0]?.url).not.toContain(CREDENCIAL)
    expect((peticiones[0]?.init?.headers as Record<string, string>).Authorization).toBe(
      `Bearer ${CREDENCIAL}`,
    )
  })

  it('reintenta el mismo comando no-voto con el mismo id y contenido tras reconectar', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_PAUSA)
    const pendiente = cliente.enviarComando('reanudar', {})
    expect(ws0.enviados).toHaveLength(2)
    const enviadoOriginal = ws0.enviados[1]

    ws0.fallarRed()
    await vi.advanceTimersByTimeAsync(500)
    const ws1 = WebSocketFalso.instancias[1]
    if (!ws1) throw new Error('falta el WebSocket de reconexión')
    ws1.abrir()
    ws1.recibir(SNAPSHOT_PAUSA)

    expect(ws1.enviados).toHaveLength(2)
    expect(ws1.enviados[1]).toBe(enviadoOriginal)
    ws1.recibir({
      tipo: 'confirmacion',
      id: 'cmd-1',
      comando: 'reanudar',
      ronda_id: 'r-1',
      revision: 10,
    })
    await expect(pendiente).resolves.toMatchObject({ ok: true })
  })
})

describe('ClienteSesion: pausa y tiempo visible', () => {
  it('restaura la pausa congelada y calcula la cuenta atrás con la hora del servidor', async () => {
    const { cliente, avanzarReloj } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)

    let estado = cliente.obtenerEstado()
    let tiempo = calcularTiempoVisible(
      estado.snapshot,
      cliente.horaLocal(),
      estado.desfaseServidorMs,
    )
    expect(tiempo.restanteMs).toBe(28000)
    expect(tiempo.congelado).toBe(false)

    avanzarReloj(5000)
    tiempo = calcularTiempoVisible(estado.snapshot, cliente.horaLocal(), estado.desfaseServidorMs)
    expect(tiempo.restanteMs).toBe(23000)

    ws0.fallarRed()
    expect(cliente.obtenerEstado().estado).toBe('desconectado')
    const ws1 = await reconectarYAutenticar(SNAPSHOT_PAUSA)
    expect(ws1).not.toBe(ws0)
    estado = cliente.obtenerEstado()
    expect(estado.snapshot?.fase).toBe('pausa')
    tiempo = calcularTiempoVisible(estado.snapshot, cliente.horaLocal(), estado.desfaseServidorMs)
    expect(tiempo.restanteMs).toBe(7000)
    expect(tiempo.congelado).toBe(true)

    avanzarReloj(20000)
    tiempo = calcularTiempoVisible(estado.snapshot, cliente.horaLocal(), estado.desfaseServidorMs)
    expect(tiempo.restanteMs).toBe(7000)

    const reanudado = snapshotReanudadoTrasPausa()
    ws1.recibir(reanudado)
    estado = cliente.obtenerEstado()
    tiempo = calcularTiempoVisible(estado.snapshot, cliente.horaLocal(), estado.desfaseServidorMs)
    expect(tiempo.restanteMs).toBe(7000)
    expect(tiempo.congelado).toBe(false)

    avanzarReloj(3000)
    tiempo = calcularTiempoVisible(estado.snapshot, cliente.horaLocal(), estado.desfaseServidorMs)
    expect(tiempo.restanteMs).toBe(4000)

    avanzarReloj(4000)
    tiempo = calcularTiempoVisible(estado.snapshot, cliente.horaLocal(), estado.desfaseServidorMs)
    expect(tiempo.restanteMs).toBe(0)
    expect(tiempo.cerrando).toBe(true)
    expect(estado.snapshot?.fase).toBe('turno_abierto')
    expect(estado.snapshot?.tu.puede_votar).toBe(true)
  })
})

describe('ClienteSesion: credencial inválida y expiración', () => {
  it('limpia la credencial y no reconecta ante credencial_invalida', async () => {
    const { cliente, storage } = prepararSesion()
    const ws = await activarYConectar(cliente)
    ws.recibir(SNAPSHOT_TURNO)
    ws.recibir({
      tipo: 'error',
      id: null,
      codigo: 'credencial_invalida',
      mensaje: 'La credencial ya no vale.',
      revision: null,
      reintentable: false,
    })

    const estado = cliente.obtenerEstado()
    expect(estado.estado).toBe('credencial_invalida')
    expect(estado.error).toMatchObject({
      codigo: 'credencial_invalida',
      mensaje: 'La credencial ya no vale.',
    })
    expect(estado.snapshot).toBeNull()
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('sale con claridad y limpia la sesión cuando la sala expira (4404)', async () => {
    const { cliente, storage } = prepararSesion()
    const ws = await activarYConectar(cliente)
    ws.recibir(SNAPSHOT_TURNO)
    ws.cerrarDesdeServidor(4404)

    const estado = cliente.obtenerEstado()
    expect(estado.estado).toBe('expirada')
    expect(estado.error?.codigo).toBe('sala_no_encontrada')
    expect(estado.error?.mensaje).toBe('La sala no existe o ha caducado.')
    expect(estado.snapshot).toBeNull()
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('trata un 401 de reanudar como credencial inválida y no sigue reintentando', async () => {
    const { fetch } = crearFetchFalso([
      {
        estado: 401,
        cuerpo: {
          error: {
            codigo: 'credencial_invalida',
            mensaje: 'La credencial no es válida.',
            reintentable: false,
          },
        },
      },
    ])
    const { cliente, storage } = prepararSesion({ fetch })
    cliente.activar()
    await vi.advanceTimersByTimeAsync(0)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    ws.fallarRed()
    await vi.advanceTimersByTimeAsync(0)

    expect(cliente.obtenerEstado().estado).toBe('credencial_invalida')
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('trata un 404 de reanudar como sala expirada', async () => {
    const { fetch } = crearFetchFalso([
      {
        estado: 404,
        cuerpo: {
          error: {
            codigo: 'sala_no_encontrada',
            mensaje: 'La sala no existe o ha caducado.',
            reintentable: false,
          },
        },
      },
    ])
    const { cliente, storage } = prepararSesion({ fetch })
    cliente.activar()
    await vi.advanceTimersByTimeAsync(0)
    const ws = WebSocketFalso.instancias[0]
    if (!ws) throw new Error('falta el WebSocket')
    ws.fallarRed()
    await vi.advanceTimersByTimeAsync(0)

    expect(cliente.obtenerEstado().estado).toBe('expirada')
    expect(cliente.obtenerEstado().error?.codigo).toBe('sala_no_encontrada')
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('marca la sesión reemplazada sin reconectar sola y permite reconectar a mano', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)
    ws0.cerrarDesdeServidor(4409)

    expect(cliente.obtenerEstado().estado).toBe('reemplazada')
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)

    cliente.reconectarAhora()
    await vi.advanceTimersByTimeAsync(0)
    expect(WebSocketFalso.instancias).toHaveLength(2)
  })
})

describe('ClienteSesion: comandos y votos antiguos', () => {
  it('no reenvía un voto cuyo candidato ya se refleja en el snapshot reconectado', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)
    const pendiente = cliente.enviarComando('cambiar_voto', { candidato_id: 'j-pablo' })

    expect(ws0.enviados).toHaveLength(2)
    const comandoEnviado = leerComando(JSON.parse(ws0.enviados[1] ?? ''), 'comando')
    expect(comandoEnviado).toMatchObject({
      tipo: 'comando',
      id: 'cmd-1',
      nombre: 'cambiar_voto',
      ronda_id: 'r-1',
      version: 7,
      datos: { candidato_id: 'j-pablo' },
    })
    expect(cliente.obtenerEstado().enviando).toBe(true)

    ws0.fallarRed()
    const ws1 = await reconectarYAutenticar(
      snapshotConVoto(SNAPSHOT_TURNO, 'j-pablo', 8),
    )
    expect(ws1.enviados).toHaveLength(1)
    expect(ws1.enviados[0]).toContain('"tipo":"autenticar"')
    await expect(pendiente).resolves.toEqual({
      ok: true,
      confirmacion: null,
      revision: 8,
    })
    expect(cliente.obtenerEstado().enviando).toBe(false)
  })

  it('descarta un voto pendiente de una ronda antigua sin reenviarlo', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)
    const pendiente = cliente.enviarComando('cambiar_voto', { candidato_id: 'j-pablo' })

    ws0.fallarRed()
    const ws1 = await reconectarYAutenticar(
      snapshotConVoto(SNAPSHOT_TURNO, null, 8, 'r-2'),
    )
    expect(ws1.enviados).toHaveLength(1)
    await expect(pendiente).resolves.toMatchObject({
      ok: false,
      error: { codigo: 'ronda_invalida' },
    })
    expect(cliente.obtenerEstado().errorComando?.codigo).toBe('ronda_invalida')
  })

  it('cuando una nueva elección reemplaza a un voto pendiente, solo confirma la nueva', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)
    const primero = cliente.enviarComando('cambiar_voto', { candidato_id: 'j-pablo' })
    const segundo = cliente.enviarComando('cambiar_voto', { candidato_id: 'j-carlos' })

    await expect(primero).resolves.toMatchObject({
      ok: false,
      error: { codigo: 'voto_reemplazado' },
    })
    expect(ws0.enviados).toHaveLength(3)

    ws0.fallarRed()
    const ws1 = await reconectarYAutenticar(
      snapshotConVoto(SNAPSHOT_TURNO, 'j-carlos', 8),
    )
    expect(ws1.enviados).toHaveLength(1)
    await expect(segundo).resolves.toEqual({
      ok: true,
      confirmacion: null,
      revision: 8,
    })
  })

  it('un error del servidor resuelve y elimina el comando pendiente sin reenviarlo', async () => {
    const { cliente } = prepararSesion()
    const ws0 = await activarYConectar(cliente)
    ws0.recibir(SNAPSHOT_TURNO)
    const pendiente = cliente.enviarComando('votar', { candidato_id: 'j-maria' })
    ws0.recibir({
      tipo: 'error',
      id: 'cmd-1',
      codigo: 'ya_voto',
      mensaje: 'Ya votaste en esta ronda.',
      revision: 7,
      reintentable: false,
    })
    await expect(pendiente).resolves.toMatchObject({
      ok: false,
      error: { codigo: 'ya_voto' },
    })
    expect(cliente.obtenerEstado().errorComando?.codigo).toBe('ya_voto')

    ws0.fallarRed()
    const ws1 = await reconectarYAutenticar(SNAPSHOT_TURNO)
    expect(ws1.enviados).toHaveLength(1)
  })
})

describe('ClienteSesion: limpieza y secretos', () => {
  it('al salir cierra el socket, cancela reintentos y borra la credencial guardada', async () => {
    const { cliente, storage } = prepararSesion()
    const ws = await activarYConectar(cliente)
    ws.recibir(SNAPSHOT_TURNO)
    const pendiente = cliente.enviarComando('votar', { candidato_id: 'j-maria' })

    cliente.salir()

    expect(cliente.obtenerEstado()).toMatchObject({
      estado: 'sin_sesion',
      snapshot: null,
      version: null,
      error: null,
      enviando: false,
    })
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBeNull()
    expect(ws.readyState).toBe(3)
    await expect(pendiente).resolves.toMatchObject({
      ok: false,
      error: { codigo: 'sesion_cerrada' },
    })
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
  })

  it('no expone ni registra la credencial en URL, logs, historial ni estado público', async () => {
    const spies = [
      vi.spyOn(console, 'log').mockImplementation(() => {}),
      vi.spyOn(console, 'info').mockImplementation(() => {}),
      vi.spyOn(console, 'warn').mockImplementation(() => {}),
      vi.spyOn(console, 'error').mockImplementation(() => {}),
      vi.spyOn(console, 'debug').mockImplementation(() => {}),
    ]
    const hrefInicial = location.href
    const historialInicial = history.length
    const { cliente, storage } = prepararSesion()
    const ws = await activarYConectar(cliente)
    ws.recibir(SNAPSHOT_TURNO)
    const envio = cliente.enviarComando('cambiar_voto', { candidato_id: 'j-pablo' })
    ws.recibir({
      tipo: 'confirmacion',
      id: 'cmd-1',
      comando: 'cambiar_voto',
      ronda_id: 'r-1',
      revision: 8,
    })
    await envio
    ws.recibir({
      tipo: 'error',
      id: 'cmd-inexistente',
      codigo: 'formato_invalido',
      mensaje: 'Error de prueba.',
      revision: 8,
      reintentable: false,
    })
    const estado = cliente.reanudar()
    await Promise.resolve()
    await estado

    expect(ws.url).not.toContain(CREDENCIAL)
    expect(location.href).toBe(hrefInicial)
    expect(location.href).not.toContain(CREDENCIAL)
    expect(history.length).toBe(historialInicial)
    expect(document.cookie).not.toContain(CREDENCIAL)
    expect(JSON.stringify(cliente.obtenerEstado())).not.toContain(CREDENCIAL)
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBe(CREDENCIAL)
    const comandos = ws.enviados.slice(1).map((texto) => JSON.parse(texto) as unknown)
    expect(JSON.stringify(comandos)).not.toContain(CREDENCIAL)
    for (const spy of spies) {
      expect(spy).not.toHaveBeenCalled()
    }
  })

  it('mantiene la credencial guardada al desactivar para recargar la misma pestaña pero limpia recursos', async () => {
    const { cliente, storage } = prepararSesion()
    const ws = await activarYConectar(cliente)
    ws.recibir(SNAPSHOT_RESULTADO)
    cliente.desactivar()
    expect(ws.readyState).toBe(3)
    expect(storage.getItem(`sin-rencores:sesion:${PIN}`)).toBe(CREDENCIAL)
    await vi.advanceTimersByTimeAsync(10000)
    expect(WebSocketFalso.instancias).toHaveLength(1)
    expect(SNAPSHOT_FINAL.fase).toBe('finalizado')
  })
})
