import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import App from './App'

describe('App', () => {
  it('muestra el título del juego en español', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('<h1>Sin Rencores</h1>')
    expect(html).toContain('votación anónima')
  })

  it('indica que todavía no hay partida', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('Todavía no hay partida')
  })
})
