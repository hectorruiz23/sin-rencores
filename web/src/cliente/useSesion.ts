import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import type { SolicitudAltaJugador, SolicitudCrearSala } from './http'
import type {
  ErrorProtocolo,
  NombreComando,
  Snapshot,
} from './protocolo'
import {
  ClienteSesion,
  type DatosPorComando,
  type EstadoConexion,
  type ErrorVisible,
  type OpcionesClienteSesion,
  type ResultadoComando,
  type ResultadoSesion,
} from './sesion'
import { calcularTiempoVisible, debeLatir } from './tiempo'

export interface OpcionesUseSesion extends OpcionesClienteSesion {
  pin?: string | null
}

export interface UseSesion {
  estado: EstadoConexion
  snapshot: Snapshot | null
  version: number | null
  error: ErrorVisible | null
  errorComando: ErrorProtocolo | null
  enviando: boolean
  restanteMs: number | null
  congelado: boolean
  ilimitado: boolean
  cerrando: boolean
  crearSala: (solicitud: SolicitudCrearSala) => Promise<ResultadoSesion>
  unirseJugador: (solicitud: SolicitudAltaJugador) => Promise<ResultadoSesion>
  unirseObservador: () => Promise<ResultadoSesion>
  reanudar: () => Promise<ResultadoSesion>
  enviarComando: <K extends NombreComando>(
    nombre: K,
    datos: DatosPorComando[K],
  ) => Promise<ResultadoComando>
  reintentarAhora: () => void
  reconectarAhora: () => void
  limpiarErrorComando: () => void
  salir: () => void
}

const INTERVALO_RELOJ_MS = 250

/**
 * Hook React compartido para crear, unirse o reanudar una sesión y mantenerla
 * sincronizada. Delega todo en `ClienteSesion`; el reloj visible solo pinta la
 * cuenta atrás y nunca decide cierres ni permisos.
 */
export function useSesion(opciones: OpcionesUseSesion = {}): UseSesion {
  const pin = opciones.pin ?? null
  const clienteRef = useRef<ClienteSesion | null>(null)
  if (clienteRef.current === null) {
    clienteRef.current = new ClienteSesion({ ...opciones, pin })
  }
  const cliente = clienteRef.current

  const estado = useSyncExternalStore(
    cliente.suscribir,
    cliente.obtenerEstado,
    cliente.obtenerEstado,
  )

  useEffect(() => {
    cliente.configurarPin(pin)
    cliente.activar()
    return () => {
      cliente.desactivar()
    }
  }, [cliente, pin])

  const [tick, setTick] = useState(0)
  useEffect(() => {
    if (!debeLatir(estado.snapshot)) return
    const intervalo = setInterval(() => {
      setTick((valor) => valor + 1)
    }, INTERVALO_RELOJ_MS)
    return () => {
      clearInterval(intervalo)
    }
  }, [estado.snapshot])

  const tiempo = useMemo(
    () =>
      calcularTiempoVisible(
        estado.snapshot,
        cliente.horaLocal(),
        estado.desfaseServidorMs,
      ),
    [estado.snapshot, estado.desfaseServidorMs, cliente, tick],
  )

  const crearSala = useCallback(
    (solicitud: SolicitudCrearSala) => cliente.crearSala(solicitud),
    [cliente],
  )
  const unirseJugador = useCallback(
    (solicitud: SolicitudAltaJugador) => cliente.altaJugador(solicitud),
    [cliente],
  )
  const unirseObservador = useCallback(
    () => cliente.altaObservador(),
    [cliente],
  )
  const reanudar = useCallback(() => cliente.reanudar(), [cliente])
  const enviarComando = useCallback(
    <K extends NombreComando>(nombre: K, datos: DatosPorComando[K]) =>
      cliente.enviarComando(nombre, datos),
    [cliente],
  )
  const reintentarAhora = useCallback(
    () => cliente.reintentarAhora(),
    [cliente],
  )
  const reconectarAhora = useCallback(
    () => cliente.reconectarAhora(),
    [cliente],
  )
  const limpiarErrorComando = useCallback(
    () => cliente.limpiarErrorComando(),
    [cliente],
  )
  const salir = useCallback(() => cliente.salir(), [cliente])

  return {
    estado: estado.estado,
    snapshot: estado.snapshot,
    version: estado.version,
    error: estado.error,
    errorComando: estado.errorComando,
    enviando: estado.enviando,
    restanteMs: tiempo.restanteMs,
    congelado: tiempo.congelado,
    ilimitado: tiempo.ilimitado,
    cerrando: tiempo.cerrando,
    crearSala,
    unirseJugador,
    unirseObservador,
    reanudar,
    enviarComando,
    reintentarAhora,
    reconectarAhora,
    limpiarErrorComando,
    salir,
  }
}
