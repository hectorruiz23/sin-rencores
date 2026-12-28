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
const PREGUNTA_SIGUIENTE = '¿Quién organiza la próxima quedada?'
const NOMBRE_ANA = 'Ana Sofía'
const NOMBRE_BRUNO = 'Bruno Alejandro'
const NOMBRE_CARLA = 'Carla'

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

async function crearSala(page: Page): Promise<string> {
  await page.goto('/crear')
  await expect(page.getByRole('heading', { name: 'Crea una sala' })).toBeVisible()
  await page.getByLabel('Nombre').fill('Héctor')
  await page.getByRole('radio', { name: 'Zorro' }).check()
  await page.getByRole('radio', { name: 'Sin límite' }).check()
  await page.getByRole('radio', { name: 'Mis preguntas' }).check()
  await page
    .getByLabel('Lista propia (solo propias o mezcla)')
    .fill(`${PREGUNTA_LARGA}\n${PREGUNTA_SIGUIENTE}`)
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

async function sinScrollHorizontal(page: Page): Promise<void> {
  const medidas = await page.evaluate(() => ({
    viewport: document.documentElement.clientWidth,
    documento: document.documentElement.scrollWidth,
    cuerpo: document.body.scrollWidth,
  }))
  expect(medidas.documento).toBeLessThanOrEqual(medidas.viewport)
  expect(medidas.cuerpo).toBeLessThanOrEqual(medidas.viewport)
}

async function comprobarPodio(
  page: Page,
  esperado: Array<{ nombre: string; porcentaje: number }>,
): Promise<void> {
  const podio = page.getByRole('region', { name: 'Podio' })
  await expect(podio).toBeVisible()
  await expect(
    podio.getByText(PREGUNTA_LARGA, { exact: true }),
  ).toBeVisible()
  const filas = podio.getByRole('list', { name: 'Podio' }).getByRole('listitem')
  await expect(filas).toHaveCount(esperado.length)
  for (let i = 0; i < esperado.length; i += 1) {
    await expect(filas.nth(i)).toContainText(esperado[i]!.nombre)
    await expect(filas.nth(i)).toContainText(`${esperado[i]!.porcentaje} %`)
  }
  await expect(podio).not.toContainText(NOMBRE_CARLA)
  await expect(podio).not.toContainText('0 %')
  await expect(podio).not.toContainText(/aciertos|puntos|recuento|privado|votos/i)
  await expect(podio.getByRole('button')).toHaveCount(0)
  await expect(podio.getByRole('link')).toHaveCount(0)
  await expect(podio.getByRole('img')).toHaveCount(0)
  await expect(podio.locator('svg, canvas, input, textarea, select')).toHaveCount(0)
  await expect(page.locator('svg.codigo-qr')).toHaveCount(0)
}

test('revela el top 3 con empate, espera al anfitrión y desaparece con la siguiente pregunta', async ({
  browser,
  baseURL,
}, testInfo) => {
  test.setTimeout(60_000)
  expect([...PREGUNTA_LARGA].length).toBeLessThanOrEqual(200)
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL)
    const contextoAna = await abrirContexto(browser, baseURL, MOVIL)
    const contextoBruno = await abrirContexto(browser, baseURL, MOVIL)
    const contextoCarla = await abrirContexto(browser, baseURL, MOVIL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(
      contextoHost,
      contextoAna,
      contextoBruno,
      contextoCarla,
      contextoTV,
    )
    const host = await contextoHost.newPage()
    const ana = await contextoAna.newPage()
    const bruno = await contextoBruno.newPage()
    const carla = await contextoCarla.newPage()
    const tv = await contextoTV.newPage()

    const comandosHost: string[] = []
    host.on('websocket', (ws) => {
      ws.on('framesent', (evento) => {
        try {
          const texto =
            typeof evento.payload === 'string'
              ? evento.payload
              : Buffer.from(evento.payload).toString('utf8')
          const mensaje = JSON.parse(texto) as { tipo?: string; nombre?: string }
          if (mensaje.tipo === 'comando' && typeof mensaje.nombre === 'string') {
            comandosHost.push(mensaje.nombre)
          }
        } catch {
          // Ignorar frames que no sean JSON.
        }
      })
    })
    const fasesTv: string[] = []
    tv.on('websocket', (ws) => {
      ws.on('framereceived', (evento) => {
        try {
          const texto =
            typeof evento.payload === 'string'
              ? evento.payload
              : Buffer.from(evento.payload).toString('utf8')
          const mensaje = JSON.parse(texto) as { tipo?: string; fase?: string }
          if (mensaje.tipo === 'snapshot' && typeof mensaje.fase === 'string') {
            fasesTv.push(mensaje.fase)
          }
        } catch {
          // Ignorar frames que no sean JSON.
        }
      })
    })

    const pin = await crearSala(host)
    await entrarComoJugador(ana, pin, NOMBRE_ANA, 'Gato')
    await entrarComoJugador(bruno, pin, NOMBRE_BRUNO, 'Osa')
    await entrarComoJugador(carla, pin, NOMBRE_CARLA, 'Tortuga')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('4/20')).toBeVisible()
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_LARGA, { exact: true }),
      ).toBeVisible()
    }

    // Cuatro votos repartidos: cuatro candidatos empatados al 25 %; el podio
    // público muestra los tres primeros por orden de entrada y excluye a Carla.
    await candidato(host, NOMBRE_BRUNO).click()
    await expect(
      host.getByText(`Tu voto: ${NOMBRE_BRUNO} (privado)`),
    ).toBeVisible()
    await candidato(ana, NOMBRE_CARLA).click()
    await expect(ana.getByText(`Tu voto: ${NOMBRE_CARLA} (privado)`)).toBeVisible()
    await candidato(bruno, 'Héctor').click()
    await expect(bruno.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await candidato(carla, NOMBRE_ANA).click()
    await expect(carla.getByText(`Tu voto: ${NOMBRE_ANA} (privado)`)).toBeVisible()
    await expect(tv.getByText('4 de 4 han votado')).toBeVisible()

    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }

    await expect(tv.locator('.podio[data-centrar]')).toHaveCount(0)
    await expect(tv.locator('.podio__entrada[data-nivel="0"]')).toHaveCount(3)
    await host.emulateMedia({ reducedMotion: 'reduce' })
    expect(await host.locator('.podio').evaluate((node) =>
      node.getAnimations({ subtree: true }).length,
    )).toBe(0)
    const esperado = [
      { nombre: 'Héctor', porcentaje: 25 },
      { nombre: NOMBRE_ANA, porcentaje: 25 },
      { nombre: NOMBRE_BRUNO, porcentaje: 25 },
    ]
    await comprobarPodio(host, esperado)
    await comprobarPodio(ana, esperado)
    await comprobarPodio(tv, esperado)
    await sinScrollHorizontal(host)
    await sinScrollHorizontal(tv)

    // La revelación es la misma en móvil y TV; la TV no tiene controles ni
    // datos privados en el árbol de accesibilidad.
    const arbolTv = await tv.locator('body').ariaSnapshot()
    expect(arbolTv).toContain('Héctor')
    expect(arbolTv).toContain(NOMBRE_ANA)
    expect(arbolTv).toContain(NOMBRE_BRUNO)
    expect(arbolTv).toContain('25 %')
    expect(arbolTv).not.toContain(NOMBRE_CARLA)
    expect(arbolTv).not.toMatch(/aciertos|puntos|recuento|privado|\bvotos\b/i)
    expect(arbolTv).not.toMatch(/Tu voto|Ronda 1|Cerrar ronda|Aportar pregunta/)
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(tv.getByRole('link')).toHaveCount(0)
    await expect(tv.getByRole('textbox')).toHaveCount(0)
    await expect(
      tv.getByRole('region', { name: 'Controles de dirección' }),
    ).toHaveCount(0)

    // Controles del anfitrión separados del bloque del podio.
    const podioHost = host.getByRole('region', { name: 'Podio' })
    const controlesHost = host.getByRole('region', {
      name: 'Controles de dirección',
    })
    await expect(
      controlesHost.getByRole('button', { name: 'Siguiente' }),
    ).toBeVisible()
    await expect(
      controlesHost.getByRole('button', { name: 'Finalizar' }),
    ).toBeVisible()
    await expect(podioHost.getByRole('button')).toHaveCount(0)
    await expect(
      host.getByRole('button', { name: 'Aportar pregunta' }),
    ).toBeVisible()

    // Legibilidad y tratamiento idéntico de los porcentajes empatados.
    for (const [pagina, tamanoPorcentaje, tamanoNombre, tamanoPregunta] of [
      [host, '32px', '16px', '24px'],
      [tv, '64px', '28px', '52px'],
    ] as const) {
      const porcentajes = await pagina
        .locator('.podio__porcentaje')
        .evaluateAll((nodos) =>
          nodos.map((nodo) => {
            const estilo = getComputedStyle(nodo)
            const caja = nodo.getBoundingClientRect()
            return {
              texto: (nodo.textContent ?? '').trim(),
              fontSize: estilo.fontSize,
              fontWeight: estilo.fontWeight,
              color: estilo.color,
              ancho: caja.width,
              alto: caja.height,
            }
          }),
        )
      expect(porcentajes.map((p) => p.texto)).toEqual(['25 %', '25 %', '25 %'])
      expect(new Set(porcentajes.map((p) => p.fontSize)).size).toBe(1)
      expect(new Set(porcentajes.map((p) => p.color)).size).toBe(1)
      expect(new Set(porcentajes.map((p) => p.fontWeight)).size).toBe(1)
      for (const porcentaje of porcentajes) {
        expect(parseFloat(porcentaje.fontSize)).toBeGreaterThanOrEqual(parseFloat(tamanoPorcentaje))
        expect(porcentaje.ancho).toBeGreaterThan(0)
        expect(porcentaje.alto).toBeGreaterThan(0)
      }
      const nombres = await pagina.locator('.podio__nombre').evaluateAll((nodos) =>
        nodos.map((nodo) => getComputedStyle(nodo).fontSize),
      )
      expect(new Set(nombres)).toEqual(new Set([tamanoNombre]))
      await expect(pagina.locator('.podio__pregunta')).toHaveCSS(
        'font-size',
        tamanoPregunta,
      )
    }

    await host.screenshot({
      path: testInfo.outputPath('revelacion-movil.png'),
      fullPage: true,
    })
    await tv.screenshot({
      path: testInfo.outputPath('revelacion-tv.png'),
      animations: 'disabled',
      fullPage: true,
    })

    // Nunca avanza sola: tras esperar, las pantallas siguen en el resultado y
    // el anfitrión no ha enviado «siguiente».
    const resultadosAntes = fasesTv.filter((fase) => fase === 'resultado').length
    await host.waitForTimeout(1500)
    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    expect(comandosHost).not.toContain('siguiente')
    expect(fasesTv.filter((fase) => fase === 'resultado')).toHaveLength(
      resultadosAntes,
    )

    // Siguiente es manual: abre la siguiente pregunta y quita la revelación.
    await controlesHost.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_SIGUIENTE, { exact: true }),
      ).toBeVisible()
      await expect(pagina.getByRole('region', { name: 'Podio' })).toHaveCount(0)
      await expect(pagina.getByRole('list', { name: 'Podio' })).toHaveCount(0)
      await expect(pagina.getByText(PREGUNTA_LARGA)).toHaveCount(0)
      await expect(pagina.locator('.podio__porcentaje')).toHaveCount(0)
    }
    expect(
      comandosHost.filter((nombre) => nombre === 'siguiente'),
    ).toHaveLength(1)
    expect(fasesTv.at(-1)).toBe('turno_abierto')
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
