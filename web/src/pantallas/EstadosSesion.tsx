import { Aviso, EstadoCargando } from '../componentes'

export function PantallaRecuperando() {
  return (
    <main className="shell">
      <header className="cabecera">
        <h1>Sin Rencores</h1>
      </header>
      <EstadoCargando texto="Recuperando sesión…" />
    </main>
  )
}

export interface PantallaSalaNoEncontradaProps {
  mensaje?: string | null
}

export function PantallaSalaNoEncontrada({
  mensaje,
}: PantallaSalaNoEncontradaProps) {
  return (
    <main className="shell">
      <header className="cabecera">
        <h1>Sin Rencores</h1>
      </header>
      <Aviso
        tono="error"
        titulo="La sala no existe o ha caducado"
      >
        {mensaje ?? 'La sala no existe o ha expirado.'}
      </Aviso>
      <p className="formulario__volver">
        <a className="boton boton--principal" href="/">
          Volver al inicio
        </a>
      </p>
    </main>
  )
}
