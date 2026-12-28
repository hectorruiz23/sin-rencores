import {
  expect,
  test,
  type Browser,
  type BrowserContext,
  type Page,
} from '@playwright/test'

const MOVIL = { width: 360, height: 800 }
const TELEVISION = { width: 1920, height: 1080 }
const URL_BASE_POR_DEFECTO = 'http://127.0.0.1:4173'
const PREGUNTA_UNO = '¿Quién organiza el plan del viernes?'
const PREGUNTA_DOS = '¿Quién paga la cuenta?'

function extraerPin(url: string): string {
  const coincidencia = /\/j\/([A-Z0-9]{6})$/.exec(new URL(url).pathname)
  if (!coincidencia?.[1]) {
    throw new Error(`La URL no contiene un PIN de sala: ${url}`)
  }
  return coincidencia[1]
}

function escaparRegex(texto: string): string {
  return texto.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

async function abrirContexto(
  browser: Browser,
  baseURL: string | undefined,
  viewport = MOVIL,
): Promise<BrowserContext> {
  return browser.newContext({
    baseURL: baseURL ?? URL_BASE_POR_DEFECTO,
    viewport,
  })
}

interface OpcionesSala {
  nombre?: string
  temporizador?: 'Sin límite' | '15 s' | '30 s' | '45 s' | '60 s'
  preguntas?: string
  director?: boolean
}

async function crearSala(page: Page, opciones: OpcionesSala = {}): Promise<string> {
  const {
    nombre = 'Héctor',
    temporizador = 'Sin límite',
    preguntas = PREGUNTA_UNO,
    director = false,
  } = opciones
  await page.goto('/crear')
  await expect(page.getByRole('heading', { name: 'Crea una sala' })).toBeVisible()
  if (director) {
    await page.getByRole('radio', { name: 'Solo dirijo' }).check()
  } else {
    await page.getByLabel('Nombre').fill(nombre)
    await page.getByRole('radio', { name: 'Zorro' }).check()
  }
  await page.getByRole('radio', { name: temporizador, exact: true }).check()
  await page.getByRole('radio', { name: 'Mis preguntas' }).check()
  await page
    .getByLabel('Lista propia (solo propias o mezcla)')
    .fill(preguntas)
  await page.getByRole('button', { name: 'Crear sala' }).click()
  await expect(page).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  return extraerPin(page.url())
}

async function entrarComoJugador(
  page: Page,
  pin: string,
  nombre: string,
  avatar: string,
): Promise<void> {
  await page.goto(`/j/${pin}`)
  await expect(page.getByLabel('PIN')).toHaveValue(pin)
  await page.getByLabel('Nombre').fill(nombre)
  await page.getByRole('radio', { name: avatar }).check()
  await page.getByRole('button', { name: 'Entrar como jugador' }).click()
  await expect(page).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
}

async function entrarComoTv(page: Page, pin: string): Promise<void> {
  await page.goto('/tv')
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Entrar como TV' }).click()
  await expect(page).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
}

function candidato(page: Page, nombre: string) {
  return page
    .getByRole('group', { name: 'Elige a una persona' })
    .getByRole('button', { name: new RegExp(escaparRegex(nombre)) })
}

function segundosDeTimer(texto: string): number {
  const coincidencia = /(\d{2}):(\d{2})/.exec(texto)
  if (!coincidencia) {
    throw new Error(`El temporizador no muestra un tiempo válido: ${texto}`)
  }
  return Number(coincidencia[1]) * 60 + Number(coincidencia[2])
}

async function segundosTimer(page: Page): Promise<number> {
  return segundosDeTimer((await page.getByRole('timer').textContent()) ?? '')
}

function registrarFasesTv(tv: Page): string[] {
  const fases: string[] = []
  tv.on('websocket', (ws) => {
    ws.on('framereceived', (evento) => {
      try {
        const texto =
          typeof evento.payload === 'string'
            ? evento.payload
            : Buffer.from(evento.payload).toString('utf8')
        const mensaje = JSON.parse(texto) as {
          tipo?: string
          fase?: string
        }
        if (
          mensaje.tipo === 'snapshot' &&
          typeof mensaje.fase === 'string'
        ) {
          fases.push(mensaje.fase)
        }
      } catch {
        // Ignorar frames que no sean JSON.
      }
    })
  })
  return fases
}

function registrarComandos(page: Page): string[] {
  const comandos: string[] = []
  page.on('websocket', (ws) => {
    ws.on('framesent', (evento) => {
      try {
        const texto =
          typeof evento.payload === 'string'
            ? evento.payload
            : Buffer.from(evento.payload).toString('utf8')
        const mensaje = JSON.parse(texto) as {
          tipo?: string
          nombre?: string
        }
        if (mensaje.tipo === 'comando' && typeof mensaje.nombre === 'string') {
          comandos.push(mensaje.nombre)
        }
      } catch {
        // Ignorar frames que no sean JSON.
      }
    })
  })
  return comandos
}

async function intentarVotoPorWS(
  page: Page,
  pin: string,
): Promise<Record<string, unknown>> {
  return page.evaluate(async ({ pinSala }) => {
    const credencial = sessionStorage.getItem(`sin-rencores:sesion:${pinSala}`)
    if (!credencial) throw new Error('No hay credencial guardada para la sala')
    const url = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/salas/${encodeURIComponent(pinSala)}/ws`
    return await new Promise<Record<string, unknown>>((resolve, reject) => {
      const ws = new WebSocket(url)
      const id = `cmd-voto-crudo-${Date.now()}`
      let autenticado = false
      const temporizador = setTimeout(() => {
        ws.close()
        reject(new Error('Tiempo agotado esperando el rechazo del servidor'))
      }, 6000)
      ws.onerror = () => {
        clearTimeout(temporizador)
        reject(new Error('Error al abrir el WebSocket'))
      }
      ws.onopen = () => {
        ws.send(JSON.stringify({ tipo: 'autenticar', credencial }))
      }
      ws.onmessage = (evento) => {
        const mensaje = JSON.parse(String(evento.data)) as {
          tipo?: string
          revision?: number
          ronda?: { id?: string; candidatos?: Array<{ id?: string }> }
          [clave: string]: unknown
        }
        if (mensaje.tipo === 'snapshot' && !autenticado) {
          autenticado = true
          const ronda = mensaje.ronda
          const primerCandidato = ronda?.candidatos?.[0]
          if (!ronda?.id || !primerCandidato?.id) {
            clearTimeout(temporizador)
            ws.close()
            reject(new Error('No hay una ronda activa para intentar votar'))
            return
          }
          ws.send(
            JSON.stringify({
              tipo: 'comando',
              id,
              nombre: 'votar',
              ronda_id: ronda.id,
              version: mensaje.revision,
              datos: { candidato_id: primerCandidato.id },
            }),
          )
          return
        }
        if (mensaje.tipo === 'error') {
          clearTimeout(temporizador)
          ws.close()
          resolve(mensaje)
        }
      }
    })
  }, { pinSala: pin })
}

test('pausa congela reloj y votos, recarga del host, reanudación y reintento tras corte', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(60_000)
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL)
    const contextoMaria = await abrirContexto(browser, baseURL)
    const contextoPablo = await abrirContexto(browser, baseURL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(contextoHost, contextoMaria, contextoPablo, contextoTV)
    await contextoMaria.addInitScript(() => {
      const Nativo = window.WebSocket
      const almacen = window as unknown as { __sockets?: WebSocket[] }
      almacen.__sockets = []
      window.WebSocket = class extends Nativo {
        constructor(url: string | URL, protocols?: string | string[]) {
          super(url, protocols)
          almacen.__sockets?.push(this)
        }
      } as typeof WebSocket
    })
    const host = await contextoHost.newPage()
    const maria = await contextoMaria.newPage()
    const pablo = await contextoPablo.newPage()
    const tv = await contextoTV.newPage()

    const pin = await crearSala(host, {
      temporizador: '60 s',
      preguntas: PREGUNTA_UNO,
    })
    await entrarComoJugador(maria, pin, 'María', 'Gato')
    await entrarComoJugador(pablo, pin, 'Pablo', 'Osa')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('3/20')).toBeVisible()
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [host, maria, pablo, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
    }
    await expect(
      host.getByText(PREGUNTA_UNO, { exact: true }),
    ).toBeVisible()

    await candidato(host, 'María').click()
    await expect(host.getByText('Tu voto: María (privado)')).toBeVisible()
    await candidato(maria, 'Héctor').click()
    await expect(maria.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await expect(tv.getByText('2 de 3 han votado')).toBeVisible()
    await expect.poll(() => segundosTimer(host)).toBeLessThan(60)

    // Pausa manual: el reloj se congela y los votos se conservan.
    await host.getByRole('button', { name: 'Pausar' }).click()
    for (const pagina of [host, maria, pablo, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Partida en pausa' }),
      ).toBeVisible()
    }
    await expect(host.getByRole('button', { name: 'Reanudar' })).toBeVisible()
    await expect(host.getByRole('button', { name: 'Pausar' })).toHaveCount(0)
    await expect(
      host.getByRole('button', { name: 'Cerrar ronda' }),
    ).toHaveCount(0)
    await expect(maria.getByRole('button', { name: 'Reanudar' })).toHaveCount(0)
    await expect(
      maria.getByRole('button', { name: 'Pausar' }),
    ).toHaveCount(0)
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(host.getByText('Tu voto guardado: María (privado)')).toBeVisible()
    await expect(maria.getByText('Tu voto guardado: Héctor (privado)')).toBeVisible()
    await expect(tv.getByText('2 de 3 han votado')).toBeVisible()
    const grupoHost = host.getByRole('group', { name: 'Elige a una persona' })
    for (let i = 0; i < 3; i += 1) {
      await expect(grupoHost.getByRole('button').nth(i)).toBeDisabled()
    }
    const congelado = await segundosTimer(host)
    expect(congelado).toBeGreaterThan(0)
    expect(await segundosTimer(tv)).toBe(congelado)
    await host.waitForTimeout(1300)
    expect(await segundosTimer(host)).toBe(congelado)
    expect(await segundosTimer(tv)).toBe(congelado)
    await expect(tv.getByText('2 de 3 han votado')).toBeVisible()

    // Recarga del host en pausa: conserva rol, voto y tiempo congelado.
    await host.reload()
    await expect(
      host.getByRole('heading', { name: 'Partida en pausa' }),
    ).toBeVisible()
    await expect(host.getByText('Jugando como Héctor')).toBeVisible()
    await expect(host.getByRole('button', { name: 'Reanudar' })).toBeVisible()
    await expect(host.getByText('Tu voto guardado: María (privado)')).toBeVisible()
    expect(await segundosTimer(host)).toBe(congelado)

    // Corte de la conexión de una invitada: banner con reintento explícito
    // que recupera la misma pausa y el mismo voto.
    await maria.evaluate(() => {
      const almacen = window as unknown as { __sockets?: WebSocket[] }
      for (const socket of almacen.__sockets ?? []) socket.close()
    })
    await expect(maria.getByText('Sin conexión. Reconectando…')).toBeVisible()
    await expect(
      maria.getByRole('button', { name: 'Reintentar ahora' }),
    ).toBeVisible()
    // Evita que el reintento automático gane la carrera al clic explícito.
    await maria.getByRole('button', { name: 'Reintentar ahora' }).click()
    await expect(
      maria.getByRole('heading', { name: 'Partida en pausa' }),
    ).toBeVisible()
    await expect(maria.getByText('Sin conexión. Reconectando…')).toHaveCount(0)
    await expect(maria.getByText('Tu voto guardado: Héctor (privado)')).toBeVisible()

    // Reanudación manual: retoma el mismo restante, sin reiniciar el plazo,
    // y conserva votos y progreso agregado.
    await host.getByRole('button', { name: 'Reanudar' }).click()
    for (const pagina of [host, maria, pablo, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
    }
    const reanudado = await segundosTimer(host)
    expect(reanudado).toBeGreaterThan(0)
    expect(reanudado).toBeLessThanOrEqual(congelado)
    expect(congelado - reanudado).toBeLessThanOrEqual(1)
    expect(reanudado).toBeLessThan(60)
    await expect(tv.getByText('2 de 3 han votado')).toBeVisible()
    await expect(host.getByText('Tu voto: María (privado)')).toBeVisible()
    await expect(maria.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await expect(host.getByRole('button', { name: 'Pausar' })).toBeVisible()
    await expect(tv.getByRole('button')).toHaveCount(0)
    await host.waitForTimeout(1200)
    expect(await segundosTimer(host)).toBeLessThan(reanudado)
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})

test('salto con confirmación sin puntos, cola agotada, aporte, siguiente y cancelación final', async ({
  browser,
  baseURL,
}, testInfo) => {
  test.setTimeout(60_000)
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL)
    const contextoAna = await abrirContexto(browser, baseURL)
    const contextoBruno = await abrirContexto(browser, baseURL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(contextoHost, contextoAna, contextoBruno, contextoTV)
    const host = await contextoHost.newPage()
    const ana = await contextoAna.newPage()
    const bruno = await contextoBruno.newPage()
    const tv = await contextoTV.newPage()
    const fasesTv = registrarFasesTv(tv)
    const comandosHost = registrarComandos(host)

    const pin = await crearSala(host, {
      temporizador: 'Sin límite',
      preguntas: PREGUNTA_UNO,
    })
    await entrarComoJugador(ana, pin, 'Ana', 'Gato')
    await entrarComoJugador(bruno, pin, 'Bruno', 'Osa')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('3/20')).toBeVisible()
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [host, ana, bruno, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
    }

    await expect(host.getByRole('button', { name: 'Pausar' })).toBeVisible()
    await expect(
      host.getByRole('group', { name: 'Elige a una persona' }),
    ).toBeVisible()
    await host.screenshot({
      path: testInfo.outputPath('direccion-movil.png'),
      fullPage: true,
    })

    // La invitada no accede a los mandos de dirección.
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
      await expect(
        ana.getByRole('button', { name: nombre, exact: true }),
      ).toHaveCount(0)
    }
    await expect(ana.getByRole('button', { name: 'Aportar pregunta' })).toBeVisible()
    await expect(tv.getByRole('button')).toHaveCount(0)

    // Un voto en la ronda que se va a saltar no debe repartir puntos.
    await candidato(ana, 'Héctor').click()
    await expect(ana.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await expect(tv.getByText('1 de 3 han votado')).toBeVisible()

    // Cancelar el diálogo de salto no envía nada ni altera la ronda o el voto.
    await host.getByRole('button', { name: 'Más opciones' }).click()
    await host.getByRole('button', { name: 'Saltar pregunta' }).click()
    const dialogoSalto = host.getByRole('dialog', {
      name: '¿Saltar esta pregunta?',
    })
    await expect(dialogoSalto).toContainText(
      'La ronda actual se descartará sin puntos ni podio y la pregunta no volverá a la cola.',
    )
    await dialogoSalto.getByRole('button', { name: 'Cancelar' }).click()
    await expect(dialogoSalto).toHaveCount(0)
    await expect(
      host.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(host.getByText(PREGUNTA_UNO, { exact: true })).toBeVisible()
    await expect(ana.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    expect(comandosHost).not.toContain('saltar_pregunta')

    // Confirmar el salto: consume la única pregunta, entra en espera y no
    // muestra podio, resultados ni puntos.
    await host.getByRole('button', { name: 'Más opciones' }).click()
    await host.getByRole('button', { name: 'Saltar pregunta' }).click()
    const dialogoSalto2 = host.getByRole('dialog', {
      name: '¿Saltar esta pregunta?',
    })
    await dialogoSalto2
      .getByRole('button', { name: 'Saltar pregunta' })
      .click()
    for (const pagina of [host, ana, bruno, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Esperando la siguiente pregunta' }),
      ).toBeVisible()
    }
    await expect.poll(() => comandosHost.filter((c) => c === 'saltar_pregunta')).toHaveLength(1)
    expect(fasesTv).not.toContain('resultado')
    expect(fasesTv).toContain('espera_pregunta')
    for (const pagina of [host, tv]) {
      await expect(pagina.getByText('Podio', { exact: true })).toHaveCount(0)
      await expect(pagina.getByText('Resultado de la ronda')).toHaveCount(0)
      await expect(pagina.getByText(/aciertos/i)).toHaveCount(0)
    }
    await expect(tv.getByText('La partida continuará cuando el anfitrión lo indique.')).toBeVisible()
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(host.getByText(/Para continuar hacen falta al menos 3 jugadores activos y una pregunta disponible/)).toBeVisible()
    await expect(host.getByRole('button', { name: 'Siguiente' })).toHaveCount(0)
    await expect(
      host.getByRole('button', { name: 'Finalizar', exact: true }),
    ).toBeVisible()

    // La invitada aporta una pregunta; no abre ronda por sí sola y habilita
    // «Siguiente» solo en el anfitrión.
    await ana.getByRole('button', { name: 'Aportar pregunta' }).click()
    await ana.getByRole('textbox', { name: 'Pregunta' }).fill(PREGUNTA_DOS)
    await ana.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(ana.getByText('Pregunta enviada')).toBeVisible()
    await expect(
      host.getByRole('button', { name: 'Siguiente' }),
    ).toBeVisible()
    await expect(
      host.getByRole('heading', { name: 'Esperando la siguiente pregunta' }),
    ).toBeVisible()
    await expect(tv.getByText(PREGUNTA_DOS)).toHaveCount(0)
    await expect(host.getByText(/Pulsa «Siguiente» para continuar/)).toBeVisible()
    await expect(
      ana.getByRole('button', { name: 'Siguiente' }),
    ).toHaveCount(0)

    // Continuar abre la siguiente ronda con la pregunta aportada y sin votos
    // heredados del salto.
    await host.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of [host, ana, bruno, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(pagina.getByText(PREGUNTA_DOS, { exact: true })).toBeVisible()
    }
    await expect(ana.getByText('Aún no has votado.')).toBeVisible()
    await expect(tv.getByText('0 de 3 han votado')).toBeVisible()
    expect(fasesTv).not.toContain('resultado')

    // Cancelar el diálogo final no envía `finalizar` ni cambia la ronda.
    await host.getByRole('button', { name: 'Más opciones' }).click()
    await host.getByRole('button', { name: 'Finalizar partida' }).click()
    const dialogoFinal = host.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    await expect(dialogoFinal).toContainText(
      'La ronda actual se descartará sin puntos ni podio',
    )
    await dialogoFinal.getByRole('button', { name: 'Cancelar' }).click()
    await expect(dialogoFinal).toHaveCount(0)
    await expect(
      host.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(host.getByText(PREGUNTA_DOS, { exact: true })).toBeVisible()
    expect(comandosHost).not.toContain('finalizar')

    // Confirmar el final muestra la clasificación; la ronda saltada y la
    // descartada dejan a todos con 0 aciertos y la TV sigue sin mandos.
    await host.getByRole('button', { name: 'Más opciones' }).click()
    await host.getByRole('button', { name: 'Finalizar partida' }).click()
    const dialogoFinal2 = host.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    await dialogoFinal2
      .getByRole('button', { name: 'Finalizar partida' })
      .click()
    for (const pagina of [host, ana, bruno, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Partida finalizada' }),
      ).toBeVisible()
    }
    const filasHost = host
      .getByRole('list', { name: 'Clasificación final' })
      .getByRole('listitem')
    await expect(filasHost).toHaveCount(3)
    for (let i = 0; i < 3; i += 1) {
      await expect(filasHost.nth(i)).toContainText('0 aciertos')
    }
    const filasTv = tv
      .getByRole('list', { name: 'Clasificación final' })
      .getByRole('listitem')
    await expect(filasTv).toHaveCount(3)
    await expect(tv.getByRole('button')).toHaveCount(0)
    expect(fasesTv).not.toContain('resultado')
    expect(fasesTv).toContain('finalizado')
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})

test('el anfitrión director no vota y la TV sigue el estado sin dirigir', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(60_000)
  const contextos: BrowserContext[] = []
  try {
    const contextoDirector = await abrirContexto(browser, baseURL)
    const contextoAna = await abrirContexto(browser, baseURL)
    const contextoBruno = await abrirContexto(browser, baseURL)
    const contextoCarla = await abrirContexto(browser, baseURL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(
      contextoDirector,
      contextoAna,
      contextoBruno,
      contextoCarla,
      contextoTV,
    )
    const director = await contextoDirector.newPage()
    const ana = await contextoAna.newPage()
    const bruno = await contextoBruno.newPage()
    const carla = await contextoCarla.newPage()
    const tv = await contextoTV.newPage()
    const fasesTv = registrarFasesTv(tv)

    const pin = await crearSala(director, {
      director: true,
      temporizador: 'Sin límite',
      preguntas: PREGUNTA_UNO,
    })
    await entrarComoJugador(ana, pin, 'Ana', 'Gato')
    await entrarComoJugador(bruno, pin, 'Bruno', 'Osa')
    await entrarComoJugador(carla, pin, 'Carla', 'Tortuga')
    await entrarComoTv(tv, pin)
    await expect(director.getByText('3/20')).toBeVisible()
    await expect(
      director.getByRole('button', { name: 'Iniciar partida' }),
    ).toBeEnabled()
    await director.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [director, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
    }

    // El director ve candidatos pasivos y controles, pero no papeleta ni voto.
    await expect(
      director.getByRole('button', { name: 'Pausar' }),
    ).toBeVisible()
    await expect(
      director.getByRole('button', { name: 'Cerrar ronda' }),
    ).toBeVisible()
    await expect(
      director.getByRole('group', { name: 'Elige a una persona' }),
    ).toHaveCount(0)
    await expect(
      director.getByRole('list', { name: 'Candidatos' }).getByRole('listitem'),
    ).toHaveCount(3)
    await expect(director.getByText('Jugando como')).toHaveCount(0)
    await expect(director.getByText(/Tu voto/)).toHaveCount(0)
    await expect(director.getByText('Aún no has votado.')).toHaveCount(0)
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(tv.getByText('0 de 3 han votado')).toBeVisible()

    // Un invitado vota; director y TV ven el mismo progreso agregado.
    await candidato(ana, 'Bruno').click()
    await expect(ana.getByText('Tu voto: Bruno (privado)')).toBeVisible()
    await expect(director.getByText('1 de 3 han votado')).toBeVisible()
    await expect(tv.getByText('1 de 3 han votado')).toBeVisible()

    // El servidor rechaza el intento de voto del anfitrión director.
    const rechazo = await intentarVotoPorWS(director, pin)
    expect(rechazo.tipo).toBe('error')
    expect(rechazo.codigo).toBe('permiso_denegado')
    expect(String(rechazo.mensaje).trim().length).toBeGreaterThan(0)
    expect(fasesTv).not.toContain('resultado')
    await expect(tv.getByRole('button')).toHaveCount(0)
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})

test('avisa del caducado de una sesión guardada y limpia la credencial local', async ({
  browser,
  baseURL,
}) => {
  const contexto = await abrirContexto(browser, baseURL)
  try {
    await contexto.addInitScript(() => {
      sessionStorage.setItem(
        'sin-rencores:sesion:ZZZZZZ',
        `sr_${'Z'.repeat(43)}`,
      )
    })
    const page = await contexto.newPage()
    await page.goto('/j/ZZZZZZ')
    const aviso = page.getByRole('alert')
    await expect(aviso).toContainText('La sala no existe o ha caducado')
    await expect(aviso).toContainText('La sala no existe o ha expirado.')
    await expect(page.getByRole('link', { name: 'Volver al inicio' })).toBeVisible()
    const credencial = await page.evaluate(() =>
      sessionStorage.getItem('sin-rencores:sesion:ZZZZZZ'),
    )
    expect(credencial).toBeNull()
  } finally {
    await contexto.close()
  }
})
