// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import altaJson from '../../../testdata/protocol/alta.json'
import pausaJson from '../../../testdata/protocol/pausa.json'
import resultadoJson from '../../../testdata/protocol/resultado.json'
import finalJson from '../../../testdata/protocol/final.json'
import votoJson from '../../../testdata/protocol/voto.json'
import {
  leerRespuestaSesion,
  leerSnapshot,
  type Snapshot,
  type Tu,
} from '../cliente/protocolo'
import { clonar } from '../cliente/pruebas'
import { CompositorPregunta, matrizQR } from '../componentes'
import { urlInvitacionCompleta } from '../invitacion'
import { VistaSesion, type VistaSesionProps } from './Sesion'

afterEach(() => {
  cleanup()
})

const SNAPSHOT_LOBBY = leerRespuestaSesion(
  altaJson.salida.cuerpo,
  'alta',
).snapshot
const SNAPSHOT_TURNO = snapshotDe(votoJson.salida.mensajes)
const SNAPSHOT_PAUSA = snapshotDe(pausaJson.salida.mensajes)
const SNAPSHOT_RESULTADO = snapshotDe(resultadoJson.salida.mensajes)
const SNAPSHOT_FINAL = snapshotDe(finalJson.salida.mensajes)

function snapshotDe(mensajes: unknown[]): Snapshot {
  const mensaje = mensajes.find(
    (candidato) =>
      typeof candidato === 'object' &&
      candidato !== null &&
      'tipo' in candidato &&
      candidato.tipo === 'snapshot',
  )
  return leerSnapshot(mensaje, 'fixture')
}

const CONTROLES_APAGADOS = {
  iniciar: false,
  pausar: false,
  reanudar: false,
  saltar: false,
  cerrar_ronda: false,
  siguiente: false,
  finalizar: false,
}

function conTu(snapshot: Snapshot, tu: Tu): Snapshot {
  return { ...clonar(snapshot), tu }
}

function lobbyAnfitrion(iniciar: boolean): Snapshot {
  return conTu(SNAPSHOT_LOBBY, {
    rol: 'anfitrion_jugador',
    jugador: SNAPSHOT_LOBBY.tu.jugador,
    voto: null,
    puede_votar: false,
    puede_aportar: true,
    controles: { ...CONTROLES_APAGADOS, iniciar },
  })
}

function lobbyObservador(): Snapshot {
  return conTu(SNAPSHOT_LOBBY, {
    rol: 'observador',
    jugador: null,
    voto: null,
    puede_votar: false,
    puede_aportar: false,
    controles: null,
  })
}

function esperaHost(): Snapshot {
  const copia = clonar(SNAPSHOT_PAUSA)
  copia.fase = 'espera_pregunta'
  copia.ronda = null
  copia.plazo = null
  copia.pausa = { activa: false, desde: null }
  copia.resultado = null
  copia.lobby = null
  copia.clasificacion = null
  copia.tu.controles = { ...CONTROLES_APAGADOS, finalizar: true }
  return copia
}

function props(snapshot: Snapshot): VistaSesionProps {
  return {
    snapshot,
    estado: 'conectado',
    restanteMs: 7000,
    congelado: false,
    ilimitado: false,
    cerrando: false,
    onIniciar: vi.fn(async () => ({
      ok: true as const,
      confirmacion: null,
      revision: snapshot.revision + 1,
    })),
    onEnviarPregunta: vi.fn(async () => ({ ok: true as const })),
    onReintentar: vi.fn(),
    onReconectar: vi.fn(),
    origen: 'http://127.0.0.1:4173',
  }
}

describe('QR e invitación local', () => {
  it('construye la URL pública con origen y ruta sin secreto', () => {
    const url = urlInvitacionCompleta(
      '/j/K7M2QX?credencial=sr_no',
      'http://127.0.0.1:4173',
    )
    expect(url).toBe('http://127.0.0.1:4173/j/K7M2QX')
    expect(matrizQR(url).ruta.length).toBeGreaterThan(0)
  })

  it('la TV muestra PIN, URL y QR sin controles de edición', () => {
    render(<VistaSesion {...props(lobbyObservador())} />)
    expect(screen.getByRole('img', { name: /Código QR/ })).toBeTruthy()
    expect(screen.getAllByText('K7M2QX').length).toBeGreaterThan(0)
    expect(screen.getByText('/j/K7M2QX')).toBeTruthy()
    expect(screen.getByText('Escanea para jugar o entra por PIN.')).toBeTruthy()
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.queryByRole('link')).toBeNull()
    expect(screen.queryByRole('textbox')).toBeNull()
    expect(screen.queryByText('Iniciar partida')).toBeNull()
    expect(screen.queryByText('Aportar pregunta')).toBeNull()
  })
})

describe('lobby y control de inicio exclusivo del host', () => {
  it('oculta iniciar con menos de tres hasta que el host recibe controles.iniciar', async () => {
    const usuario = userEvent.setup()
    const sinMinimo = props(lobbyAnfitrion(false))
    const vista = render(<VistaSesion {...sinMinimo} />)
    expect(
      screen.getByText('Se necesitan al menos 3 jugadores para iniciar.'),
    ).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Iniciar partida' })).toBeNull()
    vista.unmount()

    const conMinimo = props(lobbyAnfitrion(true))
    render(<VistaSesion {...conMinimo} />)
    const boton = screen.getByRole('button', { name: 'Iniciar partida' })
    await usuario.click(boton)
    await waitFor(() => expect(conMinimo.onIniciar).toHaveBeenCalledTimes(1))
  })

  it('el invitado no ve iniciar y sí el aviso de espera y el compositor', () => {
    render(<VistaSesion {...props(conTu(SNAPSHOT_LOBBY, SNAPSHOT_LOBBY.tu))} />)
    expect(screen.queryByRole('button', { name: 'Iniciar partida' })).toBeNull()
    expect(
      screen.getByText('Esperando a que empiece la partida.'),
    ).toBeTruthy()
    expect(
      screen.getByRole('button', { name: 'Aportar pregunta' }),
    ).toBeTruthy()
  })
})

describe('compositor de preguntas anónimas reutilizable', () => {
  it('se muestra en lobby, turno, pausa, resultado y espera, y no en finalizado', () => {
    const fases: Array<[string, Snapshot]> = [
      ['lobby', lobbyAnfitrion(true)],
      ['turno', SNAPSHOT_TURNO],
      ['pausa', SNAPSHOT_PAUSA],
      ['resultado', SNAPSHOT_RESULTADO],
      ['espera', esperaHost()],
    ]
    for (const [, snapshot] of fases) {
      const vista = render(<VistaSesion {...props(snapshot)} />)
      expect(
        screen.getByRole('button', { name: 'Aportar pregunta' }),
      ).toBeTruthy()
      vista.unmount()
    }
    render(<VistaSesion {...props(SNAPSHOT_FINAL)} />)
    expect(screen.queryByRole('button', { name: 'Aportar pregunta' })).toBeNull()
  })

  it('envío vacío muestra el error del servidor y conserva el borrador; válido confirma y vacía', async () => {
    const usuario = userEvent.setup()
    const onEnviar = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        error: { mensaje: 'La pregunta no es válida.' },
      })
      .mockResolvedValueOnce({ ok: true })
    render(<CompositorPregunta onEnviar={onEnviar} />)

    await usuario.click(screen.getByRole('button', { name: 'Aportar pregunta' }))
    const area = screen.getByLabelText('Pregunta') as HTMLTextAreaElement
    await usuario.click(screen.getByRole('button', { name: 'Enviar pregunta' }))
    expect(await screen.findByText('La pregunta no es válida.')).toBeTruthy()
    expect(onEnviar).toHaveBeenNthCalledWith(1, '')
    expect(area.value).toBe('')

    await usuario.type(area, '¿Quién organiza la cena?')
    await usuario.click(screen.getByRole('button', { name: 'Enviar pregunta' }))
    expect(await screen.findByText('Pregunta enviada')).toBeTruthy()
    expect(onEnviar).toHaveBeenNthCalledWith(2, '¿Quién organiza la cena?')
    expect(area.value).toBe('')
    expect(screen.queryByText(/pendiente/i)).toBeNull()
    expect(screen.queryByText(/autor/i)).toBeNull()
  })

  it('la TV no recibe el compositor aunque pueda haber botones de otras fases', () => {
    const observadorTurno = conTu(SNAPSHOT_TURNO, {
      rol: 'observador',
      jugador: null,
      voto: null,
      puede_votar: false,
      puede_aportar: false,
      controles: null,
    })
    render(<VistaSesion {...props(observadorTurno)} />)
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.queryByRole('textbox')).toBeNull()
    expect(screen.getByText(SNAPSHOT_TURNO.ronda?.pregunta ?? '')).toBeTruthy()
  })
})
