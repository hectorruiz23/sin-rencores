import { expect, test } from '@playwright/test'

const MOVIL = { width: 360, height: 800 }

test('las 16 siluetas cargan y el sonido cómico de portada se silencia y persiste', async ({
  page,
}) => {
  await page.setViewportSize(MOVIL)
  await page.goto('/crear')

  const avatares = page.locator('.avatar-opcion .avatar')
  await expect(avatares).toHaveCount(16)
  const siluetas = await avatares.evaluateAll((nodos) =>
    nodos.map((nodo) => {
      const imagen = nodo.querySelector('img')
      return {
        id: nodo.getAttribute('data-avatar') ?? '',
        src: imagen?.getAttribute('src') ?? '',
        ancho: imagen?.naturalWidth ?? 0,
        alto: imagen?.naturalHeight ?? 0,
      }
    }),
  )
  expect(new Set(siluetas.map((item) => item.id)).size).toBe(16)
  expect(new Set(siluetas.map((item) => item.src)).size).toBe(16)
  for (const silueta of siluetas) {
    expect(silueta.id).not.toBe('')
    expect(silueta.src).not.toBe('')
    expect(silueta.ancho, `${silueta.id} sin cargar`).toBeGreaterThan(0)
    expect(silueta.alto, `${silueta.id} sin cargar`).toBeGreaterThan(0)
  }

  await page.goto('/')
  const boton = page.getByRole('button', { name: /Sonido cómico/ })
  await expect(boton).toBeVisible()
  await expect(boton).toHaveAttribute('aria-pressed', 'true')
  await expect(boton).toContainText('activado')

  await boton.click()
  await expect(boton).toHaveAttribute('aria-pressed', 'false')
  await expect(boton).toContainText('silenciado')
  expect(
    await page.evaluate(() => localStorage.getItem('sin-rencores:sonido')),
  ).toBe('silencio')

  await page.reload()
  const botonGuardado = page.getByRole('button', { name: /Sonido cómico/ })
  await expect(botonGuardado).toHaveAttribute('aria-pressed', 'false')
  await expect(botonGuardado).toContainText('silenciado')

  await botonGuardado.click()
  await expect(botonGuardado).toHaveAttribute('aria-pressed', 'true')
  await expect(botonGuardado).toContainText('activado')
})

test('con audio bloqueado el interruptor de sonido no falla ni deja errores', async ({
  page,
}) => {
  await page.addInitScript(() => {
    class AudioBloqueado {
      constructor() {
        throw new Error('audio bloqueado por el navegador')
      }
    }
    Object.defineProperty(window, 'AudioContext', {
      configurable: true,
      value: AudioBloqueado,
    })
    Object.defineProperty(window, 'webkitAudioContext', {
      configurable: true,
      value: AudioBloqueado,
    })
  })
  const errores: string[] = []
  page.on('pageerror', (error) => errores.push(error.message))
  page.on('console', (mensaje) => {
    if (mensaje.type() === 'error') errores.push(mensaje.text())
  })

  await page.goto('/')
  const boton = page.getByRole('button', { name: /Sonido cómico/ })
  await boton.click()
  await boton.click()
  await expect(boton).toHaveAttribute('aria-pressed', 'true')
  await expect(boton).toContainText('activado')
  expect(errores).toEqual([])
})

test('las reacciones animan y con movimiento reducido queda la viñeta estática sin tapar la cara', async ({
  page,
}) => {
  await page.goto('/')
  await page.emulateMedia({ reducedMotion: 'no-preference' })

  await page.evaluate(() => {
    const base = document.querySelector('.pandilla .avatar') as HTMLElement
    const crear = (
      id: string,
      aspecto: string,
      reaccion: 'golpe' | 'carino' | null,
    ): HTMLElement => {
      const avatar = base.cloneNode(true) as HTMLElement
      avatar.removeAttribute('data-reaccion')
      avatar.dataset.avatar = id
      avatar.dataset.aspecto = aspecto
      avatar.style.width = '64px'
      avatar.style.height = '64px'
      if (reaccion) avatar.dataset.reaccion = reaccion
      if (aspecto !== 'feliz') {
        const capa = document.createElement('span')
        capa.className = `avatar__aspecto avatar__aspecto--${aspecto}`
        capa.dataset.forma = aspecto
        capa.innerHTML =
          '<svg class="avatar__dibujo" viewBox="-2 -2 124 112"><rect x="66" y="76" width="32" height="13" /></svg>'
        avatar.appendChild(capa)
      }
      if (reaccion === 'golpe') {
        const capa = document.createElement('span')
        capa.className = 'avatar__reaccion avatar__reaccion--golpe'
        capa.innerHTML =
          '<span class="avatar__palo"></span><span class="avatar__impacto"><svg class="avatar__dibujo" viewBox="0 0 64 64"><polygon points="32 2 62 32 32 62 2 32" /></svg></span>'
        avatar.appendChild(capa)
      }
      if (reaccion === 'carino') {
        const capa = document.createElement('span')
        capa.className = 'avatar__reaccion avatar__reaccion--carino'
        capa.innerHTML = [1, 2, 3]
          .map(
            (indice) =>
              `<span class="avatar__corazon avatar__corazon--${indice}"><svg class="avatar__dibujo" viewBox="0 0 64 64"><path d="M32 56C8 40 4 24 14 15C22 8 30 13 32 20C34 13 42 8 50 15C60 24 56 40 32 56Z" /></svg></span>`,
          )
          .join('')
        avatar.appendChild(capa)
      }
      if (reaccion) {
        const vineta = document.createElement('span')
        vineta.className = `avatar__vineta avatar__vineta--${reaccion}`
        vineta.dataset.vineta = reaccion
        vineta.innerHTML =
          reaccion === 'golpe'
            ? '<svg class="avatar__dibujo" viewBox="0 0 64 64"><polygon points="32 2 62 32 32 62 2 32" /></svg>'
            : '<svg class="avatar__dibujo" viewBox="0 0 64 64"><path d="M32 56C8 40 4 24 14 15C22 8 30 13 32 20C34 13 42 8 50 15C60 24 56 40 32 56Z" /></svg>'
        avatar.appendChild(vineta)
      }
      return avatar
    }

    const aspectos = document.createElement('div')
    aspectos.id = 'vitrina-aspectos'
    aspectos.style.cssText =
      'position:fixed;left:16px;top:16px;display:flex;gap:12px;z-index:9999;padding:12px;background:#fff9ec;'
    for (const aspecto of ['feliz', 'tirita', 'ojo_morado', 'vendas', 'alma']) {
      aspectos.appendChild(crear('zorro', aspecto, null))
    }

    const reacciones = document.createElement('div')
    reacciones.id = 'vitrina-reacciones'
    reacciones.style.cssText =
      'position:fixed;left:16px;top:120px;display:flex;gap:24px;z-index:9999;padding:12px;background:#fff9ec;'
    reacciones.appendChild(crear('gato', 'feliz', 'golpe'))
    reacciones.appendChild(crear('rana', 'vendas', 'carino'))

    document.body.append(aspectos, reacciones)
  })

  const normal = await page.evaluate(() => {
    const aspectos = Array.from(
      document.querySelectorAll('#vitrina-aspectos .avatar'),
    ) as HTMLElement[]
    const reacciones = Array.from(
      document.querySelectorAll('#vitrina-reacciones .avatar'),
    ) as HTMLElement[]
    const golpe = reacciones[0]!
    const carino = reacciones[1]!
    const estilo = (nodo: Element | null) => {
      if (!nodo) return null
      const calculado = getComputedStyle(nodo)
      return {
        animationName: calculado.animationName,
        display: calculado.display,
        opacity: calculado.opacity,
        pointerEvents: calculado.pointerEvents,
        position: calculado.position,
      }
    }
    return {
      aspectos: aspectos.map((nodo) => ({
        aspecto: nodo.dataset.aspecto,
        forma: nodo.querySelector('.avatar__aspecto')?.getAttribute('data-forma') ?? null,
        ancho: nodo.getBoundingClientRect().width,
        alto: nodo.getBoundingClientRect().height,
      })),
      golpe: {
        palo: estilo(golpe.querySelector('.avatar__palo')),
        impacto: estilo(golpe.querySelector('.avatar__impacto')),
        imagen: estilo(golpe.querySelector('.avatar__imagen')),
        vineta: estilo(golpe.querySelector('.avatar__vineta')),
        capa: estilo(golpe.querySelector('.avatar__aspecto')),
      },
      carino: {
        corazones: Array.from(carino.querySelectorAll('.avatar__corazon')).map(
          (nodo) => estilo(nodo),
        ),
        imagen: estilo(carino.querySelector('.avatar__imagen')),
        aspecto: estilo(carino.querySelector('.avatar__aspecto')),
        vineta: estilo(carino.querySelector('.avatar__vineta')),
      },
      texto: document.getElementById('vitrina-reacciones')?.textContent ?? '',
      medidores: document.querySelectorAll(
        '#vitrina-aspectos progress, #vitrina-aspectos meter, #vitrina-reacciones progress, #vitrina-reacciones meter, #vitrina-reacciones [role="progressbar"]',
      ).length,
    }
  })

  expect(normal.aspectos.map((item) => item.aspecto)).toEqual([
    'feliz',
    'tirita',
    'ojo_morado',
    'vendas',
    'alma',
  ])
  for (const aspecto of normal.aspectos) {
    expect(aspecto.ancho).toBe(64)
    expect(aspecto.alto).toBe(64)
    if (aspecto.aspecto === 'feliz') {
      expect(aspecto.forma).toBeNull()
    } else {
      expect(aspecto.forma).toBe(aspecto.aspecto)
    }
  }
  expect(normal.golpe.palo?.animationName).toBe('avatar-palo')
  expect(normal.golpe.impacto?.animationName).toBe('avatar-impacto')
  expect(normal.golpe.imagen?.animationName).toBe('avatar-aplastar')
  expect(normal.golpe.palo?.pointerEvents).toBe('none')
  expect(normal.golpe.impacto?.pointerEvents).toBe('none')
  expect(normal.golpe.vineta?.display).toBe('none')
  expect(normal.carino.imagen?.animationName).toBe('avatar-mimos')
  expect(normal.carino.aspecto?.animationName).toBe('avatar-retirada')
  expect(normal.carino.aspecto?.pointerEvents).toBe('none')
  expect(normal.carino.corazones).toHaveLength(3)
  for (const corazon of normal.carino.corazones) {
    expect(corazon?.animationName).toBe('avatar-corazon')
    expect(corazon?.pointerEvents).toBe('none')
  }
  expect(normal.carino.vineta?.display).toBe('none')
  expect(normal.texto).toBe('')
  expect(normal.medidores).toBe(0)

  await page.waitForTimeout(1500)
  const despues = await page.evaluate(() => {
    const golpe = document.querySelector(
      '#vitrina-reacciones .avatar[data-reaccion="golpe"]',
    )!
    const carino = document.querySelector(
      '#vitrina-reacciones .avatar[data-reaccion="carino"]',
    )!
    const estilo = (nodo: Element | null) => {
      if (!nodo) return null
      const calculado = getComputedStyle(nodo)
      return {
        opacity: calculado.opacity,
        transform: calculado.transform,
      }
    }
    return {
      palo: estilo(golpe.querySelector('.avatar__palo')),
      impacto: estilo(golpe.querySelector('.avatar__impacto')),
      imagenGolpe: estilo(golpe.querySelector('.avatar__imagen')),
      corazones: Array.from(carino.querySelectorAll('.avatar__corazon')).map(
        (nodo) => estilo(nodo),
      ),
      aspectoCarino: estilo(carino.querySelector('.avatar__aspecto')),
    }
  })
  expect(despues.palo?.opacity).toBe('0')
  expect(despues.impacto?.opacity).toBe('0')
  expect(['none', 'matrix(1, 0, 0, 1, 0, 0)']).toContain(
    despues.imagenGolpe?.transform,
  )
  for (const corazon of despues.corazones) expect(corazon?.opacity).toBe('0')
  expect(despues.aspectoCarino?.opacity).toBe('0')

  await page.emulateMedia({ reducedMotion: 'reduce' })
  const reducido = await page.evaluate(() => {
    const golpe = document.querySelector(
      '#vitrina-reacciones .avatar[data-reaccion="golpe"]',
    ) as HTMLElement
    const carino = document.querySelector(
      '#vitrina-reacciones .avatar[data-reaccion="carino"]',
    ) as HTMLElement
    const estilo = (nodo: Element | null) => {
      if (!nodo) return null
      const calculado = getComputedStyle(nodo)
      const caja = nodo.getBoundingClientRect()
      return {
        animationName: calculado.animationName,
        display: calculado.display,
        opacity: calculado.opacity,
        pointerEvents: calculado.pointerEvents,
        caja: {
          top: caja.top,
          bottom: caja.bottom,
          left: caja.left,
          right: caja.right,
          width: caja.width,
          height: caja.height,
        },
      }
    }
    const cajaAvatar = (nodo: HTMLElement) => {
      const caja = nodo.getBoundingClientRect()
      return {
        top: caja.top,
        bottom: caja.bottom,
        left: caja.left,
        right: caja.right,
        width: caja.width,
        height: caja.height,
      }
    }
    return {
      animacionesGolpe: golpe.getAnimations({ subtree: true }).length,
      animacionesCarino: carino.getAnimations({ subtree: true }).length,
      golpe: {
        palo: estilo(golpe.querySelector('.avatar__palo')),
        impacto: estilo(golpe.querySelector('.avatar__impacto')),
        imagen: estilo(golpe.querySelector('.avatar__imagen')),
        vineta: estilo(golpe.querySelector('.avatar__vineta')),
        caja: cajaAvatar(golpe),
      },
      carino: {
        corazones: Array.from(carino.querySelectorAll('.avatar__corazon')).map(
          (nodo) => estilo(nodo),
        ),
        aspecto: estilo(carino.querySelector('.avatar__aspecto')),
        imagen: estilo(carino.querySelector('.avatar__imagen')),
        vineta: estilo(carino.querySelector('.avatar__vineta')),
        caja: cajaAvatar(carino),
      },
    }
  })

  expect(reducido.animacionesGolpe).toBe(0)
  expect(reducido.animacionesCarino).toBe(0)
  for (const nodo of [
    reducido.golpe.palo,
    reducido.golpe.impacto,
    ...reducido.carino.corazones,
  ]) {
    expect(nodo?.display).toBe('none')
  }
  expect(reducido.golpe.imagen?.animationName).toBe('none')
  expect(reducido.carino.imagen?.animationName).toBe('none')
  expect(reducido.carino.aspecto?.display).toBe('none')
  for (const [reaccion, caja] of [
    [reducido.golpe, reducido.golpe.caja],
    [reducido.carino, reducido.carino.caja],
  ] as const) {
    const vineta = reaccion.vineta
    expect(vineta?.display).not.toBe('none')
    expect(vineta?.opacity).toBe('1')
    expect(vineta?.pointerEvents).toBe('none')
    expect(vineta?.animationName).toBe('none')
    expect(vineta!.caja.width).toBeLessThanOrEqual(caja.width * 0.45)
    expect(vineta!.caja.height).toBeLessThanOrEqual(caja.height * 0.45)
    expect(vineta!.caja.bottom).toBeLessThanOrEqual(
      caja.top + caja.height * 0.4,
    )
  }
})
