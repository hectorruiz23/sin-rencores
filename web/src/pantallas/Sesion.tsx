import { useEffect, useState } from 'react'
import type { Snapshot } from '../cliente/protocolo'
import type { EstadoConexion, ResultadoComando } from '../cliente/sesion'
import { useSesion, type OpcionesUseSesion } from '../cliente/useSesion'
import {
  Aviso,
  Avatar,
  BannerSinConexion,
  Boton,
  ClasificacionFinal,
  CompositorPregunta,
  ControlesAnfitrion,
  ElementoLista,
  Lista,
  ListaCandidatosPasiva,
  Papeleta,
  Podio,
  ProgresoVotos,
  Temporizador,
  type ResultadoEnvioPregunta,
} from '../componentes'
import { PantallaRecuperando, PantallaSalaNoEncontrada } from './EstadosSesion'
import { InvitacionSala } from './InvitacionSala'
import { tituloFase } from './error'

function etiquetaRol(snapshot: Snapshot): string {
  switch (snapshot.tu.rol) {
    case 'anfitrion_jugador':
    case 'anfitrion_director':
      return 'Anfitrión'
    case 'jugador':
      return 'Jugador'
    case 'observador':
      return 'Televisión'
  }
}

function descripcionRol(snapshot: Snapshot): string {
  switch (snapshot.tu.rol) {
    case 'anfitrion_jugador':
      return 'Juegas y diriges la sala.'
    case 'anfitrion_director':
      return 'Diriges la sala sin jugar.'
    case 'jugador':
      return 'Participas como jugador.'
    case 'observador':
      return 'Estás viendo la partida en la televisión.'
  }
}

function PantallaSesionInvalida({ mensaje }: { mensaje?: string | null }) {
  return (
    <main className="shell">
      <header className="cabecera">
        <h1>Sin Rencores</h1>
      </header>
      <Aviso tono="error" titulo="Tu sesión ya no es válida">
        {mensaje ?? 'Tu sesión ya no es válida. Vuelve a entrar.'}
      </Aviso>
      <p className="formulario__volver">
        <a className="boton boton--principal" href="/">
          Volver al inicio
        </a>
      </p>
    </main>
  )
}

export interface SesionProps {
  pin: string
  snapshotInicial?: Snapshot | null
  opciones?: Omit<OpcionesUseSesion, 'pin' | 'snapshotInicial'>
  onSalir?: () => void
}

export function Sesion({
  pin,
  snapshotInicial = null,
  opciones,
  onSalir,
}: SesionProps) {
  const sesion = useSesion({ ...opciones, pin, snapshotInicial })

  if (sesion.estado === 'expirada') {
    return <PantallaSalaNoEncontrada mensaje={sesion.error?.mensaje} />
  }
  if (sesion.estado === 'credencial_invalida') {
    return <PantallaSesionInvalida mensaje={sesion.error?.mensaje} />
  }
  if (!sesion.snapshot) {
    return <PantallaRecuperando />
  }

  const enviarPregunta = async (
    texto: string,
  ): Promise<ResultadoEnvioPregunta> => {
    const resultado = await sesion.enviarComando('aportar_pregunta', { texto })
    if (resultado.ok) return { ok: true }
    return { ok: false, error: { mensaje: resultado.error.mensaje } }
  }

  const enviarVoto = async (
    candidatoId: string,
  ): Promise<ResultadoComando> => {
    const actual = sesion.snapshot
    if (!actual || !actual.ronda) {
      return {
        ok: false,
        error: {
          tipo: 'error',
          id: null,
          codigo: 'ronda_invalida',
          mensaje: 'No hay una ronda activa.',
          revision: sesion.version,
          reintentable: false,
        },
      }
    }
    const yaVoto =
      actual.tu.voto !== null && actual.tu.voto.ronda_id === actual.ronda.id
    return sesion.enviarComando(yaVoto ? 'cambiar_voto' : 'votar', {
      candidato_id: candidatoId,
    })
  }

  const cerrarRonda = () => sesion.enviarComando('cerrar_ronda', {})

  const salirAlInicio = () => {
    sesion.salir()
    onSalir?.()
  }

  return (
    <VistaSesion
      snapshot={sesion.snapshot}
      estado={sesion.estado}
      restanteMs={sesion.restanteMs}
      congelado={sesion.congelado}
      ilimitado={sesion.ilimitado}
      cerrando={sesion.cerrando}
      onIniciar={() => sesion.enviarComando('iniciar_partida', {})}
      onEnviarPregunta={enviarPregunta}
      onVotar={enviarVoto}
      onCerrarRonda={cerrarRonda}
      onPausar={() => sesion.enviarComando('pausar', {})}
      onReanudar={() => sesion.enviarComando('reanudar', {})}
      onSaltar={() => sesion.enviarComando('saltar_pregunta', {})}
      onSiguiente={() => sesion.enviarComando('siguiente', {})}
      onFinalizar={() => sesion.enviarComando('finalizar', {})}
      onSalir={salirAlInicio}
      onReintentar={sesion.reintentarAhora}
      onReconectar={sesion.reconectarAhora}
    />
  )
}

export interface VistaSesionProps {
  snapshot: Snapshot
  estado: EstadoConexion
  restanteMs: number | null
  congelado: boolean
  ilimitado: boolean
  cerrando: boolean
  onIniciar: () => Promise<ResultadoComando>
  onEnviarPregunta: (texto: string) => Promise<ResultadoEnvioPregunta>
  onVotar: (candidatoId: string) => Promise<ResultadoComando>
  onCerrarRonda: () => Promise<ResultadoComando>
  onPausar?: () => Promise<ResultadoComando>
  onReanudar?: () => Promise<ResultadoComando>
  onSaltar?: () => Promise<ResultadoComando>
  onSiguiente?: () => Promise<ResultadoComando>
  onFinalizar?: () => Promise<ResultadoComando>
  onSalir?: () => void
  onReintentar: () => void
  onReconectar: () => void
  origen?: string
}

export function VistaSesion({
  snapshot,
  estado,
  restanteMs,
  congelado,
  ilimitado,
  cerrando,
  onIniciar,
  onEnviarPregunta,
  onVotar,
  onCerrarRonda,
  onPausar,
  onReanudar,
  onSaltar,
  onSiguiente,
  onFinalizar,
  onSalir,
  onReintentar,
  onReconectar,
  origen,
}: VistaSesionProps) {
  const [iniciando, setIniciando] = useState(false)
  const [errorInicio, setErrorInicio] = useState<string | null>(null)
  const [votoPendiente, setVotoPendiente] = useState<{
    rondaId: string
    candidatoId: string
  } | null>(null)
  const [errorVoto, setErrorVoto] = useState<string | null>(null)
  const jugadores = snapshot.lobby?.jugadores ?? []
  const esLobby = snapshot.fase === 'lobby'
  const esObservador = snapshot.tu.rol === 'observador'
  const propio = snapshot.tu.jugador
  const controles = snapshot.tu.controles
  const puedeAportar =
    snapshot.tu.puede_aportar && !esObservador && snapshot.fase !== 'finalizado'
  const conectado = estado === 'conectado'
  // Un resultado restaurado tras recargar se muestra directamente.
  const [mostrarRevelacion, setMostrarRevelacion] = useState(false)
  useEffect(() => {
    if (!conectado || snapshot.fase !== 'resultado') {
      setMostrarRevelacion(conectado && (snapshot.fase === 'turno_abierto' || snapshot.fase === 'pausa'))
    }
  }, [conectado, snapshot.fase])

  const rondaIdActual = snapshot.ronda?.id ?? null

  useEffect(() => {
    setVotoPendiente(null)
    setErrorVoto(null)
  }, [rondaIdActual, snapshot.fase])

  useEffect(() => {
    if (!votoPendiente) return
    if (
      snapshot.fase !== 'turno_abierto' ||
      snapshot.ronda?.id !== votoPendiente.rondaId
    ) {
      setVotoPendiente(null)
      return
    }
    const voto = snapshot.tu.voto
    if (
      voto !== null &&
      voto.ronda_id === votoPendiente.rondaId &&
      voto.candidato_id === votoPendiente.candidatoId
    ) {
      setVotoPendiente(null)
      setErrorVoto(null)
    }
  }, [snapshot, votoPendiente])

  async function manejarInicio() {
    if (iniciando) return
    setIniciando(true)
    setErrorInicio(null)
    const resultado = await onIniciar()
    setIniciando(false)
    if (!resultado.ok) {
      setErrorInicio(resultado.error.mensaje)
    }
  }

  async function manejarVoto(candidatoId: string) {
    const ronda = snapshot.ronda
    if (
      !ronda ||
      !snapshot.tu.puede_votar ||
      !conectado ||
      votoPendiente !== null
    ) {
      return
    }
    const votoActual = snapshot.tu.voto
    if (
      votoActual !== null &&
      votoActual.ronda_id === ronda.id &&
      votoActual.candidato_id === candidatoId
    ) {
      return
    }
    const pendiente = { rondaId: ronda.id, candidatoId }
    setErrorVoto(null)
    setVotoPendiente(pendiente)
    const resultado = await onVotar(candidatoId)
    if (!resultado.ok) {
      setVotoPendiente((actual) =>
        actual !== null &&
        actual.rondaId === pendiente.rondaId &&
        actual.candidatoId === pendiente.candidatoId
          ? null
          : actual,
      )
      setErrorVoto(resultado.error.mensaje)
    }
  }

  function compositor(clase?: string) {
    if (!puedeAportar) return null
    return (
      <CompositorPregunta
        onEnviar={onEnviarPregunta}
        deshabilitado={!conectado}
        className={clase}
      />
    )
  }

  const sinComando = async (): Promise<ResultadoComando> => ({
    ok: true,
    confirmacion: null,
    revision: snapshot.revision,
  })

  const controlesAnfitrion =
    controles !== null ? (
      <ControlesAnfitrion
        fase={snapshot.fase}
        controles={controles}
        conectado={conectado}
        rondaId={rondaIdActual}
        onPausar={onPausar ?? sinComando}
        onReanudar={onReanudar ?? sinComando}
        onSaltar={onSaltar ?? sinComando}
        onCerrarRonda={onCerrarRonda}
        onSiguiente={onSiguiente ?? sinComando}
        onFinalizar={onFinalizar ?? sinComando}
      />
    ) : null

  function contenidoFase() {
    if (esLobby) {
      return (
        <>
          <InvitacionSala
            pin={snapshot.sala.pin}
            urlPublica={snapshot.sala.url_publica}
            esObservador={esObservador}
            origen={origen}
          />

          <Lista
            titulo="Participantes"
            contador={`${jugadores.length}/20`}
            columnas={esObservador}
            desplazable={!esObservador && jugadores.length > 6}
          >
            {jugadores.map((jugador) => (
              <ElementoLista
                key={jugador.id}
                avatar={jugador.avatar}
                aspecto={jugador.aspecto}
                nombre={jugador.nombre}
                marca={jugador.anfitrion ? 'Anfitrión' : undefined}
                propio={propio?.id === jugador.id}
              />
            ))}
          </Lista>

          {jugadores.length === 0 && (
            <p className="notice">
              Todavía no hay jugadores. Comparte el PIN o el enlace público.
            </p>
          )}

          {compositor('compositor-pregunta--lobby')}

          {controles !== null ? (
            <div className="lobby-controles">
              {controles.iniciar ? (
                <Boton
                  variante="principal"
                  tamano="grande"
                  className="boton--bloque"
                  cargando={iniciando}
                  textoCargando="Iniciando…"
                  disabled={!conectado}
                  onClick={manejarInicio}
                >
                  Iniciar partida
                </Boton>
              ) : (
                <p className="notice">
                  Se necesitan al menos 3 jugadores para iniciar.
                </p>
              )}
              {errorInicio && (
                <Aviso tono="error" titulo="No se pudo iniciar la partida">
                  {errorInicio}
                </Aviso>
              )}
            </div>
          ) : (
            snapshot.tu.rol === 'jugador' && (
              <p className="notice">Esperando a que empiece la partida.</p>
            )
          )}
        </>
      )
    }

    if (snapshot.fase === 'turno_abierto' || snapshot.fase === 'pausa') {
      const ronda = snapshot.ronda
      if (!ronda) return null
      const esPausa = snapshot.fase === 'pausa'
      const esJugadorParticipante =
        (snapshot.tu.rol === 'jugador' ||
          snapshot.tu.rol === 'anfitrion_jugador') &&
        propio !== null
      const esTardio =
        esJugadorParticipante &&
        propio !== null &&
        !ronda.candidatos.some((candidato) => candidato.id === propio.id)
      const votoRonda =
        snapshot.tu.voto !== null && snapshot.tu.voto.ronda_id === ronda.id
          ? snapshot.tu.voto
          : null
      const pendienteRonda =
        votoPendiente !== null && votoPendiente.rondaId === ronda.id
          ? votoPendiente.candidatoId
          : null
      const estadoVoto = (() => {
        if (pendienteRonda !== null) return 'Enviando…'
        if (votoRonda !== null) {
          const nombre =
            ronda.candidatos.find(
              (candidato) => candidato.id === votoRonda.candidato_id,
            )?.nombre ?? votoRonda.candidato_id
          return esPausa
            ? `Tu voto guardado: ${nombre} (privado)`
            : `Tu voto: ${nombre} (privado)`
        }
        if (esTardio) return 'Sin voto en esta ronda.'
        if (esPausa) return 'No has votado en esta ronda.'
        return 'Aún no has votado.'
      })()
      return (
        <>
          <div className="ronda-cabecera">
            <span className="ronda-numero">Ronda {ronda.numero}</span>
            <Temporizador
              restanteMs={restanteMs}
              ilimitado={ilimitado}
              congelado={congelado}
              cerrando={cerrando}
              etiqueta={esPausa ? 'Tiempo congelado' : 'Tiempo restante'}
            />
          </div>
          {esPausa && (
            <p className="aviso-pausa">
              En pausa · La votación está en pausa. Los votos emitidos se
              conservan.
            </p>
          )}
          <p className="pregunta-activa" data-larga={ronda.pregunta.length > 95}>
            {ronda.pregunta}
          </p>
          {esTardio && (
            <p className="aviso-tardio" role="status">
              Entraste tarde: en esta ronda no votas; sí en la siguiente.
            </p>
          )}
          {esJugadorParticipante ? (
            <>
              <Papeleta
                rondaId={ronda.id}
                candidatos={ronda.candidatos}
                votoPropio={votoRonda}
                puedeVotar={snapshot.tu.puede_votar}
                deshabilitado={!conectado}
                pendienteCandidatoId={pendienteRonda}
                propioId={propio?.id ?? null}
                onVotar={manejarVoto}
              />
              <p
                className="papeleta__estado"
                role="status"
                aria-live="polite"
              >
                {estadoVoto}
              </p>
              {errorVoto && (
                <Aviso tono="error" titulo="No se pudo registrar tu voto">
                  {errorVoto}
                </Aviso>
              )}
            </>
          ) : (
            <>
              {snapshot.progreso !== null && (
                <ProgresoVotos progreso={snapshot.progreso} />
              )}
              <ListaCandidatosPasiva
                candidatos={ronda.candidatos}
                propioId={propio?.id ?? null}
              />
            </>
          )}
          {controlesAnfitrion}
          {compositor()}
        </>
      )
    }

    if (snapshot.fase === 'resultado') {
      const resultado = snapshot.resultado
      if (!resultado) return null
      return (
        <>
          <Podio
            animar={mostrarRevelacion && conectado}
            rondaId={resultado.ronda_id}
            pregunta={resultado.pregunta}
            entradas={resultado.podio}
          />
          {controlesAnfitrion}
          {compositor()}
        </>
      )
    }

    if (snapshot.fase === 'espera_pregunta') {
      return (
        <>
          {esObservador ? (
            <p className="notice">
              La partida continuará cuando el anfitrión lo indique.
            </p>
          ) : controles !== null ? (
            <p className="notice">
              {controles.siguiente
                ? 'Ya hay jugadores suficientes y una pregunta disponible. Pulsa «Siguiente» para continuar o finaliza la partida.'
                : 'Para continuar hacen falta al menos 3 jugadores activos y una pregunta disponible. Aporta una pregunta o espera a que se conecten jugadores; también puedes finalizar la partida.'}
            </p>
          ) : (
            <p className="notice">
              El anfitrión decidirá cuándo continuar. Puedes aportar una
              pregunta; se guarda sin tu nombre.
            </p>
          )}
          {controlesAnfitrion}
          {compositor()}
        </>
      )
    }

    if (snapshot.fase === 'finalizado') {
      const clasificacion = snapshot.clasificacion ?? []
      return (
        <>
          <ClasificacionFinal entradas={clasificacion} />
          <p className="final-salida">
            <a
              className="boton boton--secundario boton--grande"
              href="/"
              onClick={(evento) => {
                evento.preventDefault()
                onSalir?.()
              }}
            >
              Salir al inicio
            </a>
          </p>
        </>
      )
    }

    return null
  }

  return (
    <main
      className={[
        'shell',
        'shell--sesion',
        esObservador ? 'sesion--observador' : '',
        esLobby ? 'sesion--lobby' : '',
      ]
        .filter(Boolean)
        .join(' ')}
      data-fase={snapshot.fase}
      data-rol={snapshot.tu.rol}
      data-revision={snapshot.revision}
    >
      {estado === 'reemplazada' && (
        <Aviso
          tono="error"
          titulo="Sesión reemplazada"
          onReintentar={onReconectar}
          textoReintentar="Reconectar aquí"
        >
          Esta sesión se abrió en otra ventana o dispositivo.
        </Aviso>
      )}
      <BannerSinConexion
        visible={estado === 'desconectado'}
        onReintentar={onReintentar}
      />
      <header className="cabecera">
        <h1>Sin Rencores</h1>
      </header>

      <section className="panel-sesion" aria-labelledby="titulo-sesion">
        <div className="sesion-cabecera">
          <h2 id="titulo-sesion" className="titulo-pantalla">
            {tituloFase(snapshot.fase)}
          </h2>
          <span className="etiqueta-rol">{etiquetaRol(snapshot)}</span>
        </div>

        {esObservador && (
          <p className="aviso-lectura">Solo lectura · Sin voto ni aportes</p>
        )}

        <p className="sesion-descripcion">{descripcionRol(snapshot)}</p>

        {propio && (
          <p className="perfil-propio">
            <Avatar
              avatar={propio.avatar}
              nombre={propio.nombre}
              aspecto={propio.aspecto}
            />
            <span>Jugando como {propio.nombre}</span>
          </p>
        )}

        {contenidoFase()}
      </section>
    </main>
  )
}
