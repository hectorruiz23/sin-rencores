// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react'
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

describe('Inicio', () => {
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
