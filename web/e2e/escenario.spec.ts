import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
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
const DIRECTORIO_CAPTURAS =
  process.env.VISUAL_CAPTURAS_DIR ??
  path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    '../../build/capturas/entrega',
  )
const FIXTURE = JSON.parse(
  fs.readFileSync(
    path.resolve(
      path.dirname(fileURLToPath(import.meta.url)),
      '../../internal/transporte/escenario_preguntas.json',
    ),
    'utf8',
  ),
) as {
  version: number
  descripcion: string
  preguntas: Array<{ texto: string; tono: string }>
}
const PREGUNTA_PULLA = FIXTURE.preguntas[0]!.texto
const PREGUNTA_CARINO = FIXTURE.preguntas[1]!.texto
const PREGUNTA_EMPATE = FIXTURE.preguntas[2]!.texto
const PREGUNTA_USUARIO = '¿Quién propone siempre el plan del viernes?'
const PATRON_SECRETO = /sr_[A-Za-z0-9_-]{43,}/
const ASPECTOS = ['feliz', 'tirita', 'ojo_morado', 'vendas', 'alma']
const REACCIONES = ['palazo', 'curacion', 'ninguna']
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
const REACCION_POR_RONDA: Array<{
  pregunta: string
  podio: Array<{
    nombre: string
    avatar: string
    porcentaje: number
    aspecto: string
    reaccion: string
  }>
}> = [
  {
    pregunta: PREGUNTA_PULLA,
    podio: [
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 100,
        aspecto: 'tirita',
        reaccion: 'palazo',
      },
    ],
  },
  {
    pregunta: PREGUNTA_CARINO,
    podio: [
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 75,
        aspecto: 'feliz',
        reaccion: 'curacion',
      },
      {
        nombre: 'Bruno',
        avatar: 'osa',
        porcentaje: 25,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
    ],
  },
  {
    pregunta: PREGUNTA_USUARIO,
    podio: [
      {
        nombre: 'Héctor',
        avatar: 'zorro',
        porcentaje: 50,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
      {
        nombre: 'Bruno',
        avatar: 'osa',
        porcentaje: 25,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
      {
        nombre: 'Carla',
        avatar: 'buho',
        porcentaje: 25,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
    ],
  },
  {
    pregunta: PREGUNTA_EMPATE,
    podio: [
      {
        nombre: 'Bruno',
        avatar: 'osa',
        porcentaje: 50,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
      {
        nombre: 'Carla',
        avatar: 'buho',
        porcentaje: 50,
        aspecto: 'feliz',
        reaccion: 'ninguna',
      },
    ],
  },
]
const CLASIFICACION_ESPERADA = [
  {
    posicion: 1,
    nombre: 'Ana',
    avatar: 'gato',
    aspecto: 'feliz',
    aciertos: 4,
  },
  {
    posicion: 1,
    nombre: 'Bruno',
    avatar: 'osa',
    aspecto: 'feliz',
    aciertos: 4,
  },
  {
    posicion: 3,
    nombre: 'Héctor',
    avatar: 'zorro',
    aspecto: 'feliz',
    aciertos: 3,
  },
  {
    posicion: 4,
    nombre: 'Carla',
    avatar: 'buho',
    aspecto: 'feliz',
    aciertos: 2,
  },
]
const CAPTURAS_ESCENARIO = [
  'portada-movil.png',
  'portada-tv.png',
  'escenario-lobby-movil.png',
  'escenario-lobby-tv.png',
  'escenario-pulla-movil.png',
  'escenario-pulla-tv.png',
  'escenario-palazo-movil.png',
  'escenario-palazo-tv.png',
  'escenario-carino-movil.png',
  'escenario-carino-tv.png',
  'escenario-curacion-movil.png',
  'escenario-curacion-tv.png',
  'escenario-neutro-movil.png',
  'escenario-neutro-tv.png',
  'escenario-empate-movil.png',
  'escenario-empate-tv.png',
  'escenario-final-movil.png',
  'escenario-final-tv.png',
]
const SECUENCIAS_ESPERADAS = [
  ...['palazo', 'curacion'].flatMap((reaccion) =>
    ['movil', 'tv'].flatMap((vista) =>
      [1, 2, 3, 4, 5, 6].map(
        (indice) =>
          `secuencia-${reaccion}-${vista}-${String(indice).padStart(2, '0')}.png`,
      ),
    ),
  ),
]

interface Auditoria {
  rol: string
  recibidos: string[]
  comandos: string[]
  framesInvalidos: number
  recibioSecreto: boolean
  envioSecreto: boolean
  autenticaciones: number
  autenticacionesValidas: number
  errores: string[]
}

function textoPayload(payload: string | Buffer): string {
  return typeof payload === 'string' ? payload : payload.toString('utf8')
}

function auditar(page: Page, rol: string): Auditoria {
  const auditoria: Auditoria = {
    rol,
    recibidos: [],
    comandos: [],
    framesInvalidos: 0,
    recibioSecreto: false,
    envioSecreto: false,
    autenticaciones: 0,
    autenticacionesValidas: 0,
    errores: [],
  }
  page.on('websocket', (ws) => {
    ws.on('framesent', (evento) => {
      try {
        const texto = textoPayload(evento.payload)
        const mensaje = JSON.parse(texto) as Record<string, unknown>
        if (mensaje.tipo === 'autenticar') {
          auditoria.autenticaciones += 1
          if (
            typeof mensaje.credencial === 'string' &&
            PATRON_SECRETO.test(mensaje.credencial)
          ) {
            auditoria.autenticacionesValidas += 1
          }
          return
        }
        if (PATRON_SECRETO.test(texto)) {
          auditoria.envioSecreto = true
          return
        }
        if (mensaje.tipo === 'comando') {
          auditoria.comandos.push(String(mensaje.nombre))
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
        auditoria.recibidos.push(texto)
        if (mensaje.tipo === 'error') {
          auditoria.errores.push(String(mensaje.codigo))
        }
      } catch {
        auditoria.framesInvalidos += 1
      }
    })
  })
  return auditoria
}

function clavesProhibidas(valor: unknown, ruta = ''): string[] {
  if (valor === null || typeof valor !== 'object') return []
  if (Array.isArray(valor)) {
    return valor.flatMap((hijo, indice) =>
      clavesProhibidas(hijo, `${ruta}[${indice}]`),
    )
  }
  const prohibidas = [
    'credencial',
    'credenciales',
    'secretos',
    'votos',
    'total_votos',
    'abstenciones',
    'distribucion',
    'recuento',
    'desglose',
    'autor',
    'autores',
    'propuesto_por',
    'pendientes',
    'preguntas_pendientes',
    'siguiente_pregunta',
    'puntos',
    'ego',
    'dano',
    'daño',
    'delta',
    'deltas',
    'tono',
    'pulla',
    'carino',
  ]
  const resultado: string[] = []
  for (const [clave, hijo] of Object.entries(
    valor as Record<string, unknown>,
  )) {
    const rutaHija = ruta === '' ? clave : `${ruta}.${clave}`
    if (
      prohibidas.includes(clave) ||
      (clave === 'voto' && !rutaHija.startsWith('tu.'))
    ) {
      resultado.push(rutaHija)
    }
    resultado.push(...clavesProhibidas(hijo, rutaHija))
  }
  return resultado
}

function contar(texto: string, buscado: string): number {
  return texto.split(buscado).length - 1
}

function preguntasDistintas(auditoria: Auditoria): string[] {
  const preguntas: string[] = []
  for (const texto of auditoria.recibidos) {
    const mensaje = JSON.parse(texto) as Record<string, unknown>
    if (mensaje.tipo !== 'snapshot') continue
    const ronda = mensaje.ronda as Record<string, unknown> | null
    const resultado = mensaje.resultado as Record<string, unknown> | null
    const pregunta = ronda
      ? String(ronda.pregunta)
      : resultado
        ? String(resultado.pregunta)
        : null
    if (pregunta !== null && preguntas.at(-1) !== pregunta) {
      preguntas.push(pregunta)
    }
  }
  return preguntas
}

function comprobarAuditoria(auditoria: Auditoria, nombre: string): void {
  expect(auditoria.framesInvalidos, `${nombre}: frames inválidos`).toBe(0)
  expect(auditoria.recibioSecreto, `${nombre}: WS recibió secreto`).toBe(false)
  expect(auditoria.envioSecreto, `${nombre}: WS envió secreto`).toBe(false)
  expect(auditoria.errores, `${nombre}: errores WS`).toEqual([])
  expect(auditoria.autenticaciones, `${nombre}: autenticaciones`).toBeGreaterThanOrEqual(1)
  expect(auditoria.autenticacionesValidas).toBe(auditoria.autenticaciones)
  expect(auditoria.recibidos.length, `${nombre}: sin snapshots`).toBeGreaterThan(0)
  expect(preguntasDistintas(auditoria), `${nombre}: orden de preguntas`).toEqual([
    PREGUNTA_PULLA,
    PREGUNTA_CARINO,
    PREGUNTA_USUARIO,
    PREGUNTA_EMPATE,
  ])

  const resultados = new Map<string, unknown>()
  let snapshotFinal: Record<string, unknown> | null = null
  for (const texto of auditoria.recibidos) {
    const mensaje = JSON.parse(texto) as Record<string, unknown>
    expect(clavesProhibidas(mensaje), `${nombre}: claves prohibidas`).toEqual([])
    if (mensaje.tipo === 'error') {
      expect(mensaje.codigo, `${nombre}: error inesperado`).toBeUndefined()
      continue
    }
    if (mensaje.tipo === 'confirmacion') continue
    expect(mensaje.tipo, `${nombre}: tipo de mensaje`).toBe('snapshot')
    expect(Object.keys(mensaje).sort(), `${nombre}: claves del snapshot`).toEqual(
      CLAVES_SNAPSHOT,
    )
    const tu = mensaje.tu as Record<string, unknown>
    expect(Object.keys(tu).sort(), `${nombre}: claves de tu`).toEqual(CLAVES_TU)
    expect(tu.rol, `${nombre}: rol`).toBe(auditoria.rol)
    const fase = String(mensaje.fase)
    const voto = tu.voto as Record<string, unknown> | null
    if (voto === null) {
      expect(contar(texto, '"candidato_id"'), `${nombre}: candidato_id sin voto`).toBe(0)
    } else {
      expect(contar(texto, '"candidato_id"'), `${nombre}: un solo voto propio`).toBe(1)
      expect(typeof voto.ronda_id, `${nombre}: ronda del voto`).toBe('string')
    }
    if (fase !== 'resultado') {
      expect(texto, `${nombre}: reacción fuera del podio`).not.toMatch(
        /"reaccion"|"palazo"|"curacion"/,
      )
      expect(mensaje.resultado).toBeNull()
    } else {
      const resultado = mensaje.resultado as Record<string, unknown>
      expect(resultado).not.toBeNull()
      const clavesResultado = Object.keys(resultado).sort()
      expect(clavesResultado, `${nombre}: claves de resultado`).toEqual([
        'podio',
        'pregunta',
        'ronda_id',
      ])
      expect(mensaje.ronda).toBeNull()
      expect(mensaje.plazo).toBeNull()
      expect(mensaje.lobby).toBeNull()
      expect(voto).toBeNull()
      const podio = resultado.podio as Array<Record<string, unknown>>
      const esperado = REACCION_POR_RONDA.find(
        (entrada) => entrada.pregunta === resultado.pregunta,
      )
      expect(esperado, `${nombre}: resultado inesperado`).toBeDefined()
      expect(podio, `${nombre}: podio`).toEqual(esperado!.podio)
      for (const entrada of podio) {
        expect(Object.keys(entrada).sort()).toEqual([
          'aspecto',
          'avatar',
          'nombre',
          'porcentaje',
          'reaccion',
        ])
        expect(ASPECTOS).toContain(String(entrada.aspecto))
        expect(REACCIONES).toContain(String(entrada.reaccion))
      }
      resultados.set(String(resultado.ronda_id), podio)
    }
    if (fase !== 'finalizado') {
      expect(mensaje.clasificacion).toBeNull()
      expect(texto, `${nombre}: aciertos antes del final`).not.toContain('"aciertos"')
      expect(texto, `${nombre}: posición antes del final`).not.toContain('"posicion"')
    } else {
      snapshotFinal = mensaje
      expect(texto, `${nombre}: reacción en final`).not.toMatch(
        /"reaccion"|"palazo"|"curacion"/,
      )
      expect(mensaje.ronda).toBeNull()
      expect(mensaje.resultado).toBeNull()
      expect(mensaje.plazo).toBeNull()
      expect(mensaje.lobby).toBeNull()
      expect(mensaje.clasificacion).toEqual(CLASIFICACION_ESPERADA)
    }
    if (auditoria.rol === 'observador') {
      expect(tu.jugador).toBeNull()
      expect(voto).toBeNull()
      expect(tu.controles).toBeNull()
      expect(tu.puede_votar).toBe(false)
      expect(tu.puede_aportar).toBe(false)
      expect(texto).not.toContain('"candidato_id"')
    }
    if (auditoria.rol === 'jugador') {
      expect(tu.controles).toBeNull()
    }
  }
  expect(resultados.size, `${nombre}: resultados recibidos`).toBe(4)
  expect(snapshotFinal, `${nombre}: snapshot final`).not.toBeNull()
  if (auditoria.rol === 'observador') {
    expect(auditoria.comandos, `${nombre}: comandos de TV`).toEqual([])
  }
}

function extraerPin(url: string): string {
  const coincidencia = /\/j\/([A-Z0-9]{6})$/.exec(new URL(url).pathname)
  if (!coincidencia?.[1]) throw new Error(`URL sin PIN: ${url}`)
  return coincidencia[1]
}

function escaparRegex(texto: string): string {
  return texto.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

async function abrirContexto(
  browser: Browser,
  baseURL: string | undefined,
  viewport = MOVIL,
  hasTouch = false,
): Promise<BrowserContext> {
  return browser.newContext({
    baseURL: baseURL ?? URL_BASE_POR_DEFECTO,
    viewport,
    hasTouch,
  })
}

async function capturar(
  page: Page,
  nombre: string,
  opciones: { fullPage?: boolean; animations?: 'allow' | 'disabled' } = {},
): Promise<void> {
  const ruta = path.join(DIRECTORIO_CAPTURAS, nombre)
  await page.screenshot({
    path: ruta,
    fullPage: opciones.fullPage ?? true,
    animations: opciones.animations ?? 'disabled',
  })
  expect(fs.statSync(ruta).size, `${nombre} vacío`).toBeGreaterThan(0)
}

async function capturarSecuencia(
  paginas: Array<{ page: Page; vista: 'movil' | 'tv' }>,
  reaccion: 'palazo' | 'curacion',
  inicio: number,
): Promise<void> {
  const objetivos = [150, 1750, 2050, 2300, 2550, 3100]
  for (let i = 0; i < objetivos.length; i += 1) {
    const espera = objetivos[i]! - (Date.now() - inicio)
    if (espera > 0) await paginas[0]!.page.waitForTimeout(espera)
    const indice = String(i + 1).padStart(2, '0')
    await Promise.all(
      paginas.map(async ({ page, vista }) => {
        const ruta = path.join(
          DIRECTORIO_CAPTURAS,
          `secuencia-${reaccion}-${vista}-${indice}.png`,
        )
        await page.screenshot({
          path: ruta,
          fullPage: false,
          animations: 'allow',
        })
        expect(fs.statSync(ruta).size).toBeGreaterThan(0)
      }),
    )
  }
}

function candidato(page: Page, nombre: string) {
  return page
    .getByRole('group', { name: 'Elige a una persona' })
    .getByRole('button', { name: new RegExp(escaparRegex(nombre)) })
}

function filaPodio(page: Page, nombre: string) {
  return page
    .getByRole('region', { name: 'Podio' })
    .getByRole('list', { name: 'Podio' })
    .getByRole('listitem')
    .filter({ hasText: nombre })
}

async function comprobarPodio(
  page: Page,
  pregunta: string,
  esperado: Array<{
    nombre: string
    porcentaje: number
    aspecto: string
    reaccion: string
  }>,
  conReaccion = true,
): Promise<void> {
  const podio = page.getByRole('region', { name: 'Podio' })
  await expect(podio).toBeVisible()
  await expect(podio.locator('.podio__pregunta')).toHaveText(pregunta)
  const filas = podio.getByRole('list', { name: 'Podio' }).getByRole('listitem')
  await expect(filas).toHaveCount(esperado.length)
  expect(await podio.locator('.podio__nombre').allTextContents()).toEqual(
    esperado.map((entrada) => entrada.nombre),
  )
  expect(await podio.locator('.podio__porcentaje').allTextContents()).toEqual(
    esperado.map((entrada) => `${entrada.porcentaje} %`),
  )
  for (const entrada of esperado) {
    const fila = filaPodio(page, entrada.nombre)
    await expect(fila).toHaveCount(1)
    await expect(fila.locator('.avatar')).toHaveAttribute(
      'data-aspecto',
      entrada.aspecto,
    )
    if (entrada.reaccion === 'ninguna') {
      await expect(fila.locator('.avatar[data-reaccion]')).toHaveCount(0)
      await expect(fila.locator('.podio__reaccion')).toHaveCount(0)
    } else if (conReaccion) {
      await expect(fila.locator('.avatar')).toHaveAttribute(
        'data-reaccion',
        entrada.reaccion === 'palazo' ? 'golpe' : 'carino',
      )
    } else {
      await expect(fila.locator('.avatar[data-reaccion]')).toHaveCount(0)
      await expect(fila.locator('.podio__reaccion')).toHaveCount(1)
    }
  }
  await expect(podio).not.toContainText(/aciertos|puntos|privado|\bvotos\b/i)
  await expect(podio.getByRole('button')).toHaveCount(0)
  await expect(podio.getByRole('link')).toHaveCount(0)
}

async function comprobarSinIndicadores(
  page: Page,
  contexto: string,
  opciones: { permitirFinal?: boolean; permitirProgreso?: boolean } = {},
): Promise<void> {
  const datos = await page.evaluate(() => {
    const texto = document.body.innerText
    const html = document.documentElement.innerHTML
    const atributos = Array.from(document.querySelectorAll('*')).flatMap(
      (elemento) => Array.from(elemento.attributes).map((a) => a.name),
    )
    return { texto, html, atributos }
  })
  expect(datos.texto, `${contexto}: indicador de ego o daño`).not.toMatch(
    /\b(ego|daño|daños|dano|deltas?|vida|vidas|herida|heridas|dolor|puntos|medidor|medidores)\b/i,
  )
  if (!opciones.permitirFinal) {
    expect(datos.texto, `${contexto}: clasificación o aciertos antes del final`).not.toMatch(
      /\b(aciertos?|clasificación final)\b/i,
    )
  }
  const prohibidos = datos.atributos.filter((nombre) =>
    /^(data-)?(ego|dano|daño|delta|deltas|vida|herida|dolor|puntos|medidor)$/i.test(
      nombre,
    ),
  )
  expect(prohibidos, `${contexto}: atributos de daño`).toEqual([])
  expect(datos.html, `${contexto}: html con ego o daño`).not.toMatch(
    /\b(ego|daño|daños|dano|deltas?|puntos)\b/i,
  )
  if (!opciones.permitirProgreso) {
    const medidores = await page
      .locator('progress, meter, output, [role="progressbar"]')
      .count()
    expect(medidores, `${contexto}: medidores en resultado/final`).toBe(0)
  }
}

async function comprobarSinSecretos(page: Page, pin: string): Promise<void> {
  const resultado = await page.evaluate((pinSala) => {
    const patron = /sr_[A-Za-z0-9_-]{43,}/
    const html = document.documentElement.innerHTML
    const url = location.href
    const credencial = sessionStorage.getItem(
      `sin-rencores:sesion:${pinSala}`,
    )
    const local = Object.values({ ...localStorage }).join(' ')
    return {
      credencialGuardada:
        credencial !== null && /^sr_[A-Za-z0-9_-]{43,}$/.test(credencial),
      secretoEnDomOUrl:
        patron.test(html) ||
        patron.test(url) ||
        (credencial !== null &&
          (html.includes(credencial) || url.includes(credencial))),
      secretoEnLocalStorage: patron.test(local),
      sinQueryNiHash: location.search === '' && location.hash === '',
      rutaDeSala: location.pathname === `/j/${pinSala}`,
    }
  }, pin)
  expect(resultado.credencialGuardada).toBe(true)
  expect(resultado.secretoEnDomOUrl).toBe(false)
  expect(resultado.secretoEnLocalStorage).toBe(false)
  expect(resultado.sinQueryNiHash).toBe(true)
  expect(resultado.rutaDeSala).toBe(true)
}

async function leerClasificacion(page: Page): Promise<
  Array<{
    posicion: number
    nombre: string
    avatar: string
    aspecto: string
    aciertos: number
  }>
> {
  return page
    .getByRole('list', { name: 'Clasificación final' })
    .locator('li')
    .evaluateAll((filas) =>
      filas.map((fila) => ({
        posicion: Number.parseInt(
          fila.querySelector('.clasificacion-final__posicion')?.textContent ?? '',
          10,
        ),
        nombre:
          fila.querySelector('.clasificacion-final__nombre')?.textContent?.trim() ??
          '',
        avatar: fila.querySelector('.avatar')?.getAttribute('data-avatar') ?? '',
        aspecto:
          fila.querySelector('.avatar')?.getAttribute('data-aspecto') ?? '',
        aciertos: Number.parseInt(
          fila.querySelector('.clasificacion-final__aciertos')?.textContent ?? '',
          10,
        ),
      })),
    )
}

async function ingresarJugador(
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

async function ingresarTV(page: Page, pin: string): Promise<void> {
  await page.goto('/tv')
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Entrar como TV' }).click()
  await expect(page).toHaveURL(new RegExp(`/j/${pin}$`))
  await expect(page.getByRole('heading', { name: 'Sala de espera' })).toBeVisible()
}

async function votarRonda(
  votos: Array<[Page, string]>,
): Promise<void> {
  for (let i = 0; i < votos.length; i += 1) {
    const [pagina, eleccion] = votos[i]!
    await candidato(pagina, eleccion).click()
    if (i < votos.length - 1) {
      await expect(
        pagina.getByText(`Tu voto: ${eleccion} (privado)`),
      ).toBeVisible()
    }
  }
}

async function esperarResultado(paginas: Page[]): Promise<number> {
  await Promise.all(
    paginas.map((pagina) =>
      expect(
        pagina.getByRole('heading', { name: 'Resultado de la ronda' }),
      ).toBeVisible(),
    ),
  )
  return Date.now()
}

async function esperarRonda(paginas: Page[], pregunta: string): Promise<void> {
  for (const pagina of paginas) {
    await expect(
      pagina.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(pagina.getByText(pregunta, { exact: true })).toBeVisible()
  }
}

test('partida de demostración: portada, pulla, cariño, pregunta propia neutra, empate, reconexión y final', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(180_000)
  expect(FIXTURE.version).toBe(1)
  expect(FIXTURE.preguntas.map((pregunta) => pregunta.tono)).toEqual([
    'pulla',
    'carino',
    'neutra',
  ])
  expect(PREGUNTA_USUARIO).not.toBe(PREGUNTA_PULLA)
  expect(PREGUNTA_USUARIO).not.toBe(PREGUNTA_CARINO)
  expect(PREGUNTA_USUARIO).not.toBe(PREGUNTA_EMPATE)
  fs.mkdirSync(DIRECTORIO_CAPTURAS, { recursive: true })
  for (const archivo of [
    ...CAPTURAS_ESCENARIO,
    ...SECUENCIAS_ESPERADAS,
    'escenario-evidencia.json',
  ]) {
    fs.rmSync(path.join(DIRECTORIO_CAPTURAS, archivo), { force: true })
  }

  const contextos: BrowserContext[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL, true)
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

    const auditoriaHost = auditar(host, 'anfitrion_jugador')
    const auditoriaAna = auditar(ana, 'jugador')
    const auditoriaBruno = auditar(bruno, 'jugador')
    const auditoriaCarla = auditar(carla, 'jugador')
    const auditoriaTV = auditar(tv, 'observador')
    const auditorias = {
      anfitrion: auditoriaHost,
      ana: auditoriaAna,
      bruno: auditoriaBruno,
      carla: auditoriaCarla,
      television: auditoriaTV,
    }

    // Portada: cuatro toques reales en móvil y TV, sin cifras ni medidores.
    for (const [pagina, vista, tocar] of [
      [
        host,
        'movil',
        async () => {
          await host.touchscreen.tap(8, 8)
        },
      ],
      [
        tv,
        'tv',
        async () => {
          await tv.mouse.click(10, 500)
        },
      ],
    ] as const) {
      await pagina.goto('/')
      await expect(pagina.getByRole('heading', { level: 1 })).toHaveText(
        'Sin Rencores',
      )
      for (const [indice, esperado] of [
        'Sin Rencores.',
        'Sin Rencores..',
        'Sin Rencores...',
        'Sin Rencores...?',
      ].entries()) {
        await tocar()
        await expect(pagina.getByRole('heading', { level: 1 })).toHaveText(
          esperado,
        )
        if (indice === 3) {
          await expect(pagina.locator('.pandilla')).toHaveAttribute(
            'data-desconfianza',
            'true',
          )
          for (const id of ['zorro', 'gato', 'rana']) {
            await expect(
              pagina.locator(`.pandilla .avatar[data-avatar="${id}"]`),
            ).toHaveAttribute('data-desconfianza', 'true')
          }
          await expect(pagina.locator('.portada__queja')).toHaveCount(0)
        }
      }
      const texto = await pagina.locator('body').innerText()
      expect(texto, `portada ${vista}: cifras visibles`).not.toMatch(/[0-9]/)
      await expect(
        pagina.locator(
          'progress, meter, output, [role="progressbar"], .avatar[data-aspecto="alma"]',
        ),
      ).toHaveCount(0)
      await comprobarSinIndicadores(pagina, `portada ${vista}`)
      if (vista === 'movil') {
        await expect(
          host.locator('.pandilla .avatar[data-avatar="zorro"]'),
        ).toHaveAttribute('data-aspecto', 'ojo_morado')
      }
      await capturar(pagina, `portada-${vista}.png`)
    }

    // Creación real desde el móvil con las preguntas de ejemplo del entorno
    // de pruebas: el binario de escenario les asigna los tonos prefijados.
    await host.goto('/crear')
    await expect(
      host.getByRole('heading', { name: 'Crea una sala' }),
    ).toBeVisible()
    await host.getByLabel('Nombre').fill('Héctor')
    await host.getByRole('radio', { name: 'Zorro' }).check()
    await host.getByRole('radio', { name: 'Sin límite' }).check()
    await host.getByRole('radio', { name: 'Mis preguntas' }).check()
    await host
      .getByLabel('Lista propia (solo propias o mezcla)')
      .fill([PREGUNTA_PULLA, PREGUNTA_CARINO, PREGUNTA_EMPATE].join('\n'))
    await host.getByRole('button', { name: 'Crear sala' }).click()
    await expect(host).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
    await expect(
      host.getByRole('heading', { name: 'Sala de espera' }),
    ).toBeVisible()
    const pin = extraerPin(host.url())

    await ingresarJugador(ana, pin, 'Ana', 'Gato')
    await ingresarJugador(bruno, pin, 'Bruno', 'Osa')
    await ingresarJugador(carla, pin, 'Carla', 'Búho')
    await ingresarTV(tv, pin)
    await expect(host.getByText('4/20')).toBeVisible()
    await expect(
      host.getByRole('button', { name: 'Iniciar partida' }),
    ).toBeEnabled()
    for (const pagina of [host, ana, bruno, carla, tv]) {
      await expect(pagina.getByText(PREGUNTA_PULLA)).toHaveCount(0)
      await expect(pagina.getByText(PREGUNTA_CARINO)).toHaveCount(0)
    }
    await capturar(host, 'escenario-lobby-movil.png')
    await capturar(tv, 'escenario-lobby-tv.png')

    // Ronda 1: pulla unánime sobre Ana; todos los candidatos empiezan felices.
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    const paginasJugador = [host, ana, bruno, carla]
    const paginasTodos = [...paginasJugador, tv]
    await esperarRonda(paginasTodos, PREGUNTA_PULLA)
    await expect(host.getByRole('group', { name: 'Elige a una persona' }).getByRole('button')).toHaveCount(4)
    for (const pagina of paginasJugador) {
      const botones = pagina
        .getByRole('group', { name: 'Elige a una persona' })
        .getByRole('button')
      for (let i = 0; i < 4; i += 1) {
        await expect(botones.nth(i).locator('.avatar')).toHaveAttribute(
          'data-aspecto',
          'feliz',
        )
      }
    }
    await expect(tv.getByText('0 de 4 han votado')).toBeVisible()
    await expect(
      tv.locator('.candidatos-pasivos .avatar[data-aspecto="feliz"]'),
    ).toHaveCount(4)
    await comprobarSinIndicadores(host, 'ronda pulla móvil')
    await comprobarSinIndicadores(tv, 'ronda pulla TV', { permitirProgreso: true })

    await candidato(host, 'Ana').click()
    await expect(host.getByText('Tu voto: Ana (privado)')).toBeVisible()
    await expect(
      host.locator('.papeleta__candidato[aria-pressed="true"]'),
    ).toHaveCount(1)
    for (const otra of [ana, bruno, carla]) {
      await expect(otra.locator('[aria-pressed="true"]')).toHaveCount(0)
      await expect(otra.getByText(/\(privado\)/)).toHaveCount(0)
    }
    await expect(tv.getByText(/Tu voto|privado/)).toHaveCount(0)
    await expect(tv.getByText('1 de 4 han votado')).toBeVisible()
    await expect(tv.locator('[aria-pressed]')).toHaveCount(0)
    await capturar(host, 'escenario-pulla-movil.png')
    await capturar(tv, 'escenario-pulla-tv.png')

    await votarRonda([
      [ana, 'Ana'],
      [bruno, 'Ana'],
      [carla, 'Ana'],
    ])
    const inicioPalazo = await esperarResultado(paginasTodos)
    await capturarSecuencia(
      [
        { page: host, vista: 'movil' },
        { page: tv, vista: 'tv' },
      ],
      'palazo',
      inicioPalazo,
    )
    for (const pagina of paginasTodos) {
      await comprobarPodio(pagina, PREGUNTA_PULLA, REACCION_POR_RONDA[0]!.podio)
    }
    for (const pagina of [host, tv]) {
      const filaAna = filaPodio(pagina, 'Ana')
      await expect(filaAna.locator('.avatar')).toHaveAttribute(
        'data-reaccion',
        'golpe',
      )
      await expect(filaAna.locator('.podio__reaccion')).toHaveText(
        'Recibe un palazo.',
      )
      await expect(filaAna).toHaveAttribute('data-consenso', 'alto')
      await expect(filaAna.locator('.avatar__palo')).toHaveCount(1)
      await expect(filaAna.locator('.avatar__impacto')).toHaveCount(1)
    }
    await expect(tv.getByRole('button')).toHaveCount(0)
    await expect(tv.locator('input, textarea, select')).toHaveCount(0)
    await comprobarSinIndicadores(host, 'resultado palazo móvil')
    await comprobarSinIndicadores(tv, 'resultado palazo TV')
    await capturar(host, 'escenario-palazo-movil.png')
    await capturar(tv, 'escenario-palazo-tv.png')

    // Reconexión de la TV en resultado: mismo podio y aspecto, sin repetir el
    // impacto ni la animación.
    await tv.reload()
    await expect(
      tv.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()
    await comprobarPodio(tv, PREGUNTA_PULLA, REACCION_POR_RONDA[0]!.podio, false)
    await expect(tv.locator('.podio')).not.toHaveAttribute('data-revelar')
    await expect(tv.locator('.avatar[data-reaccion]')).toHaveCount(0)
    await expect(
      filaPodio(tv, 'Ana').locator('.avatar'),
    ).toHaveAttribute('data-aspecto', 'tirita')
    await expect(tv.getByText('Recibe un palazo.')).toHaveCount(1)

    await host.getByRole('button', { name: 'Siguiente' }).click()
    await esperarRonda(paginasTodos, PREGUNTA_CARINO)
    for (const pagina of paginasJugador) {
      await expect(
        pagina
          .getByRole('group', { name: 'Elige a una persona' })
          .locator('.avatar[data-avatar="gato"]'),
      ).toHaveAttribute('data-aspecto', 'tirita')
    }
    await expect(
      tv.locator('.candidatos-pasivos .avatar[data-avatar="gato"]'),
    ).toHaveAttribute('data-aspecto', 'tirita')

    // Pregunta propia de un jugador sin tono: queda pendiente y no se
    // atribuye a nadie ni se muestra hasta que el anfitrión avance.
    await bruno.getByRole('button', { name: 'Aportar pregunta' }).click()
    const areaPregunta = bruno.getByRole('textbox', { name: 'Pregunta' })
    await areaPregunta.fill(PREGUNTA_USUARIO)
    await bruno.getByRole('button', { name: 'Enviar pregunta' }).click()
    await expect(bruno.getByText('Pregunta enviada')).toBeVisible()
    await expect(areaPregunta).toHaveValue('')
    for (const pagina of paginasTodos) {
      await expect(pagina.getByText(PREGUNTA_USUARIO)).toHaveCount(0)
    }
    await capturar(host, 'escenario-carino-movil.png')
    await capturar(tv, 'escenario-carino-tv.png')

    // Cariño al mismo personaje (Ana): 3 de 4 votos, 75 %, sube de tirita a
    // feliz y solo la líder reacciona con curación; Bruno queda sin reacción.
    await votarRonda([
      [host, 'Ana'],
      [ana, 'Ana'],
      [bruno, 'Ana'],
      [carla, 'Bruno'],
    ])
    const inicioCuracion = await esperarResultado(paginasTodos)
    await capturarSecuencia(
      [
        { page: host, vista: 'movil' },
        { page: tv, vista: 'tv' },
      ],
      'curacion',
      inicioCuracion,
    )
    for (const pagina of paginasTodos) {
      await comprobarPodio(pagina, PREGUNTA_CARINO, REACCION_POR_RONDA[1]!.podio)
    }
    for (const pagina of [host, tv]) {
      const filaAna = filaPodio(pagina, 'Ana')
      await expect(filaAna.locator('.avatar')).toHaveAttribute(
        'data-aspecto',
        'feliz',
      )
      await expect(filaAna.locator('.avatar')).toHaveAttribute(
        'data-reaccion',
        'carino',
      )
      await expect(filaAna.locator('.avatar__corazon')).toHaveCount(3)
      await expect(filaAna.locator('.podio__reaccion')).toHaveText(
        'Recibe una muestra de cariño.',
      )
      await expect(filaAna).toHaveAttribute('data-consenso', 'alto')
      const filaBruno = filaPodio(pagina, 'Bruno')
      await expect(filaBruno.locator('.avatar')).toHaveAttribute(
        'data-aspecto',
        'feliz',
      )
      await expect(filaBruno.locator('.avatar[data-reaccion]')).toHaveCount(0)
      await expect(filaBruno.locator('.podio__reaccion')).toHaveCount(0)
    }
    await comprobarSinIndicadores(host, 'resultado curación móvil')
    await comprobarSinIndicadores(tv, 'resultado curación TV')
    await capturar(host, 'escenario-curacion-movil.png')
    await capturar(tv, 'escenario-curacion-tv.png')

    // Reconexión del anfitrión en resultado: conserva identidad, controles,
    // podio y aspecto, y no vuelve a reproducir la curación.
    await host.reload()
    await expect(
      host.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()
    await comprobarPodio(host, PREGUNTA_CARINO, REACCION_POR_RONDA[1]!.podio, false)
    await expect(host.locator('.podio')).not.toHaveAttribute('data-revelar')
    await expect(host.locator('.avatar[data-reaccion]')).toHaveCount(0)
    await expect(
      host.getByRole('region', { name: 'Controles de dirección' }).getByRole(
        'button',
        { name: 'Siguiente' },
      ),
    ).toBeVisible()
    await expect(host.getByText('Jugando como Héctor')).toBeVisible()

    // Ronda 3: la pregunta propia sin tono se consume y su resultado es
    // neutro (sin reacción ni cambio de aspecto).
    await host.getByRole('button', { name: 'Siguiente' }).click()
    await esperarRonda(paginasTodos, PREGUNTA_USUARIO)
    for (const pagina of paginasJugador) {
      await expect(pagina.getByText(PREGUNTA_USUARIO, { exact: true })).toBeVisible()
    }
    await expect(tv.getByText(PREGUNTA_USUARIO, { exact: true })).toBeVisible()
    await votarRonda([
      [host, 'Carla'],
      [ana, 'Héctor'],
      [bruno, 'Héctor'],
      [carla, 'Bruno'],
    ])
    await esperarResultado(paginasTodos)
    for (const pagina of paginasTodos) {
      await comprobarPodio(pagina, PREGUNTA_USUARIO, REACCION_POR_RONDA[2]!.podio)
      await expect(pagina.locator('.avatar[data-reaccion]')).toHaveCount(0)
      await expect(pagina.locator('.podio__reaccion')).toHaveCount(0)
    }
    await comprobarSinIndicadores(host, 'resultado neutro móvil')
    await comprobarSinIndicadores(tv, 'resultado neutro TV')
    await capturar(host, 'escenario-neutro-movil.png')
    await capturar(tv, 'escenario-neutro-tv.png')

    // Ronda 4: empate 50/50 en la pregunta neutra del fixture; sin reacción.
    await host.getByRole('button', { name: 'Siguiente' }).click()
    await esperarRonda(paginasTodos, PREGUNTA_EMPATE)
    await votarRonda([
      [host, 'Bruno'],
      [ana, 'Bruno'],
      [bruno, 'Carla'],
      [carla, 'Carla'],
    ])
    await esperarResultado(paginasTodos)
    for (const pagina of paginasTodos) {
      await comprobarPodio(pagina, PREGUNTA_EMPATE, REACCION_POR_RONDA[3]!.podio)
      await expect(pagina.locator('.avatar[data-reaccion]')).toHaveCount(0)
      const filas = pagina
        .getByRole('region', { name: 'Podio' })
        .getByRole('list', { name: 'Podio' })
        .getByRole('listitem')
      await expect(filas).toHaveCount(2)
      const niveles = await filas.evaluateAll((nodos) =>
        nodos.map((nodo) => nodo.getAttribute('data-nivel')),
      )
      expect(new Set(niveles).size).toBe(1)
    }
    await comprobarSinIndicadores(host, 'resultado empate móvil')
    await comprobarSinIndicadores(tv, 'resultado empate TV')
    await capturar(host, 'escenario-empate-movil.png')
    await capturar(tv, 'escenario-empate-tv.png')

    // Final: clasificación intacta, idéntica en todos los dispositivos, con
    // los aspectos conservados y sin controles ni reacciones.
    await host.getByRole('button', { name: 'Finalizar', exact: true }).click()
    const dialogo = host.getByRole('dialog', { name: '¿Finalizar la partida?' })
    await expect(dialogo).toBeVisible()
    await dialogo.getByRole('button', { name: 'Finalizar partida' }).click()
    for (const pagina of paginasTodos) {
      await expect(
        pagina.getByRole('heading', { name: 'Partida finalizada' }),
      ).toBeVisible()
      expect(await leerClasificacion(pagina)).toEqual(CLASIFICACION_ESPERADA)
      await expect(
        pagina.locator('.clasificacion-final__ganadores'),
      ).toHaveText('Ganadores: Ana, Bruno')
      await expect(pagina.getByRole('button')).toHaveCount(0)
      await expect(pagina.getByRole('textbox')).toHaveCount(0)
      await expect(pagina.getByText(/Recibe un palazo|Recibe una muestra/)).toHaveCount(0)
      await comprobarSinIndicadores(pagina, 'final', { permitirFinal: true })
    }
    await expect(
      host.getByRole('link', { name: 'Salir al inicio' }),
    ).toBeVisible()
    await expect(
      tv.getByRole('link', { name: 'Salir al inicio' }),
    ).toBeVisible()
    await capturar(host, 'escenario-final-movil.png')
    await capturar(tv, 'escenario-final-tv.png')

    // Auditoría de frames WebSocket y de privacidad por rol.
    for (const [nombre, auditoria] of Object.entries(auditorias)) {
      await expect
        .poll(() =>
          JSON.parse(auditoria.recibidos.at(-1) ?? '{}').fase ?? '',
        )
        .toBe('finalizado')
      comprobarAuditoria(auditoria, nombre)
    }
    expect(auditoriaTV.comandos).toEqual([])
    expect(
      auditoriaHost.comandos.filter((nombre) =>
        [
          'iniciar_partida',
          'siguiente',
          'finalizar',
        ].includes(nombre),
      ),
    ).toEqual(['iniciar_partida', 'siguiente', 'siguiente', 'siguiente', 'finalizar'])
    for (const auditoria of [
      auditoriaAna,
      auditoriaBruno,
      auditoriaCarla,
    ]) {
      expect(auditoria.comandos).not.toContain('siguiente')
      expect(auditoria.comandos).not.toContain('finalizar')
      expect(auditoria.comandos).not.toContain('pausar')
    }
    expect(auditoriaBruno.comandos).toContain('aportar_pregunta')

    for (const pagina of paginasTodos) {
      await comprobarSinSecretos(pagina, pin)
    }

    const evidencia = {
      vista: 'portada y partida de demostración SR-31',
      fixture: 'internal/transporte/escenario_preguntas.json (solo -tags escenario)',
      resoluciones: {
        movil: `${MOVIL.width}x${MOVIL.height}`,
        tv: `${TELEVISION.width}x${TELEVISION.height}`,
      },
      toques_portada: 4,
      preguntas: [
        { texto: PREGUNTA_PULLA, ronda: 1 },
        { texto: PREGUNTA_CARINO, ronda: 2 },
        { texto: PREGUNTA_USUARIO, ronda: 3, origen: 'aporte de jugador' },
        { texto: PREGUNTA_EMPATE, ronda: 4 },
      ],
      rondas: REACCION_POR_RONDA,
      clasificacion: CLASIFICACION_ESPERADA,
      reconexion: {
        television_en_resultado_palazo: 'mismo podio y aspecto tirita, sin repetir golpe',
        anfitrion_en_resultado_curacion:
          'misma identidad, controles y podio feliz, sin repetir curación',
      },
      privacidad: {
        secretosEnDomUrlOLocalStorage: false,
        credencialEnSessionStorage: true,
        sinVotosAjenosEnSnapshots: true,
        sinAutoresNiPendientes: true,
        tvSinControlesNiVoto: true,
        clavesProhibidasEnFrames: [],
      },
      indicadores: {
        egoODanoEnDomOFrames: false,
        medidoresEnPodioOFinal: 0,
        clasificacionSoloEnFinal: true,
      },
      capturas: CAPTURAS_ESCENARIO,
      secuencias: SECUENCIAS_ESPERADAS,
    }
    const evidenciaTexto = `${JSON.stringify(evidencia, null, 2)}\n`
    expect(evidenciaTexto).not.toMatch(PATRON_SECRETO)
    expect(evidenciaTexto).not.toContain(pin)
    fs.writeFileSync(
      path.join(DIRECTORIO_CAPTURAS, 'escenario-evidencia.json'),
      evidenciaTexto,
    )
  } finally {
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
