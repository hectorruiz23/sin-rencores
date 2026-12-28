import { useCallback, useEffect, useRef, useState } from 'react'
import { crearAlmacenSesion, type AlmacenSesion } from './cliente/almacen'
import { ClienteHTTP, ErrorHTTP } from './cliente/http'
import { PIN, type Snapshot } from './cliente/protocolo'
import type { ErrorVisible } from './cliente/sesion'
import { CrearSala } from './pantallas/CrearSala'
import { EntrarJugador } from './pantallas/EntrarJugador'
import { EntrarTelevision } from './pantallas/EntrarTelevision'
import {
  PantallaRecuperando,
  PantallaSalaNoEncontrada,
} from './pantallas/EstadosSesion'
import { Inicio } from './pantallas/Inicio'
import { Sesion } from './pantallas/Sesion'

export type Ruta =
  | { vista: 'inicio' }
  | { vista: 'crear' }
  | { vista: 'entrar'; pin: string | null }
  | { vista: 'tv' }

function sinBarrasFinales(ruta: string): string {
  const limpia = ruta.replace(/\/+$/, '')
  return limpia === '' ? '/' : limpia
}

export function leerRuta(pathname: string): Ruta {
  const ruta = sinBarrasFinales(pathname)
  if (ruta === '/') return { vista: 'inicio' }
  if (ruta === '/crear') return { vista: 'crear' }
  if (ruta === '/entrar') return { vista: 'entrar', pin: null }
  if (ruta === '/tv' || ruta === '/television') return { vista: 'tv' }
  const coincidencia = /^\/j\/([^/]+)$/.exec(ruta)
  if (coincidencia) {
    let pin = ''
    try {
      pin = decodeURIComponent(coincidencia[1] ?? '').trim().toUpperCase()
    } catch {
      pin = ''
    }
    return { vista: 'entrar', pin }
  }
  return { vista: 'inicio' }
}

function rutaActual(): Ruta {
  if (typeof window === 'undefined') return { vista: 'inicio' }
  return leerRuta(window.location.pathname)
}

const MENSAJE_SIN_RED =
  'No se pudo conectar con el servidor. Reintenta cuando haya conexión.'

export default function App() {
  const clienteRef = useRef<ClienteHTTP | null>(null)
  if (clienteRef.current === null) {
    clienteRef.current = new ClienteHTTP()
  }
  const cliente = clienteRef.current

  const almacenRef = useRef<AlmacenSesion | null>(null)
  if (almacenRef.current === null) {
    almacenRef.current = crearAlmacenSesion()
  }
  const almacen = almacenRef.current

  const [ruta, setRuta] = useState<Ruta>(rutaActual)
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null)
  const [recuperando, setRecuperando] = useState<boolean>(() => {
    const inicial = rutaActual()
    return (
      inicial.vista === 'entrar' &&
      !!inicial.pin &&
      PIN.test(inicial.pin) &&
      almacen.leer(inicial.pin) !== null
    )
  })
  const [errorRestauracion, setErrorRestauracion] =
    useState<ErrorVisible | null>(null)
  const [salaNoEncontrada, setSalaNoEncontrada] = useState<string | null>(null)
  const [reintento, setReintento] = useState(0)

  useEffect(() => {
    if (snapshot !== null) return
    if (ruta.vista !== 'entrar' || !ruta.pin || !PIN.test(ruta.pin)) {
      setRecuperando(false)
      setErrorRestauracion(null)
      setSalaNoEncontrada(null)
      return
    }
    const credencial = almacen.leer(ruta.pin)
    if (!credencial) {
      setRecuperando(false)
      setErrorRestauracion(null)
      setSalaNoEncontrada(null)
      return
    }

    let cancelado = false
    setRecuperando(true)
    setErrorRestauracion(null)
    setSalaNoEncontrada(null)
    void cliente
      .reanudar(ruta.pin, credencial)
      .then((restaurado) => {
        if (cancelado) return
        setSnapshot(restaurado)
        setRecuperando(false)
      })
      .catch((error: unknown) => {
        if (cancelado) return
        setRecuperando(false)
        if (error instanceof ErrorHTTP) {
          if (error.codigo === 'credencial_invalida') {
            almacen.borrar(ruta.pin ?? '')
            setErrorRestauracion({
              codigo: 'credencial_invalida',
              mensaje: 'Tu sesión ya no es válida. Vuelve a entrar.',
              reintentable: false,
              revision: null,
            })
          } else if (error.codigo === 'sala_no_encontrada') {
            almacen.borrar(ruta.pin ?? '')
            setSalaNoEncontrada(error.mensaje)
          } else {
            setErrorRestauracion({
              codigo: error.codigo,
              mensaje: error.mensaje,
              reintentable: error.reintentable,
              revision: null,
            })
          }
        } else {
          setErrorRestauracion({
            codigo: 'red',
            mensaje: MENSAJE_SIN_RED,
            reintentable: true,
            revision: null,
          })
        }
      })

    return () => {
      cancelado = true
    }
  }, [ruta, snapshot, reintento, cliente, almacen])

  const activarSesion = useCallback(
    (nuevo: Snapshot, credencial?: string) => {
      const pin = nuevo.sala.pin
      if (credencial) {
        almacen.guardar(pin, credencial)
      }
      setSalaNoEncontrada(null)
      setErrorRestauracion(null)
      setRecuperando(false)
      setSnapshot(nuevo)
      if (
        typeof window !== 'undefined' &&
        window.location.pathname !== `/j/${pin}`
      ) {
        window.history.replaceState(null, '', `/j/${pin}`)
      }
      setRuta({ vista: 'entrar', pin })
    },
    [almacen],
  )

  const reintentar = useCallback(() => {
    setReintento((valor) => valor + 1)
  }, [])

  const salirAlInicio = useCallback(() => {
    setSnapshot(null)
    setRecuperando(false)
    setErrorRestauracion(null)
    setSalaNoEncontrada(null)
    if (typeof window !== 'undefined') {
      window.history.replaceState(null, '', '/')
    }
    setRuta({ vista: 'inicio' })
  }, [])

  if (snapshot) {
    return (
      <Sesion
        pin={snapshot.sala.pin}
        snapshotInicial={snapshot}
        onSalir={salirAlInicio}
      />
    )
  }

  if (salaNoEncontrada !== null) {
    return <PantallaSalaNoEncontrada mensaje={salaNoEncontrada} />
  }

  switch (ruta.vista) {
    case 'crear':
      return (
        <CrearSala
          cliente={cliente}
          onSesion={(respuesta) =>
            activarSesion(respuesta.snapshot, respuesta.credencial)
          }
        />
      )
    case 'entrar':
      if (recuperando) {
        return <PantallaRecuperando />
      }
      return (
        <EntrarJugador
          cliente={cliente}
          almacen={almacen}
          pinInicial={ruta.pin ?? ''}
          errorInicial={errorRestauracion}
          onSesion={activarSesion}
          onReintentar={reintentar}
        />
      )
    case 'tv':
      return (
        <EntrarTelevision
          cliente={cliente}
          almacen={almacen}
          errorInicial={errorRestauracion}
          onSesion={activarSesion}
          onReintentar={reintentar}
        />
      )
    case 'inicio':
      return <Inicio />
  }
}
