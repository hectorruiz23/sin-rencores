import { useEffect, useId, useState } from 'react'
import type { Controles, Fase } from '../cliente/protocolo'
import type { ResultadoComando } from '../cliente/sesion'
import { Boton } from './Boton'
import { Dialogo } from './Dialogo'
import { Aviso } from './Estados'

export interface ControlesAnfitrionProps {
  fase: Fase
  controles: Controles
  conectado: boolean
  rondaId?: string | null
  onPausar: () => Promise<ResultadoComando>
  onReanudar: () => Promise<ResultadoComando>
  onSaltar: () => Promise<ResultadoComando>
  onCerrarRonda: () => Promise<ResultadoComando>
  onSiguiente: () => Promise<ResultadoComando>
  onFinalizar: () => Promise<ResultadoComando>
}

type Accion =
  | 'pausar'
  | 'reanudar'
  | 'cerrar_ronda'
  | 'saltar_pregunta'
  | 'siguiente'
  | 'finalizar'

type DialogoAbierto = 'saltar' | 'finalizar' | null

function textoFinalizacion(fase: Fase): string {
  switch (fase) {
    case 'resultado':
      return 'Se conservarán los puntos de las rondas cerradas, incluida esta. Se mostrará la clasificación final y la sala quedará en solo lectura.'
    case 'espera_pregunta':
      return 'No hay una ronda abierta; se conservarán los puntos de las rondas cerradas. Se mostrará la clasificación final y la sala quedará en solo lectura.'
    default:
      return 'La ronda actual se descartará sin puntos ni podio, y la cola de preguntas pendientes se descartará. Se mostrará la clasificación final y la sala quedará en solo lectura.'
  }
}

/**
 * Controles de dirección del anfitrión en móvil. La barra vive en el flujo de
 * la página para no tapar la papeleta; las acciones secundarias se agrupan en
 * la hoja «Más opciones» y las destructivas piden confirmación en diálogo.
 * Cada botón aparece solo si el booleano correspondiente de `tu.controles` es
 * verdadero; el servidor sigue siendo la única autoridad.
 */
export function ControlesAnfitrion({
  fase,
  controles,
  conectado,
  rondaId = null,
  onPausar,
  onReanudar,
  onSaltar,
  onCerrarRonda,
  onSiguiente,
  onFinalizar,
}: ControlesAnfitrionProps) {
  const panelId = useId()
  const [pendiente, setPendiente] = useState<Accion | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [masAbierto, setMasAbierto] = useState(false)
  const [dialogo, setDialogo] = useState<DialogoAbierto>(null)

  useEffect(() => {
    setPendiente(null)
    setError(null)
    setMasAbierto(false)
    setDialogo(null)
  }, [fase, rondaId])

  async function ejecutar(
    accion: Accion,
    comando: () => Promise<ResultadoComando>,
  ): Promise<boolean> {
    if (pendiente !== null || !conectado) return false
    setPendiente(accion)
    setError(null)
    const resultado = await comando()
    setPendiente(null)
    if (!resultado.ok) {
      setError(resultado.error.mensaje)
      return false
    }
    return true
  }

  async function confirmarDialogo() {
    if (dialogo === 'saltar') {
      if (await ejecutar('saltar_pregunta', onSaltar)) setDialogo(null)
      return
    }
    if (dialogo === 'finalizar') {
      if (await ejecutar('finalizar', onFinalizar)) setDialogo(null)
    }
  }

  const enRonda = fase === 'turno_abierto' || fase === 'pausa'
  const enCierreOEspera = fase === 'resultado' || fase === 'espera_pregunta'
  const mostrarMas =
    enRonda && (controles.saltar || controles.finalizar)
  const ocupado = pendiente !== null
  const dialogoOcupado =
    (dialogo === 'saltar' && pendiente === 'saltar_pregunta') ||
    (dialogo === 'finalizar' && pendiente === 'finalizar')

  const botonesRonda = enRonda ? (
    <>
      {fase === 'turno_abierto' && controles.cerrar_ronda && (
        <Boton
          variante="principal"
          tamano="grande"
          cargando={pendiente === 'cerrar_ronda'}
          textoCargando="Cerrando…"
          disabled={!conectado || (ocupado && pendiente !== 'cerrar_ronda')}
          onClick={() => {
            void ejecutar('cerrar_ronda', onCerrarRonda)
          }}
        >
          Cerrar ronda
        </Boton>
      )}
      {fase === 'turno_abierto' && controles.pausar && (
        <Boton
          variante={controles.cerrar_ronda ? 'secundario' : 'principal'}
          tamano="grande"
          cargando={pendiente === 'pausar'}
          textoCargando="Pausando…"
          disabled={!conectado || (ocupado && pendiente !== 'pausar')}
          onClick={() => {
            void ejecutar('pausar', onPausar)
          }}
        >
          Pausar
        </Boton>
      )}
      {fase === 'pausa' && controles.reanudar && (
        <Boton
          variante="principal"
          tamano="grande"
          cargando={pendiente === 'reanudar'}
          textoCargando="Reanudando…"
          disabled={!conectado || (ocupado && pendiente !== 'reanudar')}
          onClick={() => {
            void ejecutar('reanudar', onReanudar)
          }}
        >
          Reanudar
        </Boton>
      )}
      {mostrarMas && (
        <Boton
          variante="secundario"
          tamano="grande"
          aria-expanded={masAbierto}
          aria-controls={panelId}
          disabled={!conectado || ocupado}
          onClick={() => setMasAbierto((abierto) => !abierto)}
        >
          Más opciones
        </Boton>
      )}
    </>
  ) : null

  const botonesCierre = enCierreOEspera ? (
    <>
      {controles.siguiente && (
        <Boton
          variante="principal"
          tamano="grande"
          cargando={pendiente === 'siguiente'}
          textoCargando="Avanzando…"
          disabled={!conectado || (ocupado && pendiente !== 'siguiente')}
          onClick={() => {
            void ejecutar('siguiente', onSiguiente)
          }}
        >
          Siguiente
        </Boton>
      )}
      {controles.finalizar && (
        <Boton
          variante="secundario"
          tamano="grande"
          disabled={!conectado || ocupado}
          onClick={() => setDialogo('finalizar')}
        >
          Finalizar
        </Boton>
      )}
    </>
  ) : null

  const hayBotonesRonda =
    enRonda &&
    ((fase === 'turno_abierto' &&
      (controles.cerrar_ronda || controles.pausar)) ||
      (fase === 'pausa' && controles.reanudar) ||
      mostrarMas)
  const hayBotonesCierre =
    enCierreOEspera && (controles.siguiente || controles.finalizar)
  if (!hayBotonesRonda && !hayBotonesCierre) return null

  return (
    <section className="barra-direccion" aria-label="Controles de dirección">
      <div className="barra-direccion__acciones">
        {botonesRonda}
        {botonesCierre}
      </div>

      {mostrarMas && masAbierto && (
        <div
          id={panelId}
          className="hoja-mas-opciones"
          role="region"
          aria-label="Más opciones"
        >
          {controles.saltar && (
            <Boton
              variante="secundario"
              disabled={!conectado || ocupado}
              onClick={() => {
                setMasAbierto(false)
                setDialogo('saltar')
              }}
            >
              Saltar pregunta
            </Boton>
          )}
          {controles.finalizar && (
            <Boton
              variante="secundario"
              disabled={!conectado || ocupado}
              onClick={() => {
                setMasAbierto(false)
                setDialogo('finalizar')
              }}
            >
              Finalizar partida
            </Boton>
          )}
        </div>
      )}

      {error && (
        <Aviso tono="error" titulo="No se pudo completar la acción">
          {error}
        </Aviso>
      )}

      <Dialogo
        abierto={dialogo === 'saltar'}
        titulo="¿Saltar esta pregunta?"
        textoConfirmar="Saltar pregunta"
        ocupado={dialogoOcupado}
        onConfirmar={() => {
          void confirmarDialogo()
        }}
        onCancelar={() => {
          if (!dialogoOcupado) setDialogo(null)
        }}
      >
        <p>
          La ronda actual se descartará sin puntos ni podio y la pregunta no
          volverá a la cola.
        </p>
      </Dialogo>

      <Dialogo
        abierto={dialogo === 'finalizar'}
        titulo="¿Finalizar la partida?"
        textoConfirmar="Finalizar partida"
        peligro
        ocupado={dialogoOcupado}
        onConfirmar={() => {
          void confirmarDialogo()
        }}
        onCancelar={() => {
          if (!dialogoOcupado) setDialogo(null)
        }}
      >
        <p>{textoFinalizacion(fase)}</p>
      </Dialogo>
    </section>
  )
}
