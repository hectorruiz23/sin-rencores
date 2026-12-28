import { expect, test, type Browser, type Page } from '@playwright/test'

const MOVIL = { width: 360, height: 800 }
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
) {
  return browser.newContext({
    baseURL: baseURL ?? URL_BASE_POR_DEFECTO,
    viewport,
  })
}

async function crearSalaConAnfitrion(
  page: Page,
  nombre: string,
): Promise<string> {
  await page.setViewportSize(MOVIL)
  await page.goto('/crear')
  await expect(page.getByRole('heading', { name: 'Crea una sala' })).toBeVisible()
  await page.getByLabel('Nombre').fill(nombre)
  await page.getByRole('radio', { name: 'Zorro' }).check()
  await page.getByRole('button', { name: 'Crear sala' }).click()
  await expect(page).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  return extraerPin(page.url())
}

test('crea sala como anfitrión jugador con perfil, temporizador y preguntas propias', async ({
  page,
}) => {
  await page.setViewportSize(MOVIL)
  await page.goto('/')
  await expect(
    page.getByRole('heading', { level: 1, name: 'Sin Rencores' }),
  ).toBeVisible()
  await page.getByRole('link', { name: 'Crear una sala' }).click()
  await expect(page).toHaveURL(/\/crear$/)
  await expect(page.locator('.cabecera h1')).toHaveCSS('text-transform', 'lowercase')
  await expect(page.getByRole('radio', { name: 'Juego y dirijo' })).toBeChecked()

  await page.getByLabel('Nombre').fill('Héctor')
  await page.getByRole('radio', { name: 'Zorro' }).check()
  await page.getByRole('radio', { name: '45 s' }).check()
  await page.getByRole('radio', { name: 'Mis preguntas' }).check()
  const lista =
    '¿Quién organiza el plan?\n\n¿Quién llega tarde?'
  await page.getByLabel('Lista propia (solo propias o mezcla)').fill(lista)

  const esperaSolicitud = page.waitForRequest(
    (peticion) =>
      peticion.method() === 'POST' &&
      new URL(peticion.url()).pathname === '/api/salas',
  )
  await page.getByRole('button', { name: 'Crear sala' }).click()
  const solicitud = await esperaSolicitud
  expect(solicitud.postDataJSON()).toEqual({
    modalidad: 'anfitrion_jugador',
    temporizador_s: 45,
    perfil: { nombre: 'Héctor', avatar: 'zorro' },
    preguntas: { fuente: 'propias', propias: lista },
  })
  const respuesta = await solicitud.response()
  expect(respuesta?.status()).toBe(201)

  await expect(page).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
  const pin = extraerPin(page.url())
  expect(page.url()).not.toContain('sr_')
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  await expect(page.locator('.sala-pin__valor')).toHaveText(pin)
  const listaParticipantes = page.getByRole('list', { name: 'Participantes' })
  const filaHector = listaParticipantes
    .getByRole('listitem')
    .filter({ hasText: 'Héctor' })
  await expect(filaHector).toContainText('Anfitrión')
  await expect(page.getByText('Jugando como Héctor')).toBeVisible()
})

test('crea sala como anfitrión director en pantalla grande sin perfil', async ({
  page,
}) => {
  await page.setViewportSize({ width: 1920, height: 1080 })
  await page.goto('/crear')
  await page.getByRole('radio', { name: 'Solo dirijo' }).check()
  await expect(page.getByText('Perfil (solo si juegas)')).toHaveCount(0)
  await expect(page.getByLabel('Nombre')).toHaveCount(0)
  await expect(page.getByRole('group', { name: 'Avatar' })).toHaveCount(0)
  await page.getByRole('radio', { name: 'Sin límite' }).check()

  const esperaSolicitud = page.waitForRequest(
    (peticion) =>
      peticion.method() === 'POST' &&
      new URL(peticion.url()).pathname === '/api/salas',
  )
  await page.getByRole('button', { name: 'Crear sala' }).click()
  const solicitud = await esperaSolicitud
  expect(solicitud.postDataJSON()).toEqual({
    modalidad: 'anfitrion_director',
    temporizador_s: null,
  })
  const respuesta = await solicitud.response()
  expect(respuesta?.status()).toBe(201)

  await expect(page).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  await expect(page.getByText('Jugando como')).toHaveCount(0)
  await expect(
    page.getByRole('list', { name: 'Participantes' }).getByRole('listitem'),
  ).toHaveCount(0)
  await expect(page.getByText('0/20')).toBeVisible()
})

test('valida la lista de preguntas y conserva los datos corregibles', async ({
  page,
}) => {
  await page.setViewportSize(MOVIL)
  await page.goto('/crear')
  await page.getByLabel('Nombre').fill('Héctor')
  await page.getByRole('radio', { name: '45 s' }).check()
  await page.getByRole('radio', { name: 'Mezcla' }).check()
  await page.getByRole('button', { name: 'Crear sala' }).click()

  await expect(
    page.getByText('Escribe al menos una pregunta (una por línea).'),
  ).toBeVisible()
  await expect(page.getByLabel('Nombre')).toHaveValue('Héctor')
  await expect(page.getByRole('radio', { name: '45 s' })).toBeChecked()
  await expect(page.getByRole('radio', { name: 'Mezcla' })).toBeChecked()

  const area = page.getByLabel('Lista propia (solo propias o mezcla)')
  await area.fill('ab\n¿Pregunta válida?')
  await page.getByRole('button', { name: 'Crear sala' }).click()
  await expect(
    page.getByText('La línea 1 debe tener entre 3 y 200 caracteres.'),
  ).toBeVisible()
  await expect(area).toHaveValue('ab\n¿Pregunta válida?')
  await expect(page.getByLabel('Nombre')).toHaveValue('Héctor')
})

test('alta por PIN y enlace directo tras refrescar con contextos separados', async ({
  browser,
  page,
  baseURL,
}) => {
  const pin = await crearSalaConAnfitrion(page, 'Anfitriona')

  const contextoUno = await abrirContexto(browser, baseURL)
  const invitadoUno = await contextoUno.newPage()
  await invitadoUno.goto('/')
  await invitadoUno.getByRole('link', { name: 'Entrar en la partida' }).click()
  await expect(invitadoUno).toHaveURL(/\/entrar$/)
  await invitadoUno.getByLabel('PIN').fill(pin.toLowerCase())
  await invitadoUno.getByLabel('Nombre').fill('Carlos')
  await invitadoUno.getByRole('radio', { name: 'Gato' }).check()

  const esperaAlta = invitadoUno.waitForRequest(
    (peticion) =>
      peticion.method() === 'POST' &&
      new URL(peticion.url()).pathname === `/api/salas/${pin}/jugadores`,
  )
  await invitadoUno.getByRole('button', { name: 'Entrar como jugador' }).click()
  const alta = await esperaAlta
  expect(alta.postDataJSON()).toEqual({ nombre: 'Carlos', avatar: 'gato' })
  expect((await alta.response())?.status()).toBe(201)

  await expect(invitadoUno).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(
    invitadoUno.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
  await expect(
    invitadoUno
      .getByRole('list', { name: 'Participantes' })
      .getByText('Carlos', { exact: true }),
  ).toBeVisible()
  expect(await contextoUno.cookies()).toEqual([])

  await invitadoUno.reload()
  await expect(
    invitadoUno.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
  await expect(invitadoUno.getByLabel('Nombre')).toHaveCount(0)
  await expect(invitadoUno.getByLabel('PIN')).toHaveCount(0)
  await expect(
    invitadoUno
      .getByRole('list', { name: 'Participantes' })
      .getByText('Carlos', { exact: true }),
  ).toBeVisible()

  const contextoDos = await abrirContexto(browser, baseURL)
  const invitadoDos = await contextoDos.newPage()
  await invitadoDos.goto(`/j/${pin}`)
  await expect(invitadoDos.getByLabel('PIN')).toHaveValue(pin)
  await expect(
    invitadoDos.getByText('La sala aparece preseleccionada desde el enlace público.'),
  ).toBeVisible()
  await invitadoDos.getByLabel('Nombre').fill('Dani')
  await invitadoDos.getByRole('radio', { name: 'Búho' }).check()
  await invitadoDos.getByRole('button', { name: 'Entrar como jugador' }).click()
  await expect(invitadoDos).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(
    invitadoDos.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
  await expect(
    invitadoDos
      .getByRole('list', { name: 'Participantes' })
      .getByText('Dani', { exact: true }),
  ).toBeVisible()
  await invitadoDos.reload()
  await expect(
    invitadoDos.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
  await expect(invitadoDos.getByText('Jugando como Dani')).toBeVisible()
  await expect(invitadoDos.locator('input')).toHaveCount(0)

  await contextoUno.close()
  await contextoDos.close()
})

test('la televisión entra solo con PIN como observador sin perfil', async ({
  browser,
  page,
  baseURL,
}) => {
  const pin = await crearSalaConAnfitrion(page, 'Anfitriona')

  // Contexto separado y con viewport móvil: el rol no depende del tamaño.
  const contextoTV = await abrirContexto(browser, baseURL, MOVIL)
  const tv = await contextoTV.newPage()
  await tv.goto('/tv')
  await expect(
    tv.getByRole('heading', { name: 'Ver la partida en la televisión' }),
  ).toBeVisible()
  await expect(tv.locator('input')).toHaveCount(1)
  await expect(tv.getByText('Solo lectura · Sin voto ni aportes')).toBeVisible()

  const esperaObservador = tv.waitForRequest(
    (peticion) =>
      peticion.method() === 'POST' &&
      new URL(peticion.url()).pathname ===
        `/api/salas/${pin}/observadores`,
  )
  await tv.getByLabel('PIN').fill(pin)
  await tv.getByRole('button', { name: 'Entrar como TV' }).click()
  const alta = await esperaObservador
  expect(alta.postData()).toBe('{}')
  const respuesta = await alta.response()
  expect(respuesta?.status()).toBe(201)
  const cuerpo = (await respuesta?.json()) as {
    snapshot: { tu: { rol: string; jugador: unknown } }
  }
  expect(cuerpo.snapshot.tu.rol).toBe('observador')
  expect(cuerpo.snapshot.tu.jugador).toBeNull()

  await expect(tv).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(tv.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  await expect(tv.getByText('Solo lectura · Sin voto ni aportes')).toBeVisible()
  await expect(tv.locator('input')).toHaveCount(0)
  await expect(tv.getByRole('button')).toHaveCount(0)
  await expect(tv.getByRole('link')).toHaveCount(0)
  await expect(tv.getByText('Jugando como')).toHaveCount(0)
  await expect(
    tv.getByRole('list', { name: 'Participantes' }).getByText('Anfitriona', {
      exact: true,
    }),
  ).toBeVisible()

  await tv.reload()
  await expect(tv.getByText('Solo lectura · Sin voto ni aportes')).toBeVisible()
  await expect(tv.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
  await expect(tv.locator('input')).toHaveCount(0)

  await contextoTV.close()
})

test('errores de sala inexistente y nombre duplicado conservan los datos', async ({
  browser,
  page,
  baseURL,
}) => {
  const pin = await crearSalaConAnfitrion(page, 'Héctor')

  const contexto = await abrirContexto(browser, baseURL)
  const invitado = await contexto.newPage()
  await invitado.goto('/entrar')
  await invitado.getByLabel('PIN').fill('ZZZZZZ')
  await invitado.getByLabel('Nombre').fill('Carlos')
  await invitado.getByRole('radio', { name: 'Gato' }).check()

  const espera404 = invitado.waitForResponse(
    (respuesta) =>
      respuesta.url().endsWith('/api/salas/ZZZZZZ/jugadores') &&
      respuesta.request().method() === 'POST',
  )
  await invitado.getByRole('button', { name: 'Entrar como jugador' }).click()
  expect((await espera404).status()).toBe(404)
  await expect(invitado.getByText('La sala no existe o ha caducado')).toBeVisible()
  await expect(
    invitado.getByText('La sala no existe o ha expirado.'),
  ).toBeVisible()
  await expect(invitado.getByLabel('PIN')).toHaveValue('ZZZZZZ')
  await expect(invitado.getByLabel('Nombre')).toHaveValue('Carlos')
  await expect(invitado.getByRole('radio', { name: 'Gato' })).toBeChecked()

  await invitado.getByLabel('PIN').fill(pin)
  await invitado.getByLabel('Nombre').fill('  héctor  ')
  const espera409 = invitado.waitForResponse(
    (respuesta) =>
      respuesta.url().endsWith(`/api/salas/${pin}/jugadores`) &&
      respuesta.request().method() === 'POST',
  )
  await invitado.getByRole('button', { name: 'Entrar como jugador' }).click()
  expect((await espera409).status()).toBe(409)
  await expect(
    invitado.getByText('Ya hay un jugador con ese nombre en la sala.'),
  ).toBeVisible()
  await expect(invitado.getByLabel('PIN')).toHaveValue(pin)
  await expect(invitado.getByLabel('Nombre')).toHaveValue('  héctor  ')
  await expect(invitado.getByLabel('Nombre')).toBeFocused()
  await expect(invitado.getByRole('radio', { name: 'Gato' })).toBeChecked()

  await invitado.getByLabel('Nombre').fill('Carlos')
  await invitado.getByRole('button', { name: 'Entrar como jugador' }).click()
  await expect(invitado).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(
    invitado.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
  await expect(
    invitado
      .getByRole('list', { name: 'Participantes' })
      .getByText('Carlos', { exact: true }),
  ).toBeVisible()

  await contexto.close()
})
