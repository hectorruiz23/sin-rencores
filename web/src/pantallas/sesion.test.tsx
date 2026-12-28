// @vitest-environment jsdom
import { act, cleanup, render, screen, waitFor } from '@testing-library/react'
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
    onVotar: vi.fn(async () => ({
      ok: true as const,
      confirmacion: null,
      revision: snapshot.revision + 1,
    })),
    onCerrarRonda: vi.fn(async () => ({
      ok: true as const,
      confirmacion: null,
      revision: snapshot.revision + 1,
    })),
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

function turnoJugador(overrides: Partial<Snapshot> = {}, tu: Partial<Tu> = {}): Snapshot {
  const copia = clonar(SNAPSHOT_TURNO)
  Object.assign(copia, overrides)
  copia.tu = { ...copia.tu, ...tu }
  return copia
}

function turnoObservador(): Snapshot {
  return turnoJugador(
    {},
    {
      rol: 'observador',
      jugador: null,
      voto: null,
      puede_votar: false,
      puede_aportar: false,
      controles: null,
    },
  )
}

describe('papeleta móvil, progreso agregado y TV', () => {
  it('la papeleta del jugador muestra pregunta completa, candidatos y solo su voto confirmado', async () => {
    const usuario = userEvent.setup()
    let resolver: ((valor: Awaited<ReturnType<VistaSesionProps['onVotar']>>) => void) | null =
      null
    const onVotar = vi.fn(
      () =>
        new Promise<Awaited<ReturnType<VistaSesionProps['onVotar']>>>(
          (resolverPromesa) => {
            resolver = resolverPromesa
          },
        ),
    )
    const base = props(SNAPSHOT_TURNO)
    const vista = render(<VistaSesion {...base} onVotar={onVotar} />)

    expect(screen.getByText(SNAPSHOT_TURNO.ronda?.pregunta ?? '')).toBeTruthy()
    const grupo = screen.getByRole('group', { name: 'Elige a una persona' })
    const botones = grupo.querySelectorAll('button')
    expect(botones).toHaveLength(5)
    const seleccionado = grupo.querySelector('button[aria-pressed="true"]')
    expect(seleccionado?.textContent).toContain('María')
    expect(
      grupo.querySelector('button[aria-pressed="false"]')?.hasAttribute('disabled'),
    ).toBe(false)
    expect(screen.getByText('Tu voto: María (privado)')).toBeTruthy()

    const botonPablo = screen.getByRole('button', { name: /Pablo/ })
    await usuario.click(botonPablo)
    expect(onVotar).toHaveBeenCalledTimes(1)
    expect(onVotar).toHaveBeenCalledWith('j-pablo')
    // Mientras no llegue el acuse, no se presenta el nuevo voto como confirmado.
    expect(screen.getByText('Enviando…')).toBeTruthy()
    expect(
      screen.getByRole('group', { name: 'Elige a una persona' }).querySelector(
        'button[aria-pressed="true"]',
      )?.textContent,
    ).toContain('María')

    const actualizado = turnoJugador()
    actualizado.revision += 1
    actualizado.tu.voto = { ronda_id: 'r-1', candidato_id: 'j-pablo' }
    await act(async () => {
      resolver?.({
        ok: true,
        confirmacion: null,
        revision: actualizado.revision,
      })
    })
    vista.rerender(<VistaSesion {...base} snapshot={actualizado} onVotar={onVotar} />)
    expect(screen.getByText('Tu voto: Pablo (privado)')).toBeTruthy()
    expect(
      screen.getByRole('button', { name: /Pablo/ }).getAttribute('aria-pressed'),
    ).toBe('true')
    expect(screen.queryByText('Enviando…')).toBeNull()
  })

  it('un error del servidor al votar se anuncia y no marca la elección', async () => {
    const usuario = userEvent.setup()
    const onVotar = vi.fn(async () => ({
      ok: false as const,
      error: {
        tipo: 'error' as const,
        id: 'cmd-1',
        codigo: 'plazo_cumplido',
        mensaje: 'El plazo de la ronda ha terminado.',
        revision: 7,
        reintentable: false,
      },
    }))
    const sinVoto = turnoJugador({}, { voto: null })
    render(<VistaSesion {...props(sinVoto)} onVotar={onVotar} />)
    await usuario.click(screen.getByRole('button', { name: /Pablo/ }))
    expect(
      await screen.findByText('El plazo de la ronda ha terminado.'),
    ).toBeTruthy()
    expect(screen.queryByText('Enviando…')).toBeNull()
    expect(
      screen
        .getByRole('group', { name: 'Elige a una persona' })
        .querySelector('button[aria-pressed="true"]'),
    ).toBeNull()
  })

  it('el anfitrión jugador comparte la papeleta, puede autovotarse y cerrar ronda ilimitada', async () => {
    const usuario = userEvent.setup()
    const hostSnapshot = turnoJugador(
      {
        sala: {
          ...SNAPSHOT_TURNO.sala,
          modalidad: 'anfitrion_jugador',
          temporizador_s: null,
        },
        plazo: { tipo: 'ilimitado', vence_en: null, restante_ms: null },
        pausa: { activa: false, desde: null },
        progreso: { emitidos: 0, total: 5 },
      },
      {
        rol: 'anfitrion_jugador',
        jugador: { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro' },
        voto: null,
        puede_votar: true,
        puede_aportar: true,
        controles: { ...CONTROLES_APAGADOS, pausar: true, saltar: true, cerrar_ronda: true, finalizar: true },
      },
    )
    const onVotar = vi.fn(async () => ({
      ok: true as const,
      confirmacion: null,
      revision: hostSnapshot.revision + 1,
    }))
    const onCerrarRonda = vi.fn(async () => ({
      ok: true as const,
      confirmacion: null,
      revision: hostSnapshot.revision + 1,
    }))
    render(
      <VistaSesion
        {...props(hostSnapshot)}
        restanteMs={null}
        ilimitado
        onVotar={onVotar}
        onCerrarRonda={onCerrarRonda}
      />,
    )
    const grupo = screen.getByRole('group', { name: 'Elige a una persona' })
    expect(grupo.querySelectorAll('button')).toHaveLength(5)
    expect(screen.getByRole('button', { name: /Héctor/ }).textContent).toContain('Tú')
    await usuario.click(screen.getByRole('button', { name: /Héctor/ }))
    expect(onVotar).toHaveBeenCalledWith('j-hector')
    const cerrar = screen.getByRole('button', { name: 'Cerrar ronda' })
    await usuario.click(cerrar)
    expect(onCerrarRonda).toHaveBeenCalledTimes(1)
  })

  it('oculta Cerrar ronda si el control del servidor está apagado', () => {
    const hostSnapshot = turnoJugador(
      {},
      {
        rol: 'anfitrion_jugador',
        jugador: { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro' },
        voto: null,
        puede_votar: true,
        controles: { ...CONTROLES_APAGADOS, pausar: true, saltar: true, finalizar: true },
      },
    )
    render(<VistaSesion {...props(hostSnapshot)} />)
    expect(screen.queryByRole('button', { name: 'Cerrar ronda' })).toBeNull()
  })

  it('quien llega tarde ve el aviso, candidatos deshabilitados y conserva el botón de sugerencia', () => {
    const tarde = turnoJugador(
      {},
      {
        rol: 'jugador',
        jugador: { id: 'j-tarde', nombre: 'Tarde', avatar: 'buho' },
        voto: null,
        puede_votar: false,
        puede_aportar: true,
        controles: null,
      },
    )
    render(<VistaSesion {...props(tarde)} />)
    expect(
      screen.getByText('Entraste tarde: en esta ronda no votas; sí en la siguiente.'),
    ).toBeTruthy()
    const botones = screen
      .getByRole('group', { name: 'Elige a una persona' })
      .querySelectorAll('button')
    expect(botones).toHaveLength(5)
    for (const boton of botones) {
      expect(boton.hasAttribute('disabled')).toBe(true)
      expect(boton.getAttribute('aria-pressed')).toBe('false')
    }
    expect(screen.queryByRole('button', { name: /Tarde/ })).toBeNull()
    expect(screen.getByRole('button', { name: 'Aportar pregunta' })).toBeTruthy()
    expect(screen.getByText('Sin voto en esta ronda.')).toBeTruthy()
  })

  it('la TV muestra pregunta, plazo y progreso agregado sin botones ni marcas de voto', () => {
    const observador = turnoObservador()
    render(
      <VistaSesion
        {...props(observador)}
        restanteMs={null}
        ilimitado
        congelado={false}
        cerrando={false}
      />,
    )
    expect(screen.getByText(observador.ronda?.pregunta ?? '')).toBeTruthy()
    expect(screen.getByRole('timer').textContent).toContain('Sin límite')
    expect(screen.getByText('1 de 5 han votado')).toBeTruthy()
    const barra = screen.getByRole('progressbar', { name: 'Votos recibidos' })
    expect(barra.getAttribute('aria-valuenow')).toBe('1')
    expect(barra.getAttribute('aria-valuemax')).toBe('5')
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.queryByText(/Tu voto/)).toBeNull()
    expect(screen.queryByText('Elige a una persona')).toBeNull()
    expect(screen.getByRole('list', { name: 'Candidatos' }).querySelectorAll('li')).toHaveLength(5)
  })

  it('solo el dispositivo del votante ve su elección marcada', () => {
    const votante = turnoJugador()
    const otro = turnoJugador({}, { jugador: { id: 'j-carlos', nombre: 'Carlos', avatar: 'gato' }, voto: null })
    const vista = render(<VistaSesion {...props(votante)} />)
    expect(
      screen
        .getByRole('group', { name: 'Elige a una persona' })
        .querySelector('button[aria-pressed="true"]')?.textContent,
    ).toContain('María')
    vista.unmount()
    render(<VistaSesion {...props(otro)} />)
    expect(
      screen
        .getByRole('group', { name: 'Elige a una persona' })
        .querySelector('button[aria-pressed="true"]'),
    ).toBeNull()
    expect(screen.queryByText(/Tu voto/)).toBeNull()
  })
})
