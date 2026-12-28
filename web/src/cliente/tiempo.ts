import type { Snapshot } from './protocolo'

export interface TiempoVisible {
  restanteMs: number | null
  congelado: boolean
  ilimitado: boolean
  cerrando: boolean
}

/**
 * Desfase entre el reloj del servidor y el local en el instante de recibir el
 * snapshot (`hora_servidor` es la hora del servidor). Solo sirve para pintar la
 * cuenta atrás; no decide plazos ni permisos.
 */
export function calcularDesfaseMs(snapshot: Snapshot, ahoraClienteMs: number): number {
  const servidor = Date.parse(snapshot.hora_servidor)
  if (!Number.isFinite(servidor) || !Number.isFinite(ahoraClienteMs)) return 0
  return servidor - ahoraClienteMs
}

/** Milisegundos visibles restantes según el último snapshot y el reloj local. */
export function calcularRestanteMs(
  snapshot: Snapshot | null,
  ahoraClienteMs: number,
  desfaseServidorMs: number,
): number | null {
  if (!snapshot || snapshot.plazo === null) return null
  if (snapshot.plazo.tipo === 'ilimitado') return null
  if (snapshot.fase === 'pausa') {
    return snapshot.plazo.restante_ms
  }
  if (snapshot.fase !== 'turno_abierto') return null
  if (snapshot.plazo.vence_en === null) return snapshot.plazo.restante_ms
  const vence = Date.parse(snapshot.plazo.vence_en)
  if (!Number.isFinite(vence)) return snapshot.plazo.restante_ms
  const ahoraServidor = ahoraClienteMs + desfaseServidorMs
  return Math.max(0, vence - ahoraServidor)
}

/** Tiempo visible para pintar; `cerrando` es solo presentación, no cierra nada. */
export function calcularTiempoVisible(
  snapshot: Snapshot | null,
  ahoraClienteMs: number,
  desfaseServidorMs: number,
): TiempoVisible {
  const restanteMs = calcularRestanteMs(snapshot, ahoraClienteMs, desfaseServidorMs)
  const ilimitado = snapshot?.plazo?.tipo === 'ilimitado'
  const congelado = snapshot?.fase === 'pausa' && snapshot.plazo?.tipo === 'temporizado'
  const cerrando =
    snapshot?.fase === 'turno_abierto' &&
    snapshot.plazo?.tipo === 'temporizado' &&
    restanteMs === 0
  return { restanteMs, congelado, ilimitado, cerrando }
}

export function debeLatir(snapshot: Snapshot | null): boolean {
  return (
    snapshot?.fase === 'turno_abierto' &&
    snapshot.plazo?.tipo === 'temporizado' &&
    snapshot.plazo.vence_en !== null
  )
}
