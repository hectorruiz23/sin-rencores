import { describe, expect, it } from 'vitest'
import altaJson from '../../../testdata/protocol/alta.json'
import votoJson from '../../../testdata/protocol/voto.json'
import { esFixtureWS, leerFixture, type Mensaje } from './protocolo'
import { ClienteHTTP, ErrorHTTP } from './http'
import { crearFetchFalso, fetchSinRed } from './pruebas'

const CREDENCIAL = altaJson.salida.cuerpo.credencial
const SNAPSHOT_ALTA = altaJson.salida.cuerpo.snapshot

function snapshotVoto() {
  const fixture = leerFixture(votoJson, 'voto')
  if (!esFixtureWS(fixture)) throw new Error('voto debe ser WS')
  const mensaje = fixture.salida.mensajes.find(
    (m): m is Extract<Mensaje, { tipo: 'snapshot' }> => m.tipo === 'snapshot',
  )
  if (!mensaje) throw new Error('el fixture voto no tiene snapshot')
  return mensaje.snapshot
}

describe('ClienteHTTP', () => {
  it('da de alta un jugador con el mismo JSON del fixture de Go y valida la respuesta', async () => {
    const { fetch, peticiones } = crearFetchFalso([
      { estado: 201, cuerpo: altaJson.salida.cuerpo },
    ])
    const cliente = new ClienteHTTP({ fetch })
    const respuesta = await cliente.altaJugador('K7M2QX', altaJson.entrada.cuerpo)

    expect(respuesta.credencial).toBe(CREDENCIAL)
    expect(respuesta.snapshot).toEqual(SNAPSHOT_ALTA)
    expect(peticiones).toHaveLength(1)
    const peticion = peticiones[0]
    expect(peticion?.url).toBe('/api/salas/K7M2QX/jugadores')
    expect(peticion?.init?.method).toBe('POST')
    expect(JSON.parse(String(peticion?.init?.body))).toEqual(altaJson.entrada.cuerpo)
    expect(peticion?.url).not.toContain(CREDENCIAL)
  })

  it('crea salas con modalidad, temporizador y perfil coherentes y observador con {}', async () => {
    const respuesta = { credencial: CREDENCIAL, snapshot: SNAPSHOT_ALTA }
    const { fetch, peticiones } = crearFetchFalso([
      { estado: 201, cuerpo: respuesta },
      { estado: 201, cuerpo: respuesta },
      { estado: 201, cuerpo: respuesta },
    ])
    const cliente = new ClienteHTTP({ fetch })

    await cliente.crearSala({
      modalidad: 'anfitrion_director',
      temporizador_s: null,
      preguntas: { fuente: 'catalogo' },
    })
    await cliente.crearSala({
      modalidad: 'anfitrion_jugador',
      temporizador_s: 45,
      perfil: { nombre: 'Héctor', avatar: 'zorro' },
      preguntas: { fuente: 'mezcla', propias: '¿Quién organiza?\n¿Quién llega tarde?' },
    })
    await cliente.altaObservador('K7M2QX')

    expect(peticiones[0]?.url).toBe('/api/salas')
    expect(JSON.parse(String(peticiones[0]?.init?.body))).toEqual({
      modalidad: 'anfitrion_director',
      temporizador_s: null,
      preguntas: { fuente: 'catalogo' },
    })
    expect(JSON.parse(String(peticiones[1]?.init?.body))).toEqual({
      modalidad: 'anfitrion_jugador',
      temporizador_s: 45,
      perfil: { nombre: 'Héctor', avatar: 'zorro' },
      preguntas: {
        fuente: 'mezcla',
        propias: '¿Quién organiza?\n¿Quién llega tarde?',
      },
    })
    expect(peticiones[2]?.url).toBe('/api/salas/K7M2QX/observadores')
    expect(peticiones[2]?.init?.body).toBe('{}')
  })

  it('reanuda con Authorization Bearer y sin credencial en la URL ni en el cuerpo', async () => {
    const { fetch, peticiones } = crearFetchFalso([
      { estado: 200, cuerpo: { snapshot: snapshotVoto() } },
    ])
    const cliente = new ClienteHTTP({ fetch })
    const snapshot = await cliente.reanudar('K7M2QX', CREDENCIAL)

    expect(snapshot).toEqual(snapshotVoto())
    const peticion = peticiones[0]
    expect(peticion?.url).toBe('/api/salas/K7M2QX/reanudar')
    expect(peticion?.url).not.toContain(CREDENCIAL)
    expect(peticion?.init?.method).toBe('POST')
    expect(peticion?.init?.body).toBeUndefined()
    expect((peticion?.init?.headers as Record<string, string>).Authorization).toBe(
      `Bearer ${CREDENCIAL}`,
    )
  })

  it('traduce errores HTTP uniformes a ErrorHTTP y rechaza respuestas inválidas', async () => {
    const { fetch } = crearFetchFalso([
      {
        estado: 409,
        cuerpo: {
          error: {
            codigo: 'sala_llena',
            mensaje: 'La sala ya está completa.',
            reintentable: true,
          },
        },
      },
      {
        estado: 401,
        cuerpo: {
          error: {
            codigo: 'credencial_invalida',
            mensaje: 'La credencial no es válida.',
            reintentable: false,
          },
        },
      },
      { estado: 201, cuerpo: { credencial: CREDENCIAL, snapshot: { mal: true } } },
    ])
    const cliente = new ClienteHTTP({ fetch })

    await expect(
      cliente.altaJugador('K7M2QX', { nombre: 'Carlos', avatar: 'gato' }),
    ).rejects.toMatchObject({
      name: 'ErrorHTTP',
      codigo: 'sala_llena',
      mensaje: 'La sala ya está completa.',
      estado: 409,
      reintentable: true,
    })
    await expect(cliente.reanudar('K7M2QX', CREDENCIAL)).rejects.toBeInstanceOf(ErrorHTTP)
    await expect(
      cliente.altaJugador('K7M2QX', { nombre: 'Carlos', avatar: 'gato' }),
    ).rejects.toMatchObject({ codigo: 'formato_invalido' })
  })

  it('convierte un fallo de red en ErrorHTTP reintentable', async () => {
    const cliente = new ClienteHTTP({ fetch: fetchSinRed() })
    await expect(
      cliente.altaJugador('K7M2QX', { nombre: 'Carlos', avatar: 'gato' }),
    ).rejects.toMatchObject({
      codigo: 'red',
      estado: 0,
      reintentable: true,
    })
  })
})
