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

// Ejemplo base y empate_primero de testdata/partidas.json y GAME_RULES.md.
const PREGUNTA_A = '¿Quién es más probable que organice el plan del fin de semana?'
const PREGUNTA_B = '¿Quién llegaría primero a una quedada?'
const PREGUNTA_X = '¿Quién presta su cargador cuando falta batería?'
const PREGUNTA_Y = '¿Quién elige la película del próximo plan?'
const PREGUNTA_UNO = '¿Quién organiza la próxima quedada?'
const PREGUNTA_DOS = '¿Quién paga la siguiente ronda?'

const PATRON_SECRETO = /sr_[A-Za-z0-9_-]{43,}/
const CLAVES_SNAPSHOT = [
  'clasificacion',
  'fase',
  'hora_servidor',
  'lobby',
  'pausa',
  'plazo',
  'progreso',
  'resultado',
  'revision',
  'ronda',
  'sala',
  'tipo',
  'tu',
]
const CLAVES_TU = [
  'controles',
  'jugador',
  'puede_aportar',
  'puede_votar',
  'rol',
  'voto',
]
const CLAVES_CONTROLES = [
  'cerrar_ronda',
  'finalizar',
  'iniciar',
  'pausar',
  'reanudar',
  'saltar',
  'siguiente',
]
const COMANDOS_DIRECCION = [
  'iniciar_partida',
  'pausar',
  'reanudar',
  'saltar_pregunta',
  'cerrar_ronda',
  'siguiente',
  'finalizar',
]

type Rol = 'anfitrion_jugador' | 'anfitrion_director' | 'jugador' | 'observador'

interface SnapshotSeguro {
  revision: number
  fase: string
  rol: string
  jugadorNombre: string | null
  votoPropio: string | null
  puedeVotar: boolean
  puedeAportar: boolean
  controlesClaves: string[] | null
  pausaActiva: boolean
  progreso: { emitidos: number; total: number } | null
  progresoClaves: string[]
  rondaId: string | null
  rondaNumero: number | null
  pregunta: string | null
  candidatos: string[]
  resultado: {
    pregunta: string
    podio: Array<{ nombre: string; porcentaje: number }>
  } | null
  clasificacion: Array<{ posicion: number; nombre: string; aciertos: number }> | null
  claves: string[]
  tuClaves: string[]
}

interface Auditoria {
  rol: Rol
  comandos: Array<{
    nombre: string
    rondaId: string | null
    candidatoId: string | null
  }>
  snapshots: SnapshotSeguro[]
  confirmaciones: string[]
  errores: string[]
  autenticaciones: number
  autenticacionesValidas: number
  recibioSecreto: boolean
  envioSecreto: boolean
  framesInvalidos: number
  clavesPrivadas: string[]
}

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

function textoPayload(payload: string | Buffer): string {
  return typeof payload === 'string' ? payload : payload.toString('utf8')
}

function clavesPrivadas(valor: unknown, ruta = ''): string[] {
  if (valor === null || typeof valor !== 'object') return []
  if (Array.isArray(valor)) {
    return valor.flatMap((hijo, indice) =>
      clavesPrivadas(hijo, `${ruta}[${indice}]`),
    )
  }
  const resultado: string[] = []
  for (const [clave, hijo] of Object.entries(
    valor as Record<string, unknown>,
  )) {
    const rutaHija = ruta === '' ? clave : `${ruta}.${clave}`
    const prohibida =
      [
        'credencial',
        'credenciales',
        'autor',
        'autores',
        'votos',
        'votantes',
        'secretos',
        'pendientes',
        'preguntas_pendientes',
        'distribucion',
        'recuento',
        'desglose',
      ].includes(clave) ||
      (clave === 'voto' && !rutaHija.startsWith('tu.'))
    if (prohibida) resultado.push(rutaHija)
    resultado.push(...clavesPrivadas(hijo, rutaHija))
  }
  return resultado
}

function proyectarSnapshot(
  mensaje: Record<string, unknown>,
): SnapshotSeguro {
  const tu = (mensaje.tu ?? {}) as Record<string, unknown>
  const ronda = mensaje.ronda as Record<string, unknown> | null
  const resultadoRaw = mensaje.resultado as Record<string, unknown> | null
  const clasificacionRaw = mensaje.clasificacion as unknown[] | null
  const progresoRaw = mensaje.progreso as Record<string, unknown> | null
  const pausaRaw = mensaje.pausa as Record<string, unknown> | null
  const candidatosRaw = (ronda?.candidatos ?? []) as Array<
    Record<string, unknown>
  >
  const candidatos = candidatosRaw.map((candidato) => ({
    id: String(candidato.id),
    nombre: String(candidato.nombre),
  }))
  const jugadorRaw = tu.jugador as Record<string, unknown> | null
  const votoRaw = tu.voto as Record<string, unknown> | null
  const votoCandidatoId = votoRaw ? String(votoRaw.candidato_id) : null
  const votoPropio =
    votoCandidatoId === null
      ? null
      : (candidatos.find((candidato) => candidato.id === votoCandidatoId)
          ?.nombre ?? 'desconocido')
  const podioRaw = (resultadoRaw?.podio ?? []) as Array<
    Record<string, unknown>
  >
  const controlesRaw = tu.controles as Record<string, unknown> | null
  return {
    revision: Number(mensaje.revision),
    fase: String(mensaje.fase),
    rol: String(tu.rol),
    jugadorNombre: jugadorRaw ? String(jugadorRaw.nombre) : null,
    votoPropio,
    puedeVotar: Boolean(tu.puede_votar),
    puedeAportar: Boolean(tu.puede_aportar),
    controlesClaves: controlesRaw ? Object.keys(controlesRaw).sort() : null,
    pausaActiva: Boolean(pausaRaw?.activa),
    progreso: progresoRaw
      ? {
          emitidos: Number(progresoRaw.emitidos),
          total: Number(progresoRaw.total),
        }
      : null,
    progresoClaves: progresoRaw ? Object.keys(progresoRaw).sort() : [],
    rondaId: ronda ? String(ronda.id) : null,
    rondaNumero: ronda ? Number(ronda.numero) : null,
    pregunta: ronda
      ? String(ronda.pregunta)
      : resultadoRaw
        ? String(resultadoRaw.pregunta)
        : null,
    candidatos: candidatos.map((candidato) => candidato.nombre),
    resultado: resultadoRaw
      ? {
          pregunta: String(resultadoRaw.pregunta),
          podio: podioRaw.map((entrada) => ({
            nombre: String(entrada.nombre),
            porcentaje: Number(entrada.porcentaje),
          })),
        }
      : null,
    clasificacion: clasificacionRaw
      ? (clasificacionRaw as Array<Record<string, unknown>>).map((entrada) => ({
          posicion: Number(entrada.posicion),
          nombre: String(entrada.nombre),
          aciertos: Number(entrada.aciertos),
        }))
      : null,
    claves: Object.keys(mensaje).sort(),
    tuClaves: Object.keys(tu).sort(),
  }
}

function auditar(page: Page, rol: Rol): Auditoria {
  const auditoria: Auditoria = {
    rol,
    comandos: [],
    snapshots: [],
    confirmaciones: [],
    errores: [],
    autenticaciones: 0,
    autenticacionesValidas: 0,
    recibioSecreto: false,
    envioSecreto: false,
    framesInvalidos: 0,
    clavesPrivadas: [],
  }
  page.on('websocket', (ws) => {
    ws.on('framesent', (evento) => {
      try {
        const texto = textoPayload(evento.payload)
        const mensaje = JSON.parse(texto) as Record<string, unknown>
        if (mensaje.tipo === 'autenticar') {
          auditoria.autenticaciones += 1
          const credencial = mensaje.credencial
          if (
            typeof credencial === 'string' &&
            PATRON_SECRETO.test(credencial)
          ) {
            auditoria.autenticacionesValidas += 1
          }
          // Nunca se guarda ni se imprime el contenido de autenticar.
          return
        }
        if (PATRON_SECRETO.test(texto)) {
          auditoria.envioSecreto = true
          return
        }
        if (mensaje.tipo === 'comando') {
          const datos = (mensaje.datos ?? {}) as Record<string, unknown>
          auditoria.comandos.push({
            nombre: String(mensaje.nombre),
            rondaId:
              mensaje.ronda_id === null ? null : String(mensaje.ronda_id),
            candidatoId:
              typeof datos.candidato_id === 'string'
                ? datos.candidato_id
                : null,
          })
        }
      } catch {
        auditoria.framesInvalidos += 1
      }
    })
    ws.on('framereceived', (evento) => {
      try {
        const texto = textoPayload(evento.payload)
        if (PATRON_SECRETO.test(texto)) {
          auditoria.recibioSecreto = true
          return
        }
        const mensaje = JSON.parse(texto) as Record<string, unknown>
        const privadas = clavesPrivadas(mensaje)
        if (privadas.length > 0) {
          auditoria.clavesPrivadas.push(...privadas)
        }
        if (mensaje.tipo === 'snapshot') {
          auditoria.snapshots.push(proyectarSnapshot(mensaje))
        } else if (mensaje.tipo === 'confirmacion') {
          auditoria.confirmaciones.push(String(mensaje.comando))
        } else if (mensaje.tipo === 'error') {
          auditoria.errores.push(String(mensaje.codigo))
        }
      } catch {
        auditoria.framesInvalidos += 1
      }
    })
  })
  return auditoria
}

function comprobarAuditoria(auditoria: Auditoria): void {
  expect(auditoria.framesInvalidos, 'frames WS inválidos').toBe(0)
  expect(auditoria.recibioSecreto, 'WS recibió una credencial').toBe(false)
  expect(auditoria.envioSecreto, 'comando WS envió una credencial').toBe(false)
  expect(auditoria.autenticaciones).toBeGreaterThanOrEqual(1)
  expect(auditoria.autenticacionesValidas).toBe(auditoria.autenticaciones)
  expect(auditoria.clavesPrivadas, 'claves privadas en mensajes').toEqual([])
  expect(auditoria.errores).toEqual([])
  expect(auditoria.snapshots.length).toBeGreaterThan(0)
  for (const snapshot of auditoria.snapshots) {
    expect(snapshot.rol).toBe(auditoria.rol)
    expect(snapshot.claves).toEqual(CLAVES_SNAPSHOT)
    expect(snapshot.tuClaves).toEqual(CLAVES_TU)
    if (snapshot.progreso === null) {
      expect(snapshot.progresoClaves).toEqual([])
    } else {
      expect(snapshot.progresoClaves).toEqual(['emitidos', 'total'])
    }
    expect(snapshot.resultado === null).toBe(snapshot.fase !== 'resultado')
    expect(snapshot.clasificacion !== null).toBe(snapshot.fase === 'finalizado')
  }
}

function preguntasEnRonda(auditoria: Auditoria): string[] {
  const preguntas: string[] = []
  for (const snapshot of auditoria.snapshots) {
    if (snapshot.fase !== 'turno_abierto' && snapshot.fase !== 'pausa') continue
    if (snapshot.pregunta === null) continue
    if (preguntas.at(-1) !== snapshot.pregunta) {
      preguntas.push(snapshot.pregunta)
    }
  }
  return preguntas
}

function ultimaRevision(auditoria: Auditoria): number {
  return auditoria.snapshots.at(-1)?.revision ?? 0
}

async function comprobarPaginaSinSecretos(
  page: Page,
  pin: string,
): Promise<void> {
  const resultado = await page.evaluate((pinSala) => {
    const patron = /sr_[A-Za-z0-9_-]{43,}/
    const html = document.documentElement.innerHTML
    const url = location.href
    const credencial = sessionStorage.getItem(
      `sin-rencores:sesion:${pinSala}`,
    )
    return {
      credencialGuardada:
        credencial !== null && /^sr_[A-Za-z0-9_-]{43,}$/.test(credencial),
      secretoEnDomOUrl:
        patron.test(html) ||
        patron.test(url) ||
        (credencial !== null &&
          (html.includes(credencial) || url.includes(credencial))),
      sinQueryNiHash: location.search === '' && location.hash === '',
      rutaDeSala: location.pathname === `/j/${pinSala}`,
    }
  }, pin)
  expect(resultado.credencialGuardada).toBe(true)
  expect(resultado.secretoEnDomOUrl).toBe(false)
  expect(resultado.sinQueryNiHash).toBe(true)
  expect(resultado.rutaDeSala).toBe(true)
}

async function crearSala(page: Page, preguntas: string): Promise<string> {
  await page.goto('/crear')
  await expect(
    page.getByRole('heading', { name: 'Crea una sala' }),
  ).toBeVisible()
  await page.getByLabel('Nombre').fill('Héctor')
  await page.getByRole('radio', { name: 'Zorro' }).check()
  await page.getByRole('radio', { name: 'Sin límite' }).check()
  await page.getByRole('radio', { name: 'Mis preguntas' }).check()
  await page
    .getByLabel('Lista propia (solo propias o mezcla)')
    .fill(preguntas)
  await page.getByRole('button', { name: 'Crear sala' }).click()
  await expect(page).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
  await expect(
    page.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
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
  await expect(
    page.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
}

function candidato(page: Page, nombre: string) {
  return page
    .getByRole('group', { name: 'Elige a una persona' })
    .getByRole('button', { name: new RegExp(escaparRegex(nombre)) })
}

async function votarPor(page: Page, nombre: string): Promise<void> {
  await candidato(page, nombre).click()
  await expect(
    page.getByText(`Tu voto: ${nombre} (privado)`),
  ).toBeVisible()
}

async function cambiarVoto(
  page: Page,
  anterior: string,
  nuevo: string,
): Promise<void> {
  await candidato(page, nuevo).click()
  await expect(page.getByText(`Tu voto: ${nuevo} (privado)`)).toBeVisible()
  await expect(candidato(page, nuevo)).toHaveAttribute('aria-pressed', 'true')
  await expect(candidato(page, anterior)).toHaveAttribute(
    'aria-pressed',
    'false',
  )
}

async function enviarPregunta(page: Page, texto: string): Promise<void> {
  await page.getByRole('button', { name: 'Aportar pregunta' }).click()
  const area = page.getByRole('textbox', { name: 'Pregunta' })
  await area.fill(texto)
  await page.getByRole('button', { name: 'Enviar pregunta' }).click()
  await expect(page.getByText('Pregunta enviada')).toBeVisible()
  await expect(area).toHaveValue('')
}

async function comprobarProgreso(
  pagina: Page,
  emitidos: number,
  total: number,
): Promise<void> {
  const texto = `${emitidos} de ${total} han votado`
  await expect(pagina.getByText(texto)).toBeVisible()
  const barra = pagina.getByRole('progressbar', { name: 'Votos recibidos' })
  await expect(barra).toHaveAttribute('aria-valuenow', String(emitidos))
  await expect(barra).toHaveAttribute('aria-valuemax', String(total))
  const bloque = pagina.locator('.progreso-votos')
  expect((await bloque.innerText()).trim()).toBe(texto)
}

async function comprobarTvSinPrivados(tv: Page): Promise<void> {
  await expect(tv.getByText(/Tu voto|privado/)).toHaveCount(0)
  await expect(tv.locator('[aria-pressed]')).toHaveCount(0)
  await expect(tv.getByRole('button')).toHaveCount(0)
  await expect(tv.getByRole('link')).toHaveCount(0)
  await expect(tv.locator('input, textarea, select')).toHaveCount(0)
}

async function comprobarPodio(
  pagina: Page,
  pregunta: string,
  esperado: Array<{ nombre: string; porcentaje: number }>,
  ausentes: string[] = [],
): Promise<void> {
  const podio = pagina.getByRole('region', { name: 'Podio' })
  await expect(podio).toBeVisible()
  await expect(podio.locator('.podio__pregunta')).toHaveText(pregunta)
  if (esperado.length === 0) {
    await expect(podio.locator('.podio__vacio')).toHaveText(
      'Nadie votó en esta ronda.',
    )
    await expect(podio.getByRole('list', { name: 'Podio' })).toHaveCount(0)
  } else {
    await expect(podio.locator('.podio__vacio')).toHaveCount(0)
    const filas = podio
      .getByRole('list', { name: 'Podio' })
      .getByRole('listitem')
    await expect(filas).toHaveCount(esperado.length)
    expect(await podio.locator('.podio__nombre').allTextContents()).toEqual(
      esperado.map((entrada) => entrada.nombre),
    )
    expect(await podio.locator('.podio__porcentaje').allTextContents()).toEqual(
      esperado.map((entrada) => `${entrada.porcentaje} %`),
    )
  }
  for (const nombre of ausentes) {
    await expect(podio).not.toContainText(nombre)
  }
  await expect(podio).not.toContainText(/aciertos|puntos|privado|\bvotos\b/i)
  await expect(podio.getByRole('button')).toHaveCount(0)
  await expect(podio.getByRole('link')).toHaveCount(0)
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

async function comprobarClasificacionFinal(
  pagina: Page,
  esperada: string[],
): Promise<void> {
  await expect(
    pagina.getByRole('heading', { name: 'Partida finalizada' }),
  ).toBeVisible()
  expect(await lecturaClasificacion(pagina)).toEqual(esperada)
  const lista = pagina.getByRole('list', { name: 'Clasificación final' })
  await expect(lista.getByRole('listitem')).toHaveCount(esperada.length)
  await expect(lista).not.toContainText('Televisión')
  const region = pagina.getByRole('region', {
    name: 'Clasificación final',
  })
  await expect(region).not.toContainText('%')
  await expect(region).not.toContainText(/porcentaje|historial|votos/i)
  await expect(pagina.getByRole('button')).toHaveCount(0)
  await expect(
    pagina.getByRole('link', { name: 'Salir al inicio' }),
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

test('recorrido multijugador: ejemplo de GAME_RULES, cola A→X→Y→B, pausa, empate y final', async ({
  browser,
  baseURL,
}, testInfo) => {
  test.setTimeout(90_000)
  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL)
    const contextoMaria = await abrirContexto(browser, baseURL, MOVIL)
    const contextoPablo = await abrirContexto(browser, baseURL, MOVIL)
    const contextoLaura = await abrirContexto(browser, baseURL, MOVIL)
    const contextoCarlos = await abrirContexto(browser, baseURL, MOVIL)
    const contextoTV = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(
      contextoHost,
      contextoMaria,
      contextoPablo,
      contextoLaura,
      contextoCarlos,
      contextoTV,
    )
    const host = await contextoHost.newPage()
    const maria = await contextoMaria.newPage()
    const pablo = await contextoPablo.newPage()
    const laura = await contextoLaura.newPage()
    const carlos = await contextoCarlos.newPage()
    const tv = await contextoTV.newPage()

    const auditoriaHost = auditar(host, 'anfitrion_jugador')
    const auditoriaMaria = auditar(maria, 'jugador')
    const auditoriaPablo = auditar(pablo, 'jugador')
    const auditoriaLaura = auditar(laura, 'jugador')
    const auditoriaCarlos = auditar(carlos, 'jugador')
    const auditoriaTV = auditar(tv, 'observador')
    const auditorias = {
      auditoriaHost,
      auditoriaMaria,
      auditoriaPablo,
      auditoriaLaura,
      auditoriaCarlos,
      auditoriaTV,
    }

    const pin = await crearSala(host, `${PREGUNTA_A}\n${PREGUNTA_B}`)
    await entrarComoJugador(maria, pin, 'María', 'Gato')
    await entrarComoJugador(pablo, pin, 'Pablo', 'Osa')
    await entrarComoJugador(laura, pin, 'Laura', 'Tortuga')
    await entrarComoJugador(carlos, pin, 'Carlos', 'Conejo')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('5/20')).toBeVisible()
    await expect(
      host.getByRole('button', { name: 'Iniciar partida' }),
    ).toBeEnabled()

    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    const paginasJugador = [host, maria, pablo, laura, carlos]
    const paginasTodos = [...paginasJugador, tv]
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_A, { exact: true }),
      ).toBeVisible()
    }
    await comprobarProgreso(tv, 0, 5)
    await comprobarTvSinPrivados(tv)
    await expect(
      tv.getByRole('list', { name: 'Candidatos' }).getByRole('listitem'),
    ).toHaveCount(5)
    for (const nombre of ['Héctor', 'María', 'Pablo', 'Laura', 'Carlos']) {
      await expect(
        tv
          .getByRole('list', { name: 'Candidatos' })
          .getByRole('listitem')
          .filter({ hasText: nombre }),
      ).toBeVisible()
    }

    // Cola colaborativa FIFO: con A activa y B pendiente entran X y después Y.
    const revisionAntesAportes = ultimaRevision(auditoriaTV)
    await enviarPregunta(laura, PREGUNTA_X)
    await enviarPregunta(pablo, PREGUNTA_Y)
    await expect
      .poll(() => ultimaRevision(auditoriaTV))
      .toBeGreaterThan(revisionAntesAportes)
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByText(PREGUNTA_A, { exact: true }),
      ).toBeVisible()
      await expect(pagina.getByText(PREGUNTA_X)).toHaveCount(0)
      await expect(pagina.getByText(PREGUNTA_Y)).toHaveCount(0)
    }
    expect(
      auditoriaTV.snapshots.every(
        (snapshot) => snapshot.pregunta === null || snapshot.pregunta === PREGUNTA_A,
      ),
    ).toBe(true)

    // Ronda 1 (ejemplo_base): votos María, María, Héctor, María y Pablo.
    await votarPor(host, 'María')
    await comprobarProgreso(tv, 1, 5)
    await comprobarTvSinPrivados(tv)
    await expect(
      host.locator('.papeleta__candidato[aria-pressed="true"]'),
    ).toHaveCount(1)
    for (const otra of [maria, pablo, laura, carlos]) {
      await expect(otra.locator('[aria-pressed="true"]')).toHaveCount(0)
      await expect(otra.getByText(/Tu voto|privado/)).toHaveCount(0)
    }

    await votarPor(maria, 'María')
    await comprobarProgreso(tv, 2, 5)

    // Pablo vota primero a Laura y lo cambia a Héctor: no duplica el progreso.
    await votarPor(pablo, 'Laura')
    await comprobarProgreso(tv, 3, 5)
    await expect(
      pablo.getByText('Tu voto: Laura (privado)'),
    ).toBeVisible()
    await expect(host.getByText('Laura (privado)')).toHaveCount(0)
    await expect(maria.getByText('Laura (privado)')).toHaveCount(0)
    await expect(tv.getByText('Laura (privado)')).toHaveCount(0)
    await cambiarVoto(pablo, 'Laura', 'Héctor')
    await comprobarProgreso(tv, 3, 5)
    await expect(pablo.locator('[aria-pressed="true"]')).toHaveCount(1)
    await expect(host.locator('[aria-pressed="true"]')).toHaveCount(1)
    await expect(tv.getByText(/Tu voto|privado/)).toHaveCount(0)
    expect(
      auditoriaPablo.comandos
        .map((comando) => comando.nombre)
        .filter((nombre) => nombre === 'votar' || nombre === 'cambiar_voto'),
    ).toEqual(['votar', 'cambiar_voto'])
    await expect
      .poll(() =>
        auditoriaPablo.snapshots
          .filter((snapshot) => snapshot.votoPropio !== null)
          .map((snapshot) => snapshot.votoPropio)
          .at(-1),
      )
      .toBe('Héctor')

    // Pausa: votos congelados, papeleta bloqueada y TV sin controles.
    await host.getByRole('button', { name: 'Pausar' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Partida en pausa' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(
          'En pausa · La votación está en pausa. Los votos emitidos se conservan.',
        ),
      ).toBeVisible()
    }
    await expect(
      host.getByText('Tu voto guardado: María (privado)'),
    ).toBeVisible()
    await expect(
      pablo.getByText('Tu voto guardado: Héctor (privado)'),
    ).toBeVisible()
    await expect(
      maria.getByText('Tu voto guardado: María (privado)'),
    ).toBeVisible()
    await expect(host.getByRole('button', { name: 'Reanudar' })).toBeVisible()
    await expect(host.getByRole('button', { name: 'Cerrar ronda' })).toHaveCount(0)
    await comprobarProgreso(tv, 3, 5)
    await comprobarTvSinPrivados(tv)
    for (const pagina of paginasJugador) {
      const botones = pagina
        .getByRole('group', { name: 'Elige a una persona' })
        .getByRole('button')
      await expect(botones).toHaveCount(5)
      for (let i = 0; i < 5; i += 1) {
        await expect(botones.nth(i)).toBeDisabled()
      }
    }
    for (const pagina of [maria, pablo, laura, carlos]) {
      await expect(
        pagina.getByRole('button', { name: 'Reanudar' }),
      ).toHaveCount(0)
    }
    await expect
      .poll(() => auditoriaTV.snapshots.at(-1)?.pausaActiva)
      .toBe(true)

    // Recarga del anfitrión en pausa: misma identidad, voto y estado.
    await host.reload()
    await expect(
      host.getByRole('heading', { name: 'Partida en pausa' }),
    ).toBeVisible()
    await expect(host.getByText('Jugando como Héctor')).toBeVisible()
    await expect(
      host.getByText('Tu voto guardado: María (privado)'),
    ).toBeVisible()
    await expect(host.getByRole('button', { name: 'Reanudar' })).toBeVisible()
    await expect
      .poll(() => auditoriaHost.autenticaciones)
      .toBeGreaterThanOrEqual(2)
    await comprobarProgreso(tv, 3, 5)

    await host.getByRole('button', { name: 'Reanudar' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_A, { exact: true }),
      ).toBeVisible()
    }
    await expect(host.getByText('Tu voto: María (privado)')).toBeVisible()
    await expect(pablo.getByText('Tu voto: Héctor (privado)')).toBeVisible()
    await comprobarProgreso(tv, 3, 5)

    await votarPor(laura, 'María')
    await comprobarProgreso(tv, 4, 5)
    await votarPor(carlos, 'Pablo')
    await comprobarProgreso(tv, 5, 5)
    await comprobarTvSinPrivados(tv)
    const votoEsperado: Record<string, string> = {
      Héctor: 'María',
      María: 'María',
      Pablo: 'Héctor',
      Laura: 'María',
      Carlos: 'Pablo',
    }
    for (const pagina of paginasJugador) {
      const nombrePropio = await pagina
        .locator('.perfil-propio span')
        .last()
        .innerText()
        .then((texto) => texto.replace('Jugando como ', '').trim())
      const esperado = votoEsperado[nombrePropio]
      if (!esperado) throw new Error(`Jugador desconocido: ${nombrePropio}`)
      await expect(
        pagina.getByText(`Tu voto: ${esperado} (privado)`),
      ).toBeVisible()
      await expect(
        pagina.locator('.papeleta__candidato[aria-pressed="true"]'),
      ).toHaveCount(1)
      await expect(pagina.getByText(/\(privado\)/)).toHaveCount(1)
    }

    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    await expect(tv.locator('.podio')).toHaveAttribute('data-revelar', 'true')
    await expect(tv.locator('.podio')).toHaveAttribute('data-centrar', 'true')
    await tv.screenshot({
      path: testInfo.outputPath('pegatinas-tv.png'),
      animations: 'disabled',
      fullPage: true,
    })
    const podioRonda1 = [
      { nombre: 'María', porcentaje: 60 },
      { nombre: 'Héctor', porcentaje: 20 },
      { nombre: 'Pablo', porcentaje: 20 },
    ]
    for (const pagina of paginasTodos) {
      await comprobarPodio(
        pagina,
        PREGUNTA_A,
        podioRonda1,
        ['Laura', 'Carlos'],
      )
      await expect(pagina.getByText('Clasificación final')).toHaveCount(0)
    }
    await expect(
      host
        .getByRole('region', { name: 'Controles de dirección' })
        .getByRole('button', { name: 'Siguiente' }),
    ).toBeVisible()
    await comprobarTvSinPrivados(tv)
    await sinScrollHorizontal(host)
    await sinScrollHorizontal(tv)

    // Avance manual a X (primer aporte preferente).
    await host.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_X, { exact: true }),
      ).toBeVisible()
      await expect(pagina.getByRole('region', { name: 'Podio' })).toHaveCount(0)
      await expect(pagina.getByText(PREGUNTA_A)).toHaveCount(0)
    }
    await comprobarProgreso(tv, 0, 5)

    // Ronda X (empate_primero): 2/2/1 -> 40/40/20, empate en cabeza.
    const votosEmpate: Array<[Page, string]> = [
      [host, 'María'],
      [maria, 'Pablo'],
      [pablo, 'María'],
      [laura, 'Pablo'],
      [carlos, 'Héctor'],
    ]
    for (let i = 0; i < votosEmpate.length; i += 1) {
      const [pagina, candidatoElegido] = votosEmpate[i]!
      await votarPor(pagina, candidatoElegido)
      await comprobarProgreso(tv, i + 1, 5)
    }
    await comprobarTvSinPrivados(tv)
    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    const podioEmpate = [
      { nombre: 'María', porcentaje: 40 },
      { nombre: 'Pablo', porcentaje: 40 },
      { nombre: 'Héctor', porcentaje: 20 },
    ]
    for (const pagina of paginasTodos) {
      await comprobarPodio(
        pagina,
        PREGUNTA_X,
        podioEmpate,
        ['Laura', 'Carlos'],
      )
    }
    await tv.screenshot({
      path: testInfo.outputPath('multijugador-tv.png'),
      animations: 'disabled',
      fullPage: true,
    })

    // Avance manual a Y (segundo aporte preferente).
    await host.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_Y, { exact: true }),
      ).toBeVisible()
    }
    await comprobarProgreso(tv, 0, 5)

    // Ronda Y sin votos: podio vacío, sin puntos, y avance a B.
    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
      await comprobarPodio(pagina, PREGUNTA_Y, [])
    }
    await host.getByRole('button', { name: 'Siguiente' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_B, { exact: true }),
      ).toBeVisible()
    }
    await comprobarProgreso(tv, 0, 5)

    // Ronda B abierta: todos votan, pero finalizar durante la ronda descarta
    // el turno sin repartir puntos ni podio.
    for (const pagina of paginasJugador) {
      await votarPor(pagina, 'Pablo')
    }
    await comprobarProgreso(tv, 5, 5)
    await host.getByRole('button', { name: 'Más opciones' }).click()
    await host.getByRole('button', { name: 'Finalizar partida' }).click()
    const dialogo = host.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    await expect(dialogo).toContainText(
      'La ronda actual se descartará sin puntos ni podio',
    )
    await dialogo.getByRole('button', { name: 'Finalizar partida' }).click()

    const clasificacionEsperada = [
      '1.º Héctor 2 aciertos',
      '1.º María 2 aciertos',
      '1.º Laura 2 aciertos',
      '4.º Pablo 1 acierto',
      '5.º Carlos 0 aciertos',
    ]
    for (const pagina of paginasTodos) {
      await comprobarClasificacionFinal(pagina, clasificacionEsperada)
      await expect(
        pagina.locator('.clasificacion-final__ganadores'),
      ).toHaveText('Ganadores: Héctor, María, Laura')
    }
    await expect(
      host.getByRole('region', { name: 'Controles de dirección' }),
    ).toHaveCount(0)
    await expect(host.getByText(/Aportar pregunta/)).toHaveCount(0)
    await sinScrollHorizontal(host)
    await sinScrollHorizontal(tv)
    await host.screenshot({
      path: testInfo.outputPath('multijugador-final-movil.png'),
      fullPage: true,
    })
    await tv.screenshot({
      path: testInfo.outputPath('multijugador-final-tv.png'),
      fullPage: true,
    })

    for (const [nombre, auditoria] of Object.entries(auditorias)) {
      await expect
        .poll(() => auditoria.snapshots.at(-1)?.fase)
        .toBe('finalizado')
      comprobarAuditoria(auditoria)
      expect(
        preguntasEnRonda(auditoria),
        `orden de preguntas en ${nombre}`,
      ).toEqual([PREGUNTA_A, PREGUNTA_X, PREGUNTA_Y, PREGUNTA_B])
      const resultados = auditoria.snapshots
        .filter((snapshot) => snapshot.fase === 'resultado')
        .map((snapshot) => snapshot.pregunta)
      expect(resultados, `resultados en ${nombre}`).toEqual([
        PREGUNTA_A,
        PREGUNTA_X,
        PREGUNTA_Y,
      ])
      const final = auditoria.snapshots.at(-1)
      expect(final?.fase).toBe('finalizado')
      expect(final?.clasificacion).toEqual([
        { posicion: 1, nombre: 'Héctor', aciertos: 2 },
        { posicion: 1, nombre: 'María', aciertos: 2 },
        { posicion: 1, nombre: 'Laura', aciertos: 2 },
        { posicion: 4, nombre: 'Pablo', aciertos: 1 },
        { posicion: 5, nombre: 'Carlos', aciertos: 0 },
      ])
    }

    for (const snapshot of auditoriaTV.snapshots) {
      expect(snapshot.jugadorNombre).toBeNull()
      expect(snapshot.votoPropio).toBeNull()
      expect(snapshot.controlesClaves).toBeNull()
      expect(snapshot.puedeVotar).toBe(false)
      expect(snapshot.puedeAportar).toBe(false)
    }
    expect(auditoriaTV.comandos).toEqual([])
    expect(auditoriaHost.snapshots.every((s) => s.controlesClaves?.join(',') === CLAVES_CONTROLES.join(','))).toBe(true)
    for (const auditoria of [
      auditoriaMaria,
      auditoriaPablo,
      auditoriaLaura,
      auditoriaCarlos,
    ]) {
      expect(
        auditoria.snapshots.every((snapshot) => snapshot.controlesClaves === null),
      ).toBe(true)
      expect(
        auditoria.comandos.some((comando) =>
          COMANDOS_DIRECCION.includes(comando.nombre),
        ),
      ).toBe(false)
    }
    expect(
      auditoriaHost.comandos
        .map((comando) => comando.nombre)
        .filter((nombre) => COMANDOS_DIRECCION.includes(nombre)),
    ).toEqual([
      'iniciar_partida',
      'pausar',
      'reanudar',
      'cerrar_ronda',
      'siguiente',
      'cerrar_ronda',
      'siguiente',
      'cerrar_ronda',
      'siguiente',
      'finalizar',
    ])
    expect(
      auditoriaHost.comandos.filter((comando) => comando.nombre === 'votar'),
    ).toHaveLength(3)

    for (const [pagina, auditoria] of [
      [host, auditoriaHost],
      [maria, auditoriaMaria],
      [pablo, auditoriaPablo],
      [laura, auditoriaLaura],
      [carlos, auditoriaCarlos],
      [tv, auditoriaTV],
    ] as const) {
      await comprobarPaginaSinSecretos(pagina, pin)
      expect(auditoria.errores).toEqual([])
    }
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})

test('alta tardía y recarga conservan identidad, voto y elegibilidad en la ronda siguiente', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(60_000)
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

    const auditoriaHost = auditar(host, 'anfitrion_jugador')
    const auditoriaAna = auditar(ana, 'jugador')
    const auditoriaBruno = auditar(bruno, 'jugador')
    const auditoriaCarla = auditar(carla, 'jugador')
    const auditoriaDaniel = auditar(daniel, 'jugador')
    const auditoriaTV = auditar(tv, 'observador')

    const pin = await crearSala(
      host,
      `${PREGUNTA_UNO}\n${PREGUNTA_DOS}`,
    )
    await entrarComoJugador(ana, pin, 'Ana', 'Gato')
    await entrarComoJugador(bruno, pin, 'Bruno', 'Búho')
    await entrarComoJugador(carla, pin, 'Carla', 'Tortuga')
    await entrarComoTv(tv, pin)
    await expect(host.getByText('4/20')).toBeVisible()
    await host.getByRole('button', { name: 'Iniciar partida' }).click()

    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_UNO, { exact: true }),
      ).toBeVisible()
    }
    await comprobarProgreso(tv, 0, 4)
    await comprobarTvSinPrivados(tv)

    await votarPor(host, 'Ana')
    await votarPor(ana, 'Ana')
    await comprobarProgreso(tv, 2, 4)

    // Recarga de una invitada que ya votó: conserva identidad y voto sin
    // duplicar jugador, voto ni progreso.
    await ana.reload()
    await expect(
      ana.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(ana.getByText('Jugando como Ana')).toBeVisible()
    await expect(ana.getByText('Tu voto: Ana (privado)')).toBeVisible()
    await expect
      .poll(() => auditoriaAna.autenticaciones)
      .toBeGreaterThanOrEqual(2)
    await comprobarProgreso(tv, 2, 4)
    await expect
      .poll(
        () =>
          auditoriaAna.comandos.filter(
            (comando) =>
              comando.nombre === 'votar' ||
              comando.nombre === 'cambiar_voto',
          ).length,
      )
      .toBe(1)

    // Alta tardía durante la ronda: entra, ve la ronda en solo lectura y no
    // cuenta en el total de votantes congelados.
    await entrarComoJugador(
      daniel,
      pin,
      'Daniel',
      'Lechuza',
      'Ronda en curso',
    )
    await expect(
      daniel.getByText(
        'Entraste tarde: en esta ronda no votas; sí en la siguiente.',
      ),
    ).toBeVisible()
    await expect(
      daniel.getByText(PREGUNTA_UNO, { exact: true }),
    ).toBeVisible()
    await expect(daniel.getByText('Sin voto en esta ronda.')).toBeVisible()
    const botonesDaniel = daniel
      .getByRole('group', { name: 'Elige a una persona' })
      .getByRole('button')
    await expect(botonesDaniel).toHaveCount(4)
    for (let i = 0; i < 4; i += 1) {
      await expect(botonesDaniel.nth(i)).toBeDisabled()
    }
    await expect(
      daniel.getByRole('button', { name: 'Aportar pregunta' }),
    ).toBeVisible()
    await expect
      .poll(() => auditoriaDaniel.snapshots.length)
      .toBeGreaterThan(0)
    await expect
      .poll(() => auditoriaDaniel.snapshots.at(-1)?.puedeVotar)
      .toBe(false)
    await comprobarProgreso(tv, 2, 4)
    await expect(
      tv.getByRole('list', { name: 'Candidatos' }).getByRole('listitem'),
    ).toHaveCount(4)
    await expect(tv.getByText('Daniel')).toHaveCount(0)

    // Recarga del alta tardía: sigue en la misma ronda sin voto ni candidatura.
    await daniel.reload()
    await expect(
      daniel.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(
      daniel.getByText(
        'Entraste tarde: en esta ronda no votas; sí en la siguiente.',
      ),
    ).toBeVisible()
    await expect(
      daniel.getByText('Sin voto en esta ronda.'),
    ).toBeVisible()
    await expect(
      daniel
        .getByRole('group', { name: 'Elige a una persona' })
        .getByRole('button'),
    ).toHaveCount(4)
    await expect
      .poll(() => auditoriaDaniel.autenticaciones)
      .toBeGreaterThanOrEqual(2)
    expect(auditoriaDaniel.comandos).toEqual([])
    await comprobarProgreso(tv, 2, 4)

    await host.getByRole('button', { name: 'Cerrar ronda' }).click()
    for (const pagina of [host, ana, bruno, carla, daniel, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible()
    }
    await comprobarPodio(
      tv,
      PREGUNTA_UNO,
      [{ nombre: 'Ana', porcentaje: 100 }],
      ['Bruno', 'Carla', 'Daniel', 'Héctor'],
    )
    await host.getByRole('button', { name: 'Siguiente' }).click()

    // En la siguiente ronda Daniel ya es candidato y votante.
    for (const pagina of [host, ana, bruno, carla, daniel, tv]) {
      await expect(
        pagina.getByRole('heading', { name: 'Ronda en curso' }),
      ).toBeVisible()
      await expect(
        pagina.getByText(PREGUNTA_DOS, { exact: true }),
      ).toBeVisible()
    }
    await comprobarProgreso(tv, 0, 5)
    await expect(
      tv.getByRole('list', { name: 'Candidatos' }).getByRole('listitem'),
    ).toHaveCount(5)
    await expect(tv.getByRole('list', { name: 'Candidatos' })).toContainText('Daniel')
    await expect(candidato(host, 'Daniel')).toBeVisible()
    await expect(
      daniel.getByText('Entraste tarde: en esta ronda no votas; sí en la siguiente.'),
    ).toHaveCount(0)
    const botonesDanielRonda2 = daniel
      .getByRole('group', { name: 'Elige a una persona' })
      .getByRole('button')
    await expect(botonesDanielRonda2).toHaveCount(5)
    for (let i = 0; i < 5; i += 1) {
      await expect(botonesDanielRonda2.nth(i)).toBeEnabled()
    }
    await expect
      .poll(() => auditoriaDaniel.snapshots.at(-1)?.progreso?.total)
      .toBe(5)
    await expect
      .poll(() => auditoriaDaniel.snapshots.at(-1)?.puedeVotar)
      .toBe(true)
    await votarPor(daniel, 'Ana')
    await comprobarProgreso(tv, 1, 5)
    await expect
      .poll(() => auditoriaDaniel.snapshots.at(-1)?.votoPropio)
      .toBe('Ana')
    await comprobarTvSinPrivados(tv)

    for (const auditoria of [
      auditoriaHost,
      auditoriaAna,
      auditoriaBruno,
      auditoriaCarla,
      auditoriaDaniel,
      auditoriaTV,
    ]) {
      await expect
        .poll(() => auditoria.snapshots.at(-1)?.rondaNumero)
        .toBe(2)
      comprobarAuditoria(auditoria)
    }
    expect(
      auditoriaHost.comandos.filter(
        (comando) => comando.nombre === 'votar',
      ),
    ).toHaveLength(1)
    expect(auditoriaTV.comandos).toEqual([])
    for (const auditoria of [
      auditoriaAna,
      auditoriaBruno,
      auditoriaCarla,
      auditoriaDaniel,
    ]) {
      expect(
        auditoria.comandos.some((comando) =>
          COMANDOS_DIRECCION.includes(comando.nombre),
        ),
      ).toBe(false)
      expect(
        auditoria.snapshots.every(
          (snapshot) => snapshot.controlesClaves === null,
        ),
      ).toBe(true)
    }

    for (const [pagina, auditoria] of [
      [host, auditoriaHost],
      [ana, auditoriaAna],
      [bruno, auditoriaBruno],
      [carla, auditoriaCarla],
      [daniel, auditoriaDaniel],
      [tv, auditoriaTV],
    ] as const) {
      await comprobarPaginaSinSecretos(pagina, pin)
      expect(auditoria.errores).toEqual([])
    }
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
