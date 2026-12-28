// @vitest-environment jsdom
import { act, cleanup, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import altaJson from '../../../testdata/protocol/alta.json'
import pausaJson from '../../../testdata/protocol/pausa.json'
import resultadoJson from '../../../testdata/protocol/resultado.json'
import finalJson from '../../../testdata/protocol/final.json'
import votoJson from '../../../testdata/protocol/voto.json'
import partidasJson from '../../../testdata/partidas.json'
import {
  leerRespuestaSesion,
  leerSnapshot,
  type ClasificacionEntrada,
  type Rol,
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
        jugador: { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro', aspecto: 'feliz' },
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
        jugador: { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro', aspecto: 'feliz' },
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
        jugador: { id: 'j-tarde', nombre: 'Tarde', avatar: 'buho', aspecto: 'feliz' },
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
    const otro = turnoJugador({}, { jugador: { id: 'j-carlos', nombre: 'Carlos', avatar: 'gato', aspecto: 'feliz' }, voto: null })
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


type PartidaFixture = {
  id: string
  pregunta: string
  jugadores: string[]
  esperado: {
    podio: Array<{ nombre: string; porcentaje: number }>
  }
}

const PARTIDAS = (partidasJson as { partidas: PartidaFixture[] }).partidas

const AVATARES_POR_NOMBRE: Record<string, string> = {
  Héctor: 'zorro',
  María: 'lechuza',
  Pablo: 'oso',
  Laura: 'tortuga',
  Carlos: 'gato',
  Ana: 'gato',
  Bruno: 'buho',
  Carla: 'tortuga',
  Diego: 'osa',
  Elena: 'zorrito',
  Félix: 'lechuza',
  Gema: 'gato',
  Hugo: 'oso',
  Irene: 'tortuga',
  Jon: 'buho',
  Kira: 'osa',
  Luis: 'zorro',
}

function avatarPara(nombre: string): string {
  return AVATARES_POR_NOMBRE[nombre] ?? 'gato'
}

function resultadoDeFixture(id: string, rol: Rol): Snapshot {
  const partida = PARTIDAS.find((candidata) => candidata.id === id)
  if (!partida) throw new Error(`No existe la partida ${id} en testdata/partidas.json`)
  const snapshot = clonar(SNAPSHOT_RESULTADO)
  snapshot.fase = 'resultado'
  snapshot.sala = {
    ...snapshot.sala,
    modalidad: 'anfitrion_jugador',
    temporizador_s: null,
  }
  snapshot.plazo = null
  snapshot.progreso = null
  snapshot.pausa = { activa: false, desde: null }
  snapshot.lobby = null
  snapshot.ronda = null
  snapshot.clasificacion = null
  snapshot.resultado = {
    ronda_id: 'r-1',
    pregunta: partida.pregunta,
    podio: partida.esperado.podio.map((entrada) => ({
      nombre: entrada.nombre,
      avatar: avatarPara(entrada.nombre),
      porcentaje: entrada.porcentaje,
      aspecto: 'feliz',
      reaccion: 'ninguna',
    })),
  }
  snapshot.tu = {
    rol,
    jugador:
      rol === 'anfitrion_jugador'
        ? { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro', aspecto: 'feliz' }
        : rol === 'jugador'
          ? { id: 'j-maria', nombre: 'María', avatar: 'lechuza', aspecto: 'feliz' as const }
          : null,
    voto: null,
    puede_votar: false,
    puede_aportar: rol !== 'observador',
    controles:
      rol === 'anfitrion_jugador' || rol === 'anfitrion_director'
        ? { ...CONTROLES_APAGADOS, siguiente: true, finalizar: true }
        : null,
  }
  return snapshot
}

function textoAccesible(elemento: Element): string {
  const partes: string[] = []
  const recorrer = (nodo: Node) => {
    if (nodo.nodeType === 3) {
      const texto = (nodo.textContent ?? '').replace(/\s+/g, ' ').trim()
      if (texto !== '') partes.push(texto)
      return
    }
    if (nodo.nodeType !== 1) return
    const actual = nodo as Element
    if (actual.getAttribute('aria-hidden') === 'true') return
    for (const hijo of Array.from(actual.childNodes)) recorrer(hijo)
  }
  recorrer(elemento)
  return partes.join(' ')
}

function resultadoOk(snapshot: Snapshot) {
  return {
    ok: true as const,
    confirmacion: null,
    revision: snapshot.revision + 1,
  }
}

function hostTurno(
  controles: Partial<NonNullable<Tu['controles']>> = {},
  overrides: Partial<Snapshot> = {},
): Snapshot {
  return turnoJugador(
    {
      ...overrides,
      sala: {
        ...SNAPSHOT_TURNO.sala,
        modalidad: 'anfitrion_jugador',
        temporizador_s: 30,
      },
    },
    {
      rol: 'anfitrion_jugador',
      jugador: { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro', aspecto: 'feliz' },
      puede_votar: true,
      puede_aportar: true,
      controles: { ...CONTROLES_APAGADOS, ...controles },
    },
  )
}

describe('controles de dirección del anfitrión', () => {
  it('pausa sin tapar la papeleta y agrupa las acciones secundarias en Más opciones', async () => {
    const usuario = userEvent.setup()
    const snapshot = hostTurno({ pausar: true, saltar: true, finalizar: true })
    const onPausar = vi.fn(async () => resultadoOk(snapshot))
    const vista = render(
      <VistaSesion {...props(snapshot)} onPausar={onPausar} />,
    )

    expect(screen.getByRole('group', { name: 'Elige a una persona' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Pausar' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Cerrar ronda' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Saltar pregunta' })).toBeNull()

    await usuario.click(screen.getByRole('button', { name: 'Pausar' }))
    expect(onPausar).toHaveBeenCalledTimes(1)

    await usuario.click(screen.getByRole('button', { name: 'Más opciones' }))
    const hoja = screen.getByRole('region', { name: 'Más opciones' })
    expect(within(hoja).getByRole('button', { name: 'Saltar pregunta' })).toBeTruthy()
    expect(within(hoja).getByRole('button', { name: 'Finalizar partida' })).toBeTruthy()
    vista.unmount()

    const invitado = turnoJugador(
      {},
      {
        rol: 'jugador',
        jugador: { id: 'j-carlos', nombre: 'Carlos', avatar: 'gato', aspecto: 'feliz' },
        controles: null,
      },
    )
    render(<VistaSesion {...props(invitado)} />)
    for (const nombre of [
      'Pausar',
      'Reanudar',
      'Cerrar ronda',
      'Más opciones',
      'Saltar pregunta',
      'Siguiente',
      'Finalizar',
      'Finalizar partida',
    ]) {
      expect(screen.queryByRole('button', { name: nombre })).toBeNull()
    }
  })

  it('en pausa ofrece Reanudar y conserva el voto propio', async () => {
    const usuario = userEvent.setup()
    const snapshot = hostTurno(
      { reanudar: true, saltar: true, finalizar: true },
      {
        fase: 'pausa',
        pausa: { activa: true, desde: '2026-11-18T18:00:20.000Z' },
        plazo: { tipo: 'temporizado', vence_en: null, restante_ms: 7000 },
      },
    )
    snapshot.tu.voto = { ronda_id: 'r-1', candidato_id: 'j-maria' }
    snapshot.tu.puede_votar = false
    const onReanudar = vi.fn(async () => resultadoOk(snapshot))
    render(
      <VistaSesion
        {...props(snapshot)}
        restanteMs={7000}
        congelado
        onReanudar={onReanudar}
      />,
    )
    expect(screen.getByText('Tu voto guardado: María (privado)')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Pausar' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Cerrar ronda' })).toBeNull()
    await usuario.click(screen.getByRole('button', { name: 'Reanudar' }))
    expect(onReanudar).toHaveBeenCalledTimes(1)
  })

  it('saltar pregunta pide confirmación y Cancelar no envía el comando', async () => {
    const usuario = userEvent.setup()
    const snapshot = hostTurno({ pausar: true, saltar: true, finalizar: true })
    const onSaltar = vi.fn(async () => resultadoOk(snapshot))
    render(<VistaSesion {...props(snapshot)} onSaltar={onSaltar} />)

    await usuario.click(screen.getByRole('button', { name: 'Más opciones' }))
    await usuario.click(screen.getByRole('button', { name: 'Saltar pregunta' }))
    const dialogo = screen.getByRole('dialog', { name: '¿Saltar esta pregunta?' })
    expect(dialogo.textContent).toContain(
      'La ronda actual se descartará sin puntos ni podio y la pregunta no volverá a la cola.',
    )
    await usuario.click(within(dialogo).getByRole('button', { name: 'Cancelar' }))
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(onSaltar).not.toHaveBeenCalled()

    await usuario.click(screen.getByRole('button', { name: 'Más opciones' }))
    await usuario.click(screen.getByRole('button', { name: 'Saltar pregunta' }))
    const segundo = screen.getByRole('dialog', { name: '¿Saltar esta pregunta?' })
    await usuario.click(within(segundo).getByRole('button', { name: 'Saltar pregunta' }))
    await waitFor(() => expect(onSaltar).toHaveBeenCalledTimes(1))
  })

  it('finalizar pide confirmación con texto por fase y Cancelar no cambia nada', async () => {
    const usuario = userEvent.setup()
    const turno = hostTurno({ pausar: true, saltar: true, finalizar: true })
    const onFinalizar = vi.fn(async () => resultadoOk(turno))
    const vista = render(
      <VistaSesion {...props(turno)} onFinalizar={onFinalizar} />,
    )
    await usuario.click(screen.getByRole('button', { name: 'Más opciones' }))
    await usuario.click(screen.getByRole('button', { name: 'Finalizar partida' }))
    let dialogo = screen.getByRole('dialog', { name: '¿Finalizar la partida?' })
    expect(dialogo.textContent).toContain(
      'La ronda actual se descartará sin puntos ni podio',
    )
    await usuario.click(within(dialogo).getByRole('button', { name: 'Cancelar' }))
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(onFinalizar).not.toHaveBeenCalled()
    vista.unmount()

    const resultado = hostTurno(
      { siguiente: true, finalizar: true },
      {
        fase: 'resultado',
        resultado: {
          ronda_id: 'r-1',
          pregunta: '¿Quién organiza el plan?',
          podio: [
            {
              nombre: 'Ana',
              avatar: 'gato',
              porcentaje: 50,
              aspecto: 'feliz',
              reaccion: 'ninguna',
            },
          ],
        },
        ronda: null,
        plazo: null,
        progreso: null,
        pausa: { activa: false, desde: null },
      },
    )
    resultado.tu.voto = null
    const onSiguiente = vi.fn(async () => resultadoOk(resultado))
    const onFinalizarResultado = vi.fn(async () => resultadoOk(resultado))
    const vistaResultado = render(
      <VistaSesion
        {...props(resultado)}
        onSiguiente={onSiguiente}
        onFinalizar={onFinalizarResultado}
      />,
    )
    await usuario.click(screen.getByRole('button', { name: 'Siguiente' }))
    expect(onSiguiente).toHaveBeenCalledTimes(1)
    await usuario.click(screen.getByRole('button', { name: 'Finalizar' }))
    dialogo = screen.getByRole('dialog', { name: '¿Finalizar la partida?' })
    expect(dialogo.textContent).toContain(
      'Se conservarán los puntos de las rondas cerradas, incluida esta.',
    )
    await usuario.click(within(dialogo).getByRole('button', { name: 'Cancelar' }))
    expect(onFinalizarResultado).not.toHaveBeenCalled()
    vistaResultado.unmount()

    const espera = esperaHost()
    const onFinalizarEspera = vi.fn(async () => resultadoOk(espera))
    const vistaEspera = render(
      <VistaSesion
        {...props(espera)}
        onFinalizar={onFinalizarEspera}
        onSiguiente={vi.fn(async () => resultadoOk(espera))}
      />,
    )
    expect(
      screen.getByText(/Para continuar hacen falta al menos 3 jugadores activos y una pregunta disponible/),
    ).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Siguiente' })).toBeNull()
    await usuario.click(screen.getByRole('button', { name: 'Finalizar' }))
    dialogo = screen.getByRole('dialog', { name: '¿Finalizar la partida?' })
    expect(dialogo.textContent).toContain(
      'No hay una ronda abierta; se conservarán los puntos de las rondas cerradas.',
    )
    await usuario.click(within(dialogo).getByRole('button', { name: 'Cancelar' }))
    vistaEspera.rerender(
      <VistaSesion
        {...props({
          ...espera,
          tu: {
            ...espera.tu,
            controles: { ...CONTROLES_APAGADOS, siguiente: true, finalizar: true },
          },
        })}
        onFinalizar={onFinalizarEspera}
        onSiguiente={vi.fn(async () => resultadoOk(espera))}
      />,
    )
    expect(screen.getByRole('button', { name: 'Siguiente' })).toBeTruthy()
    expect(screen.getByText(/Pulsa «Siguiente» para continuar/)).toBeTruthy()
    expect(onFinalizarEspera).not.toHaveBeenCalled()
  })

  it('tras un corte muestra Reintentar ahora y deshabilita los controles', async () => {
    const usuario = userEvent.setup()
    const snapshot = hostTurno({ pausar: true, saltar: true, finalizar: true })
    const onReintentar = vi.fn()
    render(
      <VistaSesion
        {...props(snapshot)}
        estado="desconectado"
        onReintentar={onReintentar}
      />,
    )
    expect(screen.getByText('Sin conexión. Reconectando…')).toBeTruthy()
    expect(
      screen.getByRole('button', { name: 'Pausar' }).hasAttribute('disabled'),
    ).toBe(true)
    await usuario.click(screen.getByRole('button', { name: 'Reintentar ahora' }))
    expect(onReintentar).toHaveBeenCalledTimes(1)
  })
})

describe('revelación del podio', () => {
  const casos: Array<{
    id: string
    entradas: Array<[string, number]>
    excluidos: string[]
  }> = [
    {
      id: 'ejemplo_base',
      entradas: [
        ['María', 60],
        ['Héctor', 20],
        ['Pablo', 20],
      ],
      excluidos: ['Laura', 'Carlos'],
    },
    {
      id: 'unanimidad',
      entradas: [['Carla', 100]],
      excluidos: ['Ana', 'Bruno', 'Diego'],
    },
    {
      id: 'abstencion',
      entradas: [
        ['María', 67],
        ['Pablo', 33],
      ],
      excluidos: ['Héctor', 'Laura', 'Carlos'],
    },
    {
      id: 'empate_al_corte',
      entradas: [
        ['Ana', 33],
        ['Bruno', 25],
        ['Carla', 17],
      ],
      excluidos: [
        'Diego',
        'Elena',
        'Félix',
        'Gema',
        'Hugo',
        'Irene',
        'Jon',
        'Kira',
        'Luis',
      ],
    },
    {
      id: 'cero_votos',
      entradas: [],
      excluidos: ['Héctor', 'María', 'Pablo', 'Laura', 'Carlos'],
    },
  ]

  for (const caso of casos) {
    it(`con el fixture ${caso.id} muestra solo el podio agregado y respeta empates y ceros`, () => {
      const snapshot = resultadoDeFixture(caso.id, 'anfitrion_jugador')
      const vista = render(<VistaSesion {...props(snapshot)} />)
      const podio = screen.getByRole('region', { name: 'Podio' })
      const pregunta = snapshot.resultado?.pregunta ?? ''
      expect(within(podio).getByText(pregunta, { exact: true })).toBeTruthy()
      expect(within(podio).queryByRole('button')).toBeNull()
      expect(within(podio).queryByRole('link')).toBeNull()
      expect(within(podio).queryByRole('textbox')).toBeNull()
      expect(within(podio).queryByRole('img')).toBeNull()
      expect(podio.querySelector('svg, canvas, input, textarea, select')).toBeNull()
      expect(podio.getAttribute('aria-live')).toBe('polite')

      const textoPodio = textoAccesible(podio)
      expect(textoPodio).not.toMatch(
        /aciertos|puntos|medalla|recuento|autor|privado|\bvotos\b/i,
      )
      expect(textoPodio).not.toMatch(/[🥇🥈🥉]/)

      if (caso.entradas.length === 0) {
        expect(within(podio).queryByRole('list', { name: 'Podio' })).toBeNull()
        expect(within(podio).getByText('Nadie votó en esta ronda.')).toBeTruthy()
        expect(textoPodio).not.toContain('%')
        expect(textoPodio).toBe(`${pregunta} Nadie votó en esta ronda.`)
      } else {
        const lista = within(podio).getByRole('list', { name: 'Podio' })
        const filas = within(lista).getAllByRole('listitem')
        expect(filas).toHaveLength(caso.entradas.length)
        const porcentajes = within(lista)
          .getAllByText(/\d+ %/)
          .map((nodo) => nodo.textContent)
        expect(porcentajes).toEqual(
          caso.entradas.map(([, porcentaje]) => `${porcentaje} %`),
        )
        expect(textoPodio).toBe(
          [
            pregunta,
            ...caso.entradas.map(
              ([nombre, porcentaje]) => `${nombre} ${porcentaje} %`,
            ),
          ].join(' '),
        )
        caso.entradas.forEach(([nombre, porcentaje], indice) => {
          const fila = filas[indice]
          expect(fila?.className).toBe('podio__entrada')
          expect(textoAccesible(fila!)).toBe(`${nombre} ${porcentaje} %`)
          expect(fila?.textContent).toContain(nombre)
          expect(within(fila!).getByText(`${porcentaje} %`).className).toBe(
            'podio__porcentaje',
          )
          expect(porcentaje).toBeGreaterThan(0)
        })
        const clasesPorcentaje = new Set(
          porcentajes.map(
            (_, indice) =>
              within(filas[indice]!).getByText(/\d+ %/).className,
          ),
        )
        expect(clasesPorcentaje.size).toBe(1)
      }

      for (const excluido of caso.excluidos) {
        expect(textoPodio).not.toContain(excluido)
        expect(podio.getAttribute('aria-label') ?? '').not.toContain(excluido)
        expect(
          Array.from(podio.querySelectorAll('[aria-label], [title], [alt]'))
            .map((nodo) =>
              [
                nodo.getAttribute('aria-label'),
                nodo.getAttribute('title'),
                nodo.getAttribute('alt'),
              ].join(' '),
            )
            .join(' '),
        ).not.toContain(excluido)
      }

      const controles = screen.getByRole('region', {
        name: 'Controles de dirección',
      })
      expect(podio.contains(controles)).toBe(false)
      expect(
        screen.getByRole('button', { name: 'Aportar pregunta' }),
      ).toBeTruthy()
      expect(podio.contains(screen.getByRole('button', { name: 'Aportar pregunta' }))).toBe(false)
      expect(document.querySelector('svg.codigo-qr')).toBeNull()
      vista.unmount()
    })
  }

  it('presenta la misma revelación en móvil y TV sin controles en la TV', () => {
    const textos: string[] = []
    const roles: Rol[] = ['anfitrion_jugador', 'jugador', 'observador']
    for (const rol of roles) {
      const snapshot = resultadoDeFixture('empate_al_corte', rol)
      const vista = render(
        <VistaSesion {...props(snapshot)} />,
      )
      const podio = screen.getByRole('region', { name: 'Podio' })
      textos.push(textoAccesible(podio))
      expect(
        dentroDePodio(within(podio).getAllByRole('listitem')),
      ).toEqual([
        'Ana 33 %',
        'Bruno 25 %',
        'Carla 17 %',
      ])
      const porcentajes = within(podio).getAllByText(/\d+ %/)
      expect(new Set(porcentajes.map((nota) => nota.className)).size).toBe(1)
      if (rol === 'observador') {
        expect(screen.queryByRole('button')).toBeNull()
        expect(screen.queryByRole('link')).toBeNull()
        expect(screen.queryByRole('textbox')).toBeNull()
        expect(screen.queryByRole('img')).toBeNull()
        expect(
          screen.queryByRole('region', { name: 'Controles de dirección' }),
        ).toBeNull()
        expect(screen.queryByText(/Aportar pregunta/)).toBeNull()
        expect(textoAccesible(document.body)).not.toMatch(
          /Diego|Elena|Félix|Gema|Hugo|Irene|Jon|Kira|Luis|QR/,
        )
        expect(textoAccesible(document.body)).not.toMatch(
          /aciertos|puntos|recuento|privado|\bvotos\b/i,
        )
      } else if (rol === 'jugador') {
        expect(
          screen.queryByRole('region', { name: 'Controles de dirección' }),
        ).toBeNull()
        expect(screen.queryByRole('button', { name: 'Siguiente' })).toBeNull()
        expect(screen.getByRole('button', { name: 'Aportar pregunta' })).toBeTruthy()
      } else {
        const controles = screen.getByRole('region', {
          name: 'Controles de dirección',
        })
        expect(podio.contains(controles)).toBe(false)
        expect(within(controles).getByRole('button', { name: 'Siguiente' })).toBeTruthy()
      }
      vista.unmount()
    }
    expect(new Set(textos).size).toBe(1)
  })

  it('nunca avanza solo y la siguiente pregunta elimina la revelación anterior', async () => {
    vi.useFakeTimers()
    const snapshot = resultadoDeFixture('ejemplo_base', 'anfitrion_jugador')
    const onSiguiente = vi.fn(async () => resultadoOk(snapshot))
    const base = props(snapshot)
    const vista = render(
      <VistaSesion {...base} onSiguiente={onSiguiente} />,
    )
    await act(async () => {
      vi.advanceTimersByTime(120_000)
    })
    expect(onSiguiente).not.toHaveBeenCalled()
    expect(
      screen.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeTruthy()
    expect(screen.getByRole('region', { name: 'Podio' })).toBeTruthy()

    vi.useRealTimers()
    const usuario = userEvent.setup()
    await usuario.click(screen.getByRole('button', { name: 'Siguiente' }))
    expect(onSiguiente).toHaveBeenCalledTimes(1)

    const siguiente = clonar(SNAPSHOT_TURNO)
    siguiente.revision = snapshot.revision + 1
    siguiente.ronda = {
      id: 'r-2',
      numero: 2,
      pregunta: '¿Cuál es la siguiente pregunta?',
      candidatos: SNAPSHOT_TURNO.ronda?.candidatos ?? [],
    }
    vista.rerender(<VistaSesion {...props(siguiente)} />)
    expect(
      screen.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeTruthy()
    expect(screen.queryByRole('region', { name: 'Podio' })).toBeNull()
    expect(screen.queryByRole('list', { name: 'Podio' })).toBeNull()
    expect(
      screen.queryByText(snapshot.resultado?.pregunta ?? ''),
    ).toBeNull()
    expect(screen.getByText('¿Cuál es la siguiente pregunta?')).toBeTruthy()
    expect(screen.queryByText(/\d+ %/)).toBeNull()
  })
})

function resultadoPodio(
  podio: NonNullable<Snapshot['resultado']>['podio'],
  rondaId = 'r-1',
): Snapshot {
  const snapshot = hostTurno(
    { siguiente: true, finalizar: true },
    {
      fase: 'resultado',
      ronda: null,
      plazo: null,
      progreso: null,
      pausa: { activa: false, desde: null },
      resultado: {
        ronda_id: rondaId,
        pregunta: '¿Quién se lleva la última galleta?',
        podio,
      },
    },
  )
  snapshot.tu.voto = null
  return snapshot
}

describe('reacciones del podio y aspecto persistente', () => {
  it('al revelar un resultado en vivo solo reaccionan los líderes, una vez y sin adelantarse', () => {
    const turno = hostTurno()
    const resultado = resultadoPodio([
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 60,
        aspecto: 'tirita',
        reaccion: 'palazo',
      },
      {
        nombre: 'Bruno',
        avatar: 'oso',
        porcentaje: 20,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
      {
        nombre: 'Carla',
        avatar: 'tortuga',
        porcentaje: 20,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
    ])
    const vista = render(<VistaSesion {...props(turno)} />)
    expect(document.querySelector('[data-reaccion]')).toBeNull()
    expect(screen.queryByText(/palazo|cariño/i)).toBeNull()

    vista.rerender(<VistaSesion {...props(resultado)} />)
    const podio = screen.getByRole('region', { name: 'Podio' })
    expect(podio.getAttribute('data-revelar')).toBe('true')
    const filas = within(podio).getAllByRole('listitem')
    expect(
      filas.map((fila) =>
        fila.querySelector('.avatar')?.getAttribute('data-reaccion'),
      ),
    ).toEqual(['golpe', null, null])
    expect(
      filas.map((fila) =>
        fila.querySelector('.avatar')?.getAttribute('data-aspecto'),
      ),
    ).toEqual(['tirita', 'feliz', 'feliz'])
    expect(
      filas.map((fila) => fila.querySelector('.podio__porcentaje')?.textContent),
    ).toEqual(['60 %', '20 %', '20 %'])
    expect(filas[0]!.querySelector('.podio__reaccion')?.textContent).toBe(
      'Recibe un palazo.',
    )
    expect(
      filas.slice(1).map((fila) => fila.querySelector('.podio__reaccion')),
    ).toEqual([null, null])
    const reaccionEnVivo = filas[0]!.querySelector('.avatar__reaccion--golpe')
    expect(reaccionEnVivo).not.toBeNull()

    // Otro snapshot de la misma ronda no reinicia la reacción.
    const actualizado = clonar(resultado)
    actualizado.revision += 1
    vista.rerender(<VistaSesion {...props(actualizado)} />)
    expect(
      screen
        .getByRole('region', { name: 'Podio' })
        .querySelector('.avatar__reaccion--golpe'),
    ).toBe(reaccionEnVivo)

    // Un corte y la reconexión conservan aspecto y descripción, sin repetir el golpe.
    vista.rerender(
      <VistaSesion {...props(actualizado)} estado="desconectado" />,
    )
    expect(
      document.querySelector('.podio')?.hasAttribute('data-revelar'),
    ).toBe(false)
    vista.rerender(<VistaSesion {...props(actualizado)} estado="conectado" />)
    const reconectado = screen.getByRole('region', { name: 'Podio' })
    expect(reconectado.hasAttribute('data-revelar')).toBe(false)
    expect(
      reconectado.querySelector('.avatar')?.getAttribute('data-reaccion'),
    ).toBeNull()
    expect(
      reconectado.querySelector('.avatar')?.getAttribute('data-aspecto'),
    ).toBe('tirita')
    expect(reconectado.querySelector('.avatar__aspecto--tirita')).not.toBeNull()
    expect(
      reconectado.querySelector('.podio__reaccion')?.textContent,
    ).toBe('Recibe un palazo.')
  })

  it('en cariño con el ego al máximo reaccionan todos los líderes empatados sin heridas', () => {
    const turno = hostTurno()
    const resultado = resultadoPodio([
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 50,
        aspecto: 'feliz',
        reaccion: 'curacion',
      },
      {
        nombre: 'Bruno',
        avatar: 'oso',
        porcentaje: 50,
        aspecto: 'feliz',
        reaccion: 'curacion',
      },
      {
        nombre: 'Carla',
        avatar: 'tortuga',
        porcentaje: 25,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
    ])
    const vista = render(<VistaSesion {...props(turno)} />)
    vista.rerender(<VistaSesion {...props(resultado)} />)
    const podio = screen.getByRole('region', { name: 'Podio' })
    const filas = within(podio).getAllByRole('listitem')
    expect(
      filas.map((fila) =>
        fila.querySelector('.avatar')?.getAttribute('data-reaccion'),
      ),
    ).toEqual(['carino', 'carino', null])
    for (const fila of filas.slice(0, 2)) {
      expect(fila.querySelectorAll('.avatar__corazon')).toHaveLength(3)
      expect(fila.querySelector('.avatar__aspecto')).toBeNull()
      expect(fila.querySelector('.podio__reaccion')?.textContent).toBe(
        'Recibe una muestra de cariño.',
      )
    }
    expect(textoAccesible(filas[0]!)).toBe(
      'Ana 50 % Recibe una muestra de cariño.',
    )
    expect(textoAccesible(filas[1]!)).toBe(
      'Bruno 50 % Recibe una muestra de cariño.',
    )
    for (const descripcion of podio.querySelectorAll('.podio__reaccion')) {
      expect(descripcion.textContent).not.toMatch(/[0-9%]|daño|nivel|crítico/i)
    }
    expect(podio.querySelectorAll('meter, progress, output')).toHaveLength(0)
  })

  it('con cero votos no hay reacción ni porcentajes y se conserva el estado vacío', () => {
    const turno = hostTurno()
    const vacio = resultadoPodio([])
    const vista = render(<VistaSesion {...props(turno)} />)
    vista.rerender(<VistaSesion {...props(vacio)} />)
    const podio = screen.getByRole('region', { name: 'Podio' })
    expect(within(podio).getByText('Nadie votó en esta ronda.')).toBeTruthy()
    expect(podio.querySelector('.avatar')).toBeNull()
    expect(podio.querySelector('.podio__reaccion')).toBeNull()
    expect(podio.hasAttribute('data-revelar')).toBe(false)
    expect(podio.textContent).not.toContain('%')
  })

  it('un resultado restaurado al recargar muestra aspecto y descripción sin repetir la reacción', () => {
    const resultado = resultadoPodio([
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 100,
        aspecto: 'feliz',
        reaccion: 'curacion',
      },
    ])
    const vista = render(<VistaSesion {...props(resultado)} />)
    const podio = screen.getByRole('region', { name: 'Podio' })
    expect(podio.hasAttribute('data-revelar')).toBe(false)
    expect(podio.querySelector('.avatar')?.getAttribute('data-reaccion')).toBeNull()
    expect(podio.querySelector('.avatar')?.getAttribute('data-aspecto')).toBe(
      'feliz',
    )
    expect(podio.querySelector('.podio__reaccion')?.textContent).toBe(
      'Recibe una muestra de cariño.',
    )
    expect(textoAccesible(podio)).toBe(
      '¿Quién se lleva la última galleta? Ana 100 % Recibe una muestra de cariño.',
    )
    vista.unmount()
  })

  it('los avatares conservan el aspecto resultante en lobby, turno, TV y clasificación final', () => {
    const lobby = lobbyAnfitrion(true)
    lobby.lobby = {
      jugadores: (lobby.lobby?.jugadores ?? []).map((jugador, indice) => ({
        ...jugador,
        aspecto:
          indice === 0 ? ('vendas' as const) : indice === 1 ? ('tirita' as const) : jugador.aspecto,
      })),
    }
    const vistaLobby = render(<VistaSesion {...props(lobby)} />)
    const avataresLobby = Array.from(
      document.querySelectorAll('.lista__elemento .avatar'),
    )
    expect(avataresLobby[0]?.getAttribute('data-aspecto')).toBe('vendas')
    expect(avataresLobby[0]?.querySelector('.avatar__aspecto--vendas')).not.toBeNull()
    expect(avataresLobby[1]?.getAttribute('data-aspecto')).toBe('tirita')
    vistaLobby.unmount()

    const turno = hostTurno()
    turno.tu.jugador = {
      ...(turno.tu.jugador ?? { id: 'j-hector', nombre: 'Héctor', avatar: 'zorro' }),
      aspecto: 'alma',
    }
    turno.ronda = {
      ...(turno.ronda ?? { id: 'r-1', numero: 1, pregunta: '', candidatos: [] }),
      candidatos: (turno.ronda?.candidatos ?? []).map((candidato, indice) => ({
        ...candidato,
        aspecto:
          indice === 0 ? ('ojo_morado' as const) : candidato.aspecto,
      })),
    }
    const vistaTurno = render(<VistaSesion {...props(turno)} />)
    expect(
      document
        .querySelector('.perfil-propio .avatar')
        ?.getAttribute('data-aspecto'),
    ).toBe('alma')
    expect(
      document
        .querySelector('.papeleta__candidato .avatar')
        ?.getAttribute('data-aspecto'),
    ).toBe('ojo_morado')
    expect(
      document.querySelector('.papeleta__candidato .avatar__aspecto--ojo_morado'),
    ).not.toBeNull()
    vistaTurno.unmount()

    const tv = turnoObservador()
    tv.ronda = {
      ...(tv.ronda ?? { id: 'r-1', numero: 1, pregunta: '', candidatos: [] }),
      candidatos: (tv.ronda?.candidatos ?? []).map((candidato) => ({
        ...candidato,
        aspecto: 'vendas' as const,
      })),
    }
    const vistaTv = render(<VistaSesion {...props(tv)} />)
    expect(
      document
        .querySelector('.candidatos-pasivos .avatar')
        ?.getAttribute('data-aspecto'),
    ).toBe('vendas')
    expect(
      document.querySelector('.candidatos-pasivos .avatar__aspecto--vendas'),
    ).not.toBeNull()
    vistaTv.unmount()

    const final = finalConRol('jugador', [
      { posicion: 1, nombre: 'Ana', avatar: 'gato', aspecto: 'tirita', aciertos: 2 },
      { posicion: 2, nombre: 'Bruno', avatar: 'oso', aspecto: 'vendas', aciertos: 1 },
    ])
    render(<VistaSesion {...props(final)} />)
    const avataresFinal = Array.from(
      document.querySelectorAll('.clasificacion-final__avatar'),
    )
    expect(
      avataresFinal.map((avatar) => avatar.getAttribute('data-aspecto')),
    ).toEqual(['tirita', 'vendas'])
    expect(
      document.querySelector('.clasificacion-final__avatar .avatar__aspecto--vendas'),
    ).not.toBeNull()
  })
})

describe('clasificación final y salida', () => {
  it('declara ganadores empatados y pinta la clasificación completa en el orden recibido', () => {
    render(<VistaSesion {...props(finalConRol('anfitrion_jugador'))} />)
    expect(
      screen.getByRole('heading', { name: 'Partida finalizada' }),
    ).toBeTruthy()
    const region = screen.getByRole('region', { name: 'Clasificación final' })
    expect(within(region).getByText('Clasificación final')).toBeTruthy()
    expect(within(region).getByText('5 jugadores')).toBeTruthy()
    expect(region.textContent).toContain('Ganadores: Héctor, María, Laura')
    const filas = within(region)
      .getByRole('list', { name: 'Clasificación final' })
      .querySelectorAll('li')
    expect(Array.from(filas).map((fila) => textoAccesible(fila))).toEqual([
      '1.º Héctor 1 acierto',
      '1.º María 1 acierto',
      '1.º Laura 1 acierto',
      '4.º Pablo 0 aciertos',
      '4.º Carlos 0 aciertos',
    ])
    expect(
      Array.from(filas).map((fila) => fila.getAttribute('data-ganador')),
    ).toEqual(['true', 'true', 'true', null, null])
  })

  it('distingue un ganador único sin porcentajes, votos ni acciones de juego', () => {
    const clasificacion: ClasificacionEntrada[] = [
      { posicion: 1, nombre: 'Héctor', avatar: 'zorro', aspecto: 'feliz', aciertos: 3 },
      { posicion: 2, nombre: 'María', avatar: 'lechuza', aspecto: 'feliz', aciertos: 1 },
      { posicion: 2, nombre: 'Pablo', avatar: 'oso', aspecto: 'feliz', aciertos: 1 },
      { posicion: 4, nombre: 'Carla', avatar: 'tortuga', aspecto: 'feliz', aciertos: 0 },
    ]
    render(
      <VistaSesion
        {...props(finalConRol('anfitrion_jugador', clasificacion))}
      />,
    )
    const region = screen.getByRole('region', { name: 'Clasificación final' })
    expect(region.textContent).toContain('Ganador: Héctor')
    expect(region.textContent).not.toContain('Ganadores')
    const filas = within(region)
      .getByRole('list', { name: 'Clasificación final' })
      .querySelectorAll('li')
    expect(Array.from(filas).map((fila) => textoAccesible(fila))).toEqual([
      '1.º Héctor 3 aciertos',
      '2.º María 1 acierto',
      '2.º Pablo 1 acierto',
      '4.º Carla 0 aciertos',
    ])
    expect(textoAccesible(region)).not.toMatch(
      /%|porcentaje|historial|votos individuales|premio/i,
    )
    expect(screen.queryByRole('button')).toBeNull()
    expect(
      screen.queryByRole('button', { name: 'Aportar pregunta' }),
    ).toBeNull()
    expect(
      screen.getByRole('link', { name: 'Salir al inicio' }).getAttribute('href'),
    ).toBe('/')
  })

  it('presenta la misma clasificación para los cuatro roles y sale al inicio', async () => {
    const usuario = userEvent.setup()
    const roles: Rol[] = [
      'anfitrion_jugador',
      'anfitrion_director',
      'jugador',
      'observador',
    ]
    const textos: string[] = []
    for (const rol of roles) {
      const vista = render(<VistaSesion {...props(finalConRol(rol))} />)
      const region = screen.getByRole('region', {
        name: 'Clasificación final',
      })
      textos.push(textoAccesible(region))
      const lista = within(region).getByRole('list', {
        name: 'Clasificación final',
      })
      expect(lista.children).toHaveLength(5)
      expect(within(region).queryByText(/%/)).toBeNull()
      const salir = screen.getByRole('link', { name: 'Salir al inicio' })
      expect(salir.getAttribute('href')).toBe('/')
      if (rol === 'observador') {
        expect(screen.queryAllByRole('button')).toHaveLength(0)
        expect(screen.queryByText(/Jugando como/)).toBeNull()
        expect(screen.queryByText(/Aportar pregunta/)).toBeNull()
        expect(
          screen.queryByRole('region', { name: 'Controles de dirección' }),
        ).toBeNull()
      }
      vista.unmount()
    }
    expect(new Set(textos).size).toBe(1)

    const onSalir = vi.fn()
    render(
      <VistaSesion
        {...props(finalConRol('anfitrion_jugador'))}
        onSalir={onSalir}
      />,
    )
    await usuario.click(screen.getByRole('link', { name: 'Salir al inicio' }))
    expect(onSalir).toHaveBeenCalledTimes(1)
  })
})

function finalConRol(
  rol: Rol,
  clasificacion: ClasificacionEntrada[] = SNAPSHOT_FINAL.clasificacion ?? [],
): Snapshot {
  const copia = clonar(SNAPSHOT_FINAL)
  copia.sala.modalidad =
    rol === 'anfitrion_director' ? 'anfitrion_director' : 'anfitrion_jugador'
  copia.clasificacion = clasificacion
  const propio =
    rol === 'anfitrion_jugador'
      ? SNAPSHOT_FINAL.tu.jugador
      : rol === 'jugador'
        ? { id: 'j-maria', nombre: 'María', avatar: 'lechuza', aspecto: 'feliz' as const }
        : null
  copia.tu = {
    rol,
    jugador: propio,
    voto: null,
    puede_votar: false,
    puede_aportar: false,
    controles:
      rol === 'anfitrion_jugador' || rol === 'anfitrion_director'
        ? { ...CONTROLES_APAGADOS }
        : null,
  }
  return copia
}

function dentroDePodio(filas: HTMLElement[]): string[] {
  return filas.map((fila) => textoAccesible(fila))
}
