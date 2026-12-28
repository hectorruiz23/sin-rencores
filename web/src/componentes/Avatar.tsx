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
  /** En portada cada mascota completa su golpe aunque otra reciba el siguiente. */
  golpeDesde?: AspectoAvatar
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

function Garrote() {
  return (
    <svg className="avatar__palo" viewBox="0 0 120 56" fill="none" stroke="#211733" strokeLinecap="round" strokeLinejoin="round">
      <path d="M22 18Q24 8 33 3M41 14L49 6" strokeWidth="4" />
      <path d="M97 30Q86 30 55 21C30 14 6 16 4 33S26 56 53 48Q82 39 98 40C104 51 117 45 116 34S103 20 97 30Z" fill="#ca7337" strokeWidth="5" />
      <path d="M9 34Q10 15 50 24L92 33Q66 32 41 36T9 34" fill="#ffbf60" stroke="none" />
      <path d="M16 28Q23 24 35 26" stroke="#fff1b1" strokeWidth="4" />
      <path d="M21 42Q28 44 36 42M51 31L65 33M88 30L86 40M96 32L94 39" strokeWidth="3" />
      <ellipse cx="43" cy="36" rx="5" ry="3" strokeWidth="3" />
    </svg>
  )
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
        points="29 3 37 19 56 7 48 26 62 34 46 38 57 53 37 46 29 62 24 44 5 51 16 36 2 27 19 24 12 8 27 19"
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
  golpeDesde,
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
  const anterior = ilustraciones[`../ilustraciones/${limpio}/${golpeDesde}.svg`]
  const animacion = golpeDesde ? 'golpe' : reaccionActiva
  const claveImagen = animacion
    ? `${animacion}-${clave}`
    : 'base'
  const clases = [
    'avatar',
    `avatar--${tamano}`,
    animacion ? `avatar--reaccion-${animacion}` : '',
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
      {anterior && (
        <img key={`antes-${clave}`} className="avatar__antes" src={anterior} alt="" draggable={false} />
      )}
      {animacion && (
        <span
          key={`reaccion-${animacion}-${clave}`}
          className={`avatar__reaccion avatar__reaccion--${animacion}`}
        >
          {animacion === 'golpe' ? (
            <>
              <Garrote />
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
      {desconfianza && (forma === 'feliz' || forma === 'tirita') && (
        <span className="avatar__desconfianza">
          <MiradaDesconfianza forma={forma} esRana={limpio === 'rana'} />
        </span>
      )}
    </span>
  )
}
