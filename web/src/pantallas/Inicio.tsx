import { Avatar } from '../componentes/Avatar'

export function Inicio() {
  return (
    <main className="shell portada">
      <header>
        <p className="portada__sello">El juego de la votación anónima</p>
        <h1>Sin Rencores</h1>
        <div className="pandilla" aria-hidden="true">
          <Avatar avatar="zorro" />
          <Avatar avatar="gato" />
          <Avatar avatar="rana" />
        </div>
      </header>
      <nav className="accesos" aria-label="Elige cómo entrar">
        <a className="boton boton--principal" href="/crear">Crear una sala</a>
        <a className="boton" href="/entrar">Entrar en la partida</a>
        <a className="boton acceso-tv" href="/tv">Ver la partida en la televisión</a>
      </nav>
      <p className="portada__pie">Un móvil por persona. La tele es opcional.</p>
    </main>
  )
}
