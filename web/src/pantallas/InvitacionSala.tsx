import { useState } from 'react'
import { Boton, CodigoQR } from '../componentes'
import { copiarTexto, urlInvitacionCompleta } from '../invitacion'

export interface InvitacionSalaProps {
  pin: string
  urlPublica: string
  esObservador: boolean
  origen?: string
}

/**
 * Bloque de invitación a la sala: QR local con la URL pública, PIN visible y
 * enlace copiable con el PIN y la ruta a la vista como alternativa manual.
 * En TV (observador) se muestran las tres opciones sin botones ni enlaces.
 */
export function InvitacionSala({
  pin,
  urlPublica,
  esObservador,
  origen,
}: InvitacionSalaProps) {
  const [estadoCopia, setEstadoCopia] = useState<
    'inicial' | 'copiado' | 'error'
  >('inicial')
  const urlQR = urlInvitacionCompleta(urlPublica, origen)

  async function copiarEnlace() {
    const copiado = await copiarTexto(urlPublica)
    setEstadoCopia(copiado ? 'copiado' : 'error')
  }

  return (
    <section
      className={[
        'invitacion',
        esObservador ? 'invitacion--tv' : '',
      ]
        .filter(Boolean)
        .join(' ')}
      aria-label="Invitación a la sala"
    >
      <div className="invitacion__qr">
        <CodigoQR
          texto={urlQR}
          etiqueta={`Código QR para entrar en la sala ${pin}`}
        />
      </div>
      <div className="invitacion__datos">
        <p className="sala-pin">
          <span className="sala-datos__etiqueta">PIN</span>{' '}
          <strong className="sala-pin__valor">{pin}</strong>
        </p>
        <p className="sala-url">
          <span className="sala-datos__etiqueta">Enlace público</span>{' '}
          <code>{urlPublica}</code>
        </p>
        {!esObservador && (
          <Boton
            variante="secundario"
            onClick={copiarEnlace}
            className="invitacion__copiar"
          >
            Copiar enlace
          </Boton>
        )}
        {estadoCopia === 'copiado' && (
          <p className="invitacion__estado" role="status">
            Enlace copiado
          </p>
        )}
        {estadoCopia === 'error' && (
          <p className="invitacion__estado" role="alert">
            No se pudo copiar. Copia el enlace manualmente.
          </p>
        )}
        <p className="invitacion__ayuda">
          {esObservador
            ? 'Escanea para jugar o entra por PIN.'
            : 'El QR abre el alta de jugador; sin credenciales.'}
        </p>
      </div>
    </section>
  )
}
