import { useState } from 'react'
import { Avatar } from '../componentes/Avatar'
import {
  guardarSonidoActivo,
  leerSonidoActivo,
  reproducirSonidoPortada,
} from '../sonido'

function IconoSonido({ activo }: { activo: boolean }) {
  return (
    <svg
      className="portada__sonido-icono"
      viewBox="0 0 24 24"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M4 9H8L13 5V19L8 15H4Z"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinejoin="round"
      />
      {activo ? (
        <path
          d="M16 9Q19 12 16 15M18 6Q23 12 18 18"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
        />
      ) : (
        <path
          d="M16 9L21 15M21 9L16 15"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
        />
      )}
    </svg>
  )
}

export function Inicio() {
  const [sonidoActivo, setSonidoActivo] = useState(() => leerSonidoActivo())

  const alternarSonido = () => {
    const siguiente = !sonidoActivo
    setSonidoActivo(siguiente)
    guardarSonidoActivo(siguiente)
    if (siguiente) reproducirSonidoPortada('golpe')
  }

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
      <button
        type="button"
        className="boton boton--texto portada__sonido"
        aria-pressed={sonidoActivo}
        onClick={alternarSonido}
      >
        <IconoSonido activo={sonidoActivo} />
        <span>
          Sonido cómico: {sonidoActivo ? 'activado' : 'silenciado'}
        </span>
      </button>
    </main>
  )
}
