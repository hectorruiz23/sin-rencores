import { test, expect } from '@playwright/test'

const RESOLUCIONES = [
  { nombre: 'móvil 360×800', ancho: 360, alto: 800 },
  { nombre: 'televisión 1920×1080', ancho: 1920, alto: 1080 },
] as const

type Tonos = [number, number, number]

function aTonos(color: string): Tonos {
  const normalizado = color.trim().toLowerCase()
  if (normalizado.startsWith('#')) {
    const hex = normalizado.slice(1)
    const expandido =
      hex.length === 3
        ? hex
            .split('')
            .map((c) => `${c}${c}`)
            .join('')
        : hex
    return [
      parseInt(expandido.slice(0, 2), 16),
      parseInt(expandido.slice(2, 4), 16),
      parseInt(expandido.slice(4, 6), 16),
    ]
  }
  const coincidencia = normalizado.match(/rgba?\(([^)]+)\)/)
  if (!coincidencia) {
    throw new Error(`Color no reconocido: ${color}`)
  }
  const partes = coincidencia[1]!.split(',').map((parte) => parseFloat(parte.trim()))
  return [partes[0]!, partes[1]!, partes[2]!]
}

function luminancia([r, g, b]: Tonos): number {
  const lineal = (valor: number) => {
    const canal = valor / 255
    return canal <= 0.03928
      ? canal / 12.92
      : Math.pow((canal + 0.055) / 1.055, 2.4)
  }
  return 0.2126 * lineal(r) + 0.7152 * lineal(g) + 0.0722 * lineal(b)
}

function contraste(fondo: string, primerPlano: string): number {
  const l1 = luminancia(aTonos(fondo))
  const l2 = luminancia(aTonos(primerPlano))
  const claro = Math.max(l1, l2)
  const oscuro = Math.min(l1, l2)
  return (claro + 0.05) / (oscuro + 0.05)
}

for (const { nombre, ancho, alto } of RESOLUCIONES) {
  test(`carga la SPA sin scroll horizontal en ${nombre}`, async ({
    page,
  }, testInfo) => {
    const erroresConsola: string[] = []
    page.on('console', (mensaje) => {
      if (mensaje.type() === 'error') erroresConsola.push(mensaje.text())
    })
    page.on('pageerror', (error) => erroresConsola.push(error.message))

    await page.setViewportSize({ width: ancho, height: alto })
    await page.goto('/')
    await expect(page).toHaveTitle('Sin Rencores')
    await expect(page.locator('html')).toHaveAttribute('lang', 'es')
    await expect(
      page.getByRole('heading', { level: 1, name: 'Sin Rencores' }),
    ).toBeVisible()

    const medidas = await page.evaluate(() => ({
      viewport: document.documentElement.clientWidth,
      documento: document.documentElement.scrollWidth,
      cuerpo: document.body.scrollWidth,
      raiz: document.getElementById('root')?.scrollWidth ?? 0,
    }))
    expect(medidas.documento, 'scrollWidth del documento').toBeLessThanOrEqual(
      medidas.viewport,
    )
    expect(medidas.cuerpo, 'scrollWidth del body').toBeLessThanOrEqual(
      medidas.viewport,
    )
    expect(medidas.raiz, 'scrollWidth de #root').toBeLessThanOrEqual(
      medidas.viewport,
    )

    await page.screenshot({
      path: testInfo.outputPath(`spa-${ancho}x${alto}.png`),
      fullPage: true,
    })
    expect(erroresConsola).toEqual([])
  })
}

test('los tokens y el texto visible cumplen contraste WCAG', async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 800 })
  await page.goto('/')

  const tokens = await page.evaluate(() => {
    const estilos = getComputedStyle(document.documentElement)
    const nombres = [
      '--fondo',
      '--superficie',
      '--superficie-elevada',
      '--texto',
      '--texto-secundario',
      '--borde',
      '--acento',
      '--seleccion',
      '--peligro',
      '--peligro-fondo',
      '--foco',
    ]
    return Object.fromEntries(
      nombres.map((nombre) => [nombre, estilos.getPropertyValue(nombre).trim()]),
    )
  })

  const pares: Array<[string, string, number]> = [
    ['--texto', '--fondo', 4.5],
    ['--texto', '--superficie', 4.5],
    ['--texto', '--superficie-elevada', 4.5],
    ['--texto-secundario', '--fondo', 4.5],
    ['--texto-secundario', '--superficie', 4.5],
    ['--texto-secundario', '--superficie-elevada', 4.5],
    ['--borde', '--fondo', 3],
    ['--borde', '--superficie', 3],
    ['--borde', '--superficie-elevada', 3],
    ['--fondo', '--acento', 4.5],
    ['--acento', '--superficie', 4.5],
    ['--fondo', '--seleccion', 4.5],
    ['--peligro', '--fondo', 4.5],
    ['--peligro', '--superficie', 4.5],
    ['--fondo', '--peligro-fondo', 4.5],
    ['--foco', '--fondo', 3],
  ]

  for (const [primerPlano, fondo, minimo] of pares) {
    const valorFondo = tokens[fondo]
    const valorTexto = tokens[primerPlano]
    expect(valorFondo, `token ${fondo}`).toBeTruthy()
    expect(valorTexto, `token ${primerPlano}`).toBeTruthy()
    const ratio = contraste(valorFondo!, valorTexto!)
    expect(
      ratio,
      `${primerPlano} sobre ${fondo} (${ratio.toFixed(2)}:1)`,
    ).toBeGreaterThanOrEqual(minimo)
  }

  const textos = await page.evaluate(() => {
    const fondoEfectivo = (elemento: Element): string => {
      let actual: Element | null = elemento
      while (actual) {
        const color = getComputedStyle(actual).backgroundColor
        if (
          color &&
          color !== 'rgba(0, 0, 0, 0)' &&
          color !== 'transparent'
        ) {
          return color
        }
        actual = actual.parentElement
      }
      return 'rgb(17, 19, 24)'
    }
    return Array.from(document.querySelectorAll('h1, p, a, button'))
      .filter((elemento) => (elemento.textContent ?? '').trim().length > 0)
      .map((elemento) => ({
        texto: elemento.textContent?.trim() ?? '',
        color: getComputedStyle(elemento).color,
        fondo: fondoEfectivo(elemento),
      }))
  })

  expect(textos.length).toBeGreaterThanOrEqual(6)
  for (const { texto, color, fondo } of textos) {
    const ratio = contraste(fondo, color)
    expect(
      ratio,
      `texto «${texto}» (${ratio.toFixed(2)}:1)`,
    ).toBeGreaterThanOrEqual(4.5)
  }
})

test('respeta prefers-reduced-motion y conserva movimiento sin la preferencia', async ({
  page,
}) => {
  await page.goto('/')
  const medir = () =>
    page.evaluate(() => {
      const sonda = document.createElement('div')
      sonda.innerHTML = [
        '<button class="boton" type="button">Sonda</button>',
        '<div class="progreso"><div class="progreso__barra"></div></div>',
        '<div class="esqueleto"></div>',
      ].join('')
      document.body.appendChild(sonda)
      const boton = sonda.querySelector('.boton') as HTMLElement
      const barra = sonda.querySelector('.progreso__barra') as HTMLElement
      const esqueleto = sonda.querySelector('.esqueleto') as HTMLElement
      const resultado = {
        botonTransicion: getComputedStyle(boton).transitionDuration,
        botonAnimacion: getComputedStyle(boton).animationName,
        barraTransicion: getComputedStyle(barra).transitionDuration,
        barraAnimacion: getComputedStyle(barra).animationName,
        esqueletoAnimacion: getComputedStyle(esqueleto).animationName,
      }
      sonda.remove()
      return resultado
    })

  await page.emulateMedia({ reducedMotion: 'reduce' })
  const reducido = await medir()
  expect(
    reducido.botonTransicion
      .split(',')
      .every((valor) => parseFloat(valor) === 0),
    `transición del botón en movimiento reducido: ${reducido.botonTransicion}`,
  ).toBe(true)
  expect(reducido.barraTransicion).toBe('0s')
  expect(reducido.botonAnimacion).toBe('none')
  expect(reducido.barraAnimacion).toBe('none')
  expect(reducido.esqueletoAnimacion).toBe('none')

  await page.emulateMedia({ reducedMotion: 'no-preference' })
  const normal = await medir()
  expect(
    normal.botonTransicion
      .split(',')
      .some((valor) => parseFloat(valor) > 0),
    `transición del botón sin la preferencia: ${normal.botonTransicion}`,
  ).toBe(true)
  expect(normal.barraTransicion).not.toBe('0s')
})

test('el favicon se carga como SVG desde un enlace de sala', async ({ page }) => {
  await page.goto('/j/K7M2QX')
  const icono = page.locator('link[rel="icon"]')
  await expect(icono).toHaveAttribute('type', 'image/svg+xml')
  const url = await icono.evaluate((link: HTMLLinkElement) => link.href)
  const respuesta = await page.request.get(url)
  expect(respuesta.ok()).toBe(true)
  expect(respuesta.headers()['content-type']).toContain('image/svg+xml')
  expect(await respuesta.text()).toContain('<svg')
})
