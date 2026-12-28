// Contrato ejecutable de PROTOCOL.md compartido por el cliente de sesión y
// las pruebas de compatibilidad con los JSON usados por Go.

export type Rol = 'anfitrion_jugador' | 'anfitrion_director' | 'jugador' | 'observador'
export type Modalidad = 'anfitrion_jugador' | 'anfitrion_director'
export type Fase =
  | 'lobby'
  | 'turno_abierto'
  | 'pausa'
  | 'resultado'
  | 'espera_pregunta'
  | 'finalizado'
export type TemporizadorS = 15 | 30 | 45 | 60 | null
export type Controles = {
  iniciar: boolean
  pausar: boolean
  reanudar: boolean
  saltar: boolean
  cerrar_ronda: boolean
  siguiente: boolean
  finalizar: boolean
}
export type Aspecto = 'feliz' | 'tirita' | 'ojo_morado' | 'vendas' | 'alma'
export type Reaccion = 'palazo' | 'curacion' | 'ninguna'
export type Jugador = { id: string; nombre: string; avatar: string; aspecto: Aspecto }
export type Voto = { ronda_id: string; candidato_id: string }
export type Tu = {
  rol: Rol
  jugador: Jugador | null
  voto: Voto | null
  puede_votar: boolean
  puede_aportar: boolean
  controles: Controles | null
}
export type Sala = {
  pin: string
  modalidad: Modalidad
  temporizador_s: number | null
  url_publica: string
}
export type Plazo = {
  tipo: 'temporizado' | 'ilimitado'
  vence_en: string | null
  restante_ms: number | null
}
export type Progreso = { emitidos: number; total: number }
export type Pausa = { activa: boolean; desde: string | null }
export type JugadorLobby = Jugador & { anfitrion: boolean }
export type Lobby = { jugadores: JugadorLobby[] }
export type Ronda = { id: string; numero: number; pregunta: string; candidatos: Jugador[] }
export type PodioEntrada = {
  nombre: string
  avatar: string
  porcentaje: number
  aspecto: Aspecto
  reaccion: Reaccion
}
export type Resultado = { ronda_id: string; pregunta: string; podio: PodioEntrada[] }
export type ClasificacionEntrada = {
  posicion: number
  nombre: string
  avatar: string
  aspecto: Aspecto
  aciertos: number
}
export type Snapshot = {
  tipo: 'snapshot'
  revision: number
  hora_servidor: string
  fase: Fase
  sala: Sala
  plazo: Plazo | null
  progreso: Progreso | null
  pausa: Pausa
  lobby: Lobby | null
  ronda: Ronda | null
  resultado: Resultado | null
  clasificacion: ClasificacionEntrada[] | null
  tu: Tu
}
export type NombreComando =
  | 'iniciar_partida'
  | 'aportar_pregunta'
  | 'votar'
  | 'cambiar_voto'
  | 'pausar'
  | 'reanudar'
  | 'saltar_pregunta'
  | 'cerrar_ronda'
  | 'siguiente'
  | 'finalizar'
export type Comando = {
  tipo: 'comando'
  id: string
  nombre: NombreComando
  ronda_id: string | null
  version: number
  datos: Record<string, unknown>
}
export type Confirmacion = {
  tipo: 'confirmacion'
  id: string
  comando: NombreComando
  ronda_id: string | null
  revision: number
}
export type ErrorProtocolo = {
  tipo: 'error'
  id: string | null
  codigo: string
  mensaje: string
  revision: number | null
  reintentable: boolean
}
export type Mensaje =
  | { tipo: 'comando'; comando: Comando }
  | { tipo: 'confirmacion'; confirmacion: Confirmacion }
  | { tipo: 'error'; error: ErrorProtocolo }
  | { tipo: 'snapshot'; snapshot: Snapshot }
export type Autenticacion = { tipo: 'autenticar'; credencial: string }
export type EntradaHTTP = {
  transporte: 'http'
  metodo: string
  ruta: string
  cuerpo: Record<string, unknown>
}
export type SalidaHTTP = { estado: number; cuerpo: Record<string, unknown> }
export type EntradaWS = {
  transporte: 'ws'
  ruta: string
  mensaje: Mensaje
}
export type SalidaWS = { mensajes: Mensaje[] }
export type FixtureHTTP = {
  version: number
  caso: string
  descripcion: string
  entrada: EntradaHTTP
  salida: SalidaHTTP
}
export type FixtureWS = {
  version: number
  caso: string
  descripcion: string
  entrada: EntradaWS
  salida: SalidaWS
}
export type Fixture = FixtureHTTP | FixtureWS
export type RespuestaSesion = { credencial: string; snapshot: Snapshot }
export type RespuestaReanudar = { snapshot: Snapshot }
export type CuerpoErrorHTTP = {
  error: { codigo: string; mensaje: string; reintentable: boolean }
}

export const ROLES: Rol[] = ['anfitrion_jugador', 'anfitrion_director', 'jugador', 'observador']
export const ASPECTOS: Aspecto[] = ['feliz', 'tirita', 'ojo_morado', 'vendas', 'alma']
export const REACCIONES: Reaccion[] = ['palazo', 'curacion', 'ninguna']
export const FASES: Fase[] = [
  'lobby',
  'turno_abierto',
  'pausa',
  'resultado',
  'espera_pregunta',
  'finalizado',
]
export const COMANDOS_CON_RONDA: NombreComando[] = [
  'votar',
  'cambiar_voto',
  'pausar',
  'reanudar',
  'saltar_pregunta',
  'cerrar_ronda',
]
export const COMANDOS_SIN_RONDA: NombreComando[] = [
  'iniciar_partida',
  'aportar_pregunta',
  'siguiente',
  'finalizar',
]
export const NOMBRES_COMANDO: NombreComando[] = [...COMANDOS_CON_RONDA, ...COMANDOS_SIN_RONDA]
export const PIN = /^[A-Z0-9]{6}$/
export const AVATAR = /^[a-z0-9_-]{1,32}$/
export const CREDENCIAL = /^sr_[A-Za-z0-9_-]{43,}$/

export function esFixtureHTTP(fixture: Fixture): fixture is FixtureHTTP {
  return fixture.entrada.transporte === 'http'
}

export function esFixtureWS(fixture: Fixture): fixture is FixtureWS {
  return fixture.entrada.transporte === 'ws'
}

export function objeto(valor: unknown, donde: string): Record<string, unknown> {
  if (typeof valor !== 'object' || valor === null || Array.isArray(valor)) {
    throw new Error(`${donde}: se esperaba un objeto JSON`)
  }
  return valor as Record<string, unknown>
}

export function exigirClaves(obj: Record<string, unknown>, donde: string, claves: string[]): void {
  const actuales = Object.keys(obj)
  if (actuales.length !== claves.length || claves.some((clave) => !(clave in obj))) {
    throw new Error(`${donde}: claves ${actuales.join(',')} no coinciden con ${claves.join(',')}`)
  }
}

export function cadena(valor: unknown, donde: string): string {
  if (typeof valor !== 'string') {
    throw new Error(`${donde}: se esperaba una cadena`)
  }
  return valor
}

export function booleano(valor: unknown, donde: string): boolean {
  if (typeof valor !== 'boolean') {
    throw new Error(`${donde}: se esperaba un booleano`)
  }
  return valor
}

export function entero(valor: unknown, donde: string): number {
  if (typeof valor !== 'number' || !Number.isInteger(valor)) {
    throw new Error(`${donde}: se esperaba un entero`)
  }
  return valor
}

export function esFechaUTC(valor: unknown, donde: string): string {
  const texto = cadena(valor, donde)
  if (!texto.endsWith('Z') || !Number.isFinite(Date.parse(texto))) {
    throw new Error(`${donde}: fecha RFC 3339 UTC inválida: ${texto}`)
  }
  return texto
}

export function leerObjeto<T>(
  valor: unknown,
  donde: string,
  claves: string[],
  lector: (obj: Record<string, unknown>, donde: string) => T,
): T {
  const obj = objeto(valor, donde)
  exigirClaves(obj, donde, claves)
  return lector(obj, donde)
}

function leerOpcional<T>(
  valor: unknown,
  donde: string,
  lector: (valor: unknown, donde: string) => T,
): T | null {
  return valor === null ? null : lector(valor, donde)
}

function leerLista<T>(
  valor: unknown,
  donde: string,
  lector: (valor: unknown, donde: string) => T,
): T[] {
  if (!Array.isArray(valor)) {
    throw new Error(`${donde}: se esperaba una lista`)
  }
  return valor.map((elemento, indice) => lector(elemento, `${donde}[${indice}]`))
}

function leerAspecto(valor: unknown, donde: string): Aspecto {
  const aspecto = cadena(valor, donde)
  if (!ASPECTOS.includes(aspecto as Aspecto)) {
    throw new Error(`${donde}: aspecto inválido`)
  }
  return aspecto as Aspecto
}

function leerReaccion(valor: unknown, donde: string): Reaccion {
  const reaccion = cadena(valor, donde)
  if (!REACCIONES.includes(reaccion as Reaccion)) {
    throw new Error(`${donde}: reacción inválida`)
  }
  return reaccion as Reaccion
}

function leerJugador(valor: unknown, donde: string): Jugador {
  return leerObjeto(valor, donde, ['id', 'nombre', 'avatar', 'aspecto'], (obj, d) => {
    const jugador = {
      id: cadena(obj.id, `${d}.id`),
      nombre: cadena(obj.nombre, `${d}.nombre`),
      avatar: cadena(obj.avatar, `${d}.avatar`),
      aspecto: leerAspecto(obj.aspecto, `${d}.aspecto`),
    }
    if (jugador.id === '' || jugador.nombre.trim() === '') {
      throw new Error(`${donde}: jugador incompleto`)
    }
    if (!AVATAR.test(jugador.avatar)) {
      throw new Error(`${donde}: avatar inválido`)
    }
    return jugador
  })
}

function leerSala(valor: unknown, donde: string): Sala {
  return leerObjeto(valor, donde, ['pin', 'modalidad', 'temporizador_s', 'url_publica'], (obj, d) => {
    const pin = cadena(obj.pin, `${d}.pin`)
    if (!PIN.test(pin)) {
      throw new Error(`${d}: pin inválido`)
    }
    const modalidad = cadena(obj.modalidad, `${d}.modalidad`)
    if (modalidad !== 'anfitrion_jugador' && modalidad !== 'anfitrion_director') {
      throw new Error(`${d}: modalidad inválida`)
    }
    const temporizador = obj.temporizador_s === null ? null : entero(obj.temporizador_s, `${d}.temporizador_s`)
    if (temporizador !== null && ![15, 30, 45, 60].includes(temporizador)) {
      throw new Error(`${d}: temporizador inválido`)
    }
    const url = cadena(obj.url_publica, `${d}.url_publica`)
    if (url !== `/j/${pin}`) {
      throw new Error(`${d}: url_publica inválida`)
    }
    return { pin, modalidad, temporizador_s: temporizador, url_publica: url }
  })
}

function leerPlazo(valor: unknown, donde: string): Plazo {
  return leerObjeto(valor, donde, ['tipo', 'vence_en', 'restante_ms'], (obj, d) => {
    const tipo = cadena(obj.tipo, `${d}.tipo`)
    if (tipo !== 'temporizado' && tipo !== 'ilimitado') {
      throw new Error(`${d}: tipo de plazo inválido`)
    }
    return {
      tipo,
      vence_en: obj.vence_en === null ? null : esFechaUTC(obj.vence_en, `${d}.vence_en`),
      restante_ms: obj.restante_ms === null ? null : entero(obj.restante_ms, `${d}.restante_ms`),
    }
  })
}

function leerProgreso(valor: unknown, donde: string): Progreso {
  return leerObjeto(valor, donde, ['emitidos', 'total'], (obj, d) => {
    const progreso = {
      emitidos: entero(obj.emitidos, `${d}.emitidos`),
      total: entero(obj.total, `${d}.total`),
    }
    if (progreso.total < 1 || progreso.emitidos < 0 || progreso.emitidos > progreso.total) {
      throw new Error(`${d}: progreso inválido`)
    }
    return progreso
  })
}

function leerPausa(valor: unknown, donde: string): Pausa {
  return leerObjeto(valor, donde, ['activa', 'desde'], (obj, d) => ({
    activa: booleano(obj.activa, `${d}.activa`),
    desde: obj.desde === null ? null : esFechaUTC(obj.desde, `${d}.desde`),
  }))
}

function leerLobby(valor: unknown, donde: string): Lobby {
  return leerObjeto(valor, donde, ['jugadores'], (obj, d) => ({
    jugadores: leerLista(obj.jugadores, `${d}.jugadores`, (entrada, de) =>
      leerObjeto(entrada, de, ['id', 'nombre', 'avatar', 'aspecto', 'anfitrion'], (jugador, dj) => ({
        ...leerJugador(
          {
            id: jugador.id,
            nombre: jugador.nombre,
            avatar: jugador.avatar,
            aspecto: jugador.aspecto,
          },
          dj,
        ),
        anfitrion: booleano(jugador.anfitrion, `${dj}.anfitrion`),
      })),
    ),
  }))
}

function leerRonda(valor: unknown, donde: string): Ronda {
  return leerObjeto(valor, donde, ['id', 'numero', 'pregunta', 'candidatos'], (obj, d) => {
    const ronda = {
      id: cadena(obj.id, `${d}.id`),
      numero: entero(obj.numero, `${d}.numero`),
      pregunta: cadena(obj.pregunta, `${d}.pregunta`),
      candidatos: leerLista(obj.candidatos, `${d}.candidatos`, leerJugador),
    }
    if (ronda.id === '' || ronda.numero < 1 || ronda.pregunta.trim() === '' || ronda.candidatos.length === 0) {
      throw new Error(`${d}: ronda incompleta`)
    }
    if (new Set(ronda.candidatos.map((c) => c.id)).size !== ronda.candidatos.length) {
      throw new Error(`${d}: candidatos duplicados`)
    }
    return ronda
  })
}

function leerResultado(valor: unknown, donde: string): Resultado {
  return leerObjeto(valor, donde, ['ronda_id', 'pregunta', 'podio'], (obj, d) => {
    const resultado = {
      ronda_id: cadena(obj.ronda_id, `${d}.ronda_id`),
      pregunta: cadena(obj.pregunta, `${d}.pregunta`),
      podio: leerLista(obj.podio, `${d}.podio`, (entrada, de) =>
        leerObjeto(
          entrada,
          de,
          ['nombre', 'avatar', 'porcentaje', 'aspecto', 'reaccion'],
          (item, di) => {
            const nombre = cadena(item.nombre, `${di}.nombre`)
            const avatar = cadena(item.avatar, `${di}.avatar`)
            const porcentaje = entero(item.porcentaje, `${di}.porcentaje`)
            if (nombre.trim() === '' || !AVATAR.test(avatar)) {
              throw new Error(`${di}: entrada de podio inválida`)
            }
            if (porcentaje < 0 || porcentaje > 100) {
              throw new Error(`${di}: porcentaje inválido`)
            }
            return {
              nombre,
              avatar,
              porcentaje,
              aspecto: leerAspecto(item.aspecto, `${di}.aspecto`),
              reaccion: leerReaccion(item.reaccion, `${di}.reaccion`),
            }
          },
        ),
      ),
    }
    if (resultado.ronda_id === '') {
      throw new Error(`${d}: resultado sin ronda_id`)
    }
    if (resultado.pregunta.trim() === '' || resultado.podio.length > 3) {
      throw new Error(`${d}: resultado inválido`)
    }
    if (new Set(resultado.podio.map((p) => p.nombre)).size !== resultado.podio.length) {
      throw new Error(`${d}: nombres duplicados en podio`)
    }
    return resultado
  })
}

function leerClasificacion(valor: unknown, donde: string): ClasificacionEntrada[] {
  const clasificacion = leerLista(valor, donde, (entrada, de) =>
    leerObjeto(
      entrada,
      de,
      ['posicion', 'nombre', 'avatar', 'aspecto', 'aciertos'],
      (item, di) => {
        const nombre = cadena(item.nombre, `${di}.nombre`)
        const avatar = cadena(item.avatar, `${di}.avatar`)
        const posicion = entero(item.posicion, `${di}.posicion`)
        const aciertos = entero(item.aciertos, `${di}.aciertos`)
        if (nombre.trim() === '' || !AVATAR.test(avatar) || posicion < 1 || aciertos < 0) {
          throw new Error(`${di}: entrada de clasificación inválida`)
        }
        return {
          posicion,
          nombre,
          avatar,
          aspecto: leerAspecto(item.aspecto, `${di}.aspecto`),
          aciertos,
        }
      },
    ),
  )
  if (clasificacion.length === 0) {
    throw new Error(`${donde}: clasificación vacía`)
  }
  if (new Set(clasificacion.map((e) => e.nombre)).size !== clasificacion.length) {
    throw new Error(`${donde}: nombres duplicados`)
  }
  clasificacion.forEach((entrada, indice) => {
    if (indice === 0) {
      if (entrada.posicion !== 1) {
        throw new Error(`${donde}: la primera posición debe ser 1`)
      }
      return
    }
    const anterior = clasificacion[indice - 1]
    if (!anterior) {
      throw new Error(`${donde}: falta la entrada anterior`)
    }
    if (entrada.aciertos === anterior.aciertos) {
      if (entrada.posicion !== anterior.posicion) {
        throw new Error(`${donde}: empate con posición distinta`)
      }
    } else if (entrada.aciertos > anterior.aciertos || entrada.posicion !== indice + 1) {
      throw new Error(`${donde}: orden o posición inválidos`)
    }
  })
  return clasificacion
}

function leerControles(valor: unknown, donde: string): Controles {
  return leerObjeto(
    valor,
    donde,
    ['iniciar', 'pausar', 'reanudar', 'saltar', 'cerrar_ronda', 'siguiente', 'finalizar'],
    (obj, d) => ({
      iniciar: booleano(obj.iniciar, `${d}.iniciar`),
      pausar: booleano(obj.pausar, `${d}.pausar`),
      reanudar: booleano(obj.reanudar, `${d}.reanudar`),
      saltar: booleano(obj.saltar, `${d}.saltar`),
      cerrar_ronda: booleano(obj.cerrar_ronda, `${d}.cerrar_ronda`),
      siguiente: booleano(obj.siguiente, `${d}.siguiente`),
      finalizar: booleano(obj.finalizar, `${d}.finalizar`),
    }),
  )
}

function leerVoto(valor: unknown, donde: string): Voto {
  return leerObjeto(valor, donde, ['ronda_id', 'candidato_id'], (obj, d) => {
    const voto = {
      ronda_id: cadena(obj.ronda_id, `${d}.ronda_id`),
      candidato_id: cadena(obj.candidato_id, `${d}.candidato_id`),
    }
    if (voto.ronda_id === '' || voto.candidato_id === '') {
      throw new Error(`${d}: voto incompleto`)
    }
    return voto
  })
}

function leerTu(valor: unknown, donde: string): Tu {
  return leerObjeto(
    valor,
    donde,
    ['rol', 'jugador', 'voto', 'puede_votar', 'puede_aportar', 'controles'],
    (obj, d) => {
      const rol = cadena(obj.rol, `${d}.rol`)
      if (!ROLES.includes(rol as Rol)) {
        throw new Error(`${d}: rol inválido`)
      }
      return {
        rol: rol as Rol,
        jugador: leerOpcional(obj.jugador, `${d}.jugador`, leerJugador),
        voto: leerOpcional(obj.voto, `${d}.voto`, leerVoto),
        puede_votar: booleano(obj.puede_votar, `${d}.puede_votar`),
        puede_aportar: booleano(obj.puede_aportar, `${d}.puede_aportar`),
        controles: leerOpcional(obj.controles, `${d}.controles`, leerControles),
      }
    },
  )
}

function controlesEsperados(snap: Snapshot): Controles {
  const base: Controles = {
    iniciar: false,
    pausar: false,
    reanudar: false,
    saltar: false,
    cerrar_ronda: false,
    siguiente: false,
    finalizar: false,
  }
  switch (snap.fase) {
    case 'lobby':
      // `iniciar` depende de los jugadores activos (conectados), que no se
      // derivan de la lista del lobby: los desconectados conservan su fila.
      // El cliente valida la forma booleana y confía en el servidor.
      return {
        ...base,
        iniciar: snap.tu.controles?.iniciar ?? false,
      }
    case 'turno_abierto':
      return {
        ...base,
        pausar: true,
        saltar: true,
        finalizar: true,
        cerrar_ronda: snap.sala.temporizador_s === null,
      }
    case 'pausa':
      return { ...base, reanudar: true, saltar: true, finalizar: true }
    case 'resultado':
      return { ...base, siguiente: true, finalizar: true }
    case 'espera_pregunta':
      return { ...base, siguiente: snap.tu.controles?.siguiente ?? false, finalizar: true }
    case 'finalizado':
      return base
  }
}

function esJugador(rol: Rol): boolean {
  return rol === 'jugador' || rol === 'anfitrion_jugador'
}

function esAnfitrion(rol: Rol): boolean {
  return rol === 'anfitrion_jugador' || rol === 'anfitrion_director'
}

function validarSnapshot(snap: Snapshot): void {
  if (snap.revision < 1) {
    throw new Error('revision inválida')
  }
  const hora = Date.parse(esFechaUTC(snap.hora_servidor, 'hora_servidor'))
  if (snap.pausa.activa !== (snap.fase === 'pausa')) {
    throw new Error('pausa.activa incoherente con la fase')
  }
  if (snap.pausa.activa) {
    if (snap.pausa.desde === null || Date.parse(snap.pausa.desde) > hora) {
      throw new Error('pausa.desde inválido')
    }
  } else if (snap.pausa.desde !== null) {
    throw new Error('pausa.desde debe ser null si no hay pausa')
  }
  if (esAnfitrion(snap.tu.rol) && snap.sala.modalidad !== snap.tu.rol) {
    throw new Error('rol de anfitrión incoherente con la modalidad')
  }
  if (esJugador(snap.tu.rol) !== (snap.tu.jugador !== null)) {
    throw new Error('tu.jugador incoherente con el rol')
  }
  if (esAnfitrion(snap.tu.rol) !== (snap.tu.controles !== null)) {
    throw new Error('tu.controles incoherente con el rol')
  }
  if (snap.tu.puede_aportar !== (snap.fase !== 'finalizado' && snap.tu.rol !== 'observador')) {
    throw new Error('tu.puede_aportar incoherente con la fase y el rol')
  }
  if (snap.tu.puede_votar) {
    if (
      !esJugador(snap.tu.rol) ||
      snap.fase !== 'turno_abierto' ||
      snap.pausa.activa ||
      snap.ronda === null
    ) {
      throw new Error('tu.puede_votar=true incoherente con la fase y el rol')
    }
  }
  if (snap.fase === 'turno_abierto' || snap.fase === 'pausa') {
    if (snap.progreso === null) {
      throw new Error('snapshot de turno sin progreso')
    }
  } else if (snap.progreso !== null) {
    throw new Error('progreso presente fuera de ronda activa')
  }
  switch (snap.fase) {
    case 'lobby':
      if (snap.plazo !== null || snap.ronda !== null || snap.resultado !== null || snap.clasificacion !== null) {
        throw new Error('snapshot de lobby con campos de otra fase')
      }
      if (snap.lobby === null || (snap.lobby.jugadores.length === 0 && snap.sala.modalidad !== 'anfitrion_director')) {
        throw new Error('snapshot de lobby sin jugadores')
      }
      if (snap.lobby.jugadores.length > 20) {
        throw new Error('lobby con más de 20 jugadores')
      }
      if (new Set(snap.lobby.jugadores.map((j) => j.nombre.toLowerCase())).size !== snap.lobby.jugadores.length) {
        throw new Error('nombres duplicados en lobby')
      }
      {
        const anfitriones = snap.lobby.jugadores.filter((j) => j.anfitrion).length
        if (snap.sala.modalidad === 'anfitrion_jugador' && anfitriones !== 1) {
          throw new Error('lobby de anfitrión jugador sin un único anfitrión')
        }
        if (snap.sala.modalidad === 'anfitrion_director' && anfitriones !== 0) {
          throw new Error('lobby directo con anfitrión jugador')
        }
      }
      break
    case 'turno_abierto':
    case 'pausa': {
      if (snap.lobby !== null || snap.ronda === null || snap.resultado !== null || snap.clasificacion !== null || snap.plazo === null || snap.progreso === null) {
        throw new Error('snapshot de turno con campos incoherentes')
      }
      if (snap.progreso.total !== snap.ronda.candidatos.length) {
        throw new Error('progreso.total incoherente con candidatos de la ronda')
      }
      const enPausa = snap.fase === 'pausa'
      if (snap.plazo.tipo === 'temporizado') {
        if (snap.sala.temporizador_s === null) {
          throw new Error('plazo temporizado en sala ilimitada')
        }
        if (snap.plazo.restante_ms === null || snap.plazo.restante_ms < 0 || snap.plazo.restante_ms > snap.sala.temporizador_s * 1000) {
          throw new Error('plazo.restante_ms inválido')
        }
        if (enPausa) {
          if (snap.plazo.vence_en !== null) {
            throw new Error('plazo en pausa con vence_en')
          }
        } else {
          if (snap.plazo.vence_en === null) {
            throw new Error('plazo abierto sin vence_en')
          }
          if (Date.parse(snap.plazo.vence_en) - hora !== snap.plazo.restante_ms) {
            throw new Error('vence_en y restante_ms incoherentes con hora_servidor')
          }
        }
      } else {
        if (snap.sala.temporizador_s !== null || snap.plazo.vence_en !== null || snap.plazo.restante_ms !== null) {
          throw new Error('plazo ilimitado incoherente')
        }
      }
      break
    }
    case 'resultado':
      if (snap.lobby !== null || snap.ronda !== null || snap.resultado === null || snap.clasificacion !== null || snap.plazo !== null) {
        throw new Error('snapshot de resultado con campos incoherentes')
      }
      break
    case 'espera_pregunta':
      if (snap.lobby !== null || snap.ronda !== null || snap.resultado !== null || snap.clasificacion !== null || snap.plazo !== null) {
        throw new Error('snapshot de espera con campos incoherentes')
      }
      break
    case 'finalizado':
      if (snap.lobby !== null || snap.ronda !== null || snap.resultado !== null || snap.plazo !== null || snap.clasificacion === null) {
        throw new Error('snapshot finalizado con campos incoherentes')
      }
      break
  }
  if (snap.tu.voto !== null) {
    if (
      !esJugador(snap.tu.rol) ||
      (snap.fase !== 'turno_abierto' && snap.fase !== 'pausa') ||
      snap.ronda === null ||
      snap.tu.voto.ronda_id !== snap.ronda.id ||
      !snap.ronda.candidatos.some((c) => c.id === snap.tu.voto?.candidato_id)
    ) {
      throw new Error('tu.voto incoherente con la ronda activa')
    }
  }
  if (snap.tu.controles !== null) {
    const esperado = controlesEsperados(snap)
    const actual = snap.tu.controles
    for (const clave of Object.keys(esperado) as (keyof Controles)[]) {
      if (actual[clave] !== esperado[clave]) {
        throw new Error(`control ${clave} inesperado en fase ${snap.fase}`)
      }
    }
  }
}

export function leerSnapshot(valor: unknown, donde: string): Snapshot {
  const snap = leerObjeto(
    valor,
    donde,
    [
      'tipo',
      'revision',
      'hora_servidor',
      'fase',
      'sala',
      'plazo',
      'progreso',
      'pausa',
      'lobby',
      'ronda',
      'resultado',
      'clasificacion',
      'tu',
    ],
    (obj, d) => {
      if (obj.tipo !== 'snapshot') {
        throw new Error(`${d}: tipo de snapshot inválido`)
      }
      const fase = cadena(obj.fase, `${d}.fase`)
      if (!FASES.includes(fase as Fase)) {
        throw new Error(`${d}: fase inválida`)
      }
      return {
        tipo: 'snapshot' as const,
        revision: entero(obj.revision, `${d}.revision`),
        hora_servidor: esFechaUTC(obj.hora_servidor, `${d}.hora_servidor`),
        fase: fase as Fase,
        sala: leerSala(obj.sala, `${d}.sala`),
        plazo: leerOpcional(obj.plazo, `${d}.plazo`, leerPlazo),
        progreso: leerOpcional(obj.progreso, `${d}.progreso`, leerProgreso),
        pausa: leerPausa(obj.pausa, `${d}.pausa`),
        lobby: leerOpcional(obj.lobby, `${d}.lobby`, leerLobby),
        ronda: leerOpcional(obj.ronda, `${d}.ronda`, leerRonda),
        resultado: leerOpcional(obj.resultado, `${d}.resultado`, leerResultado),
        clasificacion: leerOpcional(obj.clasificacion, `${d}.clasificacion`, leerClasificacion),
        tu: leerTu(obj.tu, `${d}.tu`),
      }
    },
  )
  validarSnapshot(snap)
  return snap
}

export function leerComando(valor: unknown, donde: string): Comando {
  return leerObjeto(valor, donde, ['tipo', 'id', 'nombre', 'ronda_id', 'version', 'datos'], (obj, d) => {
    if (obj.tipo !== 'comando') {
      throw new Error(`${d}: tipo de comando inválido`)
    }
    const id = cadena(obj.id, `${d}.id`)
    const nombre = cadena(obj.nombre, `${d}.nombre`)
    const rondaId = obj.ronda_id === null ? null : cadena(obj.ronda_id, `${d}.ronda_id`)
    const version = entero(obj.version, `${d}.version`)
    const datos = objeto(obj.datos, `${d}.datos`)
    if (!/^[A-Za-z0-9_-]{1,64}$/.test(id) || version < 0) {
      throw new Error(`${d}: comando incompleto`)
    }
    if (!NOMBRES_COMANDO.includes(nombre as NombreComando)) {
      throw new Error(`${d}: comando desconocido ${nombre}`)
    }
    const conRonda = COMANDOS_CON_RONDA.includes(nombre as NombreComando)
    if (conRonda !== (rondaId !== null)) {
      throw new Error(`${d}: ronda_id incoherente con el comando`)
    }
    if (nombre === 'votar' || nombre === 'cambiar_voto') {
      if (Object.keys(datos).length !== 1 || typeof datos.candidato_id !== 'string' || datos.candidato_id === '') {
        throw new Error(`${d}: datos debe contener solo candidato_id válido`)
      }
    } else if (nombre === 'aportar_pregunta') {
      // La longitud y el contenido los decide el servidor (pregunta_invalida);
      // aquí solo se valida la forma del contrato.
      if (Object.keys(datos).length !== 1 || typeof datos.texto !== 'string') {
        throw new Error(`${d}: datos debe contener solo texto válido`)
      }
    } else if (Object.keys(datos).length !== 0) {
      throw new Error(`${d}: datos debe ser {}`)
    }
    return { tipo: 'comando' as const, id, nombre: nombre as NombreComando, ronda_id: rondaId, version, datos }
  })
}

export function leerConfirmacion(valor: unknown, donde: string): Confirmacion {
  return leerObjeto(valor, donde, ['tipo', 'id', 'comando', 'ronda_id', 'revision'], (obj, d) => {
    if (obj.tipo !== 'confirmacion') {
      throw new Error(`${d}: tipo de confirmación inválido`)
    }
    const id = cadena(obj.id, `${d}.id`)
    const comando = cadena(obj.comando, `${d}.comando`)
    const conf = {
      tipo: 'confirmacion' as const,
      id,
      comando: comando as NombreComando,
      ronda_id: obj.ronda_id === null ? null : cadena(obj.ronda_id, `${d}.ronda_id`),
      revision: entero(obj.revision, `${d}.revision`),
    }
    if (conf.id === '' || conf.revision < 1 || !NOMBRES_COMANDO.includes(conf.comando)) {
      throw new Error(`${d}: confirmación incompleta`)
    }
    return conf
  })
}

export function leerError(valor: unknown, donde: string): ErrorProtocolo {
  return leerObjeto(valor, donde, ['tipo', 'id', 'codigo', 'mensaje', 'revision', 'reintentable'], (obj, d) => {
    if (obj.tipo !== 'error') {
      throw new Error(`${d}: tipo de error inválido`)
    }
    const fallo = {
      tipo: 'error' as const,
      id: obj.id === null ? null : cadena(obj.id, `${d}.id`),
      codigo: cadena(obj.codigo, `${d}.codigo`),
      mensaje: cadena(obj.mensaje, `${d}.mensaje`),
      revision: obj.revision === null ? null : entero(obj.revision, `${d}.revision`),
      reintentable: booleano(obj.reintentable, `${d}.reintentable`),
    }
    if (fallo.codigo === '' || fallo.mensaje.trim() === '') {
      throw new Error(`${d}: error incompleto`)
    }
    if (fallo.revision !== null && fallo.revision < 1) {
      throw new Error(`${d}: revisión inválida`)
    }
    return fallo
  })
}

export function leerMensaje(valor: unknown, donde: string): Mensaje {
  const obj = objeto(valor, donde)
  const tipo = cadena(obj.tipo, `${donde}.tipo`)
  switch (tipo) {
    case 'comando':
      return { tipo: 'comando', comando: leerComando(valor, donde) }
    case 'confirmacion':
      return { tipo: 'confirmacion', confirmacion: leerConfirmacion(valor, donde) }
    case 'error':
      return { tipo: 'error', error: leerError(valor, donde) }
    case 'snapshot':
      return { tipo: 'snapshot', snapshot: leerSnapshot(valor, donde) }
    default:
      throw new Error(`${donde}: tipo de mensaje desconocido ${tipo}`)
  }
}

export function leerMensajeServidor(valor: unknown, donde: string): Exclude<Mensaje, { tipo: 'comando' }> {
  const mensaje = leerMensaje(valor, donde)
  if (mensaje.tipo === 'comando') {
    throw new Error(`${donde}: el servidor no envía comandos`)
  }
  return mensaje
}

export function leerAutenticacion(valor: unknown, donde: string): Autenticacion {
  return leerObjeto(valor, donde, ['tipo', 'credencial'], (obj, d) => {
    if (obj.tipo !== 'autenticar') {
      throw new Error(`${d}: tipo de autenticación inválido`)
    }
    const credencial = cadena(obj.credencial, `${d}.credencial`)
    if (!CREDENCIAL.test(credencial)) {
      throw new Error(`${d}: credencial inválida`)
    }
    return { tipo: 'autenticar' as const, credencial }
  })
}

export function leerRespuestaSesion(valor: unknown, donde: string): RespuestaSesion {
  return leerObjeto(valor, donde, ['credencial', 'snapshot'], (obj, d) => {
    const credencial = cadena(obj.credencial, `${d}.credencial`)
    if (!CREDENCIAL.test(credencial)) {
      throw new Error(`${d}: credencial inválida`)
    }
    return { credencial, snapshot: leerSnapshot(obj.snapshot, `${d}.snapshot`) }
  })
}

export function leerRespuestaReanudar(valor: unknown, donde: string): RespuestaReanudar {
  return leerObjeto(valor, donde, ['snapshot'], (obj, d) => ({
    snapshot: leerSnapshot(obj.snapshot, `${d}.snapshot`),
  }))
}

export function leerCuerpoErrorHTTP(valor: unknown, donde: string): CuerpoErrorHTTP {
  return leerObjeto(valor, donde, ['error'], (obj, d) => {
    const error = leerObjeto(obj.error, `${d}.error`, ['codigo', 'mensaje', 'reintentable'], (e, de) => ({
      codigo: cadena(e.codigo, `${de}.codigo`),
      mensaje: cadena(e.mensaje, `${de}.mensaje`),
      reintentable: booleano(e.reintentable, `${de}.reintentable`),
    }))
    if (error.codigo === '' || error.mensaje.trim() === '') {
      throw new Error(`${d}: error incompleto`)
    }
    return { error }
  })
}

export function leerFixture(valor: unknown, casoEsperado: string): Fixture {
  const obj = leerObjeto(valor, 'archivo', ['version', 'caso', 'descripcion', 'entrada', 'salida'], (objArchivo) => objArchivo)
  if (entero(obj.version, 'version') !== 1) {
    throw new Error('version debe ser 1')
  }
  if (cadena(obj.caso, 'caso') !== casoEsperado) {
    throw new Error('caso no coincide con el fichero')
  }
  if (cadena(obj.descripcion, 'descripcion').trim() === '') {
    throw new Error('descripcion vacía')
  }
  const entrada = objeto(obj.entrada, 'entrada')
  const transporte = cadena(entrada.transporte, 'entrada.transporte')
  if (transporte === 'http') {
    exigirClaves(entrada, 'entrada', ['transporte', 'metodo', 'ruta', 'cuerpo'])
    const salida = leerObjeto(obj.salida, 'salida', ['estado', 'cuerpo'], (s) => s)
    const estado = entero(salida.estado, 'salida.estado')
    if (estado < 200) {
      throw new Error('salida.estado inválido')
    }
    return {
      version: 1,
      caso: casoEsperado,
      descripcion: obj.descripcion as string,
      entrada: {
        transporte: 'http',
        metodo: cadena(entrada.metodo, 'entrada.metodo'),
        ruta: cadena(entrada.ruta, 'entrada.ruta'),
        cuerpo: objeto(entrada.cuerpo, 'entrada.cuerpo'),
      },
      salida: { estado, cuerpo: objeto(salida.cuerpo, 'salida.cuerpo') },
    }
  }
  if (transporte === 'ws') {
    exigirClaves(entrada, 'entrada', ['transporte', 'ruta', 'mensaje'])
    const salida = leerObjeto(obj.salida, 'salida', ['mensajes'], (s) => s)
    if (!Array.isArray(salida.mensajes) || salida.mensajes.length === 0) {
      throw new Error('salida.mensajes debe ser una lista no vacía')
    }
    return {
      version: 1,
      caso: casoEsperado,
      descripcion: obj.descripcion as string,
      entrada: {
        transporte: 'ws',
        ruta: cadena(entrada.ruta, 'entrada.ruta'),
        mensaje: leerMensaje(entrada.mensaje, 'entrada.mensaje'),
      },
      salida: {
        mensajes: (salida.mensajes as unknown[]).map((mensaje, indice) =>
          leerMensaje(mensaje, `salida.mensajes[${indice}]`),
        ),
      },
    }
  }
  throw new Error(`transporte desconocido: ${transporte}`)
}
