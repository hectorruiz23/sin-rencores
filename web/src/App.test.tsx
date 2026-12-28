import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import App, { leerRuta } from './App'

describe('App', () => {
  it('muestra el título del juego en español', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('<h1>Sin Rencores</h1>')
    expect(html).toContain('votación anónima')
  })

  it('ofrece crear sala, entrar como jugador y ver la partida en TV', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('href="/crear"')
    expect(html).toContain('href="/entrar"')
    expect(html).toContain('href="/tv"')
    expect(html).toContain('Crear una sala')
    expect(html).toContain('Entrar en la partida')
    expect(html).toContain('Ver la partida en la televisión')
  })

  it('interpreta las rutas públicas sin detectar permisos por pantalla', () => {
    expect(leerRuta('/')).toEqual({ vista: 'inicio' })
    expect(leerRuta('/crear')).toEqual({ vista: 'crear' })
    expect(leerRuta('/entrar')).toEqual({ vista: 'entrar', pin: null })
    expect(leerRuta('/tv')).toEqual({ vista: 'tv' })
    expect(leerRuta('/television')).toEqual({ vista: 'tv' })
    expect(leerRuta('/j/k7m2qx')).toEqual({
      vista: 'entrar',
      pin: 'K7M2QX',
    })
    expect(leerRuta('/j/K7M2QX/')).toEqual({
      vista: 'entrar',
      pin: 'K7M2QX',
    })
  })
})
