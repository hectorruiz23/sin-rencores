import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'

const DIRECTORIO_CAPTURAS = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  '../../build/capturas/portada',
)

async function instalarAudioFalso(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const ventana = window as unknown as { __tonos?: number; __inicio: number }
    ventana.__tonos = 0
    class AudioFalso {
      state = 'running'
      currentTime = 0
      destination = {}
      resume() {
        return Promise.resolve()
      }
      createOscillator() {
        return {
          type: 'sine',
          frequency: {
            setValueAtTime() {},
            exponentialRampToValueAtTime() {},
          },
          connect() {},
          start(inicio: number) {
            if (!ventana.__tonos) ventana.__inicio = inicio
            ventana.__tonos = (ventana.__tonos ?? 0) + 1
          },
          stop() {},
        }
      }
      createGain() {
        return {
          gain: {
            setValueAtTime() {},
            exponentialRampToValueAtTime() {},
          },
          connect() {},
        }
      }
    }
    Object.defineProperty(window, 'AudioContext', {
      configurable: true,
      value: AudioFalso,
    })
    Object.defineProperty(window, 'webkitAudioContext', {
      configurable: true,
      value: AudioFalso,
    })
  })
}

async function tonosReproducidos(page: Page): Promise<number> {
  return page.evaluate(
    () =>
      (window as unknown as { __tonos?: number }).__tonos ?? 0,
  )
}

async function medirPortada(page: Page) {
  return page.evaluate(() => {
    const caja = (selector: string) => {
      const elemento = document.querySelector(selector)
      if (!elemento) return null
      const rect = elemento.getBoundingClientRect()
      return {
        top: rect.top,
        left: rect.left,
        width: rect.width,
        height: rect.height,
        right: rect.right,
        bottom: rect.bottom,
      }
    }
    return {
      viewport: document.documentElement.clientWidth,
      documento: document.documentElement.scrollWidth,
      cuerpo: document.body.scrollWidth,
      header: caja('.portada header'),
      titulo: caja('.portada__titulo'),
      nav: caja('.accesos'),
      sonido: caja('.portada__sonido'),
    }
  })
}

function avatar(page: Page, id: string) {
  return page.locator(`.pandilla .avatar[data-avatar="${id}"]`)
}

function titulo(page: Page) {
  return page.getByRole('heading', { level: 1 })
}

async function abrirContexto(
  browser: Browser,
  opciones: Parameters<Browser['newContext']>[0],
): Promise<{ contexto: BrowserContext; page: Page }> {
  const contexto = await browser.newContext(opciones)
  const page = await contexto.newPage()
  await instalarAudioFalso(page)
  return { contexto, page }
}

test('recorre la secuencia de toques en 320 px sin saltos ni desbordamiento', async ({
  browser,
}) => {
  test.setTimeout(60_000)
  const { contexto, page } = await abrirContexto(browser, {
    viewport: { width: 320, height: 568 },
    hasTouch: true,
  })
  try {
    await page.goto('/')
    await expect(titulo(page)).toHaveText('Sin Rencores')
    await expect(page.getByText('Un móvil por persona. La tele es opcional.')).toHaveCount(0)
    const base = await medirPortada(page)
    expect(base.documento).toBeLessThanOrEqual(320)
    expect(base.cuerpo).toBeLessThanOrEqual(320)
    expect(base.nav?.top ?? 0).toBeGreaterThan(0)
    expect(base.titulo?.height ?? 0).toBeGreaterThan(0)

    // La medida invisible solo reserva el alto correcto si se dibuja con la
    // misma tipografía que el h1; si difiere, el ancho de línea cambia según
    // la fuente instalada y el título da un salto de línea en otro equipo.
    const tipografia = await page.evaluate(() => {
      const leer = (selector: string) => {
        const estilo = getComputedStyle(
          document.querySelector(selector) as Element,
        )
        return {
          familia: estilo.fontFamily,
          tamano: estilo.fontSize,
          peso: estilo.fontWeight,
          interlineado: estilo.lineHeight,
          espaciado: estilo.letterSpacing,
          equilibrio: estilo.textWrap,
        }
      }
      return {
        titulo: leer('.portada__titulo > h1'),
        medida: leer('.portada__titulo > .portada__titulo-medida'),
      }
    })
    expect(tipografia.medida).toEqual(tipografia.titulo)

    const comprobarEstable = async (paso: string) => {
      const medidas = await medirPortada(page)
      expect(medidas.viewport, `${paso}: viewport`).toBe(320)
      expect(medidas.documento, `${paso}: ancho documento`).toBeLessThanOrEqual(
        320,
      )
      expect(medidas.cuerpo, `${paso}: ancho cuerpo`).toBeLessThanOrEqual(320)
      for (const clave of ['titulo', 'nav', 'sonido'] as const) {
        const actual = medidas[clave]
        const inicial = base[clave]
        expect(actual, `${paso}: falta ${clave}`).not.toBeNull()
        expect(inicial, `${paso}: falta ${clave} inicial`).not.toBeNull()
        expect(
          Math.abs((actual?.top ?? 0) - (inicial?.top ?? 0)),
          `${paso}: salto vertical en ${clave}`,
        ).toBeLessThan(0.5)
        expect(
          Math.abs((actual?.height ?? 0) - (inicial?.height ?? 0)),
          `${paso}: cambio de alto en ${clave}`,
        ).toBeLessThan(0.5)
        expect(
          Math.abs((actual?.left ?? 0) - (inicial?.left ?? 0)),
          `${paso}: salto horizontal en ${clave}`,
        ).toBeLessThan(0.5)
        expect(
          Math.abs((actual?.width ?? 0) - (inicial?.width ?? 0)),
          `${paso}: cambio de ancho en ${clave}`,
        ).toBeLessThan(0.5)
      }
    }

    const tocarFondo = async () => {
      await page.touchscreen.tap(8, 8)
    }

    await tocarFondo()
    await expect(titulo(page)).toHaveText('Sin Rencores.')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(avatar(page, 'gato')).not.toHaveAttribute('data-reaccion')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'feliz')
    await expect(avatar(page, 'rana')).toHaveAttribute('data-aspecto', 'feliz')
    expect(await tonosReproducidos(page)).toBe(3)
    await comprobarEstable('toque 1')

    await tocarFondo()
    await expect(titulo(page)).toHaveText('Sin Rencores..')
    await expect(avatar(page, 'zorro')).not.toHaveAttribute('data-reaccion')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(avatar(page, 'rana')).toHaveAttribute('data-aspecto', 'feliz')
    expect(await tonosReproducidos(page)).toBe(6)
    await comprobarEstable('toque 2')

    await tocarFondo()
    await expect(titulo(page)).toHaveText('Sin Rencores...')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(avatar(page, 'gato')).not.toHaveAttribute('data-reaccion')
    await expect(avatar(page, 'rana')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'rana')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(page.locator('.avatar__desconfianza')).toHaveCount(0)
    expect(await tonosReproducidos(page)).toBe(9)
    await comprobarEstable('toque 3')

    await tocarFondo()
    await expect(titulo(page)).toHaveText('Sin Rencores...?')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-aspecto', 'ojo_morado')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(avatar(page, 'rana')).toHaveAttribute('data-aspecto', 'tirita')
    await expect(page.locator('.pandilla')).toHaveAttribute(
      'data-desconfianza',
      'true',
    )
    for (const id of ['zorro', 'gato', 'rana']) {
      await expect(avatar(page, id)).toHaveAttribute('data-desconfianza', 'true')
    }
    await expect(avatar(page, 'zorro').locator('.avatar__desconfianza')).toHaveCount(0)
    for (const id of ['gato', 'rana']) {
      await expect(
        avatar(page, id).locator('.avatar__desconfianza svg path'),
      ).toHaveCount(1)
    }
    await expect(page.locator('.portada__queja')).toHaveCount(0)
    expect(await tonosReproducidos(page)).toBe(12)
    await comprobarEstable('toque 4')

    await page.screenshot({
      path: path.join(DIRECTORIO_CAPTURAS, 'portada-movil-4-toques.png'),
    })

    await tocarFondo()
    await expect(titulo(page)).toHaveText('Sin Rencores...?')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'ojo_morado')
    await expect(page.locator('.portada__queja')).toHaveText(
      '¿Pero tú qué problema tienes?',
    )
    await comprobarEstable('toque 5')

    await tocarFondo()
    await expect(avatar(page, 'rana')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'rana')).toHaveAttribute('data-aspecto', 'ojo_morado')
    await comprobarEstable('toque 6')
    await expect(page.locator('.avatar__desconfianza')).toHaveCount(0)
    await page.screenshot({
      path: path.join(DIRECTORIO_CAPTURAS, 'portada-movil-6-toques.png'),
      animations: 'disabled',
    })

    for (let toque = 7; toque <= 13; toque += 1) {
      await tocarFondo()
    }
    await expect(titulo(page)).toHaveText('Sin Rencores...?')
    for (const id of ['zorro', 'gato', 'rana']) {
      await expect(avatar(page, id)).toHaveAttribute('data-aspecto', 'alma')
      await expect(avatar(page, id)).toHaveAttribute('data-desconfianza', 'true')
      await expect(avatar(page, id)).toHaveText('')
    }
    await expect(page.getByRole('status')).toHaveText(
      '¿Pero tú qué problema tienes?',
    )
    expect(
      await page.locator('progress, meter, output, [role="progressbar"]').count(),
    ).toBe(0)
    const texto = await page.locator('body').innerText()
    expect(texto).not.toMatch(/[0-9]/)
    await comprobarEstable('toque 13')
    await page.screenshot({
      path: path.join(DIRECTORIO_CAPTURAS, 'portada-movil-insistencia.png'),
    })

    await page.reload()
    await expect(titulo(page)).toHaveText('Sin Rencores')
    await expect(page.locator('.portada__queja')).toHaveCount(0)
    await expect(page.locator('.avatar__desconfianza')).toHaveCount(0)
    for (const id of ['zorro', 'gato', 'rana']) {
      await expect(avatar(page, id)).toHaveAttribute('data-aspecto', 'feliz')
      await expect(avatar(page, id)).not.toHaveAttribute('data-reaccion')
    }
    expect(Object.keys(await page.evaluate(() => ({ ...localStorage })))).toEqual(
      [],
    )
    expect(await page.evaluate(() => ({ ...sessionStorage }))).toEqual({})
  } finally {
    await contexto.close()
  }
})

test('incluye los márgenes de escritorio, alterna el sonido silenciable y excluye controles, enlaces, scroll y duplicados', async ({
  browser,
}) => {
  test.setTimeout(60_000)
  const { contexto, page } = await abrirContexto(browser, {
    viewport: { width: 1280, height: 900 },
  })
  try {
    await page.goto('/')
    await expect(titulo(page)).toHaveText('Sin Rencores')
    const portada = await page.locator('.portada').boundingBox()
    expect(portada).not.toBeNull()
    expect(portada!.x).toBeGreaterThan(20)

    await page.mouse.click(10, 450)
    await expect(titulo(page)).toHaveText('Sin Rencores.')
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-reaccion', 'golpe')
    expect(await tonosReproducidos(page)).toBe(3)

    const botonSonido = page.getByRole('button', { name: /Sonido cómico/ })
    await botonSonido.click()
    await expect(botonSonido).toHaveAttribute('aria-pressed', 'false')
    await expect(titulo(page)).toHaveText('Sin Rencores.')
    expect(await tonosReproducidos(page)).toBe(3)

    await page.mouse.click(1270, 450)
    await expect(titulo(page)).toHaveText('Sin Rencores..')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'zorro')).not.toHaveAttribute('data-reaccion')
    expect(await tonosReproducidos(page)).toBe(3)
    await page.screenshot({
      path: path.join(DIRECTORIO_CAPTURAS, 'portada-escritorio.png'),
    })

    await page.evaluate(() => {
      document
        .querySelector('a[href="/crear"]')
        ?.addEventListener('click', (evento) => evento.preventDefault(), {
          once: true,
        })
    })
    await page.getByRole('link', { name: 'Crear una sala' }).click()
    await expect(titulo(page)).toHaveText('Sin Rencores..')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'tirita')
    expect(await tonosReproducidos(page)).toBe(3)

    await page.mouse.move(12, 400)
    await page.mouse.down()
    await page.mouse.move(12, 470, { steps: 5 })
    await page.mouse.up()
    await expect(titulo(page)).toHaveText('Sin Rencores..')
    expect(await tonosReproducidos(page)).toBe(3)

    await page.evaluate(() => {
      const escena = document.querySelector('.portada-escena')
      escena?.dispatchEvent(
        new PointerEvent('pointerup', {
          bubbles: true,
          pointerId: 99,
          button: 0,
          isPrimary: true,
        }),
      )
      escena?.dispatchEvent(
        new PointerEvent('pointerup', {
          bubbles: true,
          pointerId: 99,
          button: 0,
          isPrimary: true,
        }),
      )
    })
    await expect(titulo(page)).toHaveText('Sin Rencores..')

    await page.setViewportSize({ width: 320, height: 400 })
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollHeight > innerHeight),
      )
      .toBe(true)
    await page.mouse.move(10, 200)
    await page.mouse.down()
    await page.mouse.wheel(0, 160)
    await page.mouse.up()
    await expect
      .poll(() => page.evaluate(() => window.scrollY))
      .toBeGreaterThan(0)
    await expect(titulo(page)).toHaveText('Sin Rencores..')
    expect(await tonosReproducidos(page)).toBe(3)

    await page.reload()
    await expect(titulo(page)).toHaveText('Sin Rencores')
    await expect(page.locator('.avatar__desconfianza')).toHaveCount(0)
    await expect(avatar(page, 'zorro')).toHaveAttribute('data-aspecto', 'feliz')
    await expect(
      page.getByRole('button', { name: /Sonido cómico/ }),
    ).toHaveAttribute('aria-pressed', 'false')
  } finally {
    await contexto.close()
  }
})

test('muestra el golpe estático sin cejas superpuestas con movimiento reducido', async ({
  browser,
}) => {
  test.setTimeout(60_000)
  const { contexto, page } = await abrirContexto(browser, {
    viewport: { width: 360, height: 800 },
    hasTouch: true,
    reducedMotion: 'reduce',
  })
  try {
    await page.goto('/')
    for (let toque = 0; toque < 5; toque += 1) {
      await page.touchscreen.tap(8, 8)
    }
    await expect(titulo(page)).toHaveText('Sin Rencores...?')
    await expect(page.locator('.portada__queja')).toHaveText(
      '¿Pero tú qué problema tienes?',
    )
    await expect(avatar(page, 'gato')).toHaveAttribute('data-reaccion', 'golpe')
    await expect(avatar(page, 'gato')).toHaveAttribute('data-aspecto', 'ojo_morado')

    const datos = await page.evaluate(() => {
      const escena = document.querySelector('.portada-escena') as HTMLElement
      const golpe = document.querySelector(
        '.avatar[data-reaccion="golpe"]',
      ) as HTMLElement
      const estilo = (elemento: Element) => {
        const calculado = getComputedStyle(elemento)
        return {
          animationName: calculado.animationName,
          transitionDuration: calculado.transitionDuration,
          display: calculado.display,
          opacity: calculado.opacity,
          pointerEvents: calculado.pointerEvents,
        }
      }
      return {
        animaciones: escena.getAnimations({ subtree: true }).length,
        animacionesDocumento: document.getAnimations().length,
        palo: estilo(golpe.querySelector('.avatar__palo')!),
        impacto: estilo(golpe.querySelector('.avatar__impacto')!),
        imagen: estilo(golpe.querySelector('img')!),
        vineta: estilo(golpe.querySelector('.avatar__vineta')!),
        desconfianza: golpe.querySelectorAll('.avatar__desconfianza svg').length,
        rana: document
          .querySelector('.avatar[data-avatar="rana"]')
          ?.getAttribute('data-desconfianza'),
      }
    })
    expect(datos.animaciones).toBe(0)
    expect(datos.animacionesDocumento).toBe(0)
    expect(datos.palo.display).toBe('none')
    expect(datos.impacto.display).toBe('none')
    expect(datos.vineta.display).not.toBe('none')
    expect(datos.vineta.opacity).toBe('1')
    expect(datos.vineta.pointerEvents).toBe('none')
    expect(datos.vineta.animationName).toBe('none')
    expect(datos.imagen.animationName).toBe('none')
    expect(datos.imagen.transitionDuration.split(',').every((valor) => Number.parseFloat(valor) === 0)).toBe(true)
    expect(datos.desconfianza).toBe(0)
    expect(datos.rana).toBe('true')
  } finally {
    await contexto.close()
  }
})

test.beforeAll(() => {
  fs.mkdirSync(DIRECTORIO_CAPTURAS, { recursive: true })
})

test('cada mascota conserva su golpe y cambia de cara al sonar el impacto', async ({ page }) => {
  await instalarAudioFalso(page)
  await page.setViewportSize({ width: 320, height: 568 })
  await page.goto('/')
  await page.addStyleTag({ content: '.pandilla * { animation-play-state: paused !important }' })
  for (let i = 0; i < 3; i++) await page.mouse.click(8, 8)

  const inicio = await page.evaluate(() => (window as unknown as { __inicio: number }).__inicio)
  expect(inicio).toBe(0.15)
  const palos = page.locator('.pandilla svg.avatar__palo')
  await expect(palos).toHaveCount(3)
  for (const ms of [inicio * 1000 - 1, inicio * 1000, 190, 600]) {
    const caras = await page.locator('.pandilla .avatar').evaluateAll((avatares, t) =>
      avatares.map((avatar) => {
        for (const animacion of avatar.getAnimations({ subtree: true })) {
          animacion.currentTime = t
        }
        const opacidad = (selector: string) =>
          Number(getComputedStyle(avatar.querySelector(selector)!).opacity)
        return [
          opacidad('.avatar__antes'),
          opacidad('.avatar__imagen'),
          opacidad('.avatar__palo'),
          opacidad('.avatar__impacto'),
        ]
      }), ms)
    for (const cara of caras) {
      expect(cara).toEqual([Number(ms < 150), Number(ms >= 150), Number(ms < 600), Number(ms === 190)])
    }
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(320)
  }
})
