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
const PREGUNTA_LARGA =
  'Cuando el grupo lleva más de una hora esperando y nadie se decide por un restaurante, ¿quién suele sacar el móvil, proponer una opción concreta y ponerse en marcha aunque el resto siga dudando?'
const NOMBRE_MARIA = 'María Fernanda de Vega'
const NOMBRE_PABLO = 'Pablo Alejandro Martínez'
const NOMBRE_LAURA = 'Laura Isabela Gómez'
const NOMBRE_TARDE = 'Zoe Fernández Rivas'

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

async function crearSala(
  page: Page,
): Promise<string> {
  await page.goto('/crear')
  await expect(page.getByRole('heading', { name: 'Crea una sala' })).toBeVisible()
  await page.getByLabel('Nombre').fill('Héctor')
  await page.getByRole('radio', { name: 'Zorro' }).check()
  await page.getByRole('radio', { name: 'Sin límite' }).check()
  await page.getByRole('radio', { name: 'Mis preguntas' }).check()
  await page
    .getByLabel('Lista propia (solo propias o mezcla)')
    .fill(PREGUNTA_LARGA)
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
  fase: 'lobby' | 'ronda' = 'lobby',
): Promise<void> {
  await page.goto(`/j/${pin}`)
  await expect(page.getByLabel('PIN')).toHaveValue(pin)
  await page.getByLabel('Nombre').fill(nombre)
  await page.getByRole('radio', { name: avatar }).check()
  await page.getByRole('button', { name: 'Entrar como jugador' }).click()
  await expect(page).toHaveURL(new RegExp(`/j/${pin}$`))
  if (fase === 'lobby') {
    await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  } else {
    await expect(page.getByRole('heading', { name: 'Ronda en curso' })).toBeVisible()
  }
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

async function sinScrollHorizontal(page: Page): Promise<void> {
  const medidas = await page.evaluate(() => ({
    viewport: document.documentElement.clientWidth,
    documento: document.documentElement.scrollWidth,
    cuerpo: document.body.scrollWidth,
  }))
  expect(medidas.documento).toBeLessThanOrEqual(medidas.viewport)
  expect(medidas.cuerpo).toBeLessThanOrEqual(medidas.viewport)
}

async function comandoPorWS(
  page: Page,
  pin: string,
  comando: { nombre: string; ronda_id: string | null; datos: Record<string, unknown> },
): Promise<Record<string, unknown>> {
  return page.evaluate(
    async ({ pinSala, datosComando }) => {
      const credencial = sessionStorage.getItem(`sin-rencores:sesion:${pinSala}`)
      if (!credencial) throw new Error('No hay credencial guardada para la sala')
      const url = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/salas/${encodeURIComponent(pinSala)}/ws`
      return await new Promise<Record<string, unknown>>((resolve, reject) => {
        const ws = new WebSocket(url)
        const id = `cmd-crudo-${Date.now()}`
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
          const mensaje = JSON.parse(String(evento.data)) as Record<string, unknown>
          if (mensaje.tipo === 'snapshot' && !autenticado) {
            autenticado = true
            ws.send(
              JSON.stringify({
                tipo: 'comando',
                id,
                nombre: datosComando.nombre,
                ronda_id: datosComando.ronda_id,
                version: mensaje.revision,
                datos: datosComando.datos,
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
    },
    { pinSala: pin, datosComando: comando },
  )
}

test('papeleta móvil, privacidad del voto, TV con progreso agregado y cierre', async ({
  browser,
  baseURL,
}, testInfo) => {
  test.setTimeout(60_000)
  expect([...PREGUNTA_LARGA].length).toBeLessThanOrEqual(200)
  expect([...NOMBRE_PABLO].length).toBeLessThanOrEqual(24)

  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL)
    const contextoMaria = await abrirContexto(browser, baseURL, MOVIL)
    const contextoPablo = await abrirContexto(browser, baseURL, MOVIL)
    const contextoLaura = await abrirContexto(browser, baseURL, MOVIL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    const contextoTarde = await abrirContexto(browser, baseURL, MOVIL)
    contextos.push(
      contextoHost,
      contextoMaria,
      contextoPablo,
      contextoLaura,
      contextoTV,
      contextoTarde,
    )
    const host = await contextoHost.newPage()
    const maria = await contextoMaria.newPage()
    const pablo = await contextoPablo.newPage()
    const laura = await contextoLaura.newPage()
    const tv = await contextoTV.newPage()
    const tarde = await contextoTarde.newPage()

    const framesMaria: Array<Record<string, unknown>> = []
    maria.on('websocket', (ws) => {
      ws.on('framesent', (evento) => {
        try {
          const texto =
            typeof evento.payload === 'string'
              ? evento.payload
              : Buffer.from(evento.payload).toString('utf8')
          framesMaria.push(JSON.parse(texto) as Record<string, unknown>)
        } catch {
          // Ignorar frames que no sean JSON.
        }
      })
    })

    const snapshotsTv: Array<{
      revision: number
      fase: string
      ronda: { id: string; candidatos: Array<{ id: string; nombre: string }> } | null
      resultado: { podio: Array<{ nombre: string; porcentaje: number }> } | null
    }> = []
    tv.on('websocket', (ws) => {
      ws.on('framereceived', (evento) => {
        try {
          const texto =
            typeof evento.payload === 'string'
              ? evento.payload
              : Buffer.from(evento.payload).toString('utf8')
          const mensaje = JSON.parse(texto) as {
            tipo?: string
            revision?: number
            fase?: string
            ronda?: { id: string; candidatos: Array<{ id: string; nombre: string }> } | null
            resultado?: { podio: Array<{ nombre: string; porcentaje: number }> } | null
          }
          if (
            mensaje.tipo === 'snapshot' &&
            typeof mensaje.revision === 'number' &&
            typeof mensaje.fase === 'string'
          ) {
            snapshotsTv.push({
              revision: mensaje.revision,
              fase: mensaje.fase,
              ronda: mensaje.ronda ?? null,
              resultado: mensaje.resultado ?? null,
            })
          }
        } catch {
          // Ignorar frames que no sean JSON.
        }
      })
    })

    const pin = await crearSala(host)
    await entrarComoJugador(maria, pin, NOMBRE_MARIA, 'Gato')
    await entrarComoJugador(pablo, pin, NOMBRE_PABLO, 'Osa')
    await entrarComoJugador(laura, pin, NOMBRE_LAURA, 'Tortuga')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('4/20')).toBeVisible()
    await expect(
      host.getByRole('button', { name: 'Iniciar partida' }),
    ).toBeEnabled()

    // Turno abierto ilimitado con pregunta larga y nombres extensos.
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [host, maria, pablo, laura, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(pagina.getByText(PREGUNTA_LARGA, { exact: true })).toBeVisible()
    }

    // TV: pregunta legible completa, plazo y progreso agregado, sin controles.
    await expect(tv.getByRole('timer')).toContainText('Sin límite')
    await expect(tv.getByText('0 de 4 han votado')).toBeVisible()
    await expect(
      tv.getByRole('progressbar', { name: 'Votos recibidos' }),
    ).toHaveAttribute('aria-valuenow', '0')
    await expect(
      tv.getByRole('progressbar', { name: 'Votos recibidos' }),
    ).toHaveAttribute('aria-valuemax', '4')
    const candidatosTV = tv
      .getByRole('list', { name: 'Candidatos' })
      .getByRole('listitem')
    await expect(candidatosTV).toHaveCount(4)
    for (const nombre of ['Héctor', NOMBRE_MARIA, NOMBRE_PABLO, NOMBRE_LAURA]) {
      await expect(candidatosTV.filter({ hasText: nombre })).toBeVisible()
    }
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(tv.getByRole('link')).toHaveCount(0)
    await expect(tv.locator('input, textarea')).toHaveCount(0)
    await expect(tv.getByText('Cerrar ronda')).toHaveCount(0)
    await expect(tv.getByText('Aportar pregunta')).toHaveCount(0)
    await expect(tv.locator('[aria-pressed]')).toHaveCount(0)
    await expect(tv.getByText(/Tu voto|privado/)).toHaveCount(0)
    await sinScrollHorizontal(tv)
    await sinScrollHorizontal(host)

    // El anfitrión jugador comparte la papeleta: autovoto y estado pendiente
    // resuelto con el acuse del servidor.
    const grupoHost = host.getByRole('group', { name: 'Elige a una persona' })
    await expect(grupoHost.getByRole('button')).toHaveCount(4)
    const botonHostPropio = candidato(host, 'Héctor')
    await expect(botonHostPropio).toContainText('Tú')
    await expect(botonHostPropio).toHaveAttribute('aria-pressed', 'false')
    await expect(botonHostPropio).toBeEnabled()
    const altoBoton = await botonHostPropio.boundingBox()
    expect(altoBoton?.height ?? 0).toBeGreaterThanOrEqual(60)
    await botonHostPropio.click()
    await expect(host.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await expect(botonHostPropio).toHaveAttribute('aria-pressed', 'true')
    await expect(host.getByText('Enviando…')).toHaveCount(0)
    await expect(tv.getByText('1 de 4 han votado')).toBeVisible()
    await expect(
      tv.getByRole('progressbar', { name: 'Votos recibidos' }),
    ).toHaveAttribute('aria-valuenow', '1')
    await expect(
      host.getByRole('group', { name: 'Elige a una persona' })
        .locator('button[aria-pressed="true"]'),
    ).toHaveCount(1)
    for (const otra of [maria, pablo, laura]) {
      await expect(otra.locator('[aria-pressed="true"]')).toHaveCount(0)
      await expect(otra.getByText(/Tu voto|privado/)).toHaveCount(0)
    }
    await expect(host.getByRole('button', { name: 'Cerrar ronda' })).toBeVisible()
    await expect(maria.getByRole('button', { name: 'Cerrar ronda' })).toHaveCount(0)
    await expect(tv.locator('[aria-pressed]')).toHaveCount(0)
    await host.screenshot({
      path: testInfo.outputPath('votacion-movil.png'),
      fullPage: true,
    })

    // María vota y cambia su voto antes del último voto.
    await expect(maria.getByText('Aún no has votado.')).toBeVisible()
    await candidato(maria, NOMBRE_PABLO).click()
    await expect(
      maria.getByText(`Tu voto: ${NOMBRE_PABLO} (privado)`),
    ).toBeVisible()
    await expect(tv.getByText('2 de 4 han votado')).toBeVisible()
    await candidato(maria, NOMBRE_LAURA).click()
    await expect(
      maria.getByText(`Tu voto: ${NOMBRE_LAURA} (privado)`),
    ).toBeVisible()
    await expect(candidato(maria, NOMBRE_LAURA)).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await expect(candidato(maria, NOMBRE_PABLO)).toHaveAttribute(
      'aria-pressed',
      'false',
    )
    await expect(tv.getByText('2 de 4 han votado')).toBeVisible()
    await expect.poll(() => {
      const comandos = framesMaria.filter(
        (frame) =>
          frame.tipo === 'comando' &&
          (frame.nombre === 'votar' || frame.nombre === 'cambiar_voto'),
      )
      return comandos.map((frame) => frame.nombre)
    }).toEqual(['votar', 'cambiar_voto'])
    const comandosMaria = framesMaria.filter(
      (frame) =>
        frame.tipo === 'comando' &&
        (frame.nombre === 'votar' || frame.nombre === 'cambiar_voto'),
    )
    const primerCandidato = (
      comandosMaria[0]?.datos as { candidato_id?: string } | undefined
    )?.candidato_id
    const segundoCandidato = (
      comandosMaria[1]?.datos as { candidato_id?: string } | undefined
    )?.candidato_id
    expect(primerCandidato).toBeTruthy()
    expect(segundoCandidato).toBeTruthy()
    expect(primerCandidato).not.toBe(segundoCandidato)

    // Solo cada dispositivo votante indica su propia elección.
    await expect(host.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await expect(host.getByText(`${NOMBRE_LAURA} (privado)`)).toHaveCount(0)
    for (const otra of [pablo, laura]) {
      await expect(otra.locator('[aria-pressed="true"]')).toHaveCount(0)
      await expect(otra.getByText(/Tu voto|privado/)).toHaveCount(0)
    }
    await expect(tv.locator('[aria-pressed]')).toHaveCount(0)
    await expect(tv.getByText(/Tu voto|privado/)).toHaveCount(0)
    await tv.screenshot({
      path: testInfo.outputPath('votacion-tv.png'),
      fullPage: true,
    })

    // Alta durante la ronda: entra en la siguiente, no vota ni es candidata.
    await entrarComoJugador(tarde, pin, NOMBRE_TARDE, 'Búho', 'ronda')
    await expect(
      tarde.getByText('Entraste tarde: en esta ronda no votas; sí en la siguiente.'),
    ).toBeVisible()
    await expect(tarde.getByText(PREGUNTA_LARGA, { exact: true })).toBeVisible()
    const botonesTarde = tarde
      .getByRole('group', { name: 'Elige a una persona' })
      .getByRole('button')
    await expect(botonesTarde).toHaveCount(4)
    for (let i = 0; i < 4; i += 1) {
      await expect(botonesTarde.nth(i)).toBeDisabled()
      await expect(botonesTarde.nth(i)).toHaveAttribute('aria-pressed', 'false')
    }
    await expect(
      tarde
        .getByRole('group', { name: 'Elige a una persona' })
        .getByText(NOMBRE_TARDE),
    ).toHaveCount(0)
    await expect(tarde.getByText('Sin voto en esta ronda.')).toBeVisible()
    await expect(tv.getByText('2 de 4 han votado')).toBeVisible()
    await expect(candidatosTV).toHaveCount(4)
    await expect(tv.getByText(NOMBRE_TARDE)).toHaveCount(0)

    // Conserva el botón de sugerencia en móvil y no interrumpe la pregunta activa.
    await expect(
      tarde.getByRole('button', { name: 'Aportar pregunta' }),
    ).toBeVisible()
    await tarde.getByRole('button', { name: 'Aportar pregunta' }).click()
    const areaTarde = tarde.getByRole('textbox', { name: 'Pregunta' })
    await areaTarde.fill('¿Quién propone el plan del viernes?')
    await tarde.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(tarde.getByText('Pregunta enviada')).toBeVisible()
    await expect(areaTarde).toHaveValue('')
    await expect(tv.getByText(PREGUNTA_LARGA, { exact: true })).toBeVisible()
    await expect(host.getByText(PREGUNTA_LARGA, { exact: true })).toBeVisible()
    await expect(host.getByText('¿Quién propone el plan del viernes?')).toHaveCount(0)
    await expect(tv.getByText('¿Quién propone el plan del viernes?')).toHaveCount(0)

    const ultimoTurno = [...snapshotsTv]
      .reverse()
      .find((snapshot) => snapshot.fase === 'turno_abierto' && snapshot.ronda)
    if (!ultimoTurno?.ronda) throw new Error('TV no recibió la ronda activa')
    const rondaId = ultimoTurno.ronda.id
    const candidatoLaura = ultimoTurno.ronda.candidatos.find(
      (candidatoActual) => candidatoActual.nombre === NOMBRE_LAURA,
    )
    if (!candidatoLaura) throw new Error('Falta la candidata Laura en la ronda')

    // Un voto de la persona que llegó tarde se rechaza en el servidor.
    const rechazoEntradaTarde = await comandoPorWS(tarde, pin, {
      nombre: 'votar',
      ronda_id: rondaId,
      datos: { candidato_id: candidatoLaura.id },
    })
    expect(rechazoEntradaTarde.tipo).toBe('error')
    expect(rechazoEntradaTarde.codigo).toBe('jugador_no_elegible')
    expect(String(rechazoEntradaTarde.mensaje).trim().length).toBeGreaterThan(0)

    // Laura vota a Héctor; ya hay tres votos emitidos de los cuatro elegibles.
    await candidato(laura, 'Héctor').click()
    await expect(laura.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await expect(tv.getByText('3 de 4 han votado')).toBeVisible()
    await expect(pablo.locator('[aria-pressed="true"]')).toHaveCount(0)

    // Cierre simultáneo con el último voto de Pablo. Los dos clics llevan tope:
    // si el voto cierra la ronda antes de que salga el clic del anfitrión, su
    // botón desaparece y, sin tope, el clic esperaría hasta agotar los 60 s de
    // la prueba en vez de dejar que la comprobación del resultado decida.
    const botonCierre = host.getByRole('button', { name: 'Cerrar ronda' })
    const botonVotoPablo = candidato(pablo, NOMBRE_LAURA)
    const resultadosClic = await Promise.allSettled([
      botonCierre.click({ timeout: 3000 }),
      botonVotoPablo.click({ timeout: 3000 }),
    ])
    expect(resultadosClic).toHaveLength(2)

    for (const pagina of [host, maria, pablo, laura, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    await expect.poll(
      () => snapshotsTv.filter((snapshot) => snapshot.fase === 'resultado').length,
    ).toBe(1)
    const resultadoFinal = snapshotsTv.find(
      (snapshot) => snapshot.fase === 'resultado',
    )
    expect(resultadoFinal?.resultado).toBeTruthy()
    const filasPodio = tv
      .getByRole('list', { name: 'Podio' })
      .getByRole('listitem')
    await expect(filasPodio).toHaveCount(2)
    await expect(filasPodio.nth(0)).toContainText('Héctor')
    await expect(filasPodio.nth(1)).toContainText(NOMBRE_LAURA)
    const textoPodio = (await filasPodio.allTextContents()).join(' | ')
    expect(textoPodio).not.toContain(NOMBRE_MARIA)
    expect(textoPodio).not.toContain(NOMBRE_PABLO)
    expect(textoPodio).not.toContain(NOMBRE_TARDE)
    const porcentajes = [...textoPodio.matchAll(/(\d+)\s*%/g)].map((m) =>
      Number(m[1]),
    )
    expect(porcentajes).toHaveLength(2)
    expect(
      (porcentajes[0] === 50 && porcentajes[1] === 50) ||
        (porcentajes[0] === 67 && porcentajes[1] === 33),
    ).toBe(true)
    await expect(tv.getByText(/Tu voto|privado/)).toHaveCount(0)
    await expect(tv.getByRole('button')).toHaveCount(0)

    // Intento tardío tras el cierre: rechazado sin reabrir ni cambiar el resultado.
    const rechazoTrasCierre = await comandoPorWS(pablo, pin, {
      nombre: 'votar',
      ronda_id: rondaId,
      datos: { candidato_id: candidatoLaura.id },
    })
    expect(rechazoTrasCierre.tipo).toBe('error')
    expect(rechazoTrasCierre.codigo).toBe('fase_invalida')
    expect(String(rechazoTrasCierre.mensaje).trim().length).toBeGreaterThan(0)
    await expect(
      pablo.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()
    const resultados = snapshotsTv.filter(
      (snapshot) => snapshot.fase === 'resultado',
    )
    expect(resultados.length).toBeGreaterThanOrEqual(1)
    for (const resultado of resultados) {
      expect(resultado.resultado?.podio).toEqual(resultadoFinal?.resultado?.podio)
    }
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
