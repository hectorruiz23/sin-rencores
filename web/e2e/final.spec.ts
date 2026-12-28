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
const PREGUNTA_UNO = '¿Quién organiza la primera quedada?'
const PREGUNTA_DOS = '¿Quién propone el siguiente plan?'
const PREGUNTA_TRES = '¿Quién elige la película?'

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
  director?: boolean
  preguntas?: string
}

async function crearSala(page: Page, opciones: OpcionesSala = {}): Promise<string> {
  const {
    nombre = 'Héctor',
    director = false,
    preguntas = `${PREGUNTA_UNO}\n${PREGUNTA_DOS}\n${PREGUNTA_TRES}`,
  } = opciones
  await page.goto('/crear')
  await expect(page.getByRole('heading', { name: 'Crea una sala' })).toBeVisible()
  if (director) {
    await page.getByRole('radio', { name: 'Solo dirijo' }).check()
  } else {
    await page.getByLabel('Nombre').fill(nombre)
    await page.getByRole('radio', { name: 'Zorro' }).check()
  }
  await page.getByRole('radio', { name: 'Sin límite' }).check()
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
  encabezado = 'Sala de espera',
): Promise<void> {
  await page.goto(`/j/${pin}`)
  await expect(page.getByLabel('PIN')).toHaveValue(pin)
  await page.getByLabel('Nombre').fill(nombre)
  await page.getByRole('radio', { name: avatar }).check()
  await page.getByRole('button', { name: 'Entrar como jugador' }).click()
  await expect(page).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(page.getByRole('heading', { name: encabezado })).toBeVisible()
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

async function votarPor(
  page: Page,
  nombreCandidato: string,
  nombreEsperado = nombreCandidato,
): Promise<void> {
  await candidato(page, nombreCandidato).click()
  await expect(
    page.getByText(`Tu voto: ${nombreEsperado} (privado)`),
  ).toBeVisible()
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

async function lecturaClasificacion(page: Page): Promise<string[]> {
  return page
    .getByRole('list', { name: 'Clasificación final' })
    .evaluate((lista) => {
      const texto = (nodo: Node): string => {
        if (nodo.nodeType === Node.TEXT_NODE) {
          return (nodo.textContent ?? '').replace(/\s+/g, ' ').trim()
        }
        if (nodo.nodeType !== Node.ELEMENT_NODE) return ''
        const elemento = nodo as Element
        if (elemento.getAttribute('aria-hidden') === 'true') return ''
        return Array.from(elemento.childNodes)
          .map(texto)
          .filter(Boolean)
          .join(' ')
      }
      return Array.from(lista.querySelectorAll('li')).map(texto)
    })
}

async function intentarComandoPorWS(
  page: Page,
  pin: string,
  comando: {
    nombre: string
    ronda_id: string | null
    datos: Record<string, unknown>
  },
): Promise<Record<string, unknown>> {
  return page.evaluate(async ({ pinSala, comando }) => {
    const credencial = sessionStorage.getItem(`sin-rencores:sesion:${pinSala}`)
    if (!credencial) throw new Error('No hay credencial guardada para la sala')
    const url = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/salas/${encodeURIComponent(pinSala)}/ws`
    return await new Promise<Record<string, unknown>>((resolve, reject) => {
      const ws = new WebSocket(url)
      const id = `cmd-final-${Date.now()}`
      let enviado = false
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
          [clave: string]: unknown
        }
        if (mensaje.tipo === 'snapshot' && !enviado) {
          enviado = true
          ws.send(
            JSON.stringify({
              tipo: 'comando',
              id,
              nombre: comando.nombre,
              ronda_id: comando.ronda_id,
              version: mensaje.revision,
              datos: comando.datos,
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
  }, { pinSala: pin, comando })
}

test('muestra ganadores y clasificación final tras empate, alta tardía y salida, y cierra la sesión', async ({
  browser,
  baseURL,
}, testInfo) => {
  test.setTimeout(90_000)
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL)
    const contextoAna = await abrirContexto(browser, baseURL, MOVIL)
    const contextoBruno = await abrirContexto(browser, baseURL, MOVIL)
    const contextoCarla = await abrirContexto(browser, baseURL, MOVIL)
    const contextoDaniel = await abrirContexto(browser, baseURL, MOVIL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(
      contextoHost,
      contextoAna,
      contextoBruno,
      contextoCarla,
      contextoDaniel,
      contextoTV,
    )
    const host = await contextoHost.newPage()
    const ana = await contextoAna.newPage()
    const bruno = await contextoBruno.newPage()
    const carla = await contextoCarla.newPage()
    const daniel = await contextoDaniel.newPage()
    const tv = await contextoTV.newPage()

    const pin = await crearSala(host)
    await entrarComoJugador(ana, pin, 'Ana', 'Gato')
    await entrarComoJugador(bruno, pin, 'Bruno', 'Osa')
    await entrarComoJugador(carla, pin, 'Carla', 'Tortuga')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('4/20')).toBeVisible()
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(pagina.getByText(PREGUNTA_UNO, { exact: true })).toBeVisible()
    }

    // Alta tardía durante la primera ronda: entra en la sala, pero no en la
    // ronda abierta.
    await entrarComoJugador(
      daniel,
      pin,
      'Daniel',
      'Lechuza',
      'Ronda en curso',
    )
    await expect(daniel.getByRole('heading', { name: 'Ronda en curso' })).toBeVisible()
    await expect(
      daniel.getByText(
        'Entraste tarde: en esta ronda no votas; sí en la siguiente.',
      ),
    ).toBeVisible()
    await expect(
      daniel.getByRole('group', { name: 'Elige a una persona' }).getByRole('button').first(),
    ).toBeDisabled()

    // Ronda 1: los cuatro votantes congelados eligen a Ana. Carla se va antes
    // del cierre; su voto y su acierto deben conservarse.
    await votarPor(host, 'Ana')
    await votarPor(ana, 'Ana')
    await votarPor(bruno, 'Ana')
    await votarPor(carla, 'Ana')
    await expect(tv.getByText('4 de 4 han votado')).toBeVisible()
    const revisionAntesSalida = Number(
      await host.locator('main').getAttribute('data-revision'),
    )
    await contextoCarla.close()
    await expect
      .poll(async () => Number(await host.locator('main').getAttribute('data-revision')))
      .toBeGreaterThan(revisionAntesSalida)
    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of [host, ana, bruno, daniel, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    await host.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of [host, ana, bruno, daniel, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(pagina.getByText(PREGUNTA_DOS, { exact: true })).toBeVisible()
    }

    // Ronda 2: Daniel ya vota. Bruno recibe tres votos y Ana uno; suman punto
    // Ana, Héctor y Daniel. El máximo acumulado queda empatado entre Héctor y
    // Ana.
    await votarPor(host, 'Bruno')
    await votarPor(ana, 'Bruno')
    await votarPor(bruno, 'Ana')
    await votarPor(daniel, 'Bruno')
    await expect(tv.getByText('4 de 4 han votado')).toBeVisible()
    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of [host, ana, bruno, daniel, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    await host.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of [host, ana, bruno, daniel, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(pagina.getByText(PREGUNTA_TRES, { exact: true })).toBeVisible()
    }

    // Ronda 3 abierta: se vota a Daniel, pero finalizar la descarta sin sumar.
    await votarPor(host, 'Daniel')
    await votarPor(ana, 'Daniel')
    await votarPor(bruno, 'Daniel')
    await votarPor(daniel, 'Daniel')
    await expect(tv.getByText('4 de 4 han votado')).toBeVisible()

    await host.getByRole('button', { name: 'Más opciones' }).click()
    await host.getByRole('button', { name: 'Finalizar partida' }).click()
    const dialogo = host.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    await expect(dialogo).toContainText(
      'La ronda actual se descartará sin puntos ni podio',
    )
    await dialogo.getByRole('button', { name: 'Finalizar partida' }).click()

    const paginasFinal = [host, ana, bruno, daniel, tv]
    for (const pagina of paginasFinal) {
      await expect(
        pagina.getByRole('heading', { name: 'Partida finalizada' }),
      ).toBeVisible()
      await expect(
        pagina.getByRole('list', { name: 'Clasificación final' }),
      ).toBeVisible()
      await expect(
        pagina.locator('.clasificacion-final__ganadores'),
      ).toHaveText('Ganadores: Héctor, Ana')
    }

    const esperada = [
      '1.º Héctor 2 aciertos',
      '1.º Ana 2 aciertos',
      '3.º Bruno 1 acierto',
      '3.º Carla 1 acierto',
      '3.º Daniel 1 acierto',
    ]
    for (const pagina of paginasFinal) {
      expect(await lecturaClasificacion(pagina)).toEqual(esperada)
    }

    // La ronda abierta no sumó, Carla salió antes del primer cierre y sigue
    // una sola vez, el anfitrión jugador figura y la TV no es jugadora.
    for (const pagina of paginasFinal) {
      const lista = pagina.getByRole('list', { name: 'Clasificación final' })
      await expect(lista.getByRole('listitem')).toHaveCount(5)
      await expect(lista).not.toContainText('Televisión')
      await expect(lista).not.toContainText('Ganadores')
    }
    const regionHost = host.getByRole('region', {
      name: 'Clasificación final',
    })
    await expect(regionHost).not.toContainText('%')
    await expect(regionHost).not.toContainText(/porcentaje|historial|votos/i)
    await expect(host.getByRole('button')).toHaveCount(0)
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(
      host.getByRole('link', { name: 'Salir al inicio' }),
    ).toBeVisible()
    await expect(
      tv.getByRole('link', { name: 'Salir al inicio' }),
    ).toBeVisible()
    await expect(
      host.getByRole('region', { name: 'Controles de dirección' }),
    ).toHaveCount(0)
    await expect(host.getByText(/Aportar pregunta/)).toHaveCount(0)
    await sinScrollHorizontal(host)
    await sinScrollHorizontal(tv)

    await host.screenshot({
      path: testInfo.outputPath('final-movil.png'),
      fullPage: true,
    })
    await tv.screenshot({
      path: testInfo.outputPath('final-tv.png'),
      fullPage: true,
    })

    // Tras finalizar, el servidor rechaza comandos de juego con error privado.
    const rechazoVoto = await intentarComandoPorWS(ana, pin, {
      nombre: 'votar',
      ronda_id: 'r-3',
      datos: { candidato_id: 'j-1' },
    })
    expect(rechazoVoto.tipo).toBe('error')
    expect(rechazoVoto.codigo).toBe('partida_finalizada')
    expect(rechazoVoto.reintentable).toBe(false)
    const rechazoAporte = await intentarComandoPorWS(bruno, pin, {
      nombre: 'aportar_pregunta',
      ronda_id: null,
      datos: { texto: '¿Pregunta tardía?' },
    })
    expect(rechazoAporte.tipo).toBe('error')
    expect(rechazoAporte.codigo).toBe('partida_finalizada')
    expect(rechazoAporte.reintentable).toBe(false)

    // Salir al inicio cierra la sesión local, borra la credencial y no
    // reutiliza la identidad en otra sala.
    const clave = `sin-rencores:sesion:${pin}`
    expect(await host.evaluate((k) => sessionStorage.getItem(k), clave)).toMatch(
      /^sr_/,
    )
    await host.getByRole('link', { name: 'Salir al inicio' }).click()
    await expect.poll(() => new URL(host.url()).pathname).toBe('/')
    expect(await host.evaluate((k) => sessionStorage.getItem(k), clave)).toBeNull()
    expect(
      await host.evaluate(() =>
        Object.keys(sessionStorage).filter((k) =>
          k.startsWith('sin-rencores:sesion:'),
        ),
      ),
    ).toEqual([])
    await host.getByRole('link', { name: 'Entrar en la partida' }).click()
    await expect(
      host.getByRole('heading', { name: 'Entrar en la partida' }),
    ).toBeVisible()
    await expect(host.getByLabel('PIN')).toHaveValue('')
    await expect(host.getByLabel('Nombre')).toHaveValue('')
    await host.goto('/crear')
    await expect(
      host.getByRole('heading', { name: 'Crea una sala' }),
    ).toBeVisible()
    await expect(host.getByLabel('Nombre')).toHaveValue('')
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})

test('el anfitrión director finaliza desde el resultado sin figurar en la clasificación', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(60_000)
  const contextos: BrowserContext[] = []
  try {
    const contextoDirector = await abrirContexto(browser, baseURL, MOVIL)
    const contextoAna = await abrirContexto(browser, baseURL, MOVIL)
    const contextoBruno = await abrirContexto(browser, baseURL, MOVIL)
    const contextoCarla = await abrirContexto(browser, baseURL, MOVIL)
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

    const pin = await crearSala(director, {
      director: true,
      preguntas: `${PREGUNTA_UNO}\n${PREGUNTA_DOS}`,
    })
    await entrarComoJugador(ana, pin, 'Ana', 'Gato')
    await entrarComoJugador(bruno, pin, 'Bruno', 'Osa')
    await entrarComoJugador(carla, pin, 'Carla', 'Tortuga')
    await entrarComoTv(tv, pin)
    await expect(director.getByText('3/20')).toBeVisible()
    await director.getByRole('button', { name: 'Iniciar partida' }).click()
    for (const pagina of [director, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
    }
    await votarPor(ana, 'Ana')
    await votarPor(bruno, 'Ana')
    await votarPor(carla, 'Ana')
    await expect(tv.getByText('3 de 3 han votado')).toBeVisible()

    await director.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of [director, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    await director.getByRole('button', { name: 'Finalizar', exact: true }).click()
    const dialogo = director.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    await expect(dialogo).toContainText(
      'Se conservarán los puntos de las rondas cerradas, incluida esta.',
    )
    await dialogo.getByRole('button', { name: 'Finalizar partida' }).click()

    const paginasFinal = [director, ana, bruno, carla, tv]
    for (const pagina of paginasFinal) {
      await expect(
        pagina.getByRole('heading', { name: 'Partida finalizada' }),
      ).toBeVisible()
      await expect(
        pagina.locator('.clasificacion-final__ganadores'),
      ).toHaveText('Ganadores: Ana, Bruno, Carla')
      expect(await lecturaClasificacion(pagina)).toEqual([
        '1.º Ana 1 acierto',
        '1.º Bruno 1 acierto',
        '1.º Carla 1 acierto',
      ])
    }
    const listaDirector = director.getByRole('list', {
      name: 'Clasificación final',
    })
    await expect(listaDirector.getByRole('listitem')).toHaveCount(3)
    await expect(listaDirector).not.toContainText('Héctor')
    await expect(director.getByText(/Jugando como/)).toHaveCount(0)
    await expect(director.getByRole('button')).toHaveCount(0)
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(
      director.getByRole('link', { name: 'Salir al inicio' }),
    ).toBeVisible()
    await expect(
      director.getByRole('region', { name: 'Controles de dirección' }),
    ).toHaveCount(0)
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
