export function Inicio() {
  return (
    <main className="shell">
      <header className="cabecera">
        <h1>Sin Rencores</h1>
        <p className="lead">
          Juego presencial de votación anónima para móvil y televisión.
        </p>
      </header>

      <section className="inicio" aria-label="Elige cómo entrar">
        <article className="tarjeta">
          <h2 className="tarjeta__titulo">Crear una sala</h2>
          <p className="tarjeta__texto">
            Elige si juegas y diriges o solo diriges, el ritmo de las rondas y
            las preguntas. Se crea desde el móvil.
          </p>
          <a
            className="boton boton--principal boton--grande boton--bloque"
            href="/crear"
          >
            Crear una sala
          </a>
        </article>

        <article className="tarjeta">
          <h2 className="tarjeta__titulo">Entrar en la partida</h2>
          <p className="tarjeta__texto">
            Con el PIN o el enlace público que te hayan compartido, elige tu
            nombre y tu avatar.
          </p>
          <a
            className="boton boton--grande boton--bloque"
            href="/entrar"
          >
            Entrar en la partida
          </a>
        </article>

        <article className="tarjeta">
          <h2 className="tarjeta__titulo">Ver la partida en la televisión</h2>
          <p className="tarjeta__texto">
            Solo lectura, sin nombre ni voto. Introduce el PIN de la sala para
            observar.
          </p>
          <a className="boton boton--grande boton--bloque" href="/tv">
            Ver la partida en la televisión
          </a>
        </article>
      </section>

      <p className="notice">
        Las salas son efímeras: caducan tras 30 minutos sin actividad. El PIN y
        el enlace son públicos; la credencial de cada dispositivo es privada.
      </p>
    </main>
  )
}
