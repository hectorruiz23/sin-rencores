import {
  expect,
  test,
  type Browser,
  type BrowserContext,
  type Locator,
  type Page,
} from '@playwright/test'
import jsQR from 'jsqr'
import { PNG } from 'pngjs'

const MOVIL = { width: 360, height: 800 }
const TELEVISION = { width: 1920, height: 1080 }
const URL_BASE_POR_DEFECTO = 'http://127.0.0.1:4173'

function extraerPin(url: string): string {
  const coincidencia = /\/j\/([A-Z0-9]{6})$/.exec(new URL(url).pathname)
  if (!coincidencia?.[1]) {
    throw new Error(`La URL no contiene un PIN de sala: ${url}`)
  }
  return coincidencia[1]
}

async function abrirContexto(
  browser: Browser,
  baseURL: string | undefined,
  viewport = MOVIL,
  permisos: string[] = [],
): Promise<BrowserContext> {
  return browser.newContext({
    baseURL: baseURL ?? URL_BASE_POR_DEFECTO,
    viewport,
    permissions: permisos,
  })
}

async function crearSalaAnfitrion(page: Page, nombre: string): Promise<string> {
  await page.goto('/crear')
  await expect(page.getByRole('heading', { name: 'Crea una sala' })).toBeVisible()
  await page.getByLabel('Nombre').fill(nombre)
  await page.getByRole('radio', { name: 'Zorro' }).check()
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

async function decodificarQrDe(locator: Locator): Promise<string> {
  const buffer = await locator.screenshot()
  const png = PNG.sync.read(buffer)
  const resultado = jsQR(
    new Uint8ClampedArray(png.data),
    png.width,
    png.height,
  )
  if (!resultado) {
    throw new Error('No se pudo decodificar el QR de la captura')
  }
  return resultado.data
}

test('lobby sincroniza altas y bajas, invita con QR local y deja la TV sin controles', async ({
  browser,
  baseURL,
}, testInfo) => {
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL, [
      'clipboard-read',
      'clipboard-write',
    ])
    contextos.push(contextoHost)
    const host = await contextoHost.newPage()
    const pin = await crearSalaAnfitrion(host, 'Héctor')

    // El QR es local y codifica la URL pública absoluta con origen y ruta /j/{pin},
    // sin credenciales, query ni hash.
    const qr = host.locator('svg.codigo-qr')
    await expect(qr).toBeVisible()
    const textoQr = await decodificarQrDe(qr)
    const urlQr = new URL(textoQr)
    const origenEsperado = new URL(baseURL ?? URL_BASE_POR_DEFECTO).origin
    expect(urlQr.origin).toBe(origenEsperado)
    expect(urlQr.pathname).toBe(`/j/${pin}`)
    expect(urlQr.search).toBe('')
    expect(urlQr.hash).toBe('')
    expect(textoQr).not.toContain('sr_')

    await expect(host.locator('.sala-pin__valor')).toHaveText(pin)
    await expect(host.getByText(`/j/${pin}`, { exact: true })).toBeVisible()
    expect(host.getByText('Escanea para jugar o entra por PIN.')).toHaveCount(0)

    // Copiar el enlace copia la ruta pública y no concede privilegios de host.
    await host.getByRole('button', { name: 'Copiar enlace' }).click()
    await expect(host.getByText('Enlace copiado')).toBeVisible()
    const enlaceCopiado = await host.evaluate(() =>
      navigator.clipboard.readText(),
    )
    expect(enlaceCopiado).toBe(`/j/${pin}`)
    expect(enlaceCopiado).not.toContain('sr_')

    // Primer invitado: entra desde el enlace copiado y aparece en vivo.
    const contextoAna = await abrirContexto(browser, baseURL)
    contextos.push(contextoAna)
    const ana = await contextoAna.newPage()
    await ana.goto(enlaceCopiado)
    await expect(ana).toHaveURL(new RegExp(`/j/${pin}$`))
    await expect(ana.getByLabel('PIN')).toHaveValue(pin)
    await ana.getByLabel('Nombre').fill('Ana')
    await ana.getByRole('radio', { name: 'Gato' }).check()
    await ana.getByRole('button', { name: 'Entrar como jugador' }).click()
    await expect(ana).toHaveURL(new RegExp(`/j/${pin}$`))
    await expect(ana.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()

    const listaHost = host.getByRole('list', { name: 'Participantes' })
    await expect(listaHost.getByText('Ana', { exact: true })).toBeVisible()
    await expect(host.getByText('2/20')).toBeVisible()
    await expect(
      host.getByText('Se necesitan al menos 3 jugadores para iniciar.'),
    ).toBeVisible()
    await expect(
      host.getByRole('button', { name: 'Iniciar partida' }),
    ).toHaveCount(0)
    // Ana no hereda controles de anfitrión ni aparece marcada como anfitriona.
    await expect(
      ana.getByRole('button', { name: 'Iniciar partida' }),
    ).toHaveCount(0)
    await expect(ana.getByText('Esperando a que empiece la partida.')).toBeVisible()
    const filaAna = ana
      .getByRole('list', { name: 'Participantes' })
      .getByRole('listitem')
      .filter({ hasText: 'Ana' })
    await expect(filaAna).not.toContainText('Anfitrión')

    // Segundo invitado: con tres jugadores se habilita el inicio exclusivo del host.
    const contextoBruno = await abrirContexto(browser, baseURL)
    contextos.push(contextoBruno)
    const bruno = await contextoBruno.newPage()
    await entrarComoJugador(bruno, pin, 'Bruno', 'Búho')
    await expect(listaHost.getByText('Bruno', { exact: true })).toBeVisible()
    await expect(host.getByText('3/20')).toBeVisible()
    const botonIniciar = host.getByRole('button', { name: 'Iniciar partida' })
    await expect(botonIniciar).toBeVisible()
    await expect(botonIniciar).toBeEnabled()
    await expect(
      ana.getByRole('button', { name: 'Iniciar partida' }),
    ).toHaveCount(0)

    // Dos observadores de TV a distancia: no ocupan plaza, no tienen controles,
    // voto, aportes ni inputs, y muestran PIN, enlace y QR.
    const contextoTv1 = await abrirContexto(browser, baseURL, TELEVISION)
    const contextoTv2 = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(contextoTv1, contextoTv2)
    const tv1 = await contextoTv1.newPage()
    const tv2 = await contextoTv2.newPage()
    await entrarComoTv(tv1, pin)
    await entrarComoTv(tv2, pin)
    for (const tv of [tv1, tv2]) {
      await expect(tv.locator('.sala-pin__valor')).toHaveText(pin)
      await expect(tv.getByText(`/j/${pin}`, { exact: true })).toBeVisible()
      await expect(tv.locator('svg.codigo-qr')).toBeVisible()
      await expect(tv.getByText('Escanea para jugar o entra por PIN.')).toBeVisible()
      await expect(
        tv.getByRole('list', { name: 'Participantes' }).getByRole('listitem'),
      ).toHaveCount(3)
      await expect(tv.getByRole('button')).toHaveCount(0)
      await expect(tv.getByRole('link')).toHaveCount(0)
      await expect(tv.locator('input')).toHaveCount(0)
      await expect(tv.locator('textarea')).toHaveCount(0)
      await expect(tv.getByText('Iniciar partida')).toHaveCount(0)
      await expect(tv.getByText('Aportar pregunta')).toHaveCount(0)
    }
    await expect(host.getByText('3/20')).toBeVisible()
    await expect(botonIniciar).toBeEnabled()

    for (const pagina of [host, tv1]) {
      const medidas = await pagina.evaluate(() => ({
        viewport: document.documentElement.clientWidth,
        documento: document.documentElement.scrollWidth,
        cuerpo: document.body.scrollWidth,
      }))
      expect(medidas.documento).toBeLessThanOrEqual(medidas.viewport)
      expect(medidas.cuerpo).toBeLessThanOrEqual(medidas.viewport)
    }
    await tv2.setViewportSize({ width: 1280, height: 720 })
    const lineas = await tv2.locator('.lista__nombre').first().evaluate((elemento) =>
      elemento.getBoundingClientRect().height / parseFloat(getComputedStyle(elemento).lineHeight),
    )
    expect(lineas).toBeLessThan(1.1)

    await host.screenshot({
      path: testInfo.outputPath('lobby-movil.png'),
      fullPage: true,
    })
    await tv1.screenshot({
      path: testInfo.outputPath('lobby-tv.png'),
      fullPage: true,
    })

    // Baja en vivo: Bruno cierra la pestaña y el host pierde el inicio al bajar
    // a dos jugadores activos; la identidad de Bruno se conserva en el lobby.
    await bruno.goto('about:blank')
    await expect(botonIniciar).toHaveCount(0)
    await expect(
      host.getByText('Se necesitan al menos 3 jugadores para iniciar.'),
    ).toBeVisible()
    await expect(host.getByText('3/20')).toBeVisible()

    // Reconexión en vivo con la credencial guardada: vuelve a haber tres
    // activos sin duplicar jugador y el host recupera el botón de inicio.
    await bruno.goto(`/j/${pin}`)
    await expect(
      bruno.getByRole('heading', { name: 'Sala de espera' }),
    ).toBeVisible()
    await expect(bruno.getByText('Jugando como Bruno')).toBeVisible()
    await expect(botonIniciar).toBeVisible()
    await expect(botonIniciar).toBeEnabled()
    await expect(host.getByText('3/20')).toBeVisible()
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})

test('envío vacío y válido de preguntas anónimas no interrumpe la pregunta activa', async ({
  browser,
  baseURL,
}) => {
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL)
    const contextoAna = await abrirContexto(browser, baseURL)
    const contextoBruno = await abrirContexto(browser, baseURL)
    contextos.push(contextoHost, contextoAna, contextoBruno)
    const host = await contextoHost.newPage()
    const ana = await contextoAna.newPage()
    const bruno = await contextoBruno.newPage()

    const pin = await crearSalaAnfitrion(host, 'Héctor')
    await entrarComoJugador(ana, pin, 'Ana', 'Gato')
    await entrarComoJugador(bruno, pin, 'Bruno', 'Búho')
    await expect(host.getByText('3/20')).toBeVisible()
    await expect(host.getByRole('button', { name: 'Iniciar partida' })).toBeVisible()

    // Envío vacío en lobby: error del servidor y borrador conservado.
    await host.getByRole('button', { name: 'Aportar pregunta' }).click()
    const areaHost = host.getByRole('textbox', { name: 'Pregunta' })
    await host.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(host.getByText('La pregunta no es válida.')).toBeVisible()
    await expect(areaHost).toHaveValue('')
    await expect(host.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()

    // Envío válido en lobby: confirma, vacía el borrador y no abre ronda ni lista cola.
    await areaHost.fill('¿Quién organiza la cena?')
    await host.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(host.getByText('Pregunta enviada')).toBeVisible()
    await expect(areaHost).toHaveValue('')
    await expect(host.getByText('¿Quién organiza la cena?')).toHaveCount(0)
    await expect(host.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()

    // La pregunta aportada sale como activa al iniciar; después un aporte en
    // turno abierto se envía sin interrumpir ni sustituir la pregunta activa.
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    await expect(host.getByText('Ronda 1')).toBeVisible()
    await expect(host.getByText('¿Quién organiza la cena?')).toBeVisible()
    await expect(ana.getByText('¿Quién organiza la cena?')).toBeVisible()

    await ana.getByRole('button', { name: 'Aportar pregunta' }).click()
    const areaAna = ana.getByRole('textbox', { name: 'Pregunta' })
    await ana.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(ana.getByText('La pregunta no es válida.')).toBeVisible()
    await areaAna.fill('¿Quién paga la cuenta?')
    await ana.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(ana.getByText('Pregunta enviada')).toBeVisible()
    await expect(areaAna).toHaveValue('')

    await expect(ana.getByText('¿Quién organiza la cena?')).toBeVisible()
    await expect(host.getByText('¿Quién organiza la cena?')).toBeVisible()
    await expect(host.getByText('Ronda 1')).toBeVisible()
    await expect(host.getByText('¿Quién paga la cuenta?')).toHaveCount(0)
    await expect(ana.getByText('¿Quién paga la cuenta?')).toHaveCount(0)
    await expect(host.getByText(/pendiente/i)).toHaveCount(0)
    await expect(host.getByText(/autor/i)).toHaveCount(0)
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
