// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { crearAlmacenSesion } from '../cliente/almacen'
import { ClienteHTTP } from '../cliente/http'
import { crearFetchFalso, crearStorageFalso } from '../cliente/pruebas'
import { CLAVE_SONIDO } from '../sonido'
import { CrearSala } from './CrearSala'
import { EntrarJugador } from './EntrarJugador'
import { Inicio } from './Inicio'

afterEach(() => {
  cleanup()
  window.localStorage.clear()
  vi.unstubAllGlobals()
})

function avatarDe(contenedor: HTMLElement, id: string): HTMLElement {
  const avatar = contenedor.querySelector<HTMLElement>(
    `.pandilla .avatar[data-avatar="${id}"]`,
  )
  if (!avatar) throw new Error(`Falta el avatar ${id}`)
  return avatar
}

describe('Inicio', () => {
  it('releva zorro, gato y rana con palazo, deterioro, desconfianza y queja sin cifras', async () => {
    const usuario = userEvent.setup()
    const { container } = render(<Inicio />)
    const fondo = container.querySelector<HTMLElement>('.portada-escena')
    if (!fondo) throw new Error('Falta la escena de portada')
    const titulo = () => screen.getByRole('heading', { level: 1 }).textContent
    const zorro = avatarDe(container, 'zorro')
    const gato = avatarDe(container, 'gato')
    const rana = avatarDe(container, 'rana')

    expect(titulo()).toBe('Sin Rencores')
    for (const avatar of [zorro, gato, rana]) {
      expect(avatar.getAttribute('data-aspecto')).toBe('feliz')
      expect(avatar.getAttribute('data-reaccion')).toBeNull()
      expect(avatar.getAttribute('data-desconfianza')).toBeNull()
    }
    expect(container.querySelector('.portada__queja')).toBeNull()

    await usuario.click(fondo)
    expect(titulo()).toBe('Sin Rencores.')
    expect(zorro.getAttribute('data-reaccion')).toBe('golpe')
    expect(zorro.getAttribute('data-aspecto')).toBe('tirita')
    expect(gato.getAttribute('data-reaccion')).toBeNull()
    expect(gato.getAttribute('data-aspecto')).toBe('feliz')
    expect(rana.getAttribute('data-aspecto')).toBe('feliz')

    await usuario.click(fondo)
    expect(titulo()).toBe('Sin Rencores..')
    expect(zorro.getAttribute('data-reaccion')).toBeNull()
    expect(zorro.getAttribute('data-aspecto')).toBe('tirita')
    expect(gato.getAttribute('data-reaccion')).toBe('golpe')
    expect(gato.getAttribute('data-aspecto')).toBe('tirita')
    expect(rana.getAttribute('data-aspecto')).toBe('feliz')

    await usuario.click(fondo)
    expect(titulo()).toBe('Sin Rencores...')
    expect(zorro.getAttribute('data-aspecto')).toBe('tirita')
    expect(gato.getAttribute('data-aspecto')).toBe('tirita')
    expect(gato.getAttribute('data-reaccion')).toBeNull()
    expect(rana.getAttribute('data-reaccion')).toBe('golpe')
    expect(rana.getAttribute('data-aspecto')).toBe('tirita')
    expect(container.querySelector('.avatar__desconfianza')).toBeNull()

    await usuario.click(fondo)
    expect(titulo()).toBe('Sin Rencores...?')
    expect(zorro.getAttribute('data-reaccion')).toBe('golpe')
    expect(zorro.getAttribute('data-aspecto')).toBe('ojo_morado')
    expect(gato.getAttribute('data-aspecto')).toBe('tirita')
    expect(rana.getAttribute('data-aspecto')).toBe('tirita')
    expect(container.querySelector('.portada__queja')).toBeNull()
    expect(
      container.querySelector('.pandilla')?.getAttribute('data-desconfianza'),
    ).toBe('true')
    for (const avatar of [zorro, gato, rana]) {
      expect(avatar.getAttribute('data-desconfianza')).toBe('true')
    }
    expect(zorro.querySelector('.avatar__desconfianza')).toBeNull()
    for (const avatar of [gato, rana]) {
      expect(avatar.querySelector('.avatar__desconfianza svg path')).not.toBeNull()
    }

    await usuario.click(fondo)
    expect(titulo()).toBe('Sin Rencores...?')
    expect(zorro.getAttribute('data-reaccion')).toBeNull()
    expect(gato.getAttribute('data-reaccion')).toBe('golpe')
    expect(gato.getAttribute('data-aspecto')).toBe('ojo_morado')
    expect(screen.getByRole('status').textContent).toBe(
      '¿Pero tú qué problema tienes?',
    )
    for (const avatar of [zorro, gato, rana]) {
      expect(avatar.getAttribute('data-desconfianza')).toBe('true')
    }

    await usuario.click(fondo)
    expect(rana.getAttribute('data-reaccion')).toBe('golpe')
    expect(rana.getAttribute('data-aspecto')).toBe('ojo_morado')
    expect(screen.getByRole('status').textContent).toBe(
      '¿Pero tú qué problema tienes?',
    )

    for (let toque = 7; toque <= 13; toque += 1) {
      await usuario.click(fondo)
    }
    expect(titulo()).toBe('Sin Rencores...?')
    for (const avatar of [zorro, gato, rana]) {
      expect(avatar.getAttribute('data-aspecto')).toBe('alma')
      expect(avatar.getAttribute('data-desconfianza')).toBe('true')
      expect(avatar.textContent).toBe('')
    }
    expect(screen.getByRole('status').textContent).toBe(
      '¿Pero tú qué problema tienes?',
    )
    expect(
      container.querySelectorAll(
        'progress, meter, output, [role="progressbar"]',
      ),
    ).toHaveLength(0)
    expect(container.textContent).not.toMatch(/[0-9]/)
  })

  it('excluye navegación, controles, scroll y eventos duplicados', async () => {
    const usuario = userEvent.setup()
    const { container } = render(<Inicio />)
    const fondo = container.querySelector<HTMLElement>('.portada-escena')
    if (!fondo) throw new Error('Falta la escena de portada')
    const titulo = () => screen.getByRole('heading', { level: 1 }).textContent
    const enlace = screen.getByRole('link', { name: 'Crear una sala' })
    enlace.addEventListener('click', (evento) => evento.preventDefault())
    await usuario.click(enlace)
    expect(titulo()).toBe('Sin Rencores')
    expect(container.querySelector('.avatar[data-reaccion]')).toBeNull()

    const botonSonido = screen.getByRole('button', { name: /Sonido cómico/ })
    await usuario.click(botonSonido)
    expect(titulo()).toBe('Sin Rencores')
    expect(container.querySelector('.avatar[data-reaccion]')).toBeNull()

    fireEvent.pointerDown(fondo, {
      pointerId: 5,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.scroll(window)
    fireEvent.pointerUp(fondo, {
      pointerId: 5,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    expect(titulo()).toBe('Sin Rencores')

    fireEvent.pointerDown(fondo, {
      pointerId: 11,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.wheel(window, { deltaY: 120 })
    fireEvent.pointerUp(fondo, {
      pointerId: 11,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    expect(titulo()).toBe('Sin Rencores')

    fireEvent.pointerDown(fondo, {
      pointerId: 6,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.pointerMove(fondo, {
      pointerId: 6,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 45,
    })
    fireEvent.pointerUp(fondo, {
      pointerId: 6,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 25,
    })
    expect(titulo()).toBe('Sin Rencores')

    fireEvent.pointerDown(fondo, {
      pointerId: 7,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.pointerCancel(fondo, { pointerId: 7 })
    fireEvent.pointerUp(fondo, {
      pointerId: 7,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    expect(titulo()).toBe('Sin Rencores')

    fireEvent.pointerDown(fondo, {
      pointerId: 8,
      button: 2,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.pointerUp(fondo, {
      pointerId: 8,
      button: 2,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    expect(titulo()).toBe('Sin Rencores')

    fireEvent.pointerUp(fondo, {
      pointerId: 9,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.click(fondo)
    expect(titulo()).toBe('Sin Rencores')

    fireEvent.pointerDown(fondo, {
      pointerId: 10,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.pointerUp(fondo, {
      pointerId: 10,
      button: 0,
      isPrimary: true,
      clientX: 21,
      clientY: 21,
    })
    fireEvent.click(fondo)
    fireEvent.pointerUp(fondo, {
      pointerId: 10,
      button: 0,
      isPrimary: true,
      clientX: 21,
      clientY: 21,
    })
    expect(titulo()).toBe('Sin Rencores.')
  })

  it('atiende clics sintéticos sin duplicar los toques de puntero', () => {
    const { container } = render(<Inicio />)
    const fondo = container.querySelector<HTMLElement>('.portada-escena')
    if (!fondo) throw new Error('Falta la escena de portada')
    fireEvent.click(fondo)
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(
      'Sin Rencores.',
    )
    fireEvent.pointerDown(fondo, {
      pointerId: 21,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.pointerUp(fondo, {
      pointerId: 21,
      button: 0,
      isPrimary: true,
      clientX: 20,
      clientY: 20,
    })
    fireEvent.click(fondo)
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(
      'Sin Rencores..',
    )
  })

  it('reproduce el golpe solo con el sonido activo y calla al silenciarlo', async () => {
    const usuario = userEvent.setup()
    const inicios: string[] = []
    const instancias: Array<{ state: string }> = []
    class AudioFalso {
      state = 'running'
      currentTime = 0
      destination = {}
      constructor() {
        instancias.push(this)
      }
      resume() {
        return Promise.resolve()
      }
      createOscillator() {
        return {
          type: '',
          frequency: {
            setValueAtTime() {},
            exponentialRampToValueAtTime() {},
          },
          connect() {},
          start() {
            inicios.push('inicio')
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
    vi.stubGlobal('AudioContext', AudioFalso)
    const { container } = render(<Inicio />)
    const fondo = container.querySelector<HTMLElement>('.portada-escena')
    if (!fondo) throw new Error('Falta la escena de portada')

    await usuario.click(fondo)
    expect(inicios).toHaveLength(3)

    const boton = screen.getByRole('button', { name: /Sonido cómico/ })
    await usuario.click(boton)
    expect(boton.getAttribute('aria-pressed')).toBe('false')
    await usuario.click(fondo)
    expect(inicios).toHaveLength(3)

    await usuario.click(boton)
    expect(inicios).toHaveLength(6)
    await usuario.click(fondo)
    expect(inicios).toHaveLength(9)
    for (const instancia of instancias) instancia.state = 'closed'
  })

  it('no falla al golpear el fondo si el navegador bloquea el audio', async () => {
    const usuario = userEvent.setup()
    class AudioBloqueado {
      constructor() {
        throw new Error('audio bloqueado')
      }
    }
    vi.stubGlobal('AudioContext', AudioBloqueado)
    const { container } = render(<Inicio />)
    const fondo = container.querySelector<HTMLElement>('.portada-escena')
    if (!fondo) throw new Error('Falta la escena de portada')
    await usuario.click(fondo)
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(
      'Sin Rencores.',
    )
    expect(container.querySelector('.avatar[data-reaccion="golpe"]')).not.toBeNull()
  })

  it('mantiene el estado solo en memoria y lo reinicia al recargar', async () => {
    const usuario = userEvent.setup()
    const primera = render(<Inicio />)
    const fondo = primera.container.querySelector<HTMLElement>('.portada-escena')
    if (!fondo) throw new Error('Falta la escena de portada')
    for (let toque = 0; toque < 5; toque += 1) {
      await usuario.click(fondo)
    }
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(
      'Sin Rencores...?',
    )
    expect(screen.getByRole('status').textContent).toBe(
      '¿Pero tú qué problema tienes?',
    )
    expect(window.localStorage.length).toBe(0)
    primera.unmount()

    render(<Inicio />)
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(
      'Sin Rencores',
    )
    expect(screen.queryByRole('status')).toBeNull()
    expect(document.querySelector('.avatar__desconfianza')).toBeNull()
    for (const avatar of document.querySelectorAll('.pandilla .avatar')) {
      expect(avatar.getAttribute('data-aspecto')).toBe('feliz')
      expect(avatar.getAttribute('data-reaccion')).toBeNull()
    }
  })

  it('silencia y reactiva el sonido cómico de la portada y recuerda la preferencia', async () => {
    const usuario = userEvent.setup()
    render(<Inicio />)

    const boton = screen.getByRole('button', { name: /Sonido cómico/ })
    expect(boton.getAttribute('aria-pressed')).toBe('true')
    expect(boton.textContent).toContain('activado')

    await usuario.click(boton)
    expect(boton.getAttribute('aria-pressed')).toBe('false')
    expect(boton.textContent).toContain('silenciado')
    expect(window.localStorage.getItem(CLAVE_SONIDO)).toBe('silencio')

    await usuario.click(boton)
    expect(boton.getAttribute('aria-pressed')).toBe('true')
    expect(boton.textContent).toContain('activado')
    expect(window.localStorage.getItem(CLAVE_SONIDO)).toBe('activo')
  })

  it('no falla al activar el sonido si el navegador lo bloquea', async () => {
    const usuario = userEvent.setup()
    class AudioBloqueado {
      constructor() {
        throw new Error('audio bloqueado')
      }
    }
    vi.stubGlobal('AudioContext', AudioBloqueado)
    render(<Inicio />)

    const boton = screen.getByRole('button', { name: /Sonido cómico/ })
    await usuario.click(boton)
    await usuario.click(boton)
    expect(boton.getAttribute('aria-pressed')).toBe('true')
    expect(boton.textContent).toContain('activado')
  })
})

describe('CrearSala', () => {
  it('muestra errores concretos y conserva los datos corregibles sin enviar', async () => {
    const usuario = userEvent.setup()
    const fetch = vi.fn()
    const cliente = new ClienteHTTP({ fetch: fetch as unknown as typeof globalThis.fetch })
    render(<CrearSala cliente={cliente} onSesion={() => {}} />)

    await usuario.type(screen.getByLabelText('Nombre'), 'Héctor')
    await usuario.click(screen.getByRole('radio', { name: '45 s' }))
    await usuario.click(screen.getByRole('radio', { name: 'Mezcla' }))
    await usuario.click(screen.getByRole('button', { name: 'Crear sala' }))

    expect(
      screen.getByText('Escribe al menos una pregunta (una por línea).'),
    ).toBeTruthy()
    expect((screen.getByLabelText('Nombre') as HTMLInputElement).value).toBe(
      'Héctor',
    )
    expect(
      (screen.getByRole('radio', { name: '45 s' }) as HTMLInputElement).checked,
    ).toBe(true)
    expect(
      (screen.getByRole('radio', { name: 'Mezcla' }) as HTMLInputElement).checked,
    ).toBe(true)
    expect(fetch).not.toHaveBeenCalled()
  })

  it('oculta el perfil al dirigir y no lo envía', async () => {
    const usuario = userEvent.setup()
    const { fetch, peticiones } = crearFetchFalso([
      {
        estado: 400,
        cuerpo: {
          error: {
            codigo: 'entrada_invalida',
            mensaje: 'Los datos de entrada no son válidos.',
            reintentable: false,
          },
        },
      },
    ])
    const cliente = new ClienteHTTP({ fetch })
    render(<CrearSala cliente={cliente} onSesion={() => {}} />)

    await usuario.click(screen.getByRole('radio', { name: 'Solo dirijo' }))
    expect(screen.queryByLabelText('Nombre')).toBeNull()
    await usuario.click(screen.getByRole('button', { name: 'Crear sala' }))

    await waitFor(() => expect(peticiones).toHaveLength(1))
    expect(JSON.parse(String(peticiones[0]?.init?.body))).toEqual({
      modalidad: 'anfitrion_director',
      temporizador_s: 30,
    })
    expect(screen.getByText('Los datos de entrada no son válidos.')).toBeTruthy()
  })
})

describe('EntrarJugador', () => {
  it('muestra nombre duplicado junto al campo, enfoca y conserva lo escrito', async () => {
    const usuario = userEvent.setup()
    const { fetch } = crearFetchFalso([
      {
        estado: 409,
        cuerpo: {
          error: {
            codigo: 'nombre_duplicado',
            mensaje: 'Ya hay un jugador con ese nombre en la sala.',
            reintentable: false,
          },
        },
      },
    ])
    const cliente = new ClienteHTTP({ fetch })
    const almacen = crearAlmacenSesion(crearStorageFalso())
    render(
      <EntrarJugador
        cliente={cliente}
        almacen={almacen}
        pinInicial="K7M2QX"
        onSesion={() => {}}
      />,
    )

    await usuario.type(screen.getByLabelText('Nombre'), 'Héctor')
    await usuario.click(screen.getByRole('radio', { name: 'Búho' }))
    await usuario.click(screen.getByRole('button', { name: 'Entrar como jugador' }))

    const error = await screen.findByText(
      'Ya hay un jugador con ese nombre en la sala.',
    )
    expect(error.getAttribute('role')).toBe('alert')
    const nombre = screen.getByLabelText('Nombre') as HTMLInputElement
    expect(nombre.value).toBe('Héctor')
    expect(nombre.getAttribute('aria-invalid')).toBe('true')
    expect(document.activeElement).toBe(nombre)
    expect((screen.getByLabelText('PIN') as HTMLInputElement).value).toBe(
      'K7M2QX',
    )
    expect(
      (screen.getByRole('radio', { name: 'Búho' }) as HTMLInputElement).checked,
    ).toBe(true)
  })
})
