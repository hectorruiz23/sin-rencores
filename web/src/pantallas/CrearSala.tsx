import { useEffect, useRef, useState, type FormEvent } from 'react'
import { AVATAR_POR_DEFECTO_ANFITRION } from '../avatares'
import type { ClienteHTTP, PreguntasSolicitud, SolicitudCrearSala } from '../cliente/http'
import type { RespuestaSesion } from '../cliente/protocolo'
import type { TemporizadorS } from '../cliente/protocolo'
import type { ErrorVisible } from '../cliente/sesion'
import {
  Aviso,
  Boton,
  CampoArea,
  CampoTexto,
  GrupoOpciones,
  SelectorAvatar,
  type GrupoOpcionesOpcion,
} from '../componentes'
import {
  validarNombre,
  validarPreguntasPropias,
  type FuentePreguntasUI,
} from '../formulario'
import { errorVisibleDesde } from './error'

type Modalidad = 'anfitrion_jugador' | 'anfitrion_director'
type OpcionTemporizador = '15' | '30' | '45' | '60' | 'ilimitado'

const OPCIONES_MODALIDAD: readonly GrupoOpcionesOpcion[] = [
  {
    valor: 'anfitrion_jugador',
    titulo: 'Juego y dirijo',
    descripcion:
      'Anfitrión jugador: vota, puede ser candidato y aparece en el podio y en la clasificación.',
  },
  {
    valor: 'anfitrion_director',
    titulo: 'Solo dirijo',
    descripcion:
      'Anfitrión director: no vota, no es candidato ni aparece en la clasificación.',
  },
]

const OPCIONES_TEMPORIZADOR: readonly GrupoOpcionesOpcion[] = [
  { valor: '15', titulo: '15 s' },
  { valor: '30', titulo: '30 s' },
  { valor: '45', titulo: '45 s' },
  { valor: '60', titulo: '60 s' },
  { valor: 'ilimitado', titulo: 'Sin límite' },
]

const OPCIONES_FUENTE: readonly GrupoOpcionesOpcion[] = [
  {
    valor: 'catalogo',
    titulo: 'Catálogo del juego',
    descripcion: 'Preguntas originales barajadas por el servidor.',
  },
  {
    valor: 'propias',
    titulo: 'Mis preguntas',
    descripcion: 'Solo la lista que escribas, en el orden indicado.',
  },
  {
    valor: 'mezcla',
    titulo: 'Mezcla',
    descripcion: 'Primero tus preguntas y después el catálogo barajado.',
  },
]

interface ErroresFormulario {
  nombre?: string
  avatar?: string
  preguntas?: string
}

function aTemporizadorS(opcion: OpcionTemporizador): TemporizadorS {
  switch (opcion) {
    case '15':
      return 15
    case '30':
      return 30
    case '45':
      return 45
    case '60':
      return 60
    case 'ilimitado':
      return null
  }
}

export interface CrearSalaProps {
  cliente: ClienteHTTP
  onSesion: (respuesta: RespuestaSesion) => void
}

export function CrearSala({ cliente, onSesion }: CrearSalaProps) {
  const [modalidad, setModalidad] = useState<Modalidad>('anfitrion_jugador')
  const [nombre, setNombre] = useState('')
  const [avatar, setAvatar] = useState(AVATAR_POR_DEFECTO_ANFITRION)
  const [temporizador, setTemporizador] = useState<OpcionTemporizador>('30')
  const [fuente, setFuente] = useState<FuentePreguntasUI>('catalogo')
  const [propias, setPropias] = useState('')
  const [errores, setErrores] = useState<ErroresFormulario>({})
  const [errorGeneral, setErrorGeneral] = useState<ErrorVisible | null>(null)
  const [enviando, setEnviando] = useState(false)
  const nombreRef = useRef<HTMLInputElement>(null)
  const preguntasRef = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    if (errores.nombre) nombreRef.current?.focus()
    else if (errores.preguntas) preguntasRef.current?.focus()
  }, [errores.nombre, errores.preguntas])

  function limpiarError(campo: keyof ErroresFormulario) {
    setErrores((previos) =>
      previos[campo] ? { ...previos, [campo]: undefined } : previos,
    )
  }

  function validar(): boolean {
    const nuevos: ErroresFormulario = {}
    if (modalidad === 'anfitrion_jugador') {
      const errorNombre = validarNombre(nombre)
      if (errorNombre) nuevos.nombre = errorNombre
      if (!avatar) nuevos.avatar = 'Elige un avatar.'
    }
    if (fuente !== 'catalogo') {
      const errorPreguntas = validarPreguntasPropias(propias)
      if (errorPreguntas) nuevos.preguntas = errorPreguntas
    }
    setErrores(nuevos)
    if (nuevos.nombre) {
      nombreRef.current?.focus()
      return false
    }
    if (nuevos.avatar) return false
    if (nuevos.preguntas) {
      preguntasRef.current?.focus()
      return false
    }
    return true
  }

  async function manejarEnvio(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    if (enviando) return
    setErrorGeneral(null)
    if (!validar()) return

    const preguntas: PreguntasSolicitud | undefined =
      fuente === 'catalogo' ? undefined : { fuente, propias }
    const temporizador_s = aTemporizadorS(temporizador)
    const solicitud: SolicitudCrearSala =
      modalidad === 'anfitrion_jugador'
        ? {
            modalidad,
            temporizador_s,
            perfil: { nombre, avatar },
            ...(preguntas ? { preguntas } : {}),
          }
        : {
            modalidad,
            temporizador_s,
            ...(preguntas ? { preguntas } : {}),
          }

    setEnviando(true)
    try {
      const respuesta = await cliente.crearSala(solicitud)
      onSesion(respuesta)
    } catch (error) {
      setErrorGeneral(errorVisibleDesde(error))
      setEnviando(false)
    }
  }

  return (
    <main className="shell">
      <header className="cabecera">
        <h1>Sin Rencores</h1>
        <h2 className="titulo-pantalla">Crea una sala</h2>
        <p className="notice">Solo se crea desde el móvil.</p>
      </header>

      <form className="formulario" onSubmit={manejarEnvio} noValidate>
        {errorGeneral && (
          <Aviso
            tono="error"
            titulo="No se pudo crear la sala"
          >
            {errorGeneral.mensaje}
          </Aviso>
        )}

        <GrupoOpciones
          leyenda="¿Cómo participas?"
          nombre="modalidad"
          valor={modalidad}
          onChange={(valor) => setModalidad(valor as Modalidad)}
          opciones={OPCIONES_MODALIDAD}
          disabled={enviando}
        />

        {modalidad === 'anfitrion_jugador' && (
          <fieldset className="grupo-campo" disabled={enviando}>
            <legend className="campo__etiqueta">Perfil (solo si juegas)</legend>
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
        )}

        <GrupoOpciones
          leyenda="Tiempo por ronda"
          nombre="temporizador"
          valor={temporizador}
          onChange={(valor) =>
            setTemporizador(valor as OpcionTemporizador)
          }
          opciones={OPCIONES_TEMPORIZADOR}
          disposicion="fila"
          ayuda="30 s por defecto."
          disabled={enviando}
        />

        <GrupoOpciones
          leyenda="Preguntas"
          nombre="fuente-preguntas"
          valor={fuente}
          onChange={(valor) => setFuente(valor as FuentePreguntasUI)}
          opciones={OPCIONES_FUENTE}
          disabled={enviando}
        />

        {fuente !== 'catalogo' && (
          <CampoArea
            ref={preguntasRef}
            etiqueta="Lista propia (solo propias o mezcla)"
            name="propias"
            value={propias}
            onChange={(evento) => {
              setPropias(evento.target.value)
              limpiarError('preguntas')
            }}
            placeholder="Una pregunta por línea"
            ayuda="Cada pregunta: 3–200 caracteres; las líneas vacías se ignoran."
            error={errores.preguntas}
            disabled={enviando}
            rows={6}
          />
        )}

        <Boton
          type="submit"
          variante="principal"
          tamano="grande"
          cargando={enviando}
          textoCargando="Creando sala…"
          className="boton--bloque"
        >
          Crear sala
        </Boton>

        <p className="notice">
          La sala caduca tras 30 min sin actividad. El PIN y el enlace son
          públicos; la credencial es privada.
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

