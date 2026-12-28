import type { Snapshot } from '../cliente/protocolo'
import { Avatar, ElementoLista, Lista } from '../componentes'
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

export interface SesionProps {
  snapshot: Snapshot
}

export function Sesion({ snapshot }: SesionProps) {
  const jugadores = snapshot.lobby?.jugadores ?? []
  const esLobby = snapshot.fase === 'lobby'
  const esObservador = snapshot.tu.rol === 'observador'
  const propio = snapshot.tu.jugador

  return (
    <main className="shell shell--sesion">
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

        <div className="sala-datos">
          <p className="sala-pin">
            <span className="sala-datos__etiqueta">PIN</span>{' '}
            <strong className="sala-pin__valor">{snapshot.sala.pin}</strong>
          </p>
          <p className="sala-url">
            <span className="sala-datos__etiqueta">Enlace público</span>{' '}
            <code>{snapshot.sala.url_publica}</code>
          </p>
          <p className="sala-temporizador">
            <span className="sala-datos__etiqueta">Tiempo por ronda</span>{' '}
            <span>
              {snapshot.sala.temporizador_s === null
                ? 'Sin límite'
                : `${snapshot.sala.temporizador_s} s`}
            </span>
          </p>
        </div>

        {esLobby ? (
          <>
            <Lista
              titulo="Participantes"
              contador={`${jugadores.length}/20`}
              desplazable={jugadores.length > 6}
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
          </>
        ) : (
          <p className="notice">
            La partida ya está en marcha.
          </p>
        )}
      </section>
    </main>
  )
}
