import { useState } from 'react'
import type { Snapshot } from '../cliente/protocolo'
import type { EstadoConexion, ResultadoComando } from '../cliente/sesion'
import { useSesion, type OpcionesUseSesion } from '../cliente/useSesion'
import {
  Aviso,
  Avatar,
  BannerSinConexion,
  Boton,
  CompositorPregunta,
  ElementoLista,
  Lista,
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
}

export function Sesion({
  pin,
  snapshotInicial = null,
  opciones,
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
  onReintentar,
  onReconectar,
  origen,
}: VistaSesionProps) {
  const [iniciando, setIniciando] = useState(false)
  const [errorInicio, setErrorInicio] = useState<string | null>(null)
  const jugadores = snapshot.lobby?.jugadores ?? []
  const esLobby = snapshot.fase === 'lobby'
  const esObservador = snapshot.tu.rol === 'observador'
  const propio = snapshot.tu.jugador
  const controles = snapshot.tu.controles
  const puedeAportar =
    snapshot.tu.puede_aportar && !esObservador && snapshot.fase !== 'finalizado'
  const conectado = estado === 'conectado'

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
          <p className="pregunta-activa">{ronda.pregunta}</p>
          <Lista titulo="Candidatos" etiqueta="Candidatos">
            {ronda.candidatos.map((candidato) => (
              <ElementoLista
                key={candidato.id}
                avatar={candidato.avatar}
                nombre={candidato.nombre}
                propio={propio?.id === candidato.id}
              />
            ))}
          </Lista>
          {compositor()}
        </>
      )
    }

    if (snapshot.fase === 'resultado') {
      const resultado = snapshot.resultado
      if (!resultado) return null
      return (
        <>
          <p className="pregunta-activa">{resultado.pregunta}</p>
          <Lista titulo="Podio" etiqueta="Podio">
            {resultado.podio.map((entrada) => (
              <ElementoLista
                key={`${entrada.nombre}-${entrada.porcentaje}`}
                avatar={entrada.avatar}
                nombre={entrada.nombre}
                marca={`${entrada.porcentaje} %`}
              />
            ))}
          </Lista>
          {resultado.podio.length === 0 && (
            <p className="notice">Nadie votó en esta ronda.</p>
          )}
          {compositor()}
        </>
      )
    }

    if (snapshot.fase === 'espera_pregunta') {
      return (
        <>
          <p className="notice">
            El anfitrión decidirá cuándo continuar. Puedes aportar una
            pregunta; se guarda sin tu nombre.
          </p>
          {compositor()}
        </>
      )
    }

    if (snapshot.fase === 'finalizado') {
      const clasificacion = snapshot.clasificacion ?? []
      return (
        <>
          <Lista
            titulo="Clasificación final"
            etiqueta="Clasificación final"
            ordenada
            contador={`${clasificacion.length} jugadores`}
          >
            {clasificacion.map((entrada, indice) => (
              <ElementoLista
                key={`${entrada.posicion}-${entrada.nombre}-${indice}`}
                avatar={entrada.avatar}
                nombre={entrada.nombre}
                detalle={`${entrada.posicion}.º · ${entrada.aciertos} aciertos`}
              />
            ))}
          </Lista>
          <p className="notice">
            Sala en solo lectura. No hay más rondas ni revancha en esta sala.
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
            <Avatar avatar={propio.avatar} nombre={propio.nombre} />
            <span>Jugando como {propio.nombre}</span>
          </p>
        )}

        {contenidoFase()}
      </section>
    </main>
  )
}
