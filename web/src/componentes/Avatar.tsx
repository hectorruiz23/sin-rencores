const ilustraciones = import.meta.glob<string>('../ilustraciones/*/*.svg', {
  eager: true,
  query: '?url&no-inline',
  import: 'default',
})

/** Aspectos progresivos y reversibles del avatar, de feliz a alma. */
export const ASPECTOS_AVATAR = [
  'feliz',
  'tirita',
  'ojo_morado',
  'vendas',
  'alma',
] as const

export type AspectoAvatar = (typeof ASPECTOS_AVATAR)[number]

/** Reacciones cómicas de un solo uso. */
export const REACCIONES_AVATAR = ['golpe', 'carino'] as const

export type ReaccionAvatar = (typeof REACCIONES_AVATAR)[number]

export function normalizarAspecto(
  valor?: AspectoAvatar | number | null,
): AspectoAvatar {
  if (typeof valor === 'number' && Number.isFinite(valor)) {
    const indice = Math.min(
      ASPECTOS_AVATAR.length - 1,
      Math.max(0, Math.trunc(valor)),
    )
    return ASPECTOS_AVATAR[indice] ?? 'feliz'
  }
  if (
    typeof valor === 'string' &&
    (ASPECTOS_AVATAR as readonly string[]).includes(valor)
  ) {
    return valor as AspectoAvatar
  }
  return 'feliz'
}

export function siguienteAspecto(
  actual?: AspectoAvatar | number | null,
  pasos = 1,
): AspectoAvatar {
  const salto = Number.isFinite(pasos) ? Math.trunc(pasos) : 0
  const indice = ASPECTOS_AVATAR.indexOf(normalizarAspecto(actual))
  const destino = Math.min(
    ASPECTOS_AVATAR.length - 1,
    Math.max(0, indice + salto),
  )
  return ASPECTOS_AVATAR[destino] ?? 'feliz'
}

export function anteriorAspecto(
  actual?: AspectoAvatar | number | null,
  pasos = 1,
): AspectoAvatar {
  const salto = Number.isFinite(pasos) ? Math.trunc(pasos) : 0
  return siguienteAspecto(actual, -salto)
}

export interface AvatarProps {
  avatar: string
  nombre?: string
  tamano?: 'normal' | 'grande'
  className?: string
  /**
   * Estado visual progresivo (0–4 o nombre). Es reversible: al volver a un
   * aspecto anterior se recupera la ilustración correspondiente.
   */
  aspecto?: AspectoAvatar | number
  /**
   * Reacción de un solo uso. `golpe` entra con un palo, marca el impacto y
   * aplasta y rebota al avatar; `carino` suelta corazones sobre el nuevo aspecto.
   * Al terminar, sus capas transitorias quedan invisibles y no bloquean nada.
   */
  reaccion?: ReaccionAvatar | null
  /** Cambia de valor para repetir la misma reacción sin desmontar el avatar. */
  claveReaccion?: string | number
  /** Añade una mirada de desconfianza estática sobre la silueta. */
  desconfianza?: boolean
}

function EstrellaImpacto() {
  return (
    <svg
      className="avatar__dibujo"
      viewBox="0 0 64 64"
      aria-hidden="true"
      focusable="false"
    >
      <polygon
        points="32 2 38 20 55 9 46 26 63 32 46 38 55 55 38 44 32 62 26 44 9 55 18 38 1 32 18 26 9 9 26 20"
        fill="#ffdf41"
        stroke="#211733"
        strokeWidth="4"
        strokeLinejoin="round"
      />
      <polygon
        points="32 15 36 27 48 32 36 37 32 49 28 37 16 32 28 27"
        fill="#fff9ec"
        stroke="#211733"
        strokeWidth="2.5"
        strokeLinejoin="round"
      />
    </svg>
  )
}

function Corazon() {
  return (
    <svg
      className="avatar__dibujo"
      viewBox="0 0 64 64"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M32 56C8 40 4 24 14 15C22 8 30 13 32 20C34 13 42 8 50 15C60 24 56 40 32 56Z"
        fill="#ff5c8a"
        stroke="#211733"
        strokeWidth="4"
        strokeLinejoin="round"
      />
      <path
        d="M20 22C16 27 18 33 23 37"
        fill="none"
        stroke="#fff9ec"
        strokeWidth="4"
        strokeLinecap="round"
      />
    </svg>
  )
}

function MiradaDesconfianza({ esRana, forma }: { esRana: boolean; forma: AspectoAvatar }) {
  // La tirita ya incluye el gesto de recelo. Añadimos una gota en la sien.
  if (forma === 'tirita') {
    return (
      <svg className="avatar__dibujo" viewBox="0 0 120 112" aria-hidden="true">
        <path
          d="M104 26Q91 42 98 48Q104 53 110 48Q117 42 104 26Z"
          fill="#6ddcff"
          stroke="#321c39"
          strokeWidth="3"
        />
      </svg>
    )
  }
  return (
    <svg
      className="avatar__dibujo"
      viewBox="-2 -2 124 112"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d={
          esRana
            ? 'M22 26L45 33M98 26L75 33'
            : 'M28 48L48 56M92 48L72 56'
        }
        fill="none"
        stroke="#211733"
        strokeWidth="4.5"
        strokeLinecap="round"
      />
    </svg>
  )
}

export function Avatar({
  avatar,
  nombre,
  tamano = 'normal',
  className,
  aspecto,
  reaccion,
  claveReaccion,
  desconfianza = false,
}: AvatarProps) {
  const limpio = avatar.trim()
  const inicial = (limpio[0] ?? nombre?.trim()[0] ?? '?').toUpperCase()
  const forma = normalizarAspecto(aspecto)
  const imagen = ilustraciones[`../ilustraciones/${limpio}/${forma}.svg`]
  const reaccionActiva =
    reaccion &&
    (REACCIONES_AVATAR as readonly string[]).includes(reaccion)
      ? reaccion
      : null
  const clave = claveReaccion === undefined ? '' : String(claveReaccion)
  const claveImagen = reaccionActiva
    ? `${reaccionActiva}-${clave}`
    : 'base'
  const clases = [
    'avatar',
    `avatar--${tamano}`,
    reaccionActiva ? `avatar--reaccion-${reaccionActiva}` : '',
    desconfianza ? 'avatar--desconfianza' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ')

  return (
    <span
      className={clases}
      data-avatar={limpio}
      data-aspecto={forma}
      data-reaccion={reaccionActiva ?? undefined}
      data-desconfianza={desconfianza ? 'true' : undefined}
      aria-hidden="true"
    >
      {imagen ? (
        <img
          key={`imagen-${claveImagen}`}
          className="avatar__imagen"
          src={imagen}
          alt=""
          draggable={false}
        />
      ) : (
        <span key={`imagen-${claveImagen}`} className="avatar__inicial">
          {inicial}
        </span>
      )}
      {reaccionActiva && (
        <span
          key={`reaccion-${reaccionActiva}-${clave}`}
          className={`avatar__reaccion avatar__reaccion--${reaccionActiva}`}
        >
          {reaccionActiva === 'golpe' ? (
            <>
              <span className="avatar__palo" />
              <span className="avatar__impacto">
                <EstrellaImpacto />
              </span>
            </>
          ) : (
            <>
              <span className="avatar__corazon avatar__corazon--1">
                <Corazon />
              </span>
              <span className="avatar__corazon avatar__corazon--2">
                <Corazon />
              </span>
              <span className="avatar__corazon avatar__corazon--3">
                <Corazon />
              </span>
            </>
          )}
        </span>
      )}
      {reaccionActiva && (
        <span
          key={`vineta-${reaccionActiva}-${clave}`}
          className={`avatar__vineta avatar__vineta--${reaccionActiva}`}
          data-vineta={reaccionActiva}
        >
          {reaccionActiva === 'golpe' ? <EstrellaImpacto /> : <Corazon />}
        </span>
      )}
      {desconfianza && forma !== 'vendas' && forma !== 'alma' && (
        <span className="avatar__desconfianza">
          <MiradaDesconfianza forma={forma} esRana={limpio === 'rana'} />
        </span>
      )}
    </span>
  )
}
