// Package dominio contiene el motor puro de Sin Rencores. No conoce HTTP,
// WebSockets, relojes reales ni almacenamiento: recibe y devuelve valores.
package dominio

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MinJugadores es el mínimo de jugadores activos para iniciar o abrir ronda.
	MinJugadores = 3
	// MaxJugadores es el máximo de jugadores admitidos en una sala.
	MaxJugadores = 20
	// MinNombre y MaxNombre limitan el nombre ya normalizado.
	MinNombre = 1
	MaxNombre = 24
	// MinPregunta y MaxPregunta limitan la pregunta ya normalizada.
	MinPregunta = 3
	MaxPregunta = 200
)

//go:embed catalogo_preguntas.json
var catalogoPreguntasJSON []byte

var catalogoBase = cargarCatalogoEmbebido()

type archivoCatalogo struct {
	Version   int      `json:"version"`
	Preguntas []string `json:"preguntas"`
}

func cargarCatalogoEmbebido() []string {
	dec := json.NewDecoder(bytes.NewReader(catalogoPreguntasJSON))
	dec.DisallowUnknownFields()
	var archivo archivoCatalogo
	if err := dec.Decode(&archivo); err != nil {
		panic(fmt.Sprintf("dominio: catálogo embebido inválido: %v", err))
	}
	if archivo.Version != 1 {
		panic(fmt.Sprintf("dominio: versión de catálogo embebido no soportada: %d", archivo.Version))
	}
	if len(archivo.Preguntas) < 12 {
		panic("dominio: el catálogo embebido necesita al menos 12 preguntas")
	}
	vistas := make(map[string]bool, len(archivo.Preguntas))
	for _, pregunta := range archivo.Preguntas {
		normalizada, ok := normalizarPregunta(pregunta)
		if !ok || normalizada != pregunta {
			panic(fmt.Sprintf("dominio: pregunta de catálogo inválida o sin normalizar: %q", pregunta))
		}
		clave := strings.ToLower(normalizada)
		if vistas[clave] {
			panic(fmt.Sprintf("dominio: pregunta de catálogo duplicada: %q", pregunta))
		}
		vistas[clave] = true
	}
	return append([]string(nil), archivo.Preguntas...)
}

// Catalogo devuelve una copia del catálogo base embebido en su orden original.
func Catalogo() []string {
	return append([]string(nil), catalogoBase...)
}

// FuentePreguntas decide de dónde salen las preguntas base de una sala.
type FuentePreguntas string

const (
	// FuenteCatalogo usa el catálogo embebido barajado una sola vez al crear la sala.
	FuenteCatalogo FuentePreguntas = "catalogo"
	// FuentePropias usa solo la lista propia en el orden indicado.
	FuentePropias FuentePreguntas = "propias"
	// FuenteMezcla usa la lista propia en orden y después el catálogo barajado.
	FuenteMezcla FuentePreguntas = "mezcla"
)

// GeneradorAleatorio abstrae la aleatoriedad para barajar el catálogo.
// *rand.Rand satisface esta interfaz.
type GeneradorAleatorio interface {
	Intn(n int) int
}

type aleatorioGlobal struct{}

func (aleatorioGlobal) Intn(n int) int { return rand.Intn(n) }

// Rol identifica los permisos de una sesión.
type Rol string

const (
	RolAnfitrionJugador  Rol = "anfitrion_jugador"
	RolAnfitrionDirector Rol = "anfitrion_director"
	RolJugador           Rol = "jugador"
	RolObservador        Rol = "observador"
)

// Participacion es independiente del rol: decide si una sesión ocupa plaza de
// jugador y si entra en candidatos, votantes y clasificación.
type Participacion string

const (
	ParticipacionJugador Participacion = "jugador"
	ParticipacionNinguna Participacion = "ninguna"
)

// Modalidad es la forma del anfitrión elegida al crear la sala.
type Modalidad string

const (
	ModalidadAnfitrionJugador  Modalidad = "anfitrion_jugador"
	ModalidadAnfitrionDirector Modalidad = "anfitrion_director"
)

// Fase es el estado visible del ciclo de vida de la partida.
type Fase string

const (
	FaseLobby          Fase = "lobby"
	FaseTurnoAbierto   Fase = "turno_abierto"
	FasePausa          Fase = "pausa"
	FaseResultado      Fase = "resultado"
	FaseEsperaPregunta Fase = "espera_pregunta"
	FaseFinalizado     Fase = "finalizado"
)

// NombreComando identifica las transiciones que entiende el dominio.
type NombreComando string

const (
	ComandoIniciarPartida  NombreComando = "iniciar_partida"
	ComandoAportarPregunta NombreComando = "aportar_pregunta"
	ComandoSaltarPregunta  NombreComando = "saltar_pregunta"
	ComandoCerrarRonda     NombreComando = "cerrar_ronda"
	ComandoSiguiente       NombreComando = "siguiente"
	ComandoFinalizar       NombreComando = "finalizar"
)

// CodigoError es un código estable de rechazo.
type CodigoError string

const (
	CodigoFormatoInvalido       CodigoError = "formato_invalido"
	CodigoEntradaInvalida       CodigoError = "entrada_invalida"
	CodigoPreguntaInvalida      CodigoError = "pregunta_invalida"
	CodigoCredencialInvalida    CodigoError = "credencial_invalida"
	CodigoSalaNoEncontrada      CodigoError = "sala_no_encontrada"
	CodigoSalaLlena             CodigoError = "sala_llena"
	CodigoNombreDuplicado       CodigoError = "nombre_duplicado"
	CodigoPartidaFinalizada     CodigoError = "partida_finalizada"
	CodigoPermisoDenegado       CodigoError = "permiso_denegado"
	CodigoFaseInvalida          CodigoError = "fase_invalida"
	CodigoTurnoEnPausa          CodigoError = "turno_en_pausa"
	CodigoRondaInvalida         CodigoError = "ronda_invalida"
	CodigoJugadorNoElegible     CodigoError = "jugador_no_elegible"
	CodigoCandidatoInvalido     CodigoError = "candidato_invalido"
	CodigoYaVoto                CodigoError = "ya_voto"
	CodigoNoHaVotado            CodigoError = "no_ha_votado"
	CodigoPlazoCumplido         CodigoError = "plazo_cumplido"
	CodigoMinimoJugadores       CodigoError = "minimo_jugadores"
	CodigoSinPreguntaPendiente  CodigoError = "sin_pregunta_pendiente"
	CodigoIDReutilizado         CodigoError = "id_reutilizado"
	CodigoVersionInvalida       CodigoError = "version_invalida"
	CodigoNoAutenticado         CodigoError = "no_autenticado"
	CodigoCuerpoDemasiadoGrande CodigoError = "cuerpo_demasiado_grande"
)

var mensajesError = map[CodigoError]string{
	CodigoFormatoInvalido:       "El comando no tiene un formato válido.",
	CodigoEntradaInvalida:       "Los datos de entrada no son válidos.",
	CodigoPreguntaInvalida:      "La pregunta no es válida.",
	CodigoCredencialInvalida:    "La credencial no es válida.",
	CodigoSalaNoEncontrada:      "La sala no existe o ha expirado.",
	CodigoSalaLlena:             "La sala ya está completa.",
	CodigoNombreDuplicado:       "Ya hay un jugador con ese nombre en la sala.",
	CodigoPartidaFinalizada:     "La partida ya ha finalizado.",
	CodigoPermisoDenegado:       "No tienes permiso para realizar esta acción.",
	CodigoFaseInvalida:          "La acción no está permitida en la fase actual.",
	CodigoTurnoEnPausa:          "El turno está en pausa.",
	CodigoRondaInvalida:         "La ronda indicada no es la ronda activa.",
	CodigoJugadorNoElegible:     "El jugador no es elegible en esta ronda.",
	CodigoCandidatoInvalido:     "El candidato no pertenece a esta ronda.",
	CodigoYaVoto:                "Ya has votado en esta ronda.",
	CodigoNoHaVotado:            "Todavía no has votado en esta ronda.",
	CodigoPlazoCumplido:         "El plazo de la ronda ha terminado.",
	CodigoMinimoJugadores:       "Se necesitan al menos 3 jugadores.",
	CodigoSinPreguntaPendiente:  "No hay ninguna pregunta pendiente.",
	CodigoIDReutilizado:         "El identificador de comando ya se usó con otro contenido.",
	CodigoVersionInvalida:       "La versión indicada no es válida.",
	CodigoNoAutenticado:         "La sesión no está autenticada.",
	CodigoCuerpoDemasiadoGrande: "El cuerpo o mensaje es demasiado grande.",
}

var erroresReintentables = map[CodigoError]bool{
	CodigoSalaLlena:            true,
	CodigoTurnoEnPausa:         true,
	CodigoMinimoJugadores:      true,
	CodigoSinPreguntaPendiente: true,
}

// ErrorDominio es un rechazo estable del dominio, listo para traducirse a la
// respuesta del protocolo sin exponer datos privados.
type ErrorDominio struct {
	Codigo       CodigoError
	Mensaje      string
	Reintentable bool
}

func (e *ErrorDominio) Error() string {
	return string(e.Codigo) + ": " + e.Mensaje
}

func nuevoError(codigo CodigoError) *ErrorDominio {
	return &ErrorDominio{
		Codigo:       codigo,
		Mensaje:      mensajesError[codigo],
		Reintentable: erroresReintentables[codigo],
	}
}

// Perfil es la identidad temporal de un jugador dentro de la sala.
type Perfil struct {
	Nombre string
	Avatar string
}

// Configuracion describe la creación de una sala. TemporizadorS nil significa
// ronda ilimitada; los valores admitidos son 15, 30, 45 y 60 segundos.
type Configuracion struct {
	PIN           string
	Modalidad     Modalidad
	TemporizadorS *int
	Anfitrion     *Perfil
	// Preguntas es una lista propia explícita en orden. Se conserva para
	// compatibilidad y para construir salas sin texto por líneas.
	Preguntas []string
	// PreguntasPropias es la lista propia en texto plano, una pregunta por línea.
	PreguntasPropias string
	// Fuente elige catálogo, lista propia o mezcla. Vacío equivale a propias si
	// hay lista propia y a cola vacía si no la hay.
	Fuente FuentePreguntas
	// Aleatorio baraja el catálogo una sola vez. Si es nil se usa math/rand.
	Aleatorio GeneradorAleatorio
}

// Sesion es una conexión lógica con rol propio. La participación es un campo
// separado para que el anfitrión director y los observadores no ocupen plaza.
type Sesion struct {
	ID            string
	Rol           Rol
	Participacion Participacion
	JugadorID     string
	Conectada     bool
}

// EsAnfitrion indica si la sesión tiene los controles de dirección.
func (s Sesion) EsAnfitrion() bool {
	return s.Rol == RolAnfitrionJugador || s.Rol == RolAnfitrionDirector
}

// EsJugadorParticipante indica si la sesión ocupa plaza y papeleta.
func (s Sesion) EsJugadorParticipante() bool {
	return s.Participacion == ParticipacionJugador
}

// Jugador es una identidad temporal estable dentro de la sala. Permanece en la
// lista aunque se desconecte, para conservar sus aciertos en la clasificación.
type Jugador struct {
	ID        string
	SesionID  string
	Nombre    string
	Avatar    string
	Conectado bool
	Aciertos  int
}

// Ronda congela al abrirse los votantes y candidatos conectados en ese instante.
type Ronda struct {
	ID         string
	Numero     int
	Pregunta   string
	Votantes   []string
	Candidatos []string
}

// IncluyeVotante indica si el jugador quedó congelado como votante de la ronda.
func (r Ronda) IncluyeVotante(jugadorID string) bool {
	return contieneID(r.Votantes, jugadorID)
}

// IncluyeCandidato indica si el jugador quedó congelado como candidato.
func (r Ronda) IncluyeCandidato(jugadorID string) bool {
	return contieneID(r.Candidatos, jugadorID)
}

// EntradaPodio es una fila pública del podio de una ronda.
type EntradaPodio struct {
	JugadorID  string
	Nombre     string
	Avatar     string
	Porcentaje int
}

// Resultado es la salida de una ronda cerrada. En esta tarjeta el cierre aún no
// calcula votos ni podio; la estructura queda lista para las tarjetas de voto y
// puntuación.
type Resultado struct {
	Pregunta string
	Podio    []EntradaPodio
}

// EntradaClasificacion es una fila de la clasificación final.
type EntradaClasificacion struct {
	Posicion  int
	JugadorID string
	Nombre    string
	Avatar    string
	Aciertos  int
}

// Evento es un hecho de dominio ordenado por revisión. No contiene secretos,
// votos ni identidades ajenas.
type Evento struct {
	Tipo     string
	Revision int
	Fase     Fase
	RondaID  string
}

const (
	EventoJugadorEntrado     = "jugador_entrado"
	EventoObservadorEntrado  = "observador_entrado"
	EventoSesionDesconectada = "sesion_desconectada"
	EventoPartidaIniciada    = "partida_iniciada"
	EventoPreguntaAportada   = "pregunta_aportada"
	EventoRondaAbierta       = "ronda_abierta"
	EventoRondaSaltada       = "ronda_saltada"
	EventoRondaCerrada       = "ronda_cerrada"
	EventoEsperaPregunta     = "espera_pregunta"
	EventoPartidaFinalizada  = "partida_finalizada"
)

// Estado es una instantánea pura de la sala. Las operaciones devuelven un
// estado nuevo y no modifican el recibido.
type Estado struct {
	PIN               string
	Modalidad         Modalidad
	TemporizadorS     *int
	Fase              Fase
	Revision          int
	AnfitrionSesionID string
	Sesiones          []Sesion
	Jugadores         []Jugador
	Ronda             *Ronda
	Resultado         *Resultado
	Clasificacion     []EntradaClasificacion

	// La cola pendiente es privada y nunca guarda autor. La preferente mezcla
	// aportes del anfitrión y de invitados en orden FIFO; la base conserva el
	// orden resultante del catálogo o la lista propia.
	colaPreferente   []string
	colaBase         []string
	secuenciaSesion  int
	secuenciaJugador int
	secuenciaRonda   int
}

// Comando es una orden ya autenticada. RondaID vacío equivale a null: se exige
// vacío en los comandos sin alcance de ronda y coincidente con la ronda activa
// en los que sí lo tienen. Texto solo se usa en aportar_pregunta.
type Comando struct {
	Nombre   NombreComando
	SesionID string
	RondaID  string
	Texto    string
}

// SolicitudAltaJugador contiene los datos sin normalizar de un alta de jugador.
type SolicitudAltaJugador struct {
	Nombre string
	Avatar string
}

// Transicion es el resultado de aplicar una operación. Un rechazo devuelve el
// mismo estado sin cambios y con la misma revisión.
type Transicion struct {
	Estado   Estado
	Aceptada bool
	Error    *ErrorDominio
	Eventos  []Evento
}

// NuevaSala crea la sala en lobby con su único anfitrión. La modalidad decide
// si ese anfitrión participa como jugador o solo dirige.
func NuevaSala(cfg Configuracion) (Estado, *ErrorDominio) {
	if cfg.Modalidad != ModalidadAnfitrionJugador && cfg.Modalidad != ModalidadAnfitrionDirector {
		return Estado{}, nuevoError(CodigoEntradaInvalida)
	}
	if !temporizadorValido(cfg.TemporizadorS) {
		return Estado{}, nuevoError(CodigoEntradaInvalida)
	}

	nombreAnfitrion := ""
	if cfg.Modalidad == ModalidadAnfitrionJugador {
		if cfg.Anfitrion == nil {
			return Estado{}, nuevoError(CodigoEntradaInvalida)
		}
		nombre, okNombre := normalizarNombre(cfg.Anfitrion.Nombre)
		if !okNombre || !avatarValido(cfg.Anfitrion.Avatar) {
			return Estado{}, nuevoError(CodigoEntradaInvalida)
		}
		nombreAnfitrion = nombre
	} else if cfg.Anfitrion != nil {
		return Estado{}, nuevoError(CodigoEntradaInvalida)
	}

	base, err := construirPreguntasBase(cfg)
	if err != nil {
		return Estado{}, err
	}

	e := Estado{
		PIN:           cfg.PIN,
		Modalidad:     cfg.Modalidad,
		TemporizadorS: copiarTemporizador(cfg.TemporizadorS),
		Fase:          FaseLobby,
		Revision:      1,
		colaBase:      base,
	}
	e.secuenciaSesion = 1
	e.AnfitrionSesionID = idSesion(e.secuenciaSesion)

	switch cfg.Modalidad {
	case ModalidadAnfitrionJugador:
		e.secuenciaJugador = 1
		jugador := Jugador{
			ID:        idJugador(e.secuenciaJugador),
			SesionID:  e.AnfitrionSesionID,
			Nombre:    nombreAnfitrion,
			Avatar:    cfg.Anfitrion.Avatar,
			Conectado: true,
		}
		e.Sesiones = append(e.Sesiones, Sesion{
			ID:            e.AnfitrionSesionID,
			Rol:           RolAnfitrionJugador,
			Participacion: ParticipacionJugador,
			JugadorID:     jugador.ID,
			Conectada:     true,
		})
		e.Jugadores = append(e.Jugadores, jugador)
	case ModalidadAnfitrionDirector:
		e.Sesiones = append(e.Sesiones, Sesion{
			ID:            e.AnfitrionSesionID,
			Rol:           RolAnfitrionDirector,
			Participacion: ParticipacionNinguna,
			Conectada:     true,
		})
	}
	return e, nil
}

func construirPreguntasBase(cfg Configuracion) ([]string, *ErrorDominio) {
	propias, hayPropias, err := resolverListaPropia(cfg)
	if err != nil {
		return nil, err
	}
	switch cfg.Fuente {
	case "":
		if hayPropias {
			return propias, nil
		}
		return nil, nil
	case FuenteCatalogo:
		if hayPropias {
			return nil, nuevoError(CodigoEntradaInvalida)
		}
		return catalogoBarajado(cfg.Aleatorio), nil
	case FuentePropias:
		if !hayPropias {
			return nil, nuevoError(CodigoEntradaInvalida)
		}
		return propias, nil
	case FuenteMezcla:
		if !hayPropias {
			return nil, nuevoError(CodigoEntradaInvalida)
		}
		base := make([]string, 0, len(propias)+len(catalogoBase))
		base = append(base, propias...)
		base = append(base, catalogoBarajado(cfg.Aleatorio)...)
		return base, nil
	default:
		return nil, nuevoError(CodigoEntradaInvalida)
	}
}

func resolverListaPropia(cfg Configuracion) ([]string, bool, *ErrorDominio) {
	haySlice := len(cfg.Preguntas) > 0
	hayTexto := strings.TrimSpace(cfg.PreguntasPropias) != ""
	if haySlice && hayTexto {
		return nil, false, nuevoError(CodigoEntradaInvalida)
	}
	if haySlice {
		resultado := make([]string, 0, len(cfg.Preguntas))
		for _, pregunta := range cfg.Preguntas {
			normalizada, ok := normalizarPregunta(pregunta)
			if !ok {
				return nil, false, nuevoError(CodigoEntradaInvalida)
			}
			resultado = append(resultado, normalizada)
		}
		return resultado, true, nil
	}
	if !hayTexto {
		return nil, false, nil
	}
	texto := strings.ReplaceAll(cfg.PreguntasPropias, "\r\n", "\n")
	texto = strings.ReplaceAll(texto, "\r", "\n")
	resultado := make([]string, 0)
	for _, linea := range strings.Split(texto, "\n") {
		if strings.TrimSpace(linea) == "" {
			continue
		}
		normalizada, ok := normalizarPregunta(linea)
		if !ok {
			return nil, false, nuevoError(CodigoEntradaInvalida)
		}
		resultado = append(resultado, normalizada)
	}
	if len(resultado) == 0 {
		return nil, false, nil
	}
	return resultado, true, nil
}

func catalogoBarajado(aleatorio GeneradorAleatorio) []string {
	if aleatorio == nil {
		aleatorio = aleatorioGlobal{}
	}
	preguntas := Catalogo()
	for i := len(preguntas) - 1; i > 0; i-- {
		j := aleatorio.Intn(i + 1)
		if j < 0 || j > i {
			panic(fmt.Sprintf("dominio: índice aleatorio fuera de rango: %d (n=%d)", j, i+1))
		}
		preguntas[i], preguntas[j] = preguntas[j], preguntas[i]
	}
	return preguntas
}

// Aplicar valida y aplica un comando autenticado. Orden de validación:
// forma, sesión/permiso, fase/final, ronda y condiciones de dominio.
func (e Estado) Aplicar(c Comando) Transicion {
	if !comandoConocido(c.Nombre) {
		return rechazar(e, CodigoFormatoInvalido)
	}
	sesion, existe := e.buscarSesion(c.SesionID)
	if !existe {
		return rechazar(e, CodigoPermisoDenegado)
	}
	if c.Nombre == ComandoAportarPregunta {
		if !rolPuedeAportar(sesion.Rol) {
			return rechazar(e, CodigoPermisoDenegado)
		}
		if e.Fase == FaseFinalizado {
			return rechazar(e, CodigoPartidaFinalizada)
		}
		if c.RondaID != "" {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.aportarPregunta(c.Texto)
	}
	if !sesion.EsAnfitrion() {
		return rechazar(e, CodigoPermisoDenegado)
	}
	if e.Fase == FaseFinalizado {
		return rechazar(e, CodigoPartidaFinalizada)
	}

	switch c.Nombre {
	case ComandoIniciarPartida:
		if e.Fase != FaseLobby {
			return rechazar(e, CodigoFaseInvalida)
		}
		if c.RondaID != "" {
			return rechazar(e, CodigoRondaInvalida)
		}
		if e.CantidadJugadoresActivos() < MinJugadores {
			return rechazar(e, CodigoMinimoJugadores)
		}
		if !e.HayPreguntaPendiente() {
			return rechazar(e, CodigoSinPreguntaPendiente)
		}
		n := e.clonar()
		n.Revision++
		n.abrirSiguienteRonda()
		return aceptar(n, Evento{
			Tipo: EventoPartidaIniciada, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		}, Evento{
			Tipo: EventoRondaAbierta, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		})

	case ComandoSaltarPregunta:
		if e.Fase != FaseTurnoAbierto {
			return rechazar(e, CodigoFaseInvalida)
		}
		if e.Ronda == nil || c.RondaID == "" || c.RondaID != e.Ronda.ID {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.saltarPregunta()

	case ComandoCerrarRonda:
		if e.Fase != FaseTurnoAbierto {
			return rechazar(e, CodigoFaseInvalida)
		}
		if e.Ronda == nil || c.RondaID == "" || c.RondaID != e.Ronda.ID {
			return rechazar(e, CodigoRondaInvalida)
		}
		if e.TemporizadorS != nil {
			return rechazar(e, CodigoFaseInvalida)
		}
		return e.cerrarRonda()

	case ComandoSiguiente:
		if e.Fase != FaseResultado && e.Fase != FaseEsperaPregunta {
			return rechazar(e, CodigoFaseInvalida)
		}
		if c.RondaID != "" {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.siguiente()

	case ComandoFinalizar:
		if e.Fase != FaseTurnoAbierto && e.Fase != FaseResultado && e.Fase != FaseEsperaPregunta {
			return rechazar(e, CodigoFaseInvalida)
		}
		if c.RondaID != "" {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.finalizar()
	}
	return rechazar(e, CodigoFormatoInvalido)
}

// AltaJugador valida y añade un jugador invitado. Durante turno_abierto o
// espera no altera la ronda en curso; su primera ronda elegible será la
// siguiente. En finalizado se rechaza.
func (e Estado) AltaJugador(s SolicitudAltaJugador) Transicion {
	nombre, okNombre := normalizarNombre(s.Nombre)
	if !okNombre || !avatarValido(s.Avatar) {
		return rechazar(e, CodigoEntradaInvalida)
	}
	if e.Fase == FaseFinalizado {
		return rechazar(e, CodigoPartidaFinalizada)
	}
	if len(e.Jugadores) >= MaxJugadores {
		return rechazar(e, CodigoSalaLlena)
	}
	clave := claveNombre(nombre)
	for _, j := range e.Jugadores {
		if claveNombre(j.Nombre) == clave {
			return rechazar(e, CodigoNombreDuplicado)
		}
	}

	n := e.clonar()
	n.Revision++
	n.secuenciaSesion++
	sesionID := idSesion(n.secuenciaSesion)
	n.secuenciaJugador++
	jugadorID := idJugador(n.secuenciaJugador)
	n.Sesiones = append(n.Sesiones, Sesion{
		ID:            sesionID,
		Rol:           RolJugador,
		Participacion: ParticipacionJugador,
		JugadorID:     jugadorID,
		Conectada:     true,
	})
	n.Jugadores = append(n.Jugadores, Jugador{
		ID:        jugadorID,
		SesionID:  sesionID,
		Nombre:    nombre,
		Avatar:    s.Avatar,
		Conectado: true,
	})
	return aceptar(n, Evento{
		Tipo: EventoJugadorEntrado, Revision: n.Revision, Fase: n.Fase,
	})
}

// AltaObservador añade una sesión de solo lectura, sin identidad de jugador,
// sin plaza y sin papeleta. Se admite en cualquier fase activa y se rechaza en
// finalizado.
func (e Estado) AltaObservador() Transicion {
	if e.Fase == FaseFinalizado {
		return rechazar(e, CodigoPartidaFinalizada)
	}
	n := e.clonar()
	n.Revision++
	n.secuenciaSesion++
	sesionID := idSesion(n.secuenciaSesion)
	n.Sesiones = append(n.Sesiones, Sesion{
		ID:            sesionID,
		Rol:           RolObservador,
		Participacion: ParticipacionNinguna,
		Conectada:     true,
	})
	return aceptar(n, Evento{
		Tipo: EventoObservadorEntrado, Revision: n.Revision, Fase: n.Fase,
	})
}

// DesconectarSesion marca la sesión y su jugador (si lo hay) como
// desconectados. No borra al jugador ni sus aciertos. En finalizado la sala es
// de solo lectura y la operación se rechaza.
func (e Estado) DesconectarSesion(sesionID string) Transicion {
	if e.Fase == FaseFinalizado {
		return rechazar(e, CodigoPartidaFinalizada)
	}
	indice := -1
	for i, s := range e.Sesiones {
		if s.ID == sesionID {
			indice = i
			break
		}
	}
	if indice == -1 || !e.Sesiones[indice].Conectada {
		return rechazar(e, CodigoEntradaInvalida)
	}

	n := e.clonar()
	n.Revision++
	n.Sesiones[indice].Conectada = false
	jugadorID := n.Sesiones[indice].JugadorID
	if jugadorID != "" {
		for i := range n.Jugadores {
			if n.Jugadores[i].ID == jugadorID {
				n.Jugadores[i].Conectado = false
				break
			}
		}
	}
	return aceptar(n, Evento{
		Tipo: EventoSesionDesconectada, Revision: n.Revision, Fase: n.Fase,
	})
}

// BuscarJugador devuelve el jugador con ese ID y si existe.
func (e Estado) BuscarJugador(jugadorID string) (Jugador, bool) {
	for _, j := range e.Jugadores {
		if j.ID == jugadorID {
			return j, true
		}
	}
	return Jugador{}, false
}

// BuscarSesion devuelve la sesión con ese ID y si existe.
func (e Estado) BuscarSesion(sesionID string) (Sesion, bool) {
	return e.buscarSesion(sesionID)
}

// CantidadJugadoresActivos cuenta los jugadores conectados, incluido el
// anfitrión jugador y excluyendo director y observadores.
func (e Estado) CantidadJugadoresActivos() int {
	total := 0
	for _, j := range e.Jugadores {
		if j.Conectado {
			total++
		}
	}
	return total
}

// HayPreguntaPendiente indica si la cola privada tiene alguna pregunta sin
// consumir. No revela su texto, su autor ni cuántas quedan.
func (e Estado) HayPreguntaPendiente() bool {
	return len(e.colaPreferente) > 0 || len(e.colaBase) > 0
}

func (e Estado) aportarPregunta(texto string) Transicion {
	normalizada, ok := normalizarPregunta(texto)
	if !ok {
		return rechazar(e, CodigoPreguntaInvalida)
	}
	n := e.clonar()
	n.Revision++
	n.colaPreferente = append(n.colaPreferente, normalizada)
	return aceptar(n, Evento{
		Tipo: EventoPreguntaAportada, Revision: n.Revision, Fase: n.Fase,
	})
}

func (n *Estado) consumirSiguientePregunta() (string, bool) {
	if len(n.colaPreferente) > 0 {
		pregunta := n.colaPreferente[0]
		n.colaPreferente = append([]string(nil), n.colaPreferente[1:]...)
		return pregunta, true
	}
	if len(n.colaBase) > 0 {
		pregunta := n.colaBase[0]
		n.colaBase = append([]string(nil), n.colaBase[1:]...)
		return pregunta, true
	}
	return "", false
}

func (e Estado) buscarSesion(sesionID string) (Sesion, bool) {
	for _, s := range e.Sesiones {
		if s.ID == sesionID {
			return s, true
		}
	}
	return Sesion{}, false
}

func (e Estado) saltarPregunta() Transicion {
	n := e.clonar()
	n.Revision++
	rondaID := n.Ronda.ID
	n.Ronda = nil
	n.Resultado = nil
	eventos := []Evento{{
		Tipo: EventoRondaSaltada, Revision: n.Revision, Fase: n.Fase, RondaID: rondaID,
	}}
	if n.HayPreguntaPendiente() && n.CantidadJugadoresActivos() >= MinJugadores {
		n.abrirSiguienteRonda()
		eventos = append(eventos, Evento{
			Tipo: EventoRondaAbierta, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		})
	} else {
		n.Fase = FaseEsperaPregunta
		eventos = append(eventos, Evento{
			Tipo: EventoEsperaPregunta, Revision: n.Revision, Fase: n.Fase,
		})
	}
	return aceptar(n, eventos...)
}

func (e Estado) cerrarRonda() Transicion {
	n := e.clonar()
	n.Revision++
	ronda := n.Ronda
	n.Resultado = &Resultado{
		Pregunta: ronda.Pregunta,
		Podio:    make([]EntradaPodio, 0),
	}
	n.Ronda = nil
	n.Fase = FaseResultado
	return aceptar(n, Evento{
		Tipo: EventoRondaCerrada, Revision: n.Revision, Fase: n.Fase, RondaID: ronda.ID,
	})
}

func (e Estado) siguiente() Transicion {
	if e.Fase == FaseResultado && !e.HayPreguntaPendiente() {
		n := e.clonar()
		n.Revision++
		n.Resultado = nil
		n.Fase = FaseEsperaPregunta
		return aceptar(n, Evento{
			Tipo: EventoEsperaPregunta, Revision: n.Revision, Fase: n.Fase,
		})
	}
	if !e.HayPreguntaPendiente() {
		return rechazar(e, CodigoSinPreguntaPendiente)
	}
	if e.CantidadJugadoresActivos() < MinJugadores {
		return rechazar(e, CodigoMinimoJugadores)
	}
	n := e.clonar()
	n.Revision++
	n.Resultado = nil
	n.abrirSiguienteRonda()
	return aceptar(n, Evento{
		Tipo: EventoRondaAbierta, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
	})
}

func (e Estado) finalizar() Transicion {
	n := e.clonar()
	n.Revision++
	n.Ronda = nil
	n.Resultado = nil
	n.colaPreferente = nil
	n.colaBase = nil
	n.Fase = FaseFinalizado
	n.Clasificacion = n.calcularClasificacion()
	return aceptar(n, Evento{
		Tipo: EventoPartidaFinalizada, Revision: n.Revision, Fase: n.Fase,
	})
}

func (n *Estado) abrirSiguienteRonda() {
	pregunta, ok := n.consumirSiguientePregunta()
	if !ok {
		panic("dominio: no se puede abrir ronda sin pregunta pendiente")
	}
	n.secuenciaRonda++
	rondaID := idRonda(n.secuenciaRonda)
	votantes := make([]string, 0, len(n.Jugadores))
	candidatos := make([]string, 0, len(n.Jugadores))
	for _, j := range n.Jugadores {
		if j.Conectado {
			votantes = append(votantes, j.ID)
			candidatos = append(candidatos, j.ID)
		}
	}
	n.Ronda = &Ronda{
		ID:         rondaID,
		Numero:     n.secuenciaRonda,
		Pregunta:   pregunta,
		Votantes:   votantes,
		Candidatos: candidatos,
	}
	n.Resultado = nil
	n.Fase = FaseTurnoAbierto
}

func (n Estado) calcularClasificacion() []EntradaClasificacion {
	orden := make([]Jugador, len(n.Jugadores))
	copy(orden, n.Jugadores)
	sort.SliceStable(orden, func(i, j int) bool {
		return orden[i].Aciertos > orden[j].Aciertos
	})
	clasificacion := make([]EntradaClasificacion, 0, len(orden))
	posicion := 0
	for i, j := range orden {
		if i == 0 || orden[i-1].Aciertos != j.Aciertos {
			posicion = i + 1
		}
		clasificacion = append(clasificacion, EntradaClasificacion{
			Posicion:  posicion,
			JugadorID: j.ID,
			Nombre:    j.Nombre,
			Avatar:    j.Avatar,
			Aciertos:  j.Aciertos,
		})
	}
	return clasificacion
}

func (e Estado) clonar() Estado {
	n := e
	n.TemporizadorS = copiarTemporizador(e.TemporizadorS)
	n.Sesiones = append([]Sesion(nil), e.Sesiones...)
	n.Jugadores = append([]Jugador(nil), e.Jugadores...)
	if e.Ronda != nil {
		ronda := *e.Ronda
		ronda.Votantes = append([]string(nil), e.Ronda.Votantes...)
		ronda.Candidatos = append([]string(nil), e.Ronda.Candidatos...)
		n.Ronda = &ronda
	}
	if e.Resultado != nil {
		resultado := *e.Resultado
		resultado.Podio = append([]EntradaPodio(nil), e.Resultado.Podio...)
		n.Resultado = &resultado
	}
	n.Clasificacion = append([]EntradaClasificacion(nil), e.Clasificacion...)
	n.colaPreferente = append([]string(nil), e.colaPreferente...)
	n.colaBase = append([]string(nil), e.colaBase...)
	return n
}

func aceptar(e Estado, eventos ...Evento) Transicion {
	return Transicion{Estado: e, Aceptada: true, Eventos: eventos}
}

func rechazar(e Estado, codigo CodigoError) Transicion {
	return Transicion{Estado: e, Error: nuevoError(codigo)}
}

func comandoConocido(nombre NombreComando) bool {
	switch nombre {
	case ComandoIniciarPartida, ComandoAportarPregunta, ComandoSaltarPregunta,
		ComandoCerrarRonda, ComandoSiguiente, ComandoFinalizar:
		return true
	default:
		return false
	}
}

func rolPuedeAportar(rol Rol) bool {
	switch rol {
	case RolAnfitrionJugador, RolAnfitrionDirector, RolJugador:
		return true
	default:
		return false
	}
}

func temporizadorValido(t *int) bool {
	if t == nil {
		return true
	}
	switch *t {
	case 15, 30, 45, 60:
		return true
	default:
		return false
	}
}

func copiarTemporizador(t *int) *int {
	if t == nil {
		return nil
	}
	valor := *t
	return &valor
}

func normalizarNombre(entrada string) (string, bool) {
	for _, r := range entrada {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	normalizado := strings.Join(strings.Fields(entrada), " ")
	if normalizado == "" {
		return "", false
	}
	longitud := utf8.RuneCountInString(normalizado)
	if longitud < MinNombre || longitud > MaxNombre {
		return "", false
	}
	return normalizado, true
}

func claveNombre(nombre string) string {
	return strings.ToLower(nombre)
}

func normalizarPregunta(entrada string) (string, bool) {
	for _, r := range entrada {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	normalizada := strings.Join(strings.Fields(entrada), " ")
	if normalizada == "" {
		return "", false
	}
	longitud := utf8.RuneCountInString(normalizada)
	if longitud < MinPregunta || longitud > MaxPregunta {
		return "", false
	}
	return normalizada, true
}

func avatarValido(avatar string) bool {
	if len(avatar) < 1 || len(avatar) > 32 {
		return false
	}
	for i := 0; i < len(avatar); i++ {
		c := avatar[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func contieneID(ids []string, buscado string) bool {
	for _, id := range ids {
		if id == buscado {
			return true
		}
	}
	return false
}

func idSesion(n int) string  { return fmt.Sprintf("s-%d", n) }
func idJugador(n int) string { return fmt.Sprintf("j-%d", n) }
func idRonda(n int) string   { return fmt.Sprintf("r-%d", n) }
