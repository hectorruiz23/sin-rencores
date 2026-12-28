import { useEffect, useRef, useState, type FormEvent } from 'react'
import { AVATAR_POR_DEFECTO_INVITADO } from '../avatares'
import type { ClienteHTTP } from '../cliente/http'
import { ErrorHTTP } from '../cliente/http'
import type { AlmacenSesion } from '../cliente/almacen'
import type { Snapshot } from '../cliente/protocolo'
import type { ErrorVisible } from '../cliente/sesion'
import {
  Aviso,
  Boton,
  CampoTexto,
  SelectorAvatar,
} from '../componentes'
import {
  normalizarPin,
  validarNombre,
  validarPin,
} from '../formulario'
import { errorVisibleDesde, tituloError } from './error'

interface ErroresFormulario {
  pin?: string
  nombre?: string
  avatar?: string
}

export interface EntrarJugadorProps {
  cliente: ClienteHTTP
  almacen: AlmacenSesion
  pinInicial?: string
  errorInicial?: ErrorVisible | null
  onSesion: (snapshot: Snapshot, credencial?: string) => void
  onReintentar?: () => void
}

export function EntrarJugador({
  cliente,
  almacen,
  pinInicial = '',
  errorInicial = null,
  onSesion,
  onReintentar,
}: EntrarJugadorProps) {
  const [pin, setPin] = useState(normalizarPin(pinInicial))
  const [nombre, setNombre] = useState('')
  const [avatar, setAvatar] = useState(AVATAR_POR_DEFECTO_INVITADO)
  const [errores, setErrores] = useState<ErroresFormulario>({})
  const [errorGeneral, setErrorGeneral] = useState<ErrorVisible | null>(
    errorInicial,
  )
  const [enviando, setEnviando] = useState(false)
  const pinRef = useRef<HTMLInputElement>(null)
  const nombreRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (errores.nombre) nombreRef.current?.focus()
  }, [errores.nombre])

  useEffect(() => {
    if (errorGeneral?.codigo === 'sala_no_encontrada') {
      pinRef.current?.focus()
    }
  }, [errorGeneral])

  function limpiarError(campo: keyof ErroresFormulario) {
    setErrores((previos) =>
      previos[campo] ? { ...previos, [campo]: undefined } : previos,
    )
  }

  async function manejarEnvio(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    if (enviando) return
    setErrorGeneral(null)

    const errorPin = validarPin(pin)
    if (errorPin) {
      setErrores({ pin: errorPin })
      pinRef.current?.focus()
      return
    }
    const pinLimpio = normalizarPin(pin)
    setPin(pinLimpio)
    setErrores({})

    const credencialGuardada = almacen.leer(pinLimpio)
    if (credencialGuardada) {
      setEnviando(true)
      try {
        const snapshot = await cliente.reanudar(pinLimpio, credencialGuardada)
        onSesion(snapshot)
        return
      } catch (error) {
        if (error instanceof ErrorHTTP && error.codigo === 'credencial_invalida') {
          almacen.borrar(pinLimpio)
        } else {
          if (error instanceof ErrorHTTP && error.codigo === 'sala_no_encontrada') {
            almacen.borrar(pinLimpio)
            pinRef.current?.focus()
          }
          setErrorGeneral(errorVisibleDesde(error))
          setEnviando(false)
          return
        }
      }
      setEnviando(false)
    }

    const nuevos: ErroresFormulario = {}
    const errorNombre = validarNombre(nombre)
    if (errorNombre) nuevos.nombre = errorNombre
    if (!avatar) nuevos.avatar = 'Elige un avatar.'
    setErrores(nuevos)
    if (nuevos.nombre) {
      nombreRef.current?.focus()
      return
    }
    if (nuevos.avatar) return

    setEnviando(true)
    try {
      const respuesta = await cliente.altaJugador(pinLimpio, { nombre, avatar })
      onSesion(respuesta.snapshot, respuesta.credencial)
    } catch (error) {
      const visible = errorVisibleDesde(error)
      if (visible.codigo === 'nombre_duplicado') {
        setErrores({ nombre: visible.mensaje })
        nombreRef.current?.focus()
      } else {
        if (visible.codigo === 'sala_no_encontrada') {
          pinRef.current?.focus()
        }
        setErrorGeneral(visible)
      }
      setEnviando(false)
    }
  }

  return (
    <main className="shell">
      <header className="cabecera">
        <h1>Sin Rencores</h1>
        <h2 className="titulo-pantalla">Entrar en la partida</h2>
      </header>

      <form className="formulario" onSubmit={manejarEnvio} noValidate>
        {errorGeneral && (
          <Aviso
            tono="error"
            titulo={tituloError(errorGeneral.codigo)}
            onReintentar={
              errorGeneral.reintentable ? onReintentar : undefined
            }
          >
            {errorGeneral.mensaje}
          </Aviso>
        )}

        <CampoTexto
          ref={pinRef}
          etiqueta="PIN"
          name="pin"
          value={pin}
          onChange={(evento) => {
            setPin(evento.target.value.toUpperCase())
            limpiarError('pin')
          }}
          inputMode="text"
          autoCapitalize="characters"
          autoComplete="off"
          spellCheck={false}
          placeholder="K7M2QX"
          ayuda={
            pinInicial
              ? 'La sala aparece preseleccionada desde el enlace público.'
              : 'Escribe el PIN de 6 caracteres que te hayan compartido.'
          }
          error={errores.pin}
          disabled={enviando}
        />

        <fieldset className="grupo-campo" disabled={enviando}>
          <legend className="campo__etiqueta">Tu perfil</legend>
          <CampoTexto
            ref={nombreRef}
            etiqueta="Nombre"
            name="nombre"
            value={nombre}
            onChange={(evento) => {
              setNombre(evento.target.value)
              limpiarError('nombre')
            }}
            autoComplete="off"
            maxLength={64}
            error={errores.nombre}
            disabled={enviando}
          />
          <SelectorAvatar
            valor={avatar}
            onChange={(valor) => {
              setAvatar(valor)
              limpiarError('avatar')
            }}
            error={errores.avatar}
            disabled={enviando}
          />
        </fieldset>

        <Boton
          type="submit"
          variante="principal"
          tamano="grande"
          cargando={enviando}
          textoCargando="Entrando…"
          className="boton--bloque"
        >
          Entrar como jugador
        </Boton>

        <p className="notice">
          La partida puede estar en curso: si entras tarde no votas en la ronda
          actual, pero sí en la siguiente.
        </p>
        <p className="formulario__volver">
          <a className="boton boton--texto" href="/">
            Volver al inicio
          </a>
        </p>
      </form>
    </main>
  )
}
