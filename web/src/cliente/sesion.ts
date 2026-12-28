import { crearAlmacenSesion, type AlmacenSesion } from './almacen'
import { ClienteHTTP, ErrorHTTP, type OpcionesClienteHTTP, type SolicitudAltaJugador, type SolicitudCrearSala } from './http'
import {
  COMANDOS_CON_RONDA,
  leerComando,
  leerMensajeServidor,
  type Comando,
  type Confirmacion,
  type ErrorProtocolo,
  type NombreComando,
  type Snapshot,
} from './protocolo'
import { calcularDesfaseMs } from './tiempo'

export type EstadoConexion =
  | 'sin_sesion'
  | 'conectando'
  | 'conectado'
  | 'desconectado'
  | 'expirada'
  | 'credencial_invalida'
  | 'reemplazada'
  | 'error'

export interface ErrorVisible {
  codigo: string
  mensaje: string
  reintentable: boolean
  revision: number | null
}

export interface EstadoSesion {
  estado: EstadoConexion
  snapshot: Snapshot | null
  version: number | null
  error: ErrorVisible | null
  errorComando: ErrorProtocolo | null
  enviando: boolean
  desfaseServidorMs: number
}

export type ResultadoComando =
  | { ok: true; confirmacion: Confirmacion | null; revision: number }
  | { ok: false; error: ErrorProtocolo }

export type ResultadoSesion =
  | { ok: true; snapshot: Snapshot }
  | { ok: false; error: ErrorVisible }

export interface DatosPorComando {
  iniciar_partida: Record<string, never>
  aportar_pregunta: { texto: string }
  votar: { candidato_id: string }
  cambiar_voto: { candidato_id: string }
  pausar: Record<string, never>
  reanudar: Record<string, never>
  saltar_pregunta: Record<string, never>
  cerrar_ronda: Record<string, never>
  siguiente: Record<string, never>
  finalizar: Record<string, never>
}

export interface WebSocketLike {
  readonly readyState: number
  onopen: ((evento: unknown) => void) | null
  onmessage: ((evento: { data: unknown }) => void) | null
  onerror: ((evento: unknown) => void) | null
  onclose: ((evento: { code?: number }) => void) | null
  send(datos: string): void
  close(codigo?: number, motivo?: string): void
}

export type ConstructorWebSocket = new (url: string) => WebSocketLike

export type Programar = (accion: () => void, ms: number) => unknown
export type Cancelar = (identificador: unknown) => void

export interface OpcionesClienteSesion extends OpcionesClienteHTTP {
  pin?: string | null
  snapshotInicial?: Snapshot | null
  almacen?: AlmacenSesion
  WebSocket?: ConstructorWebSocket | null
  ahora?: () => number
  generarId?: () => string
  programar?: Programar
  cancelar?: Cancelar
  esperaInicialMs?: number
  esperaMaximaMs?: number
  factorEspera?: number
}

interface Pendiente {
  comando: Comando
  resolver: (resultado: ResultadoComando) => void
}

const ERROR_CONEXION = 'No se pudo conectar con el servidor. Reintenta cuando haya conexión.'
const MENSAJE_CREDENCIAL_INVALIDA = 'Tu sesión ya no es válida. Vuelve a entrar.'
const MENSAJE_EXPIRADA = 'La sala no existe o ha caducado.'
const MENSAJE_REEMPLAZADA = 'Esta sesión se abrió en otra ventana o dispositivo.'

const programarPorDefecto: Programar = (accion, ms) => setTimeout(accion, ms)
const cancelarPorDefecto: Cancelar = (id) => {
  clearTimeout(id as Parameters<typeof clearTimeout>[0])
}

function generarIdPorDefecto(): string {
  const cripto = globalThis.crypto
  if (cripto && typeof cripto.randomUUID === 'function') {
    return `cmd-${cripto.randomUUID()}`
  }
  return `cmd-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
}

function urlWebSocket(pin: string, baseUrl?: string): string {
  const ruta = `/api/salas/${encodeURIComponent(pin)}/ws`
  let base = baseUrl
  if (!base && typeof location !== 'undefined') {
    base = location.origin
  }
  if (!base) return ruta
  try {
    const url = new URL(base)
    url.protocol = url.protocol === 'https:' || url.protocol === 'wss:' ? 'wss:' : 'ws:'
    url.pathname = ruta
    url.search = ''
    url.hash = ''
    return url.toString()
  } catch {
    return ruta
  }
}

/**
 * Cliente tipado de una sesión de sala: centraliza HTTP, WebSocket,
 * autenticación, revisiones crecientes, comandos idempotentes, reconexión con
 * espera creciente, almacenamiento temporal por PIN y salida limpia.
 *
 * No calcula plazos, votos ni puntuaciones: solo presenta lo que decide el
 * servidor y envía comandos con la última revisión aplicada.
 */
export class ClienteSesion {
  private readonly clienteHTTP: ClienteHTTP
  private readonly almacen: AlmacenSesion
  private readonly WebSocketImpl: ConstructorWebSocket | null
  private readonly ahora: () => number
  private readonly generarId: () => string
  private readonly programar: Programar
  private readonly cancelar: Cancelar
  private readonly esperaInicialMs: number
  private readonly esperaMaximaMs: number
  private readonly factorEspera: number

  private pin: string | null
  private credencial: string | null = null
  private activo = false
  private terminal = false
  private generacion = 0
  private intento = 0
  private secuenciaId = 0
  private ws: WebSocketLike | null = null
  private autenticado = false
  private timerConexion: unknown = null

  private snapshot: Snapshot | null = null
  private ultimaRevision: number | null = null
  private desfaseServidorMs = 0
  private estado: EstadoConexion = 'sin_sesion'
  private error: ErrorVisible | null = null
  private errorComando: ErrorProtocolo | null = null
  private pendientes = new Map<string, Pendiente>()

  private estadoPublico: EstadoSesion = {
    estado: 'sin_sesion',
    snapshot: null,
    version: null,
    error: null,
    errorComando: null,
    enviando: false,
    desfaseServidorMs: 0,
  }
  private oyentes = new Set<() => void>()

  constructor(opciones: OpcionesClienteSesion = {}) {
    this.pin = opciones.pin ?? null
    this.clienteHTTP = new ClienteHTTP({ fetch: opciones.fetch, baseUrl: opciones.baseUrl })
    this.almacen = opciones.almacen ?? crearAlmacenSesion()
    if ('WebSocket' in opciones) {
      this.WebSocketImpl = opciones.WebSocket ?? null
    } else {
      this.WebSocketImpl =
        typeof WebSocket !== 'undefined' ? (WebSocket as unknown as ConstructorWebSocket) : null
    }
    this.ahora = opciones.ahora ?? (() => Date.now())
    this.generarId = opciones.generarId ?? generarIdPorDefecto
    this.programar = opciones.programar ?? programarPorDefecto
    this.cancelar = opciones.cancelar ?? cancelarPorDefecto
    this.esperaInicialMs = opciones.esperaInicialMs ?? 500
    this.esperaMaximaMs = opciones.esperaMaximaMs ?? 8000
    this.factorEspera = opciones.factorEspera ?? 2
    const inicial = opciones.snapshotInicial ?? null
    if (inicial && this.pin && inicial.sala.pin === this.pin) {
      // La respuesta HTTP de creación, alta o reanudación ya trae un snapshot
      // válido: se muestra de inmediato mientras el WebSocket autentica con la
      // credencial guardada para recibir las revisiones siguientes.
      this.snapshot = inicial
      this.ultimaRevision = inicial.revision
      this.desfaseServidorMs = calcularDesfaseMs(inicial, this.ahora())
      this.estado = 'conectando'
      this.estadoPublico = {
        ...this.estadoPublico,
        estado: this.estado,
        snapshot: this.snapshot,
        version: this.ultimaRevision,
        desfaseServidorMs: this.desfaseServidorMs,
      }
    }
  }

  suscribir = (oyente: () => void): (() => void) => {
    this.oyentes.add(oyente)
    return () => {
      this.oyentes.delete(oyente)
    }
  }

  obtenerEstado = (): EstadoSesion => this.estadoPublico

  horaLocal(): number {
    return this.ahora()
  }

  private publicar(): void {
    this.estadoPublico = {
      estado: this.estado,
      snapshot: this.snapshot,
      version: this.ultimaRevision,
      error: this.error,
      errorComando: this.errorComando,
      enviando: this.pendientes.size > 0,
      desfaseServidorMs: this.desfaseServidorMs,
    }
    for (const oyente of [...this.oyentes]) {
      oyente()
    }
  }

  configurarPin(pin: string | null): void {
    if (this.pin === pin) return
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.resolverPendientes('sala_cambiada', 'La sesión cambió de sala.')
    this.pin = pin
    this.credencial = null
    this.snapshot = null
    this.ultimaRevision = null
    this.desfaseServidorMs = 0
    this.estado = 'sin_sesion'
    this.error = null
    this.errorComando = null
    this.terminal = false
    this.intento = 0
    this.publicar()
  }

  activar(): void {
    this.activo = true
    if (!this.pin) {
      if (this.estado !== 'sin_sesion') {
        this.estado = 'sin_sesion'
        this.publicar()
      }
      return
    }
    if (!this.credencial) {
      const guardada = this.almacen.leer(this.pin)
      if (guardada) this.credencial = guardada
    }
    if (!this.credencial) {
      if (this.estado !== 'sin_sesion') {
        this.estado = 'sin_sesion'
        this.publicar()
      }
      return
    }
    if (this.terminal) return
    if (this.estado === 'sin_sesion' || this.snapshot === null) {
      this.estado = 'conectando'
    }
    this.publicar()
    this.programarConexion(0)
  }

  desactivar(): void {
    this.activo = false
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.resolverPendientes('conexion_cerrada', 'La conexión se cerró.')
    this.estadoPublico = {
      ...this.estadoPublico,
      enviando: false,
    }
  }

  salir(): void {
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.resolverPendientes('sesion_cerrada', 'La sesión se cerró.')
    if (this.pin) this.almacen.borrar(this.pin)
    this.credencial = null
    this.snapshot = null
    this.ultimaRevision = null
    this.desfaseServidorMs = 0
    this.estado = 'sin_sesion'
    this.error = null
    this.errorComando = null
    this.terminal = false
    this.intento = 0
    this.publicar()
  }

  async crearSala(solicitud: SolicitudCrearSala): Promise<ResultadoSesion> {
    try {
      const respuesta = await this.clienteHTTP.crearSala(solicitud)
      return this.iniciarSesionNueva(
        respuesta.snapshot.sala.pin,
        respuesta.credencial,
        respuesta.snapshot,
      )
    } catch (error) {
      return this.manejarErrorHTTP(error)
    }
  }

  async altaJugador(solicitud: SolicitudAltaJugador): Promise<ResultadoSesion> {
    if (!this.pin) {
      return this.manejarErrorVisible({
        codigo: 'entrada_invalida',
        mensaje: 'Falta el PIN de la sala.',
        reintentable: false,
        revision: this.ultimaRevision,
      })
    }
    try {
      const respuesta = await this.clienteHTTP.altaJugador(this.pin, solicitud)
      if (respuesta.snapshot.sala.pin !== this.pin) {
        return this.manejarErrorVisible({
          codigo: 'formato_invalido',
          mensaje: 'El servidor devolvió un snapshot de otra sala.',
          reintentable: false,
          revision: this.ultimaRevision,
        })
      }
      return this.iniciarSesionNueva(this.pin, respuesta.credencial, respuesta.snapshot)
    } catch (error) {
      return this.manejarErrorHTTP(error)
    }
  }

  async altaObservador(): Promise<ResultadoSesion> {
    if (!this.pin) {
      return this.manejarErrorVisible({
        codigo: 'entrada_invalida',
        mensaje: 'Falta el PIN de la sala.',
        reintentable: false,
        revision: this.ultimaRevision,
      })
    }
    try {
      const respuesta = await this.clienteHTTP.altaObservador(this.pin)
      if (respuesta.snapshot.sala.pin !== this.pin) {
        return this.manejarErrorVisible({
          codigo: 'formato_invalido',
          mensaje: 'El servidor devolvió un snapshot de otra sala.',
          reintentable: false,
          revision: this.ultimaRevision,
        })
      }
      return this.iniciarSesionNueva(this.pin, respuesta.credencial, respuesta.snapshot)
    } catch (error) {
      return this.manejarErrorHTTP(error)
    }
  }

  async reanudar(): Promise<ResultadoSesion> {
    if (!this.pin || !this.credencial) {
      return this.manejarErrorVisible({
        codigo: 'credencial_invalida',
        mensaje: MENSAJE_CREDENCIAL_INVALIDA,
        reintentable: false,
        revision: this.ultimaRevision,
      })
    }
    try {
      const snapshot = await this.clienteHTTP.reanudar(this.pin, this.credencial)
      if (snapshot.sala.pin !== this.pin) {
        return this.manejarErrorVisible({
          codigo: 'formato_invalido',
          mensaje: 'El servidor devolvió un snapshot de otra sala.',
          reintentable: false,
          revision: this.ultimaRevision,
        })
      }
      if (this.aplicarSnapshot(snapshot)) this.publicar()
      return { ok: true, snapshot: this.snapshot ?? snapshot }
    } catch (error) {
      return this.manejarErrorHTTP(error)
    }
  }

  private iniciarSesionNueva(
    pin: string,
    credencial: string,
    snapshot: Snapshot,
  ): ResultadoSesion {
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.pin = pin
    this.credencial = credencial
    this.almacen.guardar(pin, credencial)
    this.snapshot = null
    this.ultimaRevision = null
    this.desfaseServidorMs = 0
    this.error = null
    this.errorComando = null
    this.terminal = false
    this.intento = 0
    this.aplicarSnapshot(snapshot)
    this.estado = 'conectando'
    this.publicar()
    if (this.activo) this.programarConexion(0)
    return { ok: true, snapshot }
  }

  private manejarErrorHTTP(error: unknown): ResultadoSesion {
    if (error instanceof ErrorHTTP) {
      if (error.codigo === 'credencial_invalida') {
        this.marcarCredencialInvalida(error.mensaje)
      } else if (error.codigo === 'sala_no_encontrada') {
        this.marcarExpirada(error.mensaje)
      } else {
        return this.manejarErrorVisible({
          codigo: error.codigo,
          mensaje: error.mensaje,
          reintentable: error.reintentable,
          revision: this.ultimaRevision,
        })
      }
      return {
        ok: false,
        error: this.error ?? {
          codigo: error.codigo,
          mensaje: error.mensaje,
          reintentable: error.reintentable,
          revision: this.ultimaRevision,
        },
      }
    }
    return this.manejarErrorVisible({
      codigo: 'red',
      mensaje: ERROR_CONEXION,
      reintentable: true,
      revision: this.ultimaRevision,
    })
  }

  private manejarErrorVisible(error: ErrorVisible): ResultadoSesion {
    this.error = error
    this.publicar()
    return { ok: false, error }
  }

  private programarConexion(ms: number): void {
    this.cancelarTimer()
    const generacion = this.generacion
    this.timerConexion = this.programar(() => {
      this.timerConexion = null
      if (!this.activo || generacion !== this.generacion) return
      if (!this.pin || !this.credencial || this.terminal) return
      this.abrirSocket()
    }, Math.max(0, ms))
  }

  private cancelarTimer(): void {
    if (this.timerConexion !== null) {
      this.cancelar(this.timerConexion)
      this.timerConexion = null
    }
  }

  private cerrarSocket(): void {
    const ws = this.ws
    this.ws = null
    if (!ws) return
    ws.onopen = null
    ws.onmessage = null
    ws.onerror = null
    ws.onclose = null
    try {
      ws.close()
    } catch {
      // El socket ya estaba cerrado.
    }
  }

  private abrirSocket(): void {
    if (!this.activo || !this.pin || !this.credencial || this.terminal) return
    if (this.ws) return
    if (!this.WebSocketImpl) {
      this.trasCierre(1006)
      return
    }
    let ws: WebSocketLike
    try {
      ws = new this.WebSocketImpl(urlWebSocket(this.pin))
    } catch {
      this.trasCierre(1006)
      return
    }
    this.ws = ws
    this.autenticado = false
    const credencial = this.credencial

    ws.onopen = () => {
      if (this.ws !== ws) return
      try {
        ws.send(JSON.stringify({ tipo: 'autenticar', credencial }))
      } catch {
        this.perderRed(ws)
      }
    }
    ws.onmessage = (evento) => {
      if (this.ws !== ws) return
      this.recibirMensaje(evento?.data)
    }
    ws.onerror = () => {
      if (this.ws !== ws) return
      this.perderRed(ws)
    }
    ws.onclose = (evento) => {
      if (this.ws !== ws) return
      this.ws = null
      this.autenticado = false
      this.trasCierre(evento?.code ?? 1006)
    }
  }

  private perderRed(ws: WebSocketLike): void {
    if (this.ws !== ws) return
    this.ws = null
    this.autenticado = false
    ws.onopen = null
    ws.onmessage = null
    ws.onerror = null
    ws.onclose = null
    try {
      ws.close()
    } catch {
      // Ignorar errores al cerrar un socket ya caído.
    }
    this.trasCierre(1006)
  }

  private trasCierre(codigo: number): void {
    if (!this.activo || this.terminal) return
    if (codigo === 4401) {
      this.marcarCredencialInvalida()
      return
    }
    if (codigo === 4404) {
      this.marcarExpirada()
      return
    }
    if (codigo === 4409) {
      this.marcarReemplazada()
      return
    }
    if (codigo === 1009) {
      this.marcarErrorTerminal({
        codigo: 'cuerpo_demasiado_grande',
        mensaje: 'La conexión recibió un mensaje demasiado grande.',
        reintentable: false,
        revision: this.ultimaRevision,
      })
      return
    }
    this.estado = 'desconectado'
    this.error = null
    const espera = this.siguienteEspera()
    this.intento += 1
    this.publicar()
    void this.rehidratarHTTP()
    this.programarConexion(espera)
  }

  private siguienteEspera(): number {
    const crudo = this.esperaInicialMs * Math.pow(this.factorEspera, this.intento)
    return Math.min(this.esperaMaximaMs, Math.max(0, Math.round(crudo)))
  }

  private async rehidratarHTTP(): Promise<void> {
    if (!this.activo || !this.pin || !this.credencial || this.terminal) return
    try {
      const snapshot = await this.clienteHTTP.reanudar(this.pin, this.credencial)
      if (!this.activo || this.terminal) return
      if (snapshot.sala.pin !== this.pin) return
      if (this.aplicarSnapshot(snapshot)) this.publicar()
    } catch (error) {
      if (!this.activo || this.terminal) return
      if (error instanceof ErrorHTTP) {
        if (error.codigo === 'credencial_invalida') {
          this.marcarCredencialInvalida(error.mensaje)
        } else if (error.codigo === 'sala_no_encontrada') {
          this.marcarExpirada(error.mensaje)
        }
      }
    }
  }

  reintentarAhora(): void {
    if (!this.activo || !this.pin || !this.credencial || this.terminal) return
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.intento = 0
    if (this.snapshot === null) this.estado = 'conectando'
    this.error = null
    this.publicar()
    this.programarConexion(0)
  }

  reconectarAhora(): void {
    if (this.estado !== 'reemplazada') {
      this.reintentarAhora()
      return
    }
    if (!this.activo || !this.pin || !this.credencial) return
    this.terminal = false
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.intento = 0
    this.estado = 'conectando'
    this.error = null
    this.publicar()
    this.programarConexion(0)
  }

  private recibirMensaje(data: unknown): void {
    if (typeof data !== 'string') {
      this.mensajeInvalido()
      return
    }
    let bruto: unknown
    try {
      bruto = JSON.parse(data)
    } catch {
      this.mensajeInvalido()
      return
    }
    let mensaje
    try {
      mensaje = leerMensajeServidor(bruto, 'mensaje')
    } catch {
      this.mensajeInvalido()
      return
    }
    if (mensaje.tipo === 'snapshot') {
      this.recibirSnapshot(mensaje.snapshot)
      return
    }
    if (mensaje.tipo === 'confirmacion') {
      this.recibirConfirmacion(mensaje.confirmacion)
      return
    }
    this.recibirError(mensaje.error)
  }

  private mensajeInvalido(): void {
    this.error = {
      codigo: 'formato_invalido',
      mensaje: 'El servidor envió un mensaje con formato inválido.',
      reintentable: false,
      revision: this.ultimaRevision,
    }
    this.publicar()
  }

  private recibirSnapshot(snapshot: Snapshot): void {
    this.autenticado = true
    this.intento = 0
    const aplicado = this.aplicarSnapshot(snapshot)
    this.estado = 'conectado'
    this.error = null
    this.publicar()
    if (aplicado || this.pendientes.size > 0) {
      this.reenviarPendientesSiProcede()
    }
  }

  private aplicarSnapshot(snapshot: Snapshot): boolean {
    if (this.ultimaRevision !== null && snapshot.revision <= this.ultimaRevision) {
      return false
    }
    this.snapshot = snapshot
    this.ultimaRevision = snapshot.revision
    this.desfaseServidorMs = calcularDesfaseMs(snapshot, this.ahora())
    return true
  }

  private recibirConfirmacion(confirmacion: Confirmacion): void {
    const pendiente = this.pendientes.get(confirmacion.id)
    if (!pendiente) return
    this.pendientes.delete(confirmacion.id)
    this.errorComando = null
    this.publicar()
    pendiente.resolver({
      ok: true,
      confirmacion,
      revision: confirmacion.revision,
    })
  }

  private recibirError(error: ErrorProtocolo): void {
    if (error.id !== null) {
      const pendiente = this.pendientes.get(error.id)
      if (!pendiente) return
      this.pendientes.delete(error.id)
      this.errorComando = error
      this.publicar()
      pendiente.resolver({ ok: false, error })
      return
    }
    if (error.codigo === 'credencial_invalida') {
      this.marcarCredencialInvalida(error.mensaje)
      return
    }
    if (error.codigo === 'sala_no_encontrada') {
      this.marcarExpirada(error.mensaje)
      return
    }
    this.error = {
      codigo: error.codigo,
      mensaje: error.mensaje,
      reintentable: error.reintentable,
      revision: error.revision ?? this.ultimaRevision,
    }
    this.publicar()
  }

  private marcarCredencialInvalida(mensaje?: string): void {
    const revision = this.ultimaRevision
    this.terminal = true
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    if (this.pin) this.almacen.borrar(this.pin)
    this.credencial = null
    this.snapshot = null
    this.ultimaRevision = null
    this.desfaseServidorMs = 0
    this.estado = 'credencial_invalida'
    const visible: ErrorVisible = {
      codigo: 'credencial_invalida',
      mensaje: mensaje?.trim() || MENSAJE_CREDENCIAL_INVALIDA,
      reintentable: false,
      revision,
    }
    this.error = visible
    this.resolverPendientes('credencial_invalida', visible.mensaje, false, revision)
    this.publicar()
  }

  private marcarExpirada(mensaje?: string): void {
    const revision = this.ultimaRevision
    this.terminal = true
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    if (this.pin) this.almacen.borrar(this.pin)
    this.credencial = null
    this.snapshot = null
    this.ultimaRevision = null
    this.desfaseServidorMs = 0
    this.estado = 'expirada'
    const visible: ErrorVisible = {
      codigo: 'sala_no_encontrada',
      mensaje: mensaje?.trim() || MENSAJE_EXPIRADA,
      reintentable: false,
      revision,
    }
    this.error = visible
    this.resolverPendientes('sala_no_encontrada', visible.mensaje, false, revision)
    this.publicar()
  }

  private marcarReemplazada(): void {
    const revision = this.ultimaRevision
    this.terminal = true
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.estado = 'reemplazada'
    const visible: ErrorVisible = {
      codigo: 'conexion_reemplazada',
      mensaje: MENSAJE_REEMPLAZADA,
      reintentable: false,
      revision,
    }
    this.error = visible
    this.resolverPendientes('conexion_reemplazada', visible.mensaje, false, revision)
    this.publicar()
  }

  private marcarErrorTerminal(error: ErrorVisible): void {
    this.terminal = true
    this.generacion += 1
    this.cancelarTimer()
    this.cerrarSocket()
    this.autenticado = false
    this.estado = 'error'
    this.error = error
    this.resolverPendientes(error.codigo, error.mensaje, error.reintentable, error.revision)
    this.publicar()
  }

  private errorLocal(
    id: string | null,
    codigo: string,
    mensaje: string,
    reintentable: boolean,
    revision: number | null = this.ultimaRevision,
  ): ErrorProtocolo {
    return {
      tipo: 'error',
      id,
      codigo,
      mensaje,
      revision,
      reintentable,
    }
  }

  private resolverPendientes(
    codigo: string,
    mensaje: string,
    reintentable = false,
    revision: number | null = this.ultimaRevision,
  ): void {
    const pendientes = [...this.pendientes.values()]
    this.pendientes.clear()
    for (const pendiente of pendientes) {
      pendiente.resolver({
        ok: false,
        error: this.errorLocal(
          pendiente.comando.id,
          codigo,
          mensaje,
          reintentable,
          revision,
        ),
      })
    }
  }

  private cancelarPendiente(id: string, codigo: string, mensaje: string): void {
    const pendiente = this.pendientes.get(id)
    if (!pendiente) return
    this.pendientes.delete(id)
    const error = this.errorLocal(id, codigo, mensaje, false)
    this.errorComando = error
    pendiente.resolver({ ok: false, error })
  }

  private generarIdUnico(): string {
    for (let intento = 0; intento < 10; intento += 1) {
      const bruto = this.generarId().replace(/[^A-Za-z0-9_-]/g, '-').slice(0, 64)
      if (bruto.length > 0 && !this.pendientes.has(bruto)) return bruto
    }
    this.secuenciaId += 1
    return `cmd-${this.secuenciaId}-${Date.now().toString(36)}`.slice(0, 64)
  }

  enviarComando<K extends NombreComando>(
    nombre: K,
    datos: DatosPorComando[K],
  ): Promise<ResultadoComando> {
    if (
      !this.activo ||
      !this.ws ||
      !this.autenticado ||
      this.estado !== 'conectado' ||
      !this.snapshot ||
      this.ultimaRevision === null ||
      this.ws.readyState !== 1
    ) {
      return Promise.resolve({
        ok: false,
        error: this.errorLocal(
          null,
          'sin_conexion',
          'Sin conexión con la sala. Espera a que se recupere la conexión.',
          true,
        ),
      })
    }
    const conRonda = COMANDOS_CON_RONDA.includes(nombre)
    const rondaId = conRonda ? this.snapshot.ronda?.id ?? null : null
    if (conRonda && !rondaId) {
      return Promise.resolve({
        ok: false,
        error: this.errorLocal(null, 'ronda_invalida', 'No hay una ronda activa.', false),
      })
    }
    const id = this.generarIdUnico()
    let comando: Comando
    try {
      comando = leerComando(
        {
          tipo: 'comando',
          id,
          nombre,
          ronda_id: rondaId,
          version: this.ultimaRevision,
          datos: { ...(datos as unknown as Record<string, unknown>) },
        },
        'comando',
      )
    } catch {
      return Promise.resolve({
        ok: false,
        error: this.errorLocal(
          id,
          'formato_invalido',
          'El comando no tiene un formato válido.',
          false,
        ),
      })
    }

    if (nombre === 'votar' || nombre === 'cambiar_voto') {
      for (const [pendienteId, pendiente] of [...this.pendientes]) {
        if (
          pendiente.comando.nombre === 'votar' ||
          pendiente.comando.nombre === 'cambiar_voto'
        ) {
          this.pendientes.delete(pendienteId)
          const reemplazo = this.errorLocal(
            pendienteId,
            'voto_reemplazado',
            'El voto anterior fue reemplazado por una nueva elección.',
            false,
          )
          pendiente.resolver({ ok: false, error: reemplazo })
        }
      }
    }

    return new Promise<ResultadoComando>((resolver) => {
      this.pendientes.set(id, { comando, resolver })
      this.errorComando = null
      this.publicar()
      try {
        this.ws?.send(JSON.stringify(comando))
      } catch {
        this.pendientes.delete(id)
        const error = this.errorLocal(
          id,
          'sin_conexion',
          'No se pudo enviar el comando por falta de conexión.',
          true,
        )
        this.publicar()
        if (this.ws) this.perderRed(this.ws)
        resolver({ ok: false, error })
      }
    })
  }

  private reenviarPendientesSiProcede(): void {
    if (!this.ws || !this.autenticado || this.ws.readyState !== 1) return
    const snapshot = this.snapshot
    if (!snapshot) return
    for (const [id, pendiente] of [...this.pendientes]) {
      if (!this.pendientes.has(id)) continue
      const comando = pendiente.comando
      if (comando.nombre === 'votar' || comando.nombre === 'cambiar_voto') {
        const rondaId = comando.ronda_id
        const candidato = comando.datos.candidato_id
        if (snapshot.ronda?.id !== rondaId) {
          this.cancelarPendiente(
            id,
            'ronda_invalida',
            'La ronda del voto ya terminó; no se reenvía el voto antiguo.',
          )
          continue
        }
        if (
          snapshot.tu.voto !== null &&
          snapshot.tu.voto.ronda_id === rondaId &&
          snapshot.tu.voto.candidato_id === candidato
        ) {
          this.pendientes.delete(id)
          pendiente.resolver({
            ok: true,
            confirmacion: null,
            revision: snapshot.revision,
          })
          continue
        }
        if (snapshot.fase !== 'turno_abierto' || !snapshot.tu.puede_votar) {
          this.cancelarPendiente(
            id,
            'voto_no_confirmado',
            'No se pudo confirmar el voto; la ronda ya no admite votos.',
          )
          continue
        }
        if (comando.nombre === 'votar' && snapshot.tu.voto !== null) {
          this.cancelarPendiente(
            id,
            'voto_no_confirmado',
            'Ya hay un voto registrado en esta ronda; no se reenvía un voto antiguo.',
          )
          continue
        }
      } else if (comando.ronda_id !== null && snapshot.ronda?.id !== comando.ronda_id) {
        this.cancelarPendiente(
          id,
          'ronda_invalida',
          'La ronda del comando ya terminó; no se reenvía.',
        )
        continue
      }
      try {
        this.ws.send(JSON.stringify(comando))
      } catch {
        this.perderRed(this.ws)
        return
      }
    }
    this.publicar()
  }

  limpiarErrorComando(): void {
    if (this.errorComando === null) return
    this.errorComando = null
    this.publicar()
  }
}
