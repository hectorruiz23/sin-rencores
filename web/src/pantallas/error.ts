import { ErrorHTTP } from '../cliente/http'
import type { ErrorVisible } from '../cliente/sesion'
import type { Fase } from '../cliente/protocolo'

export function errorVisibleDesde(error: unknown): ErrorVisible {
  if (error instanceof ErrorHTTP) {
    return {
      codigo: error.codigo,
      mensaje: error.mensaje,
      reintentable: error.reintentable,
      revision: null,
    }
  }
  return {
    codigo: 'red',
    mensaje:
      'No se pudo conectar con el servidor. Reintenta cuando haya conexión.',
    reintentable: true,
    revision: null,
  }
}

export function tituloError(codigo: string): string {
  switch (codigo) {
    case 'sala_no_encontrada':
      return 'La sala no existe o ha caducado'
    case 'sala_llena':
      return 'La sala ya está completa'
    case 'partida_finalizada':
      return 'La partida ya ha finalizado'
    case 'nombre_duplicado':
      return 'Ese nombre ya está en uso'
    case 'demasiadas_peticiones':
      return 'Demasiadas peticiones'
    case 'red':
      return 'Sin conexión'
    case 'entrada_invalida':
    case 'formato_invalido':
      return 'Revisa los datos'
    default:
      return 'No se pudo completar la acción'
  }
}

export function tituloFase(fase: Fase): string {
  switch (fase) {
    case 'lobby':
      return 'Sala de espera'
    case 'turno_abierto':
      return 'Ronda en curso'
    case 'pausa':
      return 'Partida en pausa'
    case 'resultado':
      return 'Resultado de la ronda'
    case 'espera_pregunta':
      return 'Esperando la siguiente pregunta'
    case 'finalizado':
      return 'Partida finalizada'
  }
}
