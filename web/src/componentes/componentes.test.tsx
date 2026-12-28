// @vitest-environment jsdom
import { AVATARES } from '../avatares'
import {
  ASPECTOS_AVATAR,
  Avatar,
  anteriorAspecto,
  normalizarAspecto,
  siguienteAspecto,
} from './Avatar'
import { useState } from 'react'
import { cleanup, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  Aviso,
  BannerSinConexion,
  Boton,
  Dialogo,
  ElementoLista,
  EstadoCargando,
  EstadoVacio,
  Lista,
  Podio,
  Progreso,
  Temporizador,
  formatearTiempo,
} from './index'

afterEach(() => {
  cleanup()
})

describe('Boton', () => {
  it('se activa con teclado Enter y Espacio', async () => {
    const usuario = userEvent.setup()
    const alPulsar = vi.fn()
    render(<Boton onClick={alPulsar}>Crear sala</Boton>)

    const boton = screen.getByRole('button', { name: 'Crear sala' })
    await usuario.tab()
    expect(document.activeElement).toBe(boton)

    await usuario.keyboard('{Enter}')
    await usuario.keyboard(' ')
    expect(alPulsar).toHaveBeenCalledTimes(2)
  })

  it('muestra el estado ocupado, se deshabilita y no dispara acciones', async () => {
    const usuario = userEvent.setup()
    const alPulsar = vi.fn()
    render(
      <Boton
        cargando
        textoCargando="Creando sala…"
        onClick={alPulsar}
      >
        Crear sala
      </Boton>,
    )

    const boton = screen.getByRole('button', { name: 'Creando sala…' })
    expect((boton as HTMLButtonElement).disabled).toBe(true)
    expect(boton.getAttribute('aria-busy')).toBe('true')
    await usuario.click(boton)
    expect(alPulsar).not.toHaveBeenCalled()
  })

  it('omite los botones deshabilitados en el orden de tabulación', async () => {
    const usuario = userEvent.setup()
    render(
      <>
        <Boton>Primero</Boton>
        <Boton disabled>Siguiente</Boton>
        <Boton>Tercero</Boton>
      </>,
    )

    const primero = screen.getByRole('button', { name: 'Primero' })
    const tercero = screen.getByRole('button', { name: 'Tercero' })
    await usuario.tab()
    expect(document.activeElement).toBe(primero)
    await usuario.tab()
    expect(document.activeElement).toBe(tercero)
  })
})

function EjemploDialogo({
  alConfirmar = () => {},
  ocupado = false,
}: {
  alConfirmar?: () => void
  ocupado?: boolean
}) {
  const [abierto, setAbierto] = useState(false)
  return (
    <>
      <button type="button" onClick={() => setAbierto(true)}>
        Finalizar partida
      </button>
      <Dialogo
        abierto={abierto}
        titulo="¿Finalizar la partida?"
        textoConfirmar="Finalizar partida"
        peligro
        ocupado={ocupado}
        onConfirmar={() => {
          alConfirmar()
          setAbierto(false)
        }}
        onCancelar={() => setAbierto(false)}
      >
        <p>
          La ronda actual se descartará sin puntos ni podio, y la cola de
          preguntas pendientes se descartará.
        </p>
      </Dialogo>
    </>
  )
}

describe('Dialogo', () => {
  it('enfoca Cancelar al abrir, atrapa el foco y devuelve el foco al cerrar con Escape', async () => {
    const usuario = userEvent.setup()
    render(<EjemploDialogo />)

    const abridor = screen.getByRole('button', { name: 'Finalizar partida' })
    await usuario.click(abridor)

    const dialogo = screen.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    expect(dialogo.getAttribute('aria-modal')).toBe('true')
    const descripcionId = dialogo.getAttribute('aria-describedby')
    expect(descripcionId).toBeTruthy()
    expect(document.getElementById(descripcionId!)?.textContent).toContain(
      'La ronda actual se descartará',
    )

    const cancelar = within(dialogo).getByRole('button', { name: 'Cancelar' })
    const confirmar = within(dialogo).getByRole('button', {
      name: 'Finalizar partida',
    })
    expect(document.activeElement).toBe(cancelar)

    await usuario.tab()
    expect(document.activeElement).toBe(confirmar)
    await usuario.tab()
    expect(document.activeElement).toBe(cancelar)
    await usuario.tab({ shift: true })
    expect(document.activeElement).toBe(confirmar)

    await usuario.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(document.activeElement).toBe(abridor)
  })

  it('confirma con el botón seguro y devuelve el foco al abridor', async () => {
    const usuario = userEvent.setup()
    const alConfirmar = vi.fn()
    render(<EjemploDialogo alConfirmar={alConfirmar} />)

    const abridor = screen.getByRole('button', { name: 'Finalizar partida' })
    await usuario.click(abridor)
    const dialogo = screen.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    const botonConfirmar = within(dialogo).getByRole('button', {
      name: 'Finalizar partida',
    })
    await usuario.click(botonConfirmar)

    expect(alConfirmar).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(document.activeElement).toBe(abridor)
  })

  it('deshabilita la confirmación ocupada y mantiene el foco atrapado', async () => {
    const usuario = userEvent.setup()
    const alConfirmar = vi.fn()
    render(<EjemploDialogo alConfirmar={alConfirmar} ocupado />)

    await usuario.click(
      screen.getByRole('button', { name: 'Finalizar partida' }),
    )
    const dialogo = screen.getByRole('dialog', {
      name: '¿Finalizar la partida?',
    })
    const confirmar = within(dialogo).getByRole('button', {
      name: 'Finalizar partida',
    }) as HTMLButtonElement
    const cancelar = within(dialogo).getByRole('button', {
      name: 'Cancelar',
    })

    expect(confirmar.disabled).toBe(true)
    expect(confirmar.getAttribute('aria-busy')).toBe('true')
    expect(document.activeElement).toBe(cancelar)
    await usuario.tab()
    expect(document.activeElement).toBe(cancelar)
    await usuario.click(confirmar)
    expect(alConfirmar).not.toHaveBeenCalled()
  })
})

describe('Avatar y Lista', () => {
  it('oculta el avatar decorativo y muestra las personas en la lista etiquetada', () => {
    render(
      <Lista titulo="Participantes" contador="2/20" etiqueta="Participantes">
        <ElementoLista
          avatar="zorro"
          nombre="Héctor"
          marca="Anfitrión"
          propio
        />
        <ElementoLista avatar="gato" nombre="Ana" detalle="Tú" />
      </Lista>,
    )

    const lista = screen.getByRole('list', { name: 'Participantes' })
    expect(lista.tagName).toBe('UL')
    expect(screen.getAllByRole('listitem')).toHaveLength(2)
    expect(screen.getByText('Héctor')).toBeTruthy()
    expect(screen.getByText('Anfitrión')).toBeTruthy()
    expect(screen.getByText('Ana')).toBeTruthy()
    expect(screen.getByText('2/20')).toBeTruthy()

    const avatar = document.querySelector('.avatar')
    expect(avatar?.getAttribute('aria-hidden')).toBe('true')
    expect(avatar?.querySelector('img')?.getAttribute('alt')).toBe('')
    expect(screen.queryByRole('img')).toBeNull()
    expect(screen.getAllByRole('listitem')[0]?.getAttribute('aria-current')).toBe(
      'true',
    )
  })

  it('admite listas ordenadas y elementos seleccionados', () => {
    render(
      <Lista titulo="Clasificación final" ordenada>
        <ElementoLista
          avatar="gato"
          nombre="Ana"
          marca="4 aciertos"
          seleccionado
        />
      </Lista>,
    )

    expect(screen.getByRole('list', { name: 'Clasificación final' }).tagName).toBe(
      'OL',
    )
    expect(screen.getByRole('listitem').getAttribute('data-seleccionado')).toBe(
      'true',
    )
    expect(screen.getByRole('listitem').className).toContain(
      'lista__elemento--seleccionado',
    )
  })
})

describe('Progreso y Temporizador', () => {
  it('expone el valor de progreso limitado a su máximo', () => {
    render(
      <>
        <Progreso valor={25} etiqueta="Tiempo restante" mostrarValor />
        <Progreso valor={140} max={100} etiqueta="Carga" />
      </>,
    )

    const tiempo = screen.getByRole('progressbar', {
      name: 'Tiempo restante',
    })
    expect(tiempo.getAttribute('aria-valuenow')).toBe('25')
    expect(tiempo.getAttribute('aria-valuemax')).toBe('100')
    expect(screen.getByText('25 %')).toBeTruthy()
    expect(
      (tiempo.querySelector('.progreso__barra') as HTMLElement).style.width,
    ).toBe('25%')

    const carga = screen.getByRole('progressbar', { name: 'Carga' })
    expect(carga.getAttribute('aria-valuenow')).toBe('100')
  })

  it('formatea el tiempo, anuncia sin cada segundo y muestra pausa o límite', () => {
    expect(formatearTiempo(null)).toBe('Sin límite')
    expect(formatearTiempo(24000)).toBe('00:24')
    expect(formatearTiempo(700)).toBe('00:01')
    expect(formatearTiempo(0)).toBe('00:00')

    const { rerender } = render(<Temporizador restanteMs={24000} />)
    const timer = screen.getByRole('timer', {
      name: 'Tiempo restante: 00:24',
    })
    expect(timer.getAttribute('aria-live')).toBe('off')
    expect(timer.textContent).toContain('00:24')

    rerender(<Temporizador restanteMs={7000} congelado />)
    expect(screen.getByRole('timer', { name: /congelado/ }).textContent).toContain(
      'Tiempo congelado',
    )
    expect(screen.getByText('00:07')).toBeTruthy()

    rerender(<Temporizador restanteMs={null} ilimitado />)
    expect(screen.getByRole('timer', { name: 'Tiempo restante: Sin límite' }).textContent).toBe(
      'Sin límite',
    )

    rerender(<Temporizador restanteMs={0} cerrando />)
    expect(screen.getByRole('timer', { name: 'Cerrando la ronda' }).textContent).toBe(
      'Cerrando…',
    )
  })
})

describe('Estados', () => {
  it('anuncia la carga con aria-busy y texto en español', () => {
    render(<EstadoCargando texto="Recuperando sesión…" />)

    const estado = screen.getByRole('status')
    expect(estado.getAttribute('aria-busy')).toBe('true')
    expect(estado.textContent).toContain('Recuperando sesión…')
    expect(estado.querySelector('.esqueleto')?.getAttribute('aria-hidden')).toBe(
      'true',
    )
  })

  it('usa role alert para errores y permite reintentar', async () => {
    const usuario = userEvent.setup()
    const alReintentar = vi.fn()
    render(
      <Aviso tono="error" onReintentar={alReintentar}>
        No se pudo conectar con la sala.
      </Aviso>,
    )

    const aviso = screen.getByRole('alert')
    expect(aviso.textContent).toContain('No se pudo conectar con la sala.')
    await usuario.click(
      screen.getByRole('button', { name: 'Reintentar ahora' }),
    )
    expect(alReintentar).toHaveBeenCalledTimes(1)
  })

  it('muestra el banner sin conexión solo cuando está visible', () => {
    const { rerender } = render(<BannerSinConexion visible={false} />)
    expect(screen.queryByRole('alert')).toBeNull()

    rerender(<BannerSinConexion visible />)
    expect(screen.getByRole('alert').textContent).toContain(
      'Sin conexión. Reconectando…',
    )
  })

  it('muestra el estado vacío con título y descripción', () => {
    render(
      <EstadoVacio
        titulo="Nadie votó en esta ronda"
        descripcion="No hay porcentajes que mostrar."
      />,
    )
    const vacio = screen.getByRole('status')
    expect(vacio.textContent).toContain('Nadie votó en esta ronda')
    expect(vacio.textContent).toContain('No hay porcentajes que mostrar.')
  })
})

it('ilustra cada animal con un recurso local distinto y conserva la inicial de reserva', () => {
  const { container } = render(<>
    {AVATARES.map(({ id }) => <Avatar key={id} avatar={id} />)}
    <Avatar avatar="inventado" />
  </>)
  const imagenes = Array.from(container.querySelectorAll('img'))
  expect(new Set(imagenes.map(img => img.src)).size).toBe(AVATARES.length)
  expect(container.lastElementChild?.textContent).toBe('I')
})

describe('Avatar: aspectos y reacciones', () => {
  it('aplica los cinco aspectos progresivos a las 16 siluetas sin cifras ni medidores', () => {
    expect(ASPECTOS_AVATAR).toEqual([
      'feliz',
      'tirita',
      'ojo_morado',
      'vendas',
      'alma',
    ])
    const { container } = render(
      <>
        {AVATARES.map(({ id }) =>
          ASPECTOS_AVATAR.map((aspecto) => (
            <Avatar
              key={`${id}-${aspecto}`}
              avatar={id}
              aspecto={aspecto}
            />
          )),
        )}
      </>,
    )
    const avatares = Array.from(container.querySelectorAll('.avatar'))
    expect(avatares).toHaveLength(AVATARES.length * ASPECTOS_AVATAR.length)
    expect(
      new Set(avatares.map((nodo) => nodo.querySelector('img')?.src)).size,
    ).toBe(AVATARES.length)
    expect(
      container.querySelectorAll('progress, meter, output, [role="progressbar"]'),
    ).toHaveLength(0)

    const formasVistas = new Map<string, string>()
    for (const nodo of avatares) {
      const avatar = nodo.getAttribute('data-avatar') ?? ''
      const aspecto = nodo.getAttribute('data-aspecto') ?? ''
      expect(avatar).toBeTruthy()
      expect(aspecto).toBeTruthy()
      expect(nodo.getAttribute('aria-hidden')).toBe('true')
      expect(nodo.textContent).toBe('')
      expect(nodo.querySelector('img')?.getAttribute('alt')).toBe('')
      const capa = nodo.querySelector('.avatar__aspecto')
      if (aspecto === 'feliz') {
        expect(capa).toBeNull()
        continue
      }
      expect(capa).not.toBeNull()
      expect(capa?.getAttribute('data-forma')).toBe(aspecto)
      expect(capa?.querySelector('svg.avatar__dibujo')).not.toBeNull()
      const dibujo = capa?.innerHTML ?? ''
      expect(dibujo).not.toBe('')
      expect(dibujo).not.toMatch(/<text|<title|[0-9]+%/)
      formasVistas.set(aspecto, dibujo)
    }
    expect(new Set(formasVistas.values()).size).toBe(4)
    for (const forma of formasVistas.values()) {
      expect(forma).not.toContain('progress')
    }
  })

  it('progresa y retrocede de forma reversible entre aspectos', () => {
    expect(normalizarAspecto()).toBe('feliz')
    expect(normalizarAspecto(0)).toBe('feliz')
    expect(normalizarAspecto(2)).toBe('ojo_morado')
    expect(normalizarAspecto(4)).toBe('alma')
    expect(normalizarAspecto(99)).toBe('alma')
    expect(normalizarAspecto(-3)).toBe('feliz')
    expect(normalizarAspecto('inventado' as never)).toBe('feliz')

    let actual = 'feliz' as (typeof ASPECTOS_AVATAR)[number]
    const progresion = [actual]
    for (let paso = 1; paso < ASPECTOS_AVATAR.length; paso += 1) {
      actual = siguienteAspecto(actual)
      progresion.push(actual)
    }
    expect(progresion).toEqual([...ASPECTOS_AVATAR])
    expect(siguienteAspecto('alma')).toBe('alma')

    const regreso = [actual]
    while (actual !== 'feliz') {
      actual = anteriorAspecto(actual)
      regreso.push(actual)
    }
    expect(regreso).toEqual([...ASPECTOS_AVATAR].reverse())
    expect(anteriorAspecto('feliz')).toBe('feliz')

    const { container, rerender } = render(
      <Avatar avatar="zorro" aspecto="alma" />,
    )
    expect(container.querySelector('.avatar__aspecto--alma')).not.toBeNull()
    rerender(<Avatar avatar="zorro" aspecto="feliz" />)
    expect(container.querySelector('.avatar__aspecto')).toBeNull()
    expect(container.querySelector('.avatar')?.getAttribute('data-aspecto')).toBe(
      'feliz',
    )
    expect(container.querySelector('img')).not.toBeNull()
  })

  it('dibuja el palazo con palo, estrella de impacto, aplastamiento y viñeta sin texto', () => {
    const { container } = render(<Avatar avatar="gato" reaccion="golpe" />)
    const avatar = container.querySelector('.avatar')
    expect(avatar?.getAttribute('data-reaccion')).toBe('golpe')
    expect(container.querySelector('.avatar__palo')).not.toBeNull()
    const impacto = container.querySelector('.avatar__impacto')
    expect(impacto?.querySelector('svg')).not.toBeNull()
    expect(impacto?.querySelector('polygon')).not.toBeNull()
    expect(container.querySelector('[data-vineta="golpe"] svg')).not.toBeNull()
    expect(avatar?.textContent).toBe('')
  })

  it('dibuja una mirada de desconfianza estática y distinta para la rana', () => {
    const { container, rerender } = render(
      <Avatar avatar="zorro" desconfianza />,
    )
    const avatar = container.querySelector('.avatar')
    expect(avatar?.getAttribute('data-desconfianza')).toBe('true')
    expect(avatar?.textContent).toBe('')
    const capa = container.querySelector('.avatar__desconfianza')
    expect(capa?.querySelector('svg path')?.getAttribute('d')).toBe(
      'M28 48L48 56M92 48L72 56',
    )

    rerender(<Avatar avatar="rana" desconfianza />)
    expect(
      container
        .querySelector('.avatar__desconfianza svg path')
        ?.getAttribute('d'),
    ).toBe('M22 26L45 33M98 26L75 33')

    rerender(<Avatar avatar="zorro" />)
    expect(
      container.querySelector('.avatar')?.getAttribute('data-desconfianza'),
    ).toBeNull()
    expect(container.querySelector('.avatar__desconfianza')).toBeNull()
  })

  it('para cariño suelta corazones y retira las heridas del aspecto', () => {
    const { container, rerender } = render(
      <Avatar
        avatar="rana"
        aspecto="vendas"
        reaccion="carino"
        claveReaccion={1}
      />,
    )
    const avatar = container.querySelector('.avatar')
    expect(avatar?.getAttribute('data-reaccion')).toBe('carino')
    expect(container.querySelector('.avatar__aspecto--vendas')).not.toBeNull()
    expect(container.querySelectorAll('.avatar__corazon')).toHaveLength(3)
    expect(container.querySelectorAll('.avatar__corazon svg')).toHaveLength(3)
    expect(container.querySelector('[data-vineta="carino"] svg path')).not.toBeNull()
    expect(avatar?.textContent).toBe('')

    const reaccionAnterior = container.querySelector('.avatar__reaccion')
    const imagenAnterior = container.querySelector('img')
    rerender(
      <Avatar
        avatar="rana"
        aspecto="vendas"
        reaccion="carino"
        claveReaccion={2}
      />,
    )
    expect(container.querySelector('.avatar__reaccion')).not.toBe(
      reaccionAnterior,
    )
    expect(container.querySelector('img')).not.toBe(imagenAnterior)

    rerender(<Avatar avatar="rana" aspecto="feliz" reaccion={null} />)
    expect(container.querySelector('.avatar__reaccion')).toBeNull()
    expect(container.querySelector('.avatar__vineta')).toBeNull()
    expect(container.querySelector('.avatar__aspecto')).toBeNull()
    expect(container.querySelector('.avatar')?.getAttribute('data-reaccion')).toBeNull()
  })
})


describe('Podio: reacciones, aspectos y accesibilidad', () => {
  const pregunta = '¿Quién se lleva el trozo más grande?'

  it('solo reaccionan las entradas con palazo o cariño al revelar, con su aspecto y descripción accesible sin magnitudes', () => {
    const { container } = render(
      <Podio
        pregunta={pregunta}
        animar
        rondaId="r-7"
        entradas={[
          {
            nombre: 'Ana',
            avatar: 'gato',
            porcentaje: 80,
            aspecto: 'tirita',
            reaccion: 'palazo',
          },
          {
            nombre: 'Bruno',
            avatar: 'oso',
            porcentaje: 20,
            aspecto: 'feliz',
            reaccion: 'curacion',
          },
          {
            nombre: 'Carla',
            avatar: 'tortuga',
            porcentaje: 10,
            aspecto: 'feliz',
            reaccion: 'ninguna',
          },
        ]}
      />,
    )
    const filas = Array.from(container.querySelectorAll('.podio__entrada'))
    expect(filas).toHaveLength(3)

    const ana = filas[0]!
    expect(ana.querySelector('.avatar')?.getAttribute('data-reaccion')).toBe(
      'golpe',
    )
    expect(ana.querySelector('.avatar')?.getAttribute('data-aspecto')).toBe(
      'tirita',
    )
    expect(ana.querySelector('.avatar__aspecto--tirita')).not.toBeNull()
    expect(ana.querySelector('.avatar__palo')).not.toBeNull()
    expect(ana.querySelector('.avatar__impacto')).not.toBeNull()
    expect(ana.querySelector('.avatar__reaccion--golpe')).not.toBeNull()
    expect(ana.getAttribute('data-consenso')).toBe('alto')
    expect(ana.querySelector('.podio__reaccion')?.textContent).toBe(
      'Recibe un palazo.',
    )

    const bruno = filas[1]!
    expect(bruno.querySelector('.avatar')?.getAttribute('data-reaccion')).toBe(
      'carino',
    )
    expect(bruno.querySelectorAll('.avatar__corazon')).toHaveLength(3)
    expect(bruno.getAttribute('data-consenso')).toBeNull()
    expect(bruno.querySelector('.podio__reaccion')?.textContent).toBe(
      'Recibe una muestra de cariño.',
    )

    const carla = filas[2]!
    expect(carla.querySelector('.avatar')?.getAttribute('data-reaccion')).toBeNull()
    expect(carla.querySelector('.avatar__reaccion')).toBeNull()
    expect(carla.querySelector('.podio__reaccion')).toBeNull()
    expect(carla.textContent).toBe('Carla10 %')

    for (const fila of filas) {
      const avatar = fila.querySelector('.avatar')
      expect(avatar?.getAttribute('aria-hidden')).toBe('true')
    }
    for (const fila of filas.slice(0, 2)) {
      expect(fila.querySelector('.podio__reaccion')?.className).toContain(
        'solo-lectores',
      )
    }
    expect(container.textContent).not.toMatch(
      /daño|crítico|critico|nivel|medidor|barra|puntos? de/i,
    )
    for (const descripcion of container.querySelectorAll('.podio__reaccion')) {
      expect(descripcion.textContent).not.toMatch(/[0-9%]/)
    }
    expect(
      container.querySelectorAll(
        'meter, progress, output, [role="progressbar"]',
      ),
    ).toHaveLength(0)
    expect(container.querySelector('.podio')?.getAttribute('data-revelar')).toBe(
      'true',
    )
  })

  it('con empate reaccionan todos los líderes visibles y conserva porcentajes iguales', () => {
    const entradas = [
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 50,
        aspecto: 'vendas' as const,
        reaccion: 'palazo' as const,
      },
      {
        nombre: 'Bruno',
        avatar: 'oso',
        porcentaje: 50,
        aspecto: 'ojo_morado' as const,
        reaccion: 'palazo' as const,
      },
      {
        nombre: 'Carla',
        avatar: 'tortuga',
        porcentaje: 25,
        aspecto: 'feliz' as const,
        reaccion: 'ninguna' as const,
      },
    ]
    const { container } = render(
      <Podio pregunta={pregunta} animar rondaId="r-8" entradas={entradas} />,
    )
    const filas = Array.from(container.querySelectorAll('.podio__entrada'))
    expect(
      filas.map((fila) =>
        fila.querySelector('.avatar')?.getAttribute('data-reaccion'),
      ),
    ).toEqual(['golpe', 'golpe', null])
    expect(
      filas.map((fila) => fila.querySelector('.avatar')?.getAttribute('data-aspecto')),
    ).toEqual(['vendas', 'ojo_morado', 'feliz'])
    expect(
      filas.map((fila) => fila.getAttribute('data-nivel')),
    ).toEqual(['0', '0', '1'])
    expect(
      filas.map((fila) => fila.querySelector('.podio__porcentaje')?.textContent),
    ).toEqual(['50 %', '50 %', '25 %'])
    expect(
      filas.slice(0, 2).map((fila) => fila.querySelector('.podio__reaccion')?.textContent),
    ).toEqual(['Recibe un palazo.', 'Recibe un palazo.'])
  })

  it('sin reacción o sin votos conserva la revelación habitual y el estado vacío', () => {
    const { container, rerender } = render(
      <Podio
        pregunta={pregunta}
        animar
        rondaId="r-9"
        entradas={[
          {
            nombre: 'Ana',
            avatar: 'gato',
            porcentaje: 100,
            aspecto: 'tirita',
            reaccion: 'ninguna',
          },
        ]}
      />,
    )
    expect(container.querySelector('.avatar')?.getAttribute('data-reaccion')).toBeNull()
    expect(container.querySelector('.avatar__aspecto--tirita')).not.toBeNull()
    expect(container.querySelector('.podio__reaccion')).toBeNull()
    expect(container.querySelector('.podio')?.getAttribute('data-revelar')).toBe(
      'true',
    )

    rerender(
      <Podio pregunta={pregunta} animar rondaId="r-10" entradas={[]} />,
    )
    expect(container.querySelector('.podio__vacio')?.textContent).toBe(
      'Nadie votó en esta ronda.',
    )
    expect(container.querySelector('.avatar')).toBeNull()
    expect(container.querySelector('.podio__reaccion')).toBeNull()
    expect(container.querySelector('.podio')?.getAttribute('data-revelar')).toBeNull()
    expect(container.textContent).not.toContain('%')
  })

  it('al reconectar conserva aspecto y descripción sin repetir la reacción, y la repite solo en otra ronda', () => {
    const entradas = [
      {
        nombre: 'Ana',
        avatar: 'gato',
        porcentaje: 75,
        aspecto: 'tirita' as const,
        reaccion: 'palazo' as const,
      },
      {
        nombre: 'Bruno',
        avatar: 'oso',
        porcentaje: 25,
        aspecto: 'feliz' as const,
        reaccion: 'ninguna' as const,
      },
    ]
    const { container, rerender } = render(
      <Podio pregunta={pregunta} animar rondaId="r-11" entradas={entradas} />,
    )
    const reaccion = container.querySelector('.avatar__reaccion--golpe')
    expect(reaccion).not.toBeNull()

    rerender(
      <Podio pregunta={pregunta} animar rondaId="r-11" entradas={entradas} />,
    )
    expect(container.querySelector('.avatar__reaccion--golpe')).toBe(reaccion)

    rerender(
      <Podio pregunta={pregunta} animar={false} rondaId="r-11" entradas={entradas} />,
    )
    expect(container.querySelector('.avatar')?.getAttribute('data-reaccion')).toBeNull()
    expect(container.querySelector('.avatar')?.getAttribute('data-aspecto')).toBe(
      'tirita',
    )
    expect(container.querySelector('.avatar__aspecto--tirita')).not.toBeNull()
    expect(container.querySelector('.podio__reaccion')?.textContent).toBe(
      'Recibe un palazo.',
    )

    rerender(
      <Podio pregunta={pregunta} animar rondaId="r-12" entradas={entradas} />,
    )
    expect(container.querySelector('.avatar__reaccion--golpe')).not.toBe(reaccion)
  })
})
