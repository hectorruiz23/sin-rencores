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
const PREGUNTA_LARGA =
  'Cuando el grupo lleva más de una hora esperando y nadie se decide por un restaurante, ¿quién suele sacar el móvil, proponer una opción concreta y ponerse en marcha aunque el resto siga dudando?'
const PREGUNTA_DOS = '¿Quién propone el siguiente plan?'
const NOMBRE_ANFITRION = 'Marta'
const IDENTIDADES = [
  'María Fernanda de Vega',
  'Pablo Alejandro Martínez',
  'Carla',
  'Diego',
  'Elena',
  'Fabio',
  'Gabi',
  'Hugo',
  'Irene',
  'Jaime',
  'Kira',
  'Luis',
  'Mabel',
  'Nico',
  'Olga',
  'Laura Isabela Gómez',
  'Quique',
  'Rosa',
  'Tania',
] as const
const AVATARES = [
  'gato',
  'buho',
  'tortuga',
  'lobo',
  'conejo',
  'pato',
  'rana',
  'zebra',
  'pulpo',
  'aguila',
  'lechuza',
  'delfin',
  'panda',
  'koala',
  'osa',
  'zorro',
] as const
const NOMBRES = [NOMBRE_ANFITRION, ...IDENTIDADES]
const DIRECTORIO_CAPTURAS =
  process.env.VISUAL_CAPTURAS_DIR ??
  path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    '../../build/capturas/entrega',
  )

interface JugadorSnapshot {
  id: string
  nombre: string
  avatar: string
}

interface SnapshotBot {
  revision: number
  fase: string
  ronda: {
    id: string
    numero: number
    pregunta: string
    candidatos: JugadorSnapshot[]
  } | null
  tu: {
    voto: { ronda_id: string; candidato_id: string } | null
  }
}

interface Espera {
  pred: (snapshot: SnapshotBot) => boolean
  resolver: (snapshot: SnapshotBot) => void
  rechazar: (error: Error) => void
  temporizador: ReturnType<typeof setTimeout>
}

let contadorComandos = 0

class JugadorSintetico {
  readonly nombre: string
  readonly avatar: string
  readonly errores: Array<{ codigo?: string; mensaje?: string }> = []
  private credencial = ''
  private snapshot: SnapshotBot | null = null
  private revision = 0
  private socket: WebSocket | null = null
  private autenticado = false
  private esperas: Espera[] = []

  constructor(nombre: string, avatar: string) {
    this.nombre = nombre
    this.avatar = avatar
  }

  get ultimo(): SnapshotBot {
    if (!this.snapshot) throw new Error(`Sin snapshot para ${this.nombre}`)
    return this.snapshot
  }

  async conectar(baseUrl: string, pin: string): Promise<void> {
    const respuesta = await fetch(`${baseUrl}/api/salas/${pin}/jugadores`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ nombre: this.nombre, avatar: this.avatar }),
    })
    const cuerpo = (await respuesta.json()) as {
      credencial?: string
      snapshot?: SnapshotBot
    }
    if (respuesta.status !== 201 || !cuerpo.credencial || !cuerpo.snapshot) {
      throw new Error(
        `No se pudo unir ${this.nombre}: ${respuesta.status} ${JSON.stringify(cuerpo)}`,
      )
    }
    this.credencial = cuerpo.credencial
    this.aplicar(cuerpo.snapshot)

    const urlSocket = `${baseUrl.replace(/^http/, 'ws')}/api/salas/${encodeURIComponent(pin)}/ws`
    await new Promise<void>((resolver, rechazar) => {
      const socket = new WebSocket(urlSocket)
      this.socket = socket
      const temporizador = setTimeout(() => {
        rechazar(new Error(`Tiempo agotado autenticando a ${this.nombre}`))
      }, 5_000)
      socket.addEventListener('error', () => {
        clearTimeout(temporizador)
        rechazar(new Error(`Error de WebSocket para ${this.nombre}`))
      })
      socket.addEventListener('open', () => {
        socket.send(
          JSON.stringify({ tipo: 'autenticar', credencial: this.credencial }),
        )
      })
      socket.addEventListener('message', (evento) => {
        const mensaje = JSON.parse(String(evento.data)) as {
          tipo?: string
          codigo?: string
          mensaje?: string
        }
        if (mensaje.tipo === 'snapshot') {
          this.aplicar(mensaje as unknown as SnapshotBot)
          if (!this.autenticado) {
            this.autenticado = true
            clearTimeout(temporizador)
            resolver()
          }
          return
        }
        if (mensaje.tipo === 'error') {
          this.errores.push({
            codigo: mensaje.codigo,
            mensaje: mensaje.mensaje,
          })
        }
      })
    })
  }

  private aplicar(snapshot: SnapshotBot): void {
    if (snapshot.revision < this.revision) return
    this.revision = snapshot.revision
    this.snapshot = snapshot
    for (const espera of [...this.esperas]) {
      if (!espera.pred(snapshot)) continue
      clearTimeout(espera.temporizador)
      this.esperas = this.esperas.filter((otra) => otra !== espera)
      espera.resolver(snapshot)
    }
  }

  esperar(
    pred: (snapshot: SnapshotBot) => boolean,
    timeoutMs = 5_000,
  ): Promise<SnapshotBot> {
    if (this.snapshot && pred(this.snapshot)) {
      return Promise.resolve(this.snapshot)
    }
    return new Promise((resolver, rechazar) => {
      const espera: Espera = {
        pred,
        resolver,
        rechazar,
        temporizador: setTimeout(() => {
          this.esperas = this.esperas.filter((otra) => otra !== espera)
          rechazar(
            new Error(
              `Tiempo agotado esperando a ${this.nombre}: ${JSON.stringify(this.errores)}`,
            ),
          )
        }, timeoutMs),
      }
      this.esperas.push(espera)
    })
  }

  async votarPor(nombreCandidato: string): Promise<void> {
    const snapshot = this.ultimo
    if (!snapshot.ronda) throw new Error(`Sin ronda para ${this.nombre}`)
    const candidato = snapshot.ronda.candidatos.find(
      (entrada) => entrada.nombre === nombreCandidato,
    )
    if (!candidato) {
      throw new Error(
        `No existe el candidato ${nombreCandidato} en la ronda de ${this.nombre}`,
      )
    }
    const yaVoto =
      snapshot.tu.voto !== null &&
      snapshot.tu.voto.ronda_id === snapshot.ronda.id
    const revisionPrevia = snapshot.revision
    contadorComandos += 1
    const id = `sr25-visual-${Date.now()}-${contadorComandos.toString(36)}`
    this.socket?.send(
      JSON.stringify({
        tipo: 'comando',
        id,
        nombre: yaVoto ? 'cambiar_voto' : 'votar',
        ronda_id: snapshot.ronda.id,
        version: revisionPrevia,
        datos: { candidato_id: candidato.id },
      }),
    )
    await this.esperar((siguiente) => siguiente.revision > revisionPrevia)
  }

  cerrar(): void {
    for (const espera of this.esperas) {
      clearTimeout(espera.temporizador)
      espera.rechazar(new Error(`Conexión cerrada: ${this.nombre}`))
    }
    this.esperas = []
    this.socket?.close()
    this.socket = null
  }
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

function candidato(page: Page, nombre: string) {
  return page
    .getByRole('group', { name: 'Elige a una persona' })
    .getByRole('button', { name: new RegExp(escaparRegex(nombre)) })
}

async function crearSala(page: Page): Promise<string> {
  await page.goto('/crear')
  await expect(
    page.getByRole('heading', { name: 'Crea una sala' }),
  ).toBeVisible()
  await page.getByLabel('Nombre').fill(NOMBRE_ANFITRION)
  await page.getByRole('radio', { name: 'Zorro' }).check()
  await page.getByRole('radio', { name: 'Sin límite' }).check()
  await page.getByRole('radio', { name: 'Mis preguntas' }).check()
  await page
    .getByLabel('Lista propia (solo propias o mezcla)')
    .fill(`${PREGUNTA_LARGA}\n${PREGUNTA_DOS}`)
  await page.getByRole('button', { name: 'Crear sala' }).click()
  await expect(page).toHaveURL(/\/j\/[A-Z0-9]{6}$/)
  await expect(
    page.getByRole('heading', { name: 'Sala de espera' }),
  ).toBeVisible()
  const coincidencia = /\/j\/([A-Z0-9]{6})$/.exec(new URL(page.url()).pathname)
  if (!coincidencia?.[1]) throw new Error('La URL no contiene un PIN')
  return coincidencia[1]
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

async function capturar(page: Page, nombre: string): Promise<void> {
  const ruta = path.join(DIRECTORIO_CAPTURAS, nombre)
  await page.screenshot({ path: ruta, fullPage: true, animations: 'disabled' })
  expect(fs.statSync(ruta).size, `${nombre} vacío`).toBeGreaterThan(0)
}

async function comprobarMovil(page: Page, contexto: string): Promise<void> {
  const medidas = await page.evaluate(() => ({
    viewport: document.documentElement.clientWidth,
    documento: document.documentElement.scrollWidth,
    cuerpo: document.body.scrollWidth,
  }))
  expect(medidas.documento, `${contexto}: scroll horizontal`).toBeLessThanOrEqual(
    medidas.viewport,
  )
  expect(medidas.cuerpo, `${contexto}: cuerpo con scroll horizontal`).toBeLessThanOrEqual(
    medidas.viewport,
  )
}

async function comprobarTV(
  page: Page,
  contexto: string,
  selectorFondo: string,
): Promise<Record<string, number>> {
  const medidas = await page.evaluate((selector) => {
    const elemento = document.querySelector(selector)
    const caja = elemento?.getBoundingClientRect()
    return {
      ancho: window.innerWidth,
      alto: window.innerHeight,
      scrollAlto: document.documentElement.scrollHeight,
      cuerpoAlto: document.body.scrollHeight,
      scrollAncho: document.documentElement.scrollWidth,
      fondo: caja?.bottom ?? -1,
    }
  }, selectorFondo)
  expect(medidas.alto, `${contexto}: alto de viewport`).toBe(1080)
  expect(medidas.ancho, `${contexto}: ancho de viewport`).toBe(1920)
  expect(medidas.scrollAlto, `${contexto}: alto desplazable`).toBeLessThanOrEqual(
    1080,
  )
  expect(medidas.cuerpoAlto, `${contexto}: alto del cuerpo`).toBeLessThanOrEqual(
    1080,
  )
  expect(medidas.scrollAncho, `${contexto}: ancho desplazable`).toBeLessThanOrEqual(
    1920,
  )
  expect(medidas.fondo, `${contexto}: fondo del contenido`).toBeGreaterThan(0)
  expect(
    medidas.fondo,
    `${contexto}: contenido dentro del margen seguro de 54 px`,
  ).toBeLessThanOrEqual(1_080 * 0.95 + 1)
  return medidas
}

async function comprobarNombresCompletos(
  page: Page,
  selector: string,
  nombres: readonly string[],
): Promise<void> {
  const datos = await page.locator(selector).evaluateAll((nodos) =>
    nodos.map((nodo) => {
      const elemento = nodo as HTMLElement
      const rango = document.createRange()
      rango.selectNodeContents(elemento)
      const limite = elemento.getBoundingClientRect()
      return {
        texto: (elemento.textContent ?? '').replace(/\s+/g, ' ').trim(),
        desborda:
          Array.from(rango.getClientRects()).some(rect =>
            rect.left < limite.left - 1 || rect.right > limite.right + 1 ||
            rect.top < limite.top - 2 || rect.bottom > limite.bottom + 2,
          ),
      }
    }),
  )
  expect(datos.length).toBe(nombres.length)
  for (const nombre of nombres) {
    expect(
      datos.some((dato) => dato.texto.includes(nombre)),
      `falta el nombre completo ${nombre} en ${selector}`,
    ).toBe(true)
  }
  expect(
    datos.filter((dato) => dato.desborda).map((dato) => dato.texto),
    `nombres recortados en ${selector}`,
  ).toEqual([])
}

async function comprobarFoco(
  page: Page,
  etiqueta: string,
): Promise<{ ancho: number; desplazamiento: number; color: string }> {
  const datos = await page.evaluate(() => {
    const elemento = document.activeElement as HTMLElement | null
    if (!elemento) throw new Error('Sin elemento enfocado')
    const estilo = getComputedStyle(elemento)
    const contenedor = elemento.closest('.papeleta__candidatos')
    return {
      etiqueta: elemento.textContent?.replace(/\s+/g, ' ').trim() ?? '',
      estiloAncho: estilo.outlineStyle,
      ancho: Number.parseFloat(estilo.outlineWidth),
      desplazamiento: Number.parseFloat(estilo.outlineOffset),
      color: estilo.outlineColor,
      caja: elemento.getBoundingClientRect().toJSON() as DOMRect,
      contenedor: contenedor
        ? (contenedor.getBoundingClientRect().toJSON() as DOMRect)
        : null,
    }
  })
  expect(datos.estiloAncho, `${etiqueta}: estilo de foco`).toBe('solid')
  expect(datos.ancho, `${etiqueta}: grosor de foco`).toBeGreaterThanOrEqual(3)
  expect(
    datos.desplazamiento,
    `${etiqueta}: separación de foco`,
  ).toBeGreaterThanOrEqual(3)
  expect(datos.color, `${etiqueta}: color de foco`).toBe(
    'rgb(65, 36, 187)',
  )
  if (datos.contenedor) {
    const extension = datos.ancho + datos.desplazamiento
    expect(
      datos.caja.top - extension,
      `${etiqueta}: foco recortado arriba`,
    ).toBeGreaterThanOrEqual(datos.contenedor.top)
    expect(
      datos.caja.left - extension,
      `${etiqueta}: foco recortado a la izquierda`,
    ).toBeGreaterThanOrEqual(datos.contenedor.left)
    expect(
      datos.caja.right + extension,
      `${etiqueta}: foco recortado a la derecha`,
    ).toBeLessThanOrEqual(datos.contenedor.right)
    expect(
      datos.caja.bottom + extension,
      `${etiqueta}: foco recortado abajo`,
    ).toBeLessThanOrEqual(datos.contenedor.bottom)
  }
  return {
    ancho: datos.ancho,
    desplazamiento: datos.desplazamiento,
    color: datos.color,
  }
}

async function comprobarMovimientoReducido(
  page: Page,
  contexto: string,
): Promise<string[]> {
  const muestras = await page.evaluate(() => {
    const nodos = Array.from(
      document.querySelectorAll(
        '.boton, .papeleta__candidato, .progreso__barra',
      ),
    )
    return nodos.map((nodo) => {
      const estilo = getComputedStyle(nodo)
      return {
        transicion: estilo.transitionDuration,
        animacion: estilo.animationName,
      }
    })
  })
  expect(muestras.length, `${contexto}: sin nodos animados`).toBeGreaterThan(0)
  for (const muestra of muestras) {
    expect(
      muestra.transicion
        .split(',')
        .every((valor) => Number.parseFloat(valor) === 0),
      `${contexto}: transición con movimiento reducido (${muestra.transicion})`,
    ).toBe(true)
    expect(muestra.animacion, `${contexto}: animación activa`).toBe('none')
  }
  return muestras.map((muestra) => `${muestra.transicion}|${muestra.animacion}`)
}

async function leerClasificacion(
  page: Page,
): Promise<Array<{ posicion: number; nombre: string; aciertos: number }>> {
  return page
    .getByRole('list', { name: 'Clasificación final' })
    .locator('li')
    .evaluateAll((filas) =>
      filas.map((fila) => {
        const posicionTexto =
          fila.querySelector('.clasificacion-final__posicion')?.textContent ?? ''
        const nombre =
          fila.querySelector('.clasificacion-final__nombre')?.textContent?.trim() ??
          ''
        const aciertosTexto =
          fila.querySelector('.clasificacion-final__aciertos')?.textContent ?? ''
        return {
          posicion: Number.parseInt(posicionTexto, 10),
          nombre,
          aciertos: Number.parseInt(aciertosTexto, 10),
        }
      }),
    )
}

test('genera capturas reproducibles y revisa foco, legibilidad, empates, 20 participantes, textos largos y movimiento reducido', async ({
  browser,
  baseURL,
}) => {
  test.setTimeout(180_000)
  expect([...PREGUNTA_LARGA].length).toBeLessThanOrEqual(200)
  for (const nombre of IDENTIDADES) {
    expect([...nombre].length).toBeLessThanOrEqual(24)
  }
  fs.mkdirSync(DIRECTORIO_CAPTURAS, { recursive: true })
  for (const archivo of [
    'lobby-movil.png',
    'lobby-tv.png',
    'votacion-movil.png',
    'votacion-tv.png',
    'pausa-movil.png',
    'pausa-tv.png',
    'podio-movil.png',
    'podio-tv.png',
    'clasificacion-movil.png',
    'clasificacion-tv.png',
    'foco-movil.png',
    'foco-tv.png',
    'movimiento-reducido-movil.png',
    'movimiento-reducido-tv.png',
    'evidencia.json',
    'clasificacion.txt',
  ]) {
    fs.rmSync(path.join(DIRECTORIO_CAPTURAS, archivo), { force: true })
  }

  const urlBase = baseURL ?? URL_BASE_POR_DEFECTO
  const contextos: BrowserContext[] = []
  const bots: JugadorSintetico[] = []
  try {
    const contextoHost = await abrirContexto(browser, baseURL, MOVIL)
    const contextoTv = await abrirContexto(browser, baseURL, TELEVISION)
    contextos.push(contextoHost, contextoTv)
    const host = await contextoHost.newPage()
    const tv = await contextoTv.newPage()

    const pin = await crearSala(host)
    for (let i = 0; i < IDENTIDADES.length; i += 1) {
      const bot = new JugadorSintetico(
        IDENTIDADES[i]!,
        AVATARES[i % AVATARES.length]!,
      )
      bots.push(bot)
      await bot.conectar(urlBase, pin)
    }
    await expect(host.getByText('20/20')).toBeVisible()
    await entrarComoTv(tv, pin)
    await expect(
      tv.getByRole('list', { name: 'Participantes' }).getByRole('listitem'),
    ).toHaveCount(20)

    // Lobby con 20 identidades sintéticas: 4×5 en TV sin desplazamiento.
    const lobbyTV = await tv
      .locator('.lista--columnas')
      .evaluate((lista) => {
        const filas = Array.from(lista.children) as HTMLElement[]
        const tops = new Set(
          filas.map((fila) => Math.round(fila.getBoundingClientRect().top)),
        )
        const columnas = getComputedStyle(lista)
          .gridTemplateColumns.split(' ')
          .filter(Boolean).length
        return { columnas, filas: tops.size }
      })
    expect(lobbyTV).toEqual({ columnas: 4, filas: 5 })
    await comprobarNombresCompletos(tv, '.lista__nombre', NOMBRES)
    await comprobarMovil(host, 'lobby móvil')
    const medidasLobbyTV = await comprobarTV(
      tv,
      'lobby TV',
      '.lista--columnas',
    )
    const lobbyMovil = await host
      .locator('.lista-bloque__desplazamiento')
      .evaluate((caja) => ({
        desplazable: caja.scrollHeight > caja.clientHeight,
        items: caja.querySelectorAll('li').length,
      }))
    expect(lobbyMovil).toEqual({ desplazable: true, items: 20 })
    await capturar(host, 'lobby-movil.png')
    await capturar(tv, 'lobby-tv.png')

    // Ronda 1: pregunta de 193 caracteres y veinte candidatos.
    await host.getByRole('button', { name: 'Iniciar partida' }).click()
    await expect(
      host.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(tv.getByRole('heading', { name: 'Ronda en curso' })).toBeVisible()
    await Promise.all(
      bots.map((bot) =>
        bot.esperar((snapshot) => snapshot.fase === 'turno_abierto'),
      ),
    )
    await expect(tv.getByText('0 de 20 han votado')).toBeVisible()
    await expect(
      host.getByRole('group', { name: 'Elige a una persona' }).getByRole('button'),
    ).toHaveCount(20)
    await expect(
      tv.getByRole('list', { name: 'Candidatos' }).getByRole('listitem'),
    ).toHaveCount(20)

    await candidato(host, NOMBRE_ANFITRION).click()
    await expect(
      host.getByText(`Tu voto: ${NOMBRE_ANFITRION} (privado)`),
    ).toBeVisible()
    for (const indice of [0, 1, 2, 3]) {
      await bots[indice]!.votarPor(NOMBRE_ANFITRION)
    }
    for (const indice of [4, 5, 6, 7, 8]) {
      await bots[indice]!.votarPor(IDENTIDADES[0])
    }
    await expect(tv.getByText('10 de 20 han votado')).toBeVisible()

    // Pegatinas reserva la TV para la pregunta y el progreso agregado.
    await host.evaluate(() => window.scrollTo(0, 0))
    await comprobarNombresCompletos(host, '.papeleta__nombre', NOMBRES)
    for (const pagina of [host, tv]) {
      await expect(pagina.locator('.pregunta-activa')).toHaveText(PREGUNTA_LARGA)
      await expect(pagina.locator('.cabecera h1')).toBeInViewport()
      await expect(pagina.locator('.temporizador')).toBeInViewport()
    }
    await expect(tv.locator('.progreso-votos')).toBeInViewport()
    await expect(tv.locator('.candidatos-pasivos')).toHaveCSS('clip-path', 'inset(50%)')
    await expect(tv.locator('.sesion--observador')).toBeVisible()
    await comprobarMovil(host, 'votación móvil')
    const medidasVotacionTV = await comprobarTV(
      tv,
      'votación TV',
      '.progreso-votos',
    )
    const papeletaMovil = await host
      .locator('.papeleta__candidatos')
      .evaluate((caja) => ({
        desplazable: caja.scrollHeight > caja.clientHeight,
        candidatos: caja.querySelectorAll('button').length,
        relleno: Number.parseFloat(getComputedStyle(caja).paddingTop),
      }))
    expect(papeletaMovil).toEqual({
      desplazable: true,
      candidatos: 20,
      relleno: 8,
    })
    await capturar(host, 'votacion-movil.png')
    await capturar(tv, 'votacion-tv.png')

    // Foco visible y sin recorte dentro de la lista desplazable de candidatos.
    await host.evaluate(() => {
      const activo = document.activeElement
      if (activo instanceof HTMLElement) activo.blur()
      window.scrollTo(0, 0)
    })
    let enfocadoCandidato = false
    for (let intento = 0; intento < 60; intento += 1) {
      await host.keyboard.press('Tab')
      enfocadoCandidato = await host.evaluate(
        () =>
          document.activeElement?.classList.contains('papeleta__candidato') ??
          false,
      )
      if (enfocadoCandidato) break
    }
    expect(enfocadoCandidato, 'no se alcanzó un candidato con Tab').toBe(true)
    const focoMovil = await comprobarFoco(host, 'foco candidato móvil')
    await capturar(host, 'foco-movil.png')

    // Movimiento reducido: sin transiciones ni animaciones en ambos tamaños.
    await host.emulateMedia({ reducedMotion: 'reduce' })
    await tv.emulateMedia({ reducedMotion: 'reduce' })
    const movimientoMovil = await comprobarMovimientoReducido(
      host,
      'movimiento reducido móvil',
    )
    const movimientoTV = await comprobarMovimientoReducido(
      tv,
      'movimiento reducido TV',
    )
    await capturar(host, 'movimiento-reducido-movil.png')
    await capturar(tv, 'movimiento-reducido-tv.png')


    // Pausa con votos y progreso congelados.
    await host.getByRole('button', { name: 'Pausar' }).click()
    await expect(
      host.getByRole('heading', { name: 'Partida en pausa' }),
    ).toBeVisible()
    await expect(
      tv.getByRole('heading', { name: 'Partida en pausa' }),
    ).toBeVisible()
    await expect(
      host.getByText(`Tu voto guardado: ${NOMBRE_ANFITRION} (privado)`),
    ).toBeVisible()
    await expect(
      tv.getByText(
        'En pausa · La votación está en pausa. Los votos emitidos se conservan.',
      ),
    ).toBeVisible()
    await expect(tv.getByText('10 de 20 han votado')).toBeVisible()
    await expect(
      host.getByRole('group', { name: 'Elige a una persona' }).getByRole('button'),
    ).toHaveCount(20)
    await comprobarMovil(host, 'pausa móvil')
    const medidasPausaTV = await comprobarTV(
      tv,
      'pausa TV',
      '.progreso-votos',
    )
    await capturar(host, 'pausa-movil.png')
    await capturar(tv, 'pausa-tv.png')

    await host.getByRole('button', { name: 'Reanudar' }).click()
    await expect(
      host.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(tv.getByRole('heading', { name: 'Ronda en curso' })).toBeVisible()
    await expect(tv.getByText('10 de 20 han votado')).toBeVisible()

    for (const indice of [9, 10, 11, 12, 13]) {
      await bots[indice]!.votarPor(IDENTIDADES[1])
    }
    for (const indice of [14, 15, 16, 17, 18]) {
      await bots[indice]!.votarPor(IDENTIDADES[2])
    }

    await expect(
      host.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()
    await expect(
      tv.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()

    // Podio: empate múltiple al 25 % con nombres extensos y misma jerarquía.
    const podioHost = host.getByRole('region', { name: 'Podio' })
    const podioTV = tv.getByRole('region', { name: 'Podio' })
    for (const [pagina, podio, minimo, nombreEsperado, preguntaEsperada] of [
      [host, podioHost, 32, '16px', '24px'],
      [tv, podioTV, 64, '28px', '52px'],
    ] as const) {
      const filas = podio.getByRole('list', { name: 'Podio' }).getByRole('listitem')
      await expect(filas).toHaveCount(3)
      for (const nombre of [
        NOMBRE_ANFITRION,
        IDENTIDADES[0],
        IDENTIDADES[1],
      ]) {
        await expect(podio).toContainText(nombre)
      }
      await expect(podio).not.toContainText(IDENTIDADES[2])
      const porcentajes = await pagina
        .locator('.podio__porcentaje')
        .evaluateAll((nodos) =>
          nodos.map((nodo) => {
            const estilo = getComputedStyle(nodo)
            return {
              texto: (nodo.textContent ?? '').trim(),
              fontSize: estilo.fontSize,
              color: estilo.color,
              fontWeight: estilo.fontWeight,
            }
          }),
        )
      expect(porcentajes.map((entrada) => entrada.texto)).toEqual([
        '25 %',
        '25 %',
        '25 %',
      ])
      expect(new Set(porcentajes.map((entrada) => entrada.fontSize)).size).toBe(1)
      expect(parseFloat(porcentajes[0]!.fontSize)).toBeGreaterThanOrEqual(minimo)
      expect(await podio.evaluate(node => node.getAnimations({ subtree: true }).length)).toBe(0)
      expect(new Set(porcentajes.map((entrada) => entrada.color)).size).toBe(1)
      expect(new Set(porcentajes.map((entrada) => entrada.fontWeight)).size).toBe(
        1,
      )
      await expect(pagina.locator('.podio__pregunta')).toHaveText(PREGUNTA_LARGA)
      await expect(pagina.locator('.podio__pregunta')).toHaveCSS(
        'font-size',
        preguntaEsperada,
      )
      const nombres = await pagina.locator('.podio__nombre').evaluateAll(
        (nodos) =>
          nodos.map((nodo) => getComputedStyle(nodo).fontSize),
      )
      expect(new Set(nombres)).toEqual(new Set([nombreEsperado]))
      await expect(podio.getByRole('button')).toHaveCount(0)
    }
    await expect(
      host
        .getByRole('region', { name: 'Controles de dirección' })
        .getByRole('button', { name: 'Siguiente' }),
    ).toBeVisible()
    await expect(tv.getByRole('button')).toHaveCount(0)
    await comprobarMovil(host, 'podio móvil')
    const medidasPodioTV = await comprobarTV(tv, 'podio TV', '.podio')
    await capturar(host, 'podio-movil.png')
    await capturar(tv, 'podio-tv.png')

    // Ronda 2: Carla gana en solitario y tres personas alcanzan 2 aciertos.
    await host.getByRole('button', { name: 'Siguiente' }).click()
    await expect(
      host.getByRole('heading', { name: 'Ronda en curso' }),
    ).toBeVisible()
    await expect(tv.getByRole('heading', { name: 'Ronda en curso' })).toBeVisible()
    await expect(host.getByText(PREGUNTA_DOS, { exact: true })).toBeVisible()
    await Promise.all(
      bots.map((bot) =>
        bot.esperar(
          (snapshot) =>
            snapshot.fase === 'turno_abierto' &&
            snapshot.ronda?.numero === 2,
        ),
      ),
    )
    await candidato(host, IDENTIDADES[2]).click()
    await expect(
      host.getByText(`Tu voto: ${IDENTIDADES[2]} (privado)`),
    ).toBeVisible()
    await bots[0]!.votarPor(IDENTIDADES[2])
    await bots[1]!.votarPor(IDENTIDADES[2])
    const sinCarla = NOMBRES.filter((nombre) => nombre !== IDENTIDADES[2])
    for (let indice = 2; indice < IDENTIDADES.length; indice += 1) {
      await bots[indice]!.votarPor(sinCarla[indice - 2]!)
    }

    await expect(
      host.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()
    await expect(
      tv.getByRole('heading', { name: 'Resultado de la ronda' }),
    ).toBeVisible()
    await host.getByRole('button', { name: 'Finalizar', exact: true }).click()
    const dialogo = host.getByRole('dialog', { name: '¿Finalizar la partida?' })
    await expect(dialogo).toBeVisible()
    await dialogo.getByRole('button', { name: 'Finalizar partida' }).click()
    await expect(
      host.getByRole('heading', { name: 'Partida finalizada' }),
    ).toBeVisible()
    await expect(
      tv.getByRole('heading', { name: 'Partida finalizada' }),
    ).toBeVisible()

    const clasificacionEsperada = [
      { posicion: 1, nombre: NOMBRE_ANFITRION, aciertos: 2 },
      { posicion: 1, nombre: IDENTIDADES[0], aciertos: 2 },
      { posicion: 1, nombre: IDENTIDADES[1], aciertos: 2 },
      ...IDENTIDADES.slice(2).map((nombre) => ({
        posicion: 4,
        nombre,
        aciertos: 1,
      })),
    ]
    const ganadoresEsperados = [
      NOMBRE_ANFITRION,
      IDENTIDADES[0],
      IDENTIDADES[1],
    ]
    const clasificacionHost = await leerClasificacion(host)
    const clasificacionTV = await leerClasificacion(tv)
    expect(clasificacionHost).toEqual(clasificacionEsperada)
    expect(clasificacionTV).toEqual(clasificacionEsperada)
    for (const pagina of [host, tv]) {
      await expect(
        pagina.locator('.clasificacion-final__ganadores'),
      ).toHaveText(`Ganadores: ${ganadoresEsperados.join(', ')}`)
      await expect(
        pagina.getByRole('list', { name: 'Clasificación final' }).getByRole('listitem'),
      ).toHaveCount(20)
    }
    await expect(host.locator('.clasificacion-final__nombre').first()).toHaveCSS(
      'font-size',
      '16px',
    )
    await expect(host.locator('.clasificacion-final__posicion').first()).toHaveCSS(
      'font-size',
      '14px',
    )
    await expect(tv.locator('.clasificacion-final__nombre').first()).toHaveCSS(
      'font-size',
      '30px',
    )
    await expect(tv.locator('.clasificacion-final__posicion').first()).toHaveCSS(
      'font-size',
      '30px',
    )
    const clasificacionTVRejilla = await tv
      .locator('.clasificacion-final__lista')
      .evaluate((lista) => {
        const filas = Array.from(lista.children) as HTMLElement[]
        const tops = new Set(
          filas.map((fila) => Math.round(fila.getBoundingClientRect().top)),
        )
        return {
          columnas: getComputedStyle(lista)
            .gridTemplateColumns.split(' ')
            .filter(Boolean).length,
          filas: tops.size,
        }
      })
    expect(clasificacionTVRejilla).toEqual({ columnas: 2, filas: 10 })
    await comprobarNombresCompletos(
      host,
      '.clasificacion-final__nombre',
      NOMBRES,
    )
    await comprobarNombresCompletos(tv, '.clasificacion-final__nombre', NOMBRES)
    await comprobarMovil(host, 'clasificación móvil')
    for (const pagina of [host, tv]) {
      const region = pagina.locator('.clasificacion-final')
      expect(await region.evaluate(node => node.getAnimations({ subtree: true }).length)).toBe(0)
    }
    const medidasClasificacionTV = await comprobarTV(
      tv,
      'clasificación TV',
      '.clasificacion-final__lista',
    )
    const clasificacionMovilScroll = await host
      .locator('.clasificacion-final__desplazamiento')
      .evaluate((caja) => caja.scrollHeight > caja.clientHeight)
    expect(clasificacionMovilScroll).toBe(true)
    await capturar(host, 'clasificacion-movil.png')
    await capturar(tv, 'clasificacion-tv.png')

    // Foco también en el único control de la TV: el enlace de salida.
    await tv.evaluate(() => {
      const activo = document.activeElement
      if (activo instanceof HTMLElement) activo.blur()
      window.scrollTo(0, 0)
    })
    let enfocadoEnlace = false
    for (let intento = 0; intento < 20; intento += 1) {
      await tv.keyboard.press('Tab')
      enfocadoEnlace = await tv.evaluate(
        () => document.activeElement?.tagName === 'A',
      )
      if (enfocadoEnlace) break
    }
    expect(enfocadoEnlace, 'no se alcanzó el enlace de salida en TV').toBe(true)
    const focoTV = await comprobarFoco(tv, 'foco enlace TV')
    await capturar(tv, 'foco-tv.png')

    // Sin credenciales en el DOM y sin errores de los clientes sintéticos.
    for (const pagina of [host, tv]) {
      const texto = await pagina.locator('body').innerText()
      expect(texto).not.toMatch(/sr_[A-Za-z0-9_-]{43,}/)
    }
    for (const bot of bots) {
      expect(bot.errores, `errores de ${bot.nombre}`).toEqual([])
    }

    const evidencia = {
      vista: 'revisión visual SR-25',
      resoluciones: {
        movil: `${MOVIL.width}x${MOVIL.height}`,
        tv: `${TELEVISION.width}x${TELEVISION.height}`,
      },
      participantes: NOMBRES.length,
      identidades: NOMBRES,
      pregunta_larga: {
        caracteres: [...PREGUNTA_LARGA].length,
        texto: PREGUNTA_LARGA,
      },
      podio: [NOMBRE_ANFITRION, IDENTIDADES[0], IDENTIDADES[1]].map(
        (nombre) => ({ nombre, porcentaje: 25 }),
      ),
      clasificacion: clasificacionHost,
      ganadores: ganadoresEsperados,
      medidas: {
        movil: {
          lobby: lobbyMovil,
          papeleta: papeletaMovil,
          clasificacionDesplazable: clasificacionMovilScroll,
        },
        tv: {
          lobby: medidasLobbyTV,
          votacion: medidasVotacionTV,
          pausa: medidasPausaTV,
          podio: medidasPodioTV,
          clasificacion: medidasClasificacionTV,
        },
      },
      comprobaciones: {
        veinteParticipantes: true,
        textosLargosCompletos: true,
        empatesMismoTratamiento: true,
        focoVisibleSinRecorte: {
          movil: focoMovil,
          tv: focoTV,
        },
        movimientoReducido: {
          movil: movimientoMovil,
          tv: movimientoTV,
        },
        sinCredencialesEnDom: true,
      },
    }
    const evidenciaTexto = `${JSON.stringify(evidencia, null, 2)}\n`
    expect(evidenciaTexto).not.toMatch(/sr_[A-Za-z0-9_-]{43,}/)
    expect(evidenciaTexto).not.toContain(pin)
    fs.writeFileSync(
      path.join(DIRECTORIO_CAPTURAS, 'evidencia.json'),
      evidenciaTexto,
    )
    fs.writeFileSync(
      path.join(DIRECTORIO_CAPTURAS, 'clasificacion.txt'),
      [
        'Clasificación final (20 jugadores)',
        `Ganadores: ${ganadoresEsperados.join(', ')}`,
        ...clasificacionHost.map(
          (entrada) =>
            `${entrada.posicion}.º ${entrada.nombre} — ${entrada.aciertos} ${
              entrada.aciertos === 1 ? 'acierto' : 'aciertos'
            }`,
        ),
        '',
        'Podio ronda 1 (empate al 25 %):',
        ...evidencia.podio.map(
          (entrada) => `${entrada.nombre} — ${entrada.porcentaje} %`,
        ),
        '',
        `Pregunta larga: ${evidencia.pregunta_larga.caracteres} caracteres`,
        'Escenario: make scenario (web/e2e/visual.spec.ts)',
      ].join('\n') + '\n',
    )
    expect(fs.statSync(path.join(DIRECTORIO_CAPTURAS, 'evidencia.json')).size)
      .toBeGreaterThan(0)
    expect(
      fs.statSync(path.join(DIRECTORIO_CAPTURAS, 'clasificacion.txt')).size,
    ).toBeGreaterThan(0)
  } finally {
    for (const bot of bots) bot.cerrar()
    await Promise.all(contextos.map((contexto) => contexto.close()))
  }
})
