import { useEffect, useRef, useState, type FormEvent } from 'react'
import type { AlmacenSesion } from '../cliente/almacen'
import { ErrorHTTP, type ClienteHTTP } from '../cliente/http'
import type { Snapshot } from '../cliente/protocolo'
import type { ErrorVisible } from '../cliente/sesion'
import { Aviso, Boton, CampoTexto } from '../componentes'
import { normalizarPin, validarPin } from '../formulario'
import { errorVisibleDesde, tituloError } from './error'

export interface EntrarTelevisionProps {
  cliente: ClienteHTTP
  almacen: AlmacenSesion
  errorInicial?: ErrorVisible | null
  onSesion: (snapshot: Snapshot, credencial?: string) => void
  onReintentar?: () => void
}

export function EntrarTelevision({
  cliente,
  almacen,
  errorInicial = null,
  onSesion,
  onReintentar,
}: EntrarTelevisionProps) {
  const [pin, setPin] = useState('')
  const [errorPin, setErrorPin] = useState<string | null>(null)
  const [errorGeneral, setErrorGeneral] = useState<ErrorVisible | null>(
    errorInicial,
  )
  const [enviando, setEnviando] = useState(false)
  const pinRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (errorPin) pinRef.current?.focus()
  }, [errorPin])

  useEffect(() => {
    if (errorGeneral?.codigo === 'sala_no_encontrada') {
      pinRef.current?.focus()
    }
  }, [errorGeneral])

  async function manejarEnvio(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    if (enviando) return
    setErrorGeneral(null)
    const error = validarPin(pin)
    if (error) {
      setErrorPin(error)
      pinRef.current?.focus()
      return
    }
    const pinLimpio = normalizarPin(pin)
    setPin(pinLimpio)
    setErrorPin(null)

    const credencialGuardada = almacen.leer(pinLimpio)
    if (credencialGuardada) {
      setEnviando(true)
      try {
        const snapshot = await cliente.reanudar(pinLimpio, credencialGuardada)
        if (snapshot.tu.rol === 'observador') {
          onSesion(snapshot)
          return
        }
        // La credencial guardada pertenece a otro rol (por ejemplo, anfitrión
        // en este mismo dispositivo): la TV no hereda privilegios y pide un
        // alta de observador nueva.
      } catch (errorReanudar) {
        if (
          errorReanudar instanceof ErrorHTTP &&
          errorReanudar.codigo === 'credencial_invalida'
        ) {
          almacen.borrar(pinLimpio)
        } else {
          if (
            errorReanudar instanceof ErrorHTTP &&
            errorReanudar.codigo === 'sala_no_encontrada'
          ) {
            almacen.borrar(pinLimpio)
            pinRef.current?.focus()
          }
          setErrorGeneral(errorVisibleDesde(errorReanudar))
          setEnviando(false)
          return
        }
      }
      setEnviando(false)
    }

    setEnviando(true)
    try {
      const respuesta = await cliente.altaObservador(pinLimpio)
      onSesion(respuesta.snapshot, respuesta.credencial)
    } catch (errorAlta) {
      const visible = errorVisibleDesde(errorAlta)
      if (visible.codigo === 'sala_no_encontrada') {
        pinRef.current?.focus()
      }
      setErrorGeneral(visible)
      setEnviando(false)
    }
  }

  return (
    <main className="shell shell--television">
      <header className="cabecera cabecera--centrada">
        <h1>Sin Rencores</h1>
        <h2 className="titulo-pantalla">
          Ver la partida en la televisión
        </h2>
        <p className="lead">Introduce el PIN de 6 caracteres</p>
      </header>

      <form className="formulario formulario--television" onSubmit={manejarEnvio} noValidate>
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
            setErrorPin(null)
          }}
          inputMode="text"
          autoCapitalize="characters"
          autoComplete="off"
          spellCheck={false}
          placeholder="K7M2QX"
          className="campo__control--pin"
          error={errorPin}
          disabled={enviando}
        />

        <Boton
          type="submit"
          variante="principal"
          tamano="grande"
          cargando={enviando}
          textoCargando="Entrando…"
          className="boton--bloque"
        >
          Entrar como TV
        </Boton>

        <p className="notice">
          Solo lectura · Sin voto ni aportes
        </p>
      </form>
    </main>
  )
}
