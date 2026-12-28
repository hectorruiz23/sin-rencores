const ilustraciones = import.meta.glob<string>('../ilustraciones/*.svg', {
  eager: true,
  query: '?url',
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

type AspectoVisible = Exclude<AspectoAvatar, 'feliz'>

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
   * aspecto anterior desaparecen las marcas de los niveles superiores.
   */
  aspecto?: AspectoAvatar | number
  /**
   * Reacción de un solo uso. `golpe` entra con un palo, marca el impacto y
   * aplasta y rebota al avatar; `carino` suelta corazones y retira las heridas.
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

function AspectoTirita() {
  return (
    <svg
      className="avatar__dibujo"
      viewBox="-2 -2 124 112"
      aria-hidden="true"
      focusable="false"
    >
      <g transform="rotate(-18 82 82)">
        <rect
          x="65"
          y="75"
          width="34"
          height="14"
          rx="7"
          fill="#ffe2a8"
          stroke="#211733"
          strokeWidth="3.5"
        />
        <rect
          x="76"
          y="76"
          width="12"
          height="12"
          rx="2"
          fill="#ff99b8"
          stroke="#211733"
          strokeWidth="2"
        />
        <circle cx="70" cy="80" r="1.2" fill="#211733" />
        <circle cx="70" cy="85" r="1.2" fill="#211733" />
        <circle cx="94" cy="80" r="1.2" fill="#211733" />
        <circle cx="94" cy="85" r="1.2" fill="#211733" />
      </g>
    </svg>
  )
}

function AspectoOjoMorado({ x, y }: { x: number; y: number }) {
  return (
    <svg
      className="avatar__dibujo"
      viewBox="-2 -2 124 112"
      aria-hidden="true"
      focusable="false"
    >
      <ellipse
        cx={x}
        cy={y}
        rx="16"
        ry="13"
        fill="#8a4fbf"
        fillOpacity="0.38"
        stroke="#211733"
        strokeWidth="4"
      />
      <path
        d={`M${x - 8} ${y - 5} Q${x - 4} ${y - 9} ${x + 1} ${y - 9}`}
        fill="none"
        stroke="#fff9ec"
        strokeWidth="2.5"
        strokeLinecap="round"
      />
      <path
        d={`M${x - 18} ${y - 9} l-5 -5 M${x + 18} ${y - 9} l5 -5 M${x - 18} ${y + 9} l-5 5 M${x + 18} ${y + 9} l5 5`}
        stroke="#211733"
        strokeWidth="2.8"
        strokeLinecap="round"
      />
    </svg>
  )
}

function BandaVenda({
  y,
  alto,
  giro,
}: {
  y: number
  alto: number
  giro: number
}) {
  const rayas = Array.from({ length: 8 }, (_, indice) => {
    const x = 18 + indice * 12
    return (
      <path
        key={indice}
        d={`M${x} ${y + 3} l5 ${alto - 6}`}
        stroke="#211733"
        strokeWidth="2"
        strokeLinecap="round"
        opacity="0.65"
      />
    )
  })
  return (
    <g transform={`rotate(${giro} 60 ${y + alto / 2})`}>
      <rect
        x="6"
        y={y}
        width="108"
        height={alto}
        rx={alto / 2}
        fill="#fff7e2"
        stroke="#211733"
        strokeWidth="3"
      />
      {rayas}
    </g>
  )
}

function AspectoVendas({ esRana }: { esRana: boolean }) {
  return (
    <svg
      className="avatar__dibujo"
      viewBox="-2 -2 124 112"
      aria-hidden="true"
      focusable="false"
    >
      <BandaVenda
        y={esRana ? 0 : 18}
        alto={esRana ? 13 : 15}
        giro={-6}
      />
      <BandaVenda y={esRana ? 97 : 93} alto={12} giro={5} />
    </svg>
  )
}

function AspectoAlma({ esRana }: { esRana: boolean }) {
  return (
    <svg
      className="avatar__dibujo"
      viewBox="-2 -2 124 112"
      aria-hidden="true"
      focusable="false"
    >
      <g
        transform={
          esRana
            ? 'translate(-36 -20) scale(1.05)'
            : 'translate(100 15) scale(1.15) translate(-100 -15)'
        }
      >
        <path
          d="M88 30V16C88 8 93 4 100 4C107 4 112 8 112 16V30L107 26L103 30L99 26L95 30L91 26Z"
          fill="#eef6ff"
          stroke="#211733"
          strokeWidth="3"
          strokeLinejoin="round"
        />
        <circle cx="96" cy="15" r="2" fill="#211733" />
        <circle cx="104" cy="15" r="2" fill="#211733" />
        <path
          d="M86 40Q82 36 84 32M114 40Q118 36 116 32"
          fill="none"
          stroke="#211733"
          strokeWidth="2.5"
          strokeLinecap="round"
        />
      </g>
    </svg>
  )
}

function Aspecto({
  forma,
  avatar,
}: {
  forma: AspectoVisible
  avatar: string
}) {
  const esRana = avatar === 'rana'
  if (forma === 'tirita') return <AspectoTirita />
  if (forma === 'ojo_morado') {
    return (
      <AspectoOjoMorado
        x={esRana ? 85 : 80}
        y={esRana ? 39 : 62}
      />
    )
  }
  if (forma === 'vendas') return <AspectoVendas esRana={esRana} />
  return <AspectoAlma esRana={esRana} />
}

/**
 * Avatar decorativo: el nombre siempre se muestra en texto junto a él, por eso
 * se oculta a lectores de pantalla (igual que un `alt=""`). Las capas de
 * aspecto y reacción son dibujos locales sin cifras, barras ni texto de daño.
 */
function MiradaDesconfianza({ esRana }: { esRana: boolean }) {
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
  const imagen = ilustraciones[`../ilustraciones/${limpio}.svg`]
  const inicial = (limpio[0] ?? nombre?.trim()[0] ?? '?').toUpperCase()
  const forma = normalizarAspecto(aspecto)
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
      {forma !== 'feliz' && (
        <span
          key={`aspecto-${forma}-${reaccionActiva ?? 'estado'}-${clave}`}
          className={`avatar__aspecto avatar__aspecto--${forma}`}
          data-forma={forma}
        >
          <Aspecto forma={forma} avatar={limpio} />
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
      {desconfianza && (
        <span className="avatar__desconfianza">
          <MiradaDesconfianza esRana={limpio === 'rana'} />
        </span>
      )}
    </span>
  )
}
