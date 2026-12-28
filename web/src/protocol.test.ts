import { describe, expect, it } from 'vitest'
import altaJson from '../../testdata/protocol/alta.json'
import cambioJson from '../../testdata/protocol/cambio.json'
import errorJson from '../../testdata/protocol/error.json'
import finalJson from '../../testdata/protocol/final.json'
import pausaJson from '../../testdata/protocol/pausa.json'
import resultadoJson from '../../testdata/protocol/resultado.json'
import votoJson from '../../testdata/protocol/voto.json'

type Rol = 'anfitrion_jugador' | 'anfitrion_director' | 'jugador' | 'observador'
type Modalidad = 'anfitrion_jugador' | 'anfitrion_director'
type Fase =
  | 'lobby'
  | 'turno_abierto'
  | 'pausa'
  | 'resultado'
  | 'espera_pregunta'
  | 'finalizado'
type Controles = {
  iniciar: boolean
  pausar: boolean
  reanudar: boolean
  saltar: boolean
  cerrar_ronda: boolean
  siguiente: boolean
  finalizar: boolean
}
type Jugador = { id: string; nombre: string; avatar: string }
type Voto = { ronda_id: string; candidato_id: string }
type Tu = {
  rol: Rol
  jugador: Jugador | null
  voto: Voto | null
  puede_votar: boolean
  puede_aportar: boolean
  controles: Controles | null
}
type Sala = {
  pin: string
  modalidad: Modalidad
  temporizador_s: number | null
  url_publica: string
}
type Plazo = {
  tipo: 'temporizado' | 'ilimitado'
  vence_en: string | null
  restante_ms: number | null
}
type Pausa = { activa: boolean; desde: string | null }
type JugadorLobby = Jugador & { anfitrion: boolean }
type Lobby = { jugadores: JugadorLobby[] }
type Ronda = { id: string; numero: number; pregunta: string; candidatos: Jugador[] }
type PodioEntrada = { nombre: string; avatar: string; porcentaje: number }
type Resultado = { pregunta: string; podio: PodioEntrada[] }
type ClasificacionEntrada = {
  posicion: number
  nombre: string
  avatar: string
  aciertos: number
}
type Snapshot = {
  tipo: 'snapshot'
  revision: number
  hora_servidor: string
  fase: Fase
  sala: Sala
  plazo: Plazo | null
  pausa: Pausa
  lobby: Lobby | null
  ronda: Ronda | null
  resultado: Resultado | null
  clasificacion: ClasificacionEntrada[] | null
  tu: Tu
}
type Comando = {
  tipo: 'comando'
  id: string
  nombre: string
  ronda_id: string | null
  version: number
  datos: Record<string, unknown>
}
type Confirmacion = {
  tipo: 'confirmacion'
  id: string
  comando: string
  ronda_id: string | null
  revision: number
}
type ErrorProtocolo = {
  tipo: 'error'
  id: string | null
  codigo: string
  mensaje: string
  revision: number | null
  reintentable: boolean
}
type Mensaje =
  | { tipo: 'comando'; comando: Comando }
  | { tipo: 'confirmacion'; confirmacion: Confirmacion }
  | { tipo: 'error'; error: ErrorProtocolo }
  | { tipo: 'snapshot'; snapshot: Snapshot }
type EntradaHTTP = {
  transporte: 'http'
  metodo: string
  ruta: string
  cuerpo: Record<string, unknown>
}
type SalidaHTTP = { estado: number; cuerpo: Record<string, unknown> }
type EntradaWS = {
  transporte: 'ws'
  ruta: string
  mensaje: Mensaje
}
type SalidaWS = { mensajes: Mensaje[] }
type FixtureHTTP = {
  version: number
  caso: string
  descripcion: string
  entrada: EntradaHTTP
  salida: SalidaHTTP
}
type FixtureWS = {
  version: number
  caso: string
  descripcion: string
  entrada: EntradaWS
  salida: SalidaWS
}
type Fixture = FixtureHTTP | FixtureWS

function esFixtureHTTP(fixture: Fixture): fixture is FixtureHTTP {
  return fixture.entrada.transporte === 'http'
}

function esFixtureWS(fixture: Fixture): fixture is FixtureWS {
  return fixture.entrada.transporte === 'ws'
}

const ROLES: Rol[] = ['anfitrion_jugador', 'anfitrion_director', 'jugador', 'observador']
const FASES: Fase[] = [
  'lobby',
  'turno_abierto',
  'pausa',
  'resultado',
  'espera_pregunta',
  'finalizado',
]
const PIN = /^[A-Z0-9]{6}$/
const AVATAR = /^[a-z0-9_-]{1,32}$/

function objeto(valor: unknown, donde: string): Record<string, unknown> {
  if (typeof valor !== 'object' || valor === null || Array.isArray(valor)) {
    throw new Error(`${donde}: se esperaba un objeto JSON`)
  }
  return valor as Record<string, unknown>
}

function exigirClaves(obj: Record<string, unknown>, donde: string, claves: string[]): void {
  const actuales = Object.keys(obj)
  if (actuales.length !== claves.length || claves.some((clave) => !(clave in obj))) {
    throw new Error(`${donde}: claves ${actuales.join(',')} no coinciden con ${claves.join(',')}`)
  }
}

function cadena(valor: unknown, donde: string): string {
  if (typeof valor !== 'string') {
    throw new Error(`${donde}: se esperaba una cadena`)
  }
  return valor
}

function booleano(valor: unknown, donde: string): boolean {
  if (typeof valor !== 'boolean') {
    throw new Error(`${donde}: se esperaba un booleano`)
  }
  return valor
}

function entero(valor: unknown, donde: string): number {
  if (typeof valor !== 'number' || !Number.isInteger(valor)) {
    throw new Error(`${donde}: se esperaba un entero`)
  }
  return valor
}

function esFechaUTC(valor: unknown, donde: string): string {
  const texto = cadena(valor, donde)
  if (!texto.endsWith('Z') || !Number.isFinite(Date.parse(texto))) {
    throw new Error(`${donde}: fecha RFC 3339 UTC inválida: ${texto}`)
  }
  return texto
}

function leerObjeto<T>(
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

function leerJugador(valor: unknown, donde: string): Jugador {
  return leerObjeto(valor, donde, ['id', 'nombre', 'avatar'], (obj, d) => {
    const jugador = {
      id: cadena(obj.id, `${d}.id`),
      nombre: cadena(obj.nombre, `${d}.nombre`),
      avatar: cadena(obj.avatar, `${d}.avatar`),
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

function leerPausa(valor: unknown, donde: string): Pausa {
  return leerObjeto(valor, donde, ['activa', 'desde'], (obj, d) => ({
    activa: booleano(obj.activa, `${d}.activa`),
    desde: obj.desde === null ? null : esFechaUTC(obj.desde, `${d}.desde`),
  }))
}

function leerLobby(valor: unknown, donde: string): Lobby {
  return leerObjeto(valor, donde, ['jugadores'], (obj, d) => ({
    jugadores: leerLista(obj.jugadores, `${d}.jugadores`, (entrada, de) =>
      leerObjeto(entrada, de, ['id', 'nombre', 'avatar', 'anfitrion'], (jugador, dj) => ({
        ...leerJugador(
          { id: jugador.id, nombre: jugador.nombre, avatar: jugador.avatar },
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
  return leerObjeto(valor, donde, ['pregunta', 'podio'], (obj, d) => {
    const resultado = {
      pregunta: cadena(obj.pregunta, `${d}.pregunta`),
      podio: leerLista(obj.podio, `${d}.podio`, (entrada, de) =>
        leerObjeto(entrada, de, ['nombre', 'avatar', 'porcentaje'], (item, di) => {
          const nombre = cadena(item.nombre, `${di}.nombre`)
          const avatar = cadena(item.avatar, `${di}.avatar`)
          const porcentaje = entero(item.porcentaje, `${di}.porcentaje`)
          if (nombre.trim() === '' || !AVATAR.test(avatar)) {
            throw new Error(`${di}: entrada de podio inválida`)
          }
          if (porcentaje < 0 || porcentaje > 100) {
            throw new Error(`${di}: porcentaje inválido`)
          }
          return { nombre, avatar, porcentaje }
        }),
      ),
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
    leerObjeto(entrada, de, ['posicion', 'nombre', 'avatar', 'aciertos'], (item, di) => {
      const nombre = cadena(item.nombre, `${di}.nombre`)
      const avatar = cadena(item.avatar, `${di}.avatar`)
      const posicion = entero(item.posicion, `${di}.posicion`)
      const aciertos = entero(item.aciertos, `${di}.aciertos`)
      if (nombre.trim() === '' || !AVATAR.test(avatar) || posicion < 1 || aciertos < 0) {
        throw new Error(`${di}: entrada de clasificación inválida`)
      }
      return { posicion, nombre, avatar, aciertos }
    }),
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
      return {
        ...base,
        iniciar:
          snap.lobby !== null &&
          snap.lobby.jugadores.length >= 3 &&
          snap.lobby.jugadores.length <= 20,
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
  switch (snap.fase) {
    case 'lobby':
      if (snap.plazo !== null || snap.ronda !== null || snap.resultado !== null || snap.clasificacion !== null) {
        throw new Error('snapshot de lobby con campos de otra fase')
      }
      if (snap.lobby === null || snap.lobby.jugadores.length === 0) {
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
      if (snap.lobby !== null || snap.ronda === null || snap.resultado !== null || snap.clasificacion !== null || snap.plazo === null) {
        throw new Error('snapshot de turno con campos incoherentes')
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

function leerSnapshot(valor: unknown, donde: string): Snapshot {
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

function leerComando(valor: unknown, donde: string): Comando {
  return leerObjeto(valor, donde, ['tipo', 'id', 'nombre', 'ronda_id', 'version', 'datos'], (obj, d) => {
    if (obj.tipo !== 'comando') {
      throw new Error(`${d}: tipo de comando inválido`)
    }
    const id = cadena(obj.id, `${d}.id`)
    const nombre = cadena(obj.nombre, `${d}.nombre`)
    const rondaId = obj.ronda_id === null ? null : cadena(obj.ronda_id, `${d}.ronda_id`)
    const version = entero(obj.version, `${d}.version`)
    const datos = objeto(obj.datos, `${d}.datos`)
    if (id === '' || nombre === '' || version < 0) {
      throw new Error(`${d}: comando incompleto`)
    }
    if (['iniciar_partida', 'pausar', 'reanudar', 'saltar_pregunta', 'cerrar_ronda', 'siguiente', 'finalizar'].includes(nombre)) {
      if (Object.keys(datos).length !== 0) {
        throw new Error(`${d}: datos debe ser {}`)
      }
    } else if (nombre === 'votar' || nombre === 'cambiar_voto') {
      if (Object.keys(datos).length !== 1 || typeof datos.candidato_id !== 'string' || datos.candidato_id === '') {
        throw new Error(`${d}: datos debe contener solo candidato_id válido`)
      }
    } else if (nombre === 'aportar_pregunta') {
      if (Object.keys(datos).length !== 1 || typeof datos.texto !== 'string' || datos.texto.trim() === '') {
        throw new Error(`${d}: datos debe contener solo texto válido`)
      }
    } else {
      throw new Error(`${d}: comando desconocido ${nombre}`)
    }
    return { tipo: 'comando' as const, id, nombre, ronda_id: rondaId, version, datos }
  })
}

function leerConfirmacion(valor: unknown, donde: string): Confirmacion {
  return leerObjeto(valor, donde, ['tipo', 'id', 'comando', 'ronda_id', 'revision'], (obj, d) => {
    if (obj.tipo !== 'confirmacion') {
      throw new Error(`${d}: tipo de confirmación inválido`)
    }
    const conf = {
      tipo: 'confirmacion' as const,
      id: cadena(obj.id, `${d}.id`),
      comando: cadena(obj.comando, `${d}.comando`),
      ronda_id: obj.ronda_id === null ? null : cadena(obj.ronda_id, `${d}.ronda_id`),
      revision: entero(obj.revision, `${d}.revision`),
    }
    if (conf.id === '' || conf.comando === '' || conf.revision < 1) {
      throw new Error(`${d}: confirmación incompleta`)
    }
    return conf
  })
}

function leerError(valor: unknown, donde: string): ErrorProtocolo {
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

function leerMensaje(valor: unknown, donde: string): Mensaje {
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

function leerFixture(valor: unknown, casoEsperado: string): Fixture {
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

const PROHIBIDAS = [
  'votos',
  'total_votos',
  'abstenciones',
  'distribucion',
  'autor',
  'autores',
  'credencial',
  'secretos',
  'token',
  'pendientes',
  'siguiente_pregunta',
]

function clavesEn(valor: unknown): string[] {
  if (Array.isArray(valor)) {
    return valor.flatMap(clavesEn)
  }
  if (typeof valor === 'object' && valor !== null) {
    return Object.entries(valor).flatMap(([clave, sub]) => [clave, ...clavesEn(sub)])
  }
  return []
}

function sinClavesProhibidas(valor: unknown, donde: string, prohibidas: string[] = PROHIBIDAS): void {
  const claves = clavesEn(valor)
  for (const prohibida of prohibidas) {
    expect(claves, `${donde} no debe contener la clave ${prohibida}`).not.toContain(prohibida)
  }
}

function esComandoMensaje(mensaje: Mensaje): mensaje is { tipo: 'comando'; comando: Comando } {
  return mensaje.tipo === 'comando'
}

function esConfirmacionMensaje(
  mensaje: Mensaje,
): mensaje is { tipo: 'confirmacion'; confirmacion: Confirmacion } {
  return mensaje.tipo === 'confirmacion'
}

function esSnapshotMensaje(mensaje: Mensaje): mensaje is { tipo: 'snapshot'; snapshot: Snapshot } {
  return mensaje.tipo === 'snapshot'
}

function esErrorMensaje(mensaje: Mensaje): mensaje is { tipo: 'error'; error: ErrorProtocolo } {
  return mensaje.tipo === 'error'
}

function exigirComando(mensaje: Mensaje | undefined, donde: string): Comando {
  if (!mensaje || !esComandoMensaje(mensaje)) {
    throw new Error(`${donde}: se esperaba un comando`)
  }
  return mensaje.comando
}

function exigirConfirmacionYSnapshot(
  mensajes: Mensaje[],
  cmd: Comando,
): { confirmacion: Confirmacion; snapshot: Snapshot } {
  if (mensajes.length !== 2) {
    throw new Error('la salida debe tener confirmación y snapshot')
  }
  const primero = mensajes[0]
  const segundo = mensajes[1]
  if (!primero || !segundo || !esConfirmacionMensaje(primero) || !esSnapshotMensaje(segundo)) {
    throw new Error('orden de salida incorrecto')
  }
  const conf = primero.confirmacion
  const snap = segundo.snapshot
  expect(conf.id).toBe(cmd.id)
  expect(conf.comando).toBe(cmd.nombre)
  expect(conf.ronda_id).toBe(cmd.ronda_id)
  expect(conf.revision).toBe(snap.revision)
  expect(snap.revision).toBeGreaterThan(cmd.version)
  return { confirmacion: conf, snapshot: snap }
}

const casos: Record<string, unknown> = {
  alta: altaJson,
  voto: votoJson,
  cambio: cambioJson,
  pausa: pausaJson,
  error: errorJson,
  resultado: resultadoJson,
  final: finalJson,
}

describe('testdata/protocol', () => {
  it('contiene los siete casos requeridos y todos son JSON válidos con versión 1', () => {
    expect(Object.keys(casos).sort()).toEqual([
      'alta',
      'cambio',
      'error',
      'final',
      'pausa',
      'resultado',
      'voto',
    ])
    for (const [caso, valor] of Object.entries(casos)) {
      const fixture = leerFixture(valor, caso)
      expect(fixture.version).toBe(1)
      expect(fixture.caso).toBe(caso)
    }
  })

  it('alta por HTTP entrega una credencial propia separada del PIN y un snapshot de lobby', () => {
    const fixture = leerFixture(altaJson, 'alta')
    if (!esFixtureHTTP(fixture)) {
      throw new Error('alta debe ser HTTP')
    }
    expect(fixture.entrada.metodo).toBe('POST')
    expect(fixture.entrada.ruta).toMatch(/^\/api\/salas\/[A-Z0-9]{6}\/jugadores$/)
    exigirClaves(fixture.entrada.cuerpo, 'entrada.cuerpo', ['nombre', 'avatar'])
    expect(typeof fixture.entrada.cuerpo.nombre).toBe('string')
    expect(fixture.salida.estado).toBe(201)
    const salida = leerObjeto(fixture.salida.cuerpo, 'salida.cuerpo', ['credencial', 'snapshot'], (obj) => obj)
    const credencial = cadena(salida.credencial, 'credencial')
    expect(credencial.startsWith('sr_')).toBe(true)
    expect(credencial.length).toBeGreaterThanOrEqual(32)
    const snapshot = leerSnapshot(salida.snapshot, 'salida.cuerpo.snapshot')
    expect(credencial).not.toContain(snapshot.sala.pin)
    expect(fixture.entrada.ruta).not.toContain(credencial)
    expect(JSON.stringify(snapshot)).not.toContain(credencial)
    expect(JSON.stringify(snapshot)).not.toContain('sr_')
    expect(snapshot.fase).toBe('lobby')
    expect(snapshot.tu.rol).toBe('jugador')
    expect(snapshot.lobby?.jugadores.length).toBe(5)
    expect(snapshot.tu.jugador?.nombre).toBe(fixture.entrada.cuerpo.nombre)
    expect(snapshot.tu.jugador?.avatar).toBe(fixture.entrada.cuerpo.avatar)
    expect(snapshot.tu.voto).toBeNull()
    expect(snapshot.tu.controles).toBeNull()
    expect(snapshot.tu.puede_votar).toBe(false)
    expect(snapshot.tu.puede_aportar).toBe(true)
  })

  it('voto y cambio confirman solo al votante y exponen su propio voto sin votos ajenos', () => {
    for (const [caso, nombre, candidato] of [
      ['voto', 'votar', 'j-maria'],
      ['cambio', 'cambiar_voto', 'j-pablo'],
    ] as const) {
      const fixture = leerFixture(casos[caso], caso)
      if (!esFixtureWS(fixture)) {
        throw new Error(`${caso} debe ser WS`)
      }
      const cmd = exigirComando(fixture.entrada.mensaje, `${caso}.entrada`)
      expect(cmd.nombre).toBe(nombre)
      expect(cmd.datos.candidato_id).toBe(candidato)
      const { snapshot } = exigirConfirmacionYSnapshot(fixture.salida.mensajes, cmd)
      expect(snapshot.fase).toBe('turno_abierto')
      expect(snapshot.tu.rol).toBe('jugador')
      expect(snapshot.tu.voto).toEqual({ ronda_id: 'r-1', candidato_id: candidato })
      expect(snapshot.tu.puede_votar).toBe(true)
      expect(snapshot.tu.controles).toBeNull()
      expect(snapshot.ronda?.candidatos.some((c) => c.id === candidato)).toBe(true)
      sinClavesProhibidas(fixture.salida, `${caso}.salida`)
      expect(JSON.stringify(fixture.salida)).not.toContain('sr_')
    }
  })

  it('pausa congela el plazo en 7000 ms, conserva el voto propio y cambia los controles de host', () => {
    const fixture = leerFixture(pausaJson, 'pausa')
    if (!esFixtureWS(fixture)) {
      throw new Error('pausa debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'pausa.entrada')
    expect(cmd.nombre).toBe('pausar')
    const { snapshot } = exigirConfirmacionYSnapshot(fixture.salida.mensajes, cmd)
    expect(snapshot.fase).toBe('pausa')
    expect(snapshot.pausa.activa).toBe(true)
    expect(snapshot.pausa.desde).toBe(snapshot.hora_servidor)
    expect(snapshot.plazo).toEqual({
      tipo: 'temporizado',
      vence_en: null,
      restante_ms: 7000,
    })
    expect(snapshot.tu.rol).toBe('anfitrion_jugador')
    expect(snapshot.tu.voto).toEqual({ ronda_id: 'r-1', candidato_id: 'j-maria' })
    expect(snapshot.tu.puede_votar).toBe(false)
    expect(snapshot.tu.controles).toEqual({
      iniciar: false,
      pausar: false,
      reanudar: true,
      saltar: true,
      cerrar_ronda: false,
      siguiente: false,
      finalizar: true,
    })
    sinClavesProhibidas(fixture.salida, 'pausa.salida')
    expect(JSON.stringify(fixture.salida)).not.toContain('sr_')
  })

  it('error rechaza sin cambiar revisión y sin filtrar secretos ni votos', () => {
    const fixture = leerFixture(errorJson, 'error')
    if (!esFixtureWS(fixture)) {
      throw new Error('error debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'error.entrada')
    expect(fixture.salida.mensajes.length).toBe(1)
    const mensaje = fixture.salida.mensajes[0]
    if (!mensaje || !esErrorMensaje(mensaje)) {
      throw new Error('error: salida inesperada')
    }
    expect(mensaje.error.id).toBe(cmd.id)
    expect(mensaje.error.codigo).toBe('turno_en_pausa')
    expect(mensaje.error.revision).toBe(cmd.version)
    expect(mensaje.error.reintentable).toBe(true)
    expect(mensaje.error.mensaje.trim()).not.toBe('')
    sinClavesProhibidas(fixture.salida, 'error.salida')
    expect(JSON.stringify(fixture.salida)).not.toContain('sr_')
    expect(JSON.stringify(fixture.salida)).not.toContain('voto')
  })

  it('resultado solo contiene podio agregado: sin votos, distribución, autores, secretos ni puntos', () => {
    const fixture = leerFixture(resultadoJson, 'resultado')
    if (!esFixtureWS(fixture)) {
      throw new Error('resultado debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'resultado.entrada')
    expect(cmd.nombre).toBe('cerrar_ronda')
    const { snapshot } = exigirConfirmacionYSnapshot(fixture.salida.mensajes, cmd)
    expect(snapshot.fase).toBe('resultado')
    expect(snapshot.resultado).toEqual({
      pregunta: '¿Quién es más probable que organice el plan del fin de semana?',
      podio: [
        { nombre: 'María', avatar: 'lechuza', porcentaje: 60 },
        { nombre: 'Héctor', avatar: 'zorro', porcentaje: 20 },
        { nombre: 'Pablo', avatar: 'oso', porcentaje: 20 },
      ],
    })
    expect(snapshot.tu.voto).toBeNull()
    expect(snapshot.clasificacion).toBeNull()
    expect(snapshot.ronda).toBeNull()
    expect(snapshot.plazo).toBeNull()
    expect(snapshot.tu.controles).toEqual({
      iniciar: false,
      pausar: false,
      reanudar: false,
      saltar: false,
      cerrar_ronda: false,
      siguiente: true,
      finalizar: true,
    })
    sinClavesProhibidas(fixture.salida, 'resultado.salida', [
      ...PROHIBIDAS,
      'puntos',
      'aciertos',
      'ranking',
      'marcador',
    ])
    const texto = JSON.stringify(fixture.salida)
    expect(texto).not.toContain('sr_')
    expect(texto).not.toContain('"votos"')
    expect(texto).not.toContain('total_votos')
    expect(texto).not.toContain('abstenciones')
    expect(texto).not.toContain('distribucion')
  })

  it('final es terminal, muestra la clasificación acordada con empates y sin secretos ni votos', () => {
    const fixture = leerFixture(finalJson, 'final')
    if (!esFixtureWS(fixture)) {
      throw new Error('final debe ser WS')
    }
    const cmd = exigirComando(fixture.entrada.mensaje, 'final.entrada')
    expect(cmd.nombre).toBe('finalizar')
    expect(cmd.ronda_id).toBeNull()
    if (fixture.salida.mensajes.length !== 2) {
      throw new Error('final debe devolver confirmación y snapshot')
    }
    const primero = fixture.salida.mensajes[0]
    const segundo = fixture.salida.mensajes[1]
    if (!primero || !segundo || !esConfirmacionMensaje(primero) || !esSnapshotMensaje(segundo)) {
      throw new Error('orden de salida de final incorrecto')
    }
    const conf = primero.confirmacion
    const snap = segundo.snapshot
    expect(conf.id).toBe(cmd.id)
    expect(conf.comando).toBe('finalizar')
    expect(conf.ronda_id).toBeNull()
    expect(conf.revision).toBe(snap.revision)
    expect(snap.revision).toBeGreaterThan(cmd.version)
    expect(snap.fase).toBe('finalizado')
    expect(snap.ronda).toBeNull()
    expect(snap.resultado).toBeNull()
    expect(snap.plazo).toBeNull()
    expect(snap.tu.voto).toBeNull()
    expect(snap.tu.puede_votar).toBe(false)
    expect(snap.tu.puede_aportar).toBe(false)
    expect(snap.tu.controles).toEqual({
      iniciar: false,
      pausar: false,
      reanudar: false,
      saltar: false,
      cerrar_ronda: false,
      siguiente: false,
      finalizar: false,
    })
    expect(snap.clasificacion).toEqual([
      { posicion: 1, nombre: 'Héctor', avatar: 'zorro', aciertos: 1 },
      { posicion: 1, nombre: 'María', avatar: 'lechuza', aciertos: 1 },
      { posicion: 1, nombre: 'Laura', avatar: 'tortuga', aciertos: 1 },
      { posicion: 4, nombre: 'Pablo', avatar: 'oso', aciertos: 0 },
      { posicion: 4, nombre: 'Carlos', avatar: 'gato', aciertos: 0 },
    ])
    sinClavesProhibidas(fixture.salida, 'final.salida', [
      ...PROHIBIDAS,
      'ranking',
      'marcador',
    ])
    const texto = JSON.stringify(fixture.salida)
    expect(texto).not.toContain('sr_')
    expect(texto).not.toContain('"votos"')
    expect(texto).not.toContain('total_votos')
    expect(texto).not.toContain('distribucion')
    expect(texto).not.toContain('"pregunta"')
  })
})
