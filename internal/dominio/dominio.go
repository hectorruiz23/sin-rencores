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
	"time"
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
	// TemporizadorPorDefectoS es el valor por defecto del protocolo cuando la
	// creación de sala omite temporizador_s. En Configuracion, TemporizadorS nil
	// representa la ronda ilimitada explícita.
	TemporizadorPorDefectoS = 30

	// EgoMinimo y EgoMaximo acotan el ego interno de cada jugador. El ego no
	// se proyecta ni se muestra en ninguna superficie.
	EgoMinimo = 0
	EgoMaximo = 100

	// Efectos internos del ego según el consenso de los votos válidos. Son una
	// propuesta ajustable documentada en GAME_RULES.
	EgoEfectoMinimo  = 10 // apoyo inferior al 50 % o un único voto
	EgoEfectoMayoria = 15 // apoyo desde el 50 %
	EgoEfectoAmplio  = 20 // apoyo desde el 75 %
	EgoEfectoUnanime = 30 // unanimidad con dos votos o más
)

// Tono es el tono interno opcional de una pregunta. Las preguntas sin tono,
// incluidas las aportadas por usuarios, se tratan como neutras. El
// tono nunca se muestra ni se expone en snapshots o logs.
type Tono string

const (
	// TonoNeutra no altera el ego.
	TonoNeutra Tono = "neutra"
	// TonoPulla daña el ego de los líderes de la ronda.
	TonoPulla Tono = "pulla"
	// TonoCarino cura el ego de los líderes de la ronda.
	TonoCarino Tono = "carino"
)

// Aspecto es el estado visual público del personaje derivado del ego interno.
// Solo viaja esta etiqueta cerrada; el ego numérico nunca se proyecta.
type Aspecto string

const (
	// AspectoFeliz corresponde a un ego alto (90–100).
	AspectoFeliz Aspecto = "feliz"
	// AspectoTirita corresponde a un ego levemente dañado (70–89).
	AspectoTirita Aspecto = "tirita"
	// AspectoOjoMorado corresponde a un ego medio (50–69).
	AspectoOjoMorado Aspecto = "ojo_morado"
	// AspectoVendas corresponde a un ego bajo (30–49).
	AspectoVendas Aspecto = "vendas"
	// AspectoAlma corresponde a un ego muy bajo (0–29).
	AspectoAlma Aspecto = "alma"
)

// Reaccion es la reacción visible de la ronda al revelar el podio. El servidor
// la decide a partir del tono interno y los votos válidos; solo se proyecta en
// la fase resultado y nunca antes.
type Reaccion string

const (
	// ReaccionNinguna cubre preguntas neutras y rondas sin votos válidos.
	ReaccionNinguna Reaccion = "ninguna"
	// ReaccionPalazo indica que los líderes reciben el golpe de una pulla.
	ReaccionPalazo Reaccion = "palazo"
	// ReaccionCuracion indica que los líderes reciben el cariño de la pregunta.
	ReaccionCuracion Reaccion = "curacion"
)

// aspectoDesdeEgo traduce el ego interno a su único estado visual público.
func aspectoDesdeEgo(ego int) Aspecto {
	switch {
	case ego >= 90:
		return AspectoFeliz
	case ego >= 70:
		return AspectoTirita
	case ego >= 50:
		return AspectoOjoMorado
	case ego >= 30:
		return AspectoVendas
	default:
		return AspectoAlma
	}
}

// PreguntaConTono declara una pregunta base con su tono interno opcional.
type PreguntaConTono struct {
	Texto string `json:"texto"`
	Tono  Tono   `json:"tono"`
}

//go:embed catalogo_preguntas.json
var catalogoPreguntasJSON []byte

var catalogoBase = cargarCatalogoEmbebido()

type archivoCatalogo struct {
	Version   int               `json:"version"`
	Preguntas []PreguntaConTono `json:"preguntas"`
}

func cargarCatalogoEmbebido() []preguntaBase {
	dec := json.NewDecoder(bytes.NewReader(catalogoPreguntasJSON))
	dec.DisallowUnknownFields()
	var archivo archivoCatalogo
	if err := dec.Decode(&archivo); err != nil {
		panic(fmt.Sprintf("dominio: catálogo embebido inválido: %v", err))
	}
	if archivo.Version != 2 {
		panic(fmt.Sprintf("dominio: versión de catálogo embebido no soportada: %d", archivo.Version))
	}
	if len(archivo.Preguntas) < 12 {
		panic("dominio: el catálogo embebido necesita al menos 12 preguntas")
	}
	vistas := make(map[string]bool, len(archivo.Preguntas))
	base := make([]preguntaBase, 0, len(archivo.Preguntas))
	for i, entrada := range archivo.Preguntas {
		tono, valido := normalizarTono(entrada.Tono)
		if !valido {
			panic(fmt.Sprintf("dominio: tono inválido en pregunta de catálogo %d", i+1))
		}
		pregunta := entrada.Texto
		normalizada, ok := normalizarPregunta(pregunta)
		if !ok || normalizada != pregunta {
			panic(fmt.Sprintf("dominio: pregunta de catálogo inválida o sin normalizar: %q", pregunta))
		}
		clave := strings.ToLower(normalizada)
		if vistas[clave] {
			panic(fmt.Sprintf("dominio: pregunta de catálogo duplicada: %q", pregunta))
		}
		vistas[clave] = true
		base = append(base, preguntaBase{texto: pregunta, tono: tono})
	}
	return base
}

// Catalogo devuelve una copia del catálogo base embebido en su orden original.
func Catalogo() []string {
	textos := make([]string, len(catalogoBase))
	for i, pregunta := range catalogoBase {
		textos[i] = pregunta.texto
	}
	return textos
}

// TemporizadorPorDefecto devuelve una copia del temporizador que aplica la
// creación de salas cuando el cliente omite temporizador_s.
func TemporizadorPorDefecto() *int {
	valor := TemporizadorPorDefectoS
	return &valor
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
	ComandoVotar           NombreComando = "votar"
	ComandoCambiarVoto     NombreComando = "cambiar_voto"
	ComandoPausar          NombreComando = "pausar"
	ComandoReanudar        NombreComando = "reanudar"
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
	CodigoDemasiadasPeticiones  CodigoError = "demasiadas_peticiones"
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
	CodigoTurnoEnPausa:          "No se puede votar mientras la partida está en pausa.",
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
	CodigoDemasiadasPeticiones:  "Demasiadas peticiones. Inténtalo de nuevo dentro de un momento.",
}

var erroresReintentables = map[CodigoError]bool{
	CodigoSalaLlena:            true,
	CodigoTurnoEnPausa:         true,
	CodigoMinimoJugadores:      true,
	CodigoSinPreguntaPendiente: true,
	CodigoDemasiadasPeticiones: true,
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

// ErrorDeCodigo construye un rechazo estable para un código del protocolo con
// su mensaje en español y su marca de reintentabilidad.
func ErrorDeCodigo(codigo CodigoError) *ErrorDominio {
	return nuevoError(codigo)
}

// Perfil es la identidad temporal de un jugador dentro de la sala.
type Perfil struct {
	Nombre string
	Avatar string
}

// Configuracion describe la creación de una sala. TemporizadorS nil significa
// ronda ilimitada; los valores admitidos son 15, 30, 45 y 60 segundos. La capa
// de creación aplica TemporizadorPorDefectoS cuando el cliente omite el campo.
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
	// PreguntasConTono es una alternativa explícita a Preguntas y
	// PreguntasPropias para declarar preguntas base con tono interno opcional.
	// Está pensada para pruebas y demos locales; el transporte de producción
	// no la rellena (solo el binario de escenario con -tags escenario usa su
	// fixture) y los aportes de usuarios siempre son neutros.
	PreguntasConTono []PreguntaConTono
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

	// ego es el ego interno del jugador (0–100). Empieza al máximo, cambia
	// solo al cerrar una ronda y nunca se serializa ni se proyecta.
	ego int
}

// Ronda congela al abrirse los votantes y candidatos conectados en ese instante.
type Ronda struct {
	ID         string
	Numero     int
	Pregunta   string
	Votantes   []string
	Candidatos []string
	// votos guarda el último voto válido por jugador (votante -> candidato).
	// Es estado interno: no se serializa ni se proyecta.
	votos map[string]string
	// tono es el tono interno de la pregunta activa. No se proyecta.
	tono Tono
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

// Resultado es la salida de una ronda cerrada. El podio y los aciertos se
// calculan una sola vez al cerrar; los votos finales se conservan en un mapa
// privado solo para verificar el cálculo, nunca se serializan ni se proyectan.
type Resultado struct {
	Pregunta string
	Podio    []EntradaPodio
	votos    map[string]string
	// rondaID, tono, efecto, reaccion y afectados guardan la resolución
	// interna del ego al cerrar la ronda. rondaID permite deduplicar la
	// reacción; reaccion es la única etiqueta visible de esa resolución.
	rondaID   string
	tono      Tono
	efecto    int
	reaccion  Reaccion
	afectados []string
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
	EventoSesionReconectada  = "sesion_reconectada"
	EventoPartidaIniciada    = "partida_iniciada"
	EventoPreguntaAportada   = "pregunta_aportada"
	EventoVotoEmitido        = "voto_emitido"
	EventoVotoCambiado       = "voto_cambiado"
	EventoTurnoPausado       = "turno_pausado"
	EventoTurnoReanudado     = "turno_reanudado"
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

	// Reloj del servidor: VenceEn es el vencimiento absoluto de la ronda
	// temporizada abierta; RestanteMS congela el restante en pausa y PausaDesde
	// guarda el instante de la pausa. Son internos y no se serializan.
	VenceEn    time.Time `json:"-"`
	RestanteMS int64     `json:"-"`
	PausaDesde time.Time `json:"-"`

	// La cola pendiente es privada y nunca guarda autor. La preferente mezcla
	// aportes del anfitrión y de invitados en orden FIFO; la base conserva el
	// orden resultante del catálogo o la lista propia. Los tonos van alineados
	// con cada carril; los aportes siempre son neutros.
	colaPreferente   []string
	colaBase         []string
	tonosPreferente  []Tono
	tonosBase        []Tono
	secuenciaSesion  int
	secuenciaJugador int
	secuenciaRonda   int
}

// Comando es una orden ya autenticada. RondaID vacío equivale a null: se exige
// vacío en los comandos sin alcance de ronda y coincidente con la ronda activa
// en los que sí lo tienen. Texto solo se usa en aportar_pregunta.
type Comando struct {
	Nombre      NombreComando
	SesionID    string
	RondaID     string
	Texto       string
	CandidatoID string
	// Ahora es la hora del servidor para comandos con plazo. AplicarEn también
	// puede recibirla explícitamente y tiene prioridad si no es cero.
	Ahora time.Time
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
	// SinCambio marca un no-op aceptado, como cambiar_voto al mismo candidato:
	// no incrementa revisión ni emite eventos.
	SinCambio bool
	// Ignorada marca un aviso obsoleto descartado sin alterar el estado.
	Ignorada bool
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
	textosBase := make([]string, 0, len(base))
	tonosBase := make([]Tono, 0, len(base))
	for _, pregunta := range base {
		textosBase = append(textosBase, pregunta.texto)
		tonosBase = append(tonosBase, pregunta.tono)
	}

	e := Estado{
		PIN:           cfg.PIN,
		Modalidad:     cfg.Modalidad,
		TemporizadorS: copiarTemporizador(cfg.TemporizadorS),
		Fase:          FaseLobby,
		Revision:      1,
		colaBase:      textosBase,
		tonosBase:     tonosBase,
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
			ego:       EgoMaximo,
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

type preguntaBase struct {
	texto string
	tono  Tono
}

func construirPreguntasBase(cfg Configuracion) ([]preguntaBase, *ErrorDominio) {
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
		base := make([]preguntaBase, 0, len(propias)+len(catalogoBase))
		base = append(base, propias...)
		base = append(base, catalogoBarajado(cfg.Aleatorio)...)
		return base, nil
	default:
		return nil, nuevoError(CodigoEntradaInvalida)
	}
}

func resolverListaPropia(cfg Configuracion) ([]preguntaBase, bool, *ErrorDominio) {
	haySlice := len(cfg.Preguntas) > 0
	hayTexto := strings.TrimSpace(cfg.PreguntasPropias) != ""
	hayConTono := len(cfg.PreguntasConTono) > 0
	fuentes := 0
	if haySlice {
		fuentes++
	}
	if hayTexto {
		fuentes++
	}
	if hayConTono {
		fuentes++
	}
	if fuentes > 1 {
		return nil, false, nuevoError(CodigoEntradaInvalida)
	}
	if hayConTono {
		resultado := make([]preguntaBase, 0, len(cfg.PreguntasConTono))
		for _, pregunta := range cfg.PreguntasConTono {
			normalizada, ok := normalizarPregunta(pregunta.Texto)
			if !ok {
				return nil, false, nuevoError(CodigoEntradaInvalida)
			}
			tono, okTono := normalizarTono(pregunta.Tono)
			if !okTono {
				return nil, false, nuevoError(CodigoEntradaInvalida)
			}
			resultado = append(resultado, preguntaBase{texto: normalizada, tono: tono})
		}
		return resultado, true, nil
	}
	if haySlice {
		resultado := make([]preguntaBase, 0, len(cfg.Preguntas))
		for _, pregunta := range cfg.Preguntas {
			normalizada, ok := normalizarPregunta(pregunta)
			if !ok {
				return nil, false, nuevoError(CodigoEntradaInvalida)
			}
			resultado = append(resultado, preguntaBase{texto: normalizada, tono: TonoNeutra})
		}
		return resultado, true, nil
	}
	if !hayTexto {
		return nil, false, nil
	}
	texto := strings.ReplaceAll(cfg.PreguntasPropias, "\r\n", "\n")
	texto = strings.ReplaceAll(texto, "\r", "\n")
	resultado := make([]preguntaBase, 0)
	for _, linea := range strings.Split(texto, "\n") {
		if strings.TrimSpace(linea) == "" {
			continue
		}
		normalizada, ok := normalizarPregunta(linea)
		if !ok {
			return nil, false, nuevoError(CodigoEntradaInvalida)
		}
		resultado = append(resultado, preguntaBase{texto: normalizada, tono: TonoNeutra})
	}
	if len(resultado) == 0 {
		return nil, false, nil
	}
	return resultado, true, nil
}

func normalizarTono(tono Tono) (Tono, bool) {
	switch tono {
	case "", TonoNeutra:
		return TonoNeutra, true
	case TonoPulla, TonoCarino:
		return tono, true
	default:
		return "", false
	}
}

func catalogoBarajado(aleatorio GeneradorAleatorio) []preguntaBase {
	if aleatorio == nil {
		aleatorio = aleatorioGlobal{}
	}
	preguntas := append([]preguntaBase(nil), catalogoBase...)
	for i := len(preguntas) - 1; i > 0; i-- {
		j := aleatorio.Intn(i + 1)
		if j < 0 || j > i {
			panic(fmt.Sprintf("dominio: índice aleatorio fuera de rango: %d (n=%d)", j, i+1))
		}
		preguntas[i], preguntas[j] = preguntas[j], preguntas[i]
	}
	return preguntas
}

// Aplicar valida y aplica un comando autenticado usando la hora transportada
// en el propio comando, si la hay. Para comandos con plazo conviene usar
// AplicarEn con la hora del reloj inyectado. Orden de validación: forma,
// sesión/permiso, finalizado, plazo vencido, fase/pausa, ronda y condiciones de
// dominio.
func (e Estado) Aplicar(c Comando) Transicion {
	return e.AplicarEn(c.Ahora, c)
}

// AplicarEn valida y aplica un comando con la hora del servidor indicada. Si un
// comando llega en el instante del vencimiento o después de él en una ronda
// temporizada abierta, la ronda se cierra atómicamente una sola vez y el
// comando se rechaza con plazo_cumplido.
func (e Estado) AplicarEn(ahora time.Time, c Comando) Transicion {
	if ahora.IsZero() {
		ahora = c.Ahora
	}
	if !comandoConocido(c.Nombre) {
		return rechazar(e, CodigoFormatoInvalido)
	}
	sesion, existe := e.buscarSesion(c.SesionID)
	if !existe {
		return rechazar(e, CodigoPermisoDenegado)
	}
	if !permisoComando(sesion, c.Nombre) {
		return rechazar(e, CodigoPermisoDenegado)
	}
	if e.Fase == FaseFinalizado {
		return rechazar(e, CodigoPartidaFinalizada)
	}
	if e.plazoVencido(ahora) {
		return e.cerrarPorPlazoYRechazar()
	}

	switch c.Nombre {
	case ComandoAportarPregunta:
		if c.RondaID != "" {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.aportarPregunta(c.Texto)

	case ComandoVotar:
		return e.aplicarVoto(c, sesion, false)
	case ComandoCambiarVoto:
		return e.aplicarVoto(c, sesion, true)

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
		n.abrirSiguienteRonda(ahora)
		return aceptar(n, Evento{
			Tipo: EventoPartidaIniciada, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		}, Evento{
			Tipo: EventoRondaAbierta, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		})

	case ComandoSaltarPregunta:
		if e.Fase != FaseTurnoAbierto && e.Fase != FasePausa {
			return rechazar(e, CodigoFaseInvalida)
		}
		if e.Ronda == nil || c.RondaID == "" || c.RondaID != e.Ronda.ID {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.saltarPregunta(ahora)

	case ComandoPausar:
		if e.Fase != FaseTurnoAbierto {
			return rechazar(e, CodigoFaseInvalida)
		}
		if e.Ronda == nil || c.RondaID == "" || c.RondaID != e.Ronda.ID {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.pausar(ahora)

	case ComandoReanudar:
		if e.Fase != FasePausa {
			return rechazar(e, CodigoFaseInvalida)
		}
		if e.Ronda == nil || c.RondaID == "" || c.RondaID != e.Ronda.ID {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.reanudar(ahora)

	case ComandoCerrarRonda:
		if e.Fase == FasePausa {
			return rechazar(e, CodigoTurnoEnPausa)
		}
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
		return e.siguiente(ahora)

	case ComandoFinalizar:
		if e.Fase != FaseTurnoAbierto && e.Fase != FasePausa && e.Fase != FaseResultado && e.Fase != FaseEsperaPregunta {
			return rechazar(e, CodigoFaseInvalida)
		}
		if c.RondaID != "" {
			return rechazar(e, CodigoRondaInvalida)
		}
		return e.finalizar()
	}
	return rechazar(e, CodigoFormatoInvalido)
}

// CumplirPlazo procesa el aviso de plazo del reloj inyectado. Solo cierra la
// ronda si coincide con la ronda abierta temporizada y la hora del servidor ya
// alcanzó el vencimiento. Un aviso obsoleto (otra ronda, pausa, ronda ya
// cerrada o antes de tiempo) se descarta con Ignorada=true sin alterar estado
// ni revisión.
func (e Estado) CumplirPlazo(rondaID string, ahora time.Time) Transicion {
	if e.Fase != FaseTurnoAbierto || e.TemporizadorS == nil || e.Ronda == nil || rondaID == "" || e.Ronda.ID != rondaID {
		return Transicion{Estado: e, Ignorada: true}
	}
	if e.VenceEn.IsZero() || ahora.IsZero() || ahora.Before(e.VenceEn) {
		return Transicion{Estado: e, Ignorada: true}
	}
	return e.cerrarRonda()
}

func (e Estado) aplicarVoto(c Comando, sesion Sesion, esCambio bool) Transicion {
	if e.Fase == FasePausa {
		return rechazar(e, CodigoTurnoEnPausa)
	}
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil {
		return rechazar(e, CodigoFaseInvalida)
	}
	if c.RondaID == "" || c.RondaID != e.Ronda.ID {
		return rechazar(e, CodigoRondaInvalida)
	}
	jugadorID := sesion.JugadorID
	jugador, existe := e.BuscarJugador(jugadorID)
	if !existe || jugadorID == "" || !sesion.Conectada || !jugador.Conectado || !e.Ronda.IncluyeVotante(jugadorID) {
		return rechazar(e, CodigoJugadorNoElegible)
	}
	if c.CandidatoID == "" || !e.Ronda.IncluyeCandidato(c.CandidatoID) {
		return rechazar(e, CodigoCandidatoInvalido)
	}

	actual, yaVoto := e.Ronda.votos[jugadorID]
	if !esCambio {
		if yaVoto {
			return rechazar(e, CodigoYaVoto)
		}
		n := e.clonar()
		n.Revision++
		n.asegurarVotosRonda()
		n.Ronda.votos[jugadorID] = c.CandidatoID
		// El último voto y el resultado se publican en una única revisión.
		if len(n.Ronda.votos) == len(n.Ronda.Votantes) {
			return n.cerrarRondaEnRevisionActual()
		}
		return aceptar(n, Evento{
			Tipo: EventoVotoEmitido, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		})
	}
	if !yaVoto {
		return rechazar(e, CodigoNoHaVotado)
	}
	if actual == c.CandidatoID {
		return Transicion{Estado: e, Aceptada: true, SinCambio: true}
	}
	n := e.clonar()
	n.Revision++
	n.asegurarVotosRonda()
	n.Ronda.votos[jugadorID] = c.CandidatoID
	return aceptar(n, Evento{
		Tipo: EventoVotoCambiado, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
	})
}

func (e Estado) plazoVencido(ahora time.Time) bool {
	if e.Fase != FaseTurnoAbierto || e.TemporizadorS == nil || e.Ronda == nil {
		return false
	}
	if e.VenceEn.IsZero() || ahora.IsZero() {
		return false
	}
	return !ahora.Before(e.VenceEn)
}

func (e Estado) cerrarPorPlazoYRechazar() Transicion {
	tr := e.cerrarRonda()
	tr.Aceptada = false
	tr.Error = nuevoError(CodigoPlazoCumplido)
	return tr
}

// cerrarRondaActual puntúa, monta el podio y resuelve el ego oculto de la
// ronda abierta una sola vez. Cada votante cuyo último voto es para cualquier
// candidato del conjunto con más votos suma exactamente 1; recibir votos no
// puntúa por sí mismo. El podio público muestra como máximo 3 candidatos con
// algún voto, ordenados por votos reales descendentes y, en empate, por orden
// de entrada (ronda.Candidatos ya está congelado en orden de entrada). El
// porcentaje es suelo(votos*100/N + 0,5), calculado con enteros; con N=0 el
// podio queda vacío. El ego interno de todos los líderes (también los que no
// caben en el podio) se ajusta según el tono y el consenso de los votos
// válidos, sin afectar a los puntos ni a la clasificación.
func (n *Estado) cerrarRondaActual() string {
	ronda := n.Ronda
	conteos := make(map[string]int, len(ronda.Candidatos))
	totalVotos := 0
	maximo := 0
	for _, candidatoID := range ronda.votos {
		conteos[candidatoID]++
		totalVotos++
	}
	for _, votos := range conteos {
		if votos > maximo {
			maximo = votos
		}
	}

	podio := make([]EntradaPodio, 0)
	if totalVotos > 0 {
		for votanteID, candidatoID := range ronda.votos {
			if conteos[candidatoID] == maximo {
				n.sumarAcierto(votanteID)
			}
		}
		orden := append([]string(nil), ronda.Candidatos...)
		sort.SliceStable(orden, func(i, j int) bool {
			return conteos[orden[i]] > conteos[orden[j]]
		})
		for _, candidatoID := range orden {
			votos := conteos[candidatoID]
			if votos == 0 {
				continue
			}
			jugador, ok := n.BuscarJugador(candidatoID)
			if !ok {
				continue
			}
			podio = append(podio, EntradaPodio{
				JugadorID:  jugador.ID,
				Nombre:     jugador.Nombre,
				Avatar:     jugador.Avatar,
				Porcentaje: porcentajePodio(votos, totalVotos),
			})
			if len(podio) == 3 {
				break
			}
		}
	}

	tono := ronda.tono
	if tono == "" {
		tono = TonoNeutra
	}
	var lideres []string
	efecto := 0
	reaccion := ReaccionNinguna
	afectados := []string(nil)
	if totalVotos > 0 {
		for _, candidatoID := range ronda.Candidatos {
			if conteos[candidatoID] == maximo {
				lideres = append(lideres, candidatoID)
			}
		}
		if tono == TonoPulla || tono == TonoCarino {
			efecto = efectoEgoPorConsenso(maximo, totalVotos)
			n.aplicarEgo(lideres, tono, efecto)
			afectados = append([]string(nil), lideres...)
			if tono == TonoPulla {
				reaccion = ReaccionPalazo
			} else {
				reaccion = ReaccionCuracion
			}
		}
	}

	n.Resultado = &Resultado{
		Pregunta:  ronda.Pregunta,
		Podio:     podio,
		votos:     copiarVotos(ronda.votos),
		rondaID:   ronda.ID,
		tono:      tono,
		efecto:    efecto,
		reaccion:  reaccion,
		afectados: afectados,
	}
	n.Ronda = nil
	n.Fase = FaseResultado
	n.limpiarReloj()
	return ronda.ID
}

// efectoEgoPorConsenso propone la magnitud del efecto según el apoyo del
// conjunto líder en los votos válidos: máximo 30 con unanimidad de 2 o más
// votos, 20 desde el 75 %, 15 desde el 50 % y mínimo 10 por debajo del 50 % o
// cuando solo hay un voto válido. Las abstenciones no entran en el total.
func efectoEgoPorConsenso(votosLider, totalVotos int) int {
	if totalVotos <= 0 || votosLider <= 0 {
		return 0
	}
	if totalVotos == 1 {
		return EgoEfectoMinimo
	}
	if votosLider >= totalVotos {
		return EgoEfectoUnanime
	}
	if votosLider*2 < totalVotos {
		return EgoEfectoMinimo
	}
	if votosLider*4 < totalVotos*3 {
		return EgoEfectoMayoria
	}
	return EgoEfectoAmplio
}

func (n *Estado) aplicarEgo(lideres []string, tono Tono, efecto int) {
	for i := range n.Jugadores {
		if !contieneID(lideres, n.Jugadores[i].ID) {
			continue
		}
		switch tono {
		case TonoPulla:
			n.Jugadores[i].ego -= efecto
			if n.Jugadores[i].ego < EgoMinimo {
				n.Jugadores[i].ego = EgoMinimo
			}
		case TonoCarino:
			n.Jugadores[i].ego += efecto
			if n.Jugadores[i].ego > EgoMaximo {
				n.Jugadores[i].ego = EgoMaximo
			}
		}
	}
}

func (n *Estado) sumarAcierto(jugadorID string) {
	for i := range n.Jugadores {
		if n.Jugadores[i].ID == jugadorID {
			n.Jugadores[i].Aciertos++
			return
		}
	}
}

// porcentajePodio implementa suelo(votos*100/total + 0,5) con aritmética
// entera, es decir, redondeo al alza desde 0,5 sin redondeo bancario.
func porcentajePodio(votos, total int) int {
	if total <= 0 {
		return 0
	}
	return (votos*200 + total) / (2 * total)
}

func (e Estado) pausar(ahora time.Time) Transicion {
	n := e.clonar()
	n.Revision++
	n.pausarSinRevision(ahora)
	return aceptar(n, Evento{
		Tipo: EventoTurnoPausado, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
	})
}

// pausarSinRevision congela el tiempo restante en una copia del estado. El
// llamante decide si la pausa es una transición propia o parte de otra (por
// ejemplo, la caída del anfitrión durante la votación).
func (n *Estado) pausarSinRevision(ahora time.Time) {
	n.Fase = FasePausa
	n.PausaDesde = ahora
	if n.TemporizadorS != nil {
		restante := n.VenceEn.Sub(ahora)
		if restante < 0 {
			restante = 0
		}
		n.RestanteMS = restante.Milliseconds()
	} else {
		n.RestanteMS = 0
	}
	n.VenceEn = time.Time{}
}

func (e Estado) reanudar(ahora time.Time) Transicion {
	n := e.clonar()
	n.Revision++
	n.Fase = FaseTurnoAbierto
	n.PausaDesde = time.Time{}
	if e.TemporizadorS != nil {
		n.VenceEn = ahora.Add(time.Duration(e.RestanteMS) * time.Millisecond)
	} else {
		n.VenceEn = time.Time{}
	}
	n.RestanteMS = 0
	return aceptar(n, Evento{
		Tipo: EventoTurnoReanudado, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
	})
}

func (n *Estado) limpiarReloj() {
	n.VenceEn = time.Time{}
	n.RestanteMS = 0
	n.PausaDesde = time.Time{}
}

func (n *Estado) asegurarVotosRonda() {
	if n.Ronda.votos == nil {
		n.Ronda.votos = make(map[string]string)
	}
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
		ego:       EgoMaximo,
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
	return e.desconectarSesion(time.Time{}, sesionID)
}

// DesconectarSesionEn aplica la misma baja con la hora del servidor. Si quien
// cae es el anfitrión durante un turno abierto, la ronda se pausa en la misma
// transición con el tiempo restante congelado y exige reanudación manual.
func (e Estado) DesconectarSesionEn(ahora time.Time, sesionID string) Transicion {
	return e.desconectarSesion(ahora, sesionID)
}

func (e Estado) desconectarSesion(ahora time.Time, sesionID string) Transicion {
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
	eventos := []Evento{{
		Tipo: EventoSesionDesconectada, Revision: n.Revision, Fase: n.Fase,
	}}
	if !ahora.IsZero() && sesionID == n.AnfitrionSesionID && n.Fase == FaseTurnoAbierto && n.Ronda != nil {
		n.pausarSinRevision(ahora)
		eventos = append(eventos, Evento{
			Tipo: EventoTurnoPausado, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		})
	}
	return aceptar(n, eventos...)
}

// ReconectarSesion marca la sesión y su jugador como conectados de nuevo sin
// crear identidad, voto ni puntos nuevos. Si ya estaba conectada no modifica el
// estado ni la revisión (SinCambio) para que reanudar siga siendo idempotente.
// En finalizado la sesión es de solo lectura y no se altera el estado terminal.
func (e Estado) ReconectarSesion(sesionID string) Transicion {
	indice := -1
	for i, s := range e.Sesiones {
		if s.ID == sesionID {
			indice = i
			break
		}
	}
	if indice == -1 {
		return rechazar(e, CodigoPermisoDenegado)
	}
	if e.Sesiones[indice].Conectada || e.Fase == FaseFinalizado {
		return Transicion{Estado: e, Aceptada: true, SinCambio: true}
	}

	n := e.clonar()
	n.Revision++
	n.Sesiones[indice].Conectada = true
	jugadorID := n.Sesiones[indice].JugadorID
	if jugadorID != "" {
		for i := range n.Jugadores {
			if n.Jugadores[i].ID == jugadorID {
				n.Jugadores[i].Conectado = true
				break
			}
		}
	}
	return aceptar(n, Evento{
		Tipo: EventoSesionReconectada, Revision: n.Revision, Fase: n.Fase,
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
	n.tonosPreferente = append(n.tonosPreferente, TonoNeutra)
	return aceptar(n, Evento{
		Tipo: EventoPreguntaAportada, Revision: n.Revision, Fase: n.Fase,
	})
}

func (n *Estado) consumirSiguientePregunta() (string, Tono, bool) {
	if len(n.colaPreferente) > 0 {
		pregunta := n.colaPreferente[0]
		tono := TonoNeutra
		if len(n.tonosPreferente) > 0 {
			tono = n.tonosPreferente[0]
			n.tonosPreferente = append([]Tono(nil), n.tonosPreferente[1:]...)
		}
		n.colaPreferente = append([]string(nil), n.colaPreferente[1:]...)
		return pregunta, tono, true
	}
	if len(n.colaBase) > 0 {
		pregunta := n.colaBase[0]
		tono := TonoNeutra
		if len(n.tonosBase) > 0 {
			tono = n.tonosBase[0]
			n.tonosBase = append([]Tono(nil), n.tonosBase[1:]...)
		}
		n.colaBase = append([]string(nil), n.colaBase[1:]...)
		return pregunta, tono, true
	}
	return "", TonoNeutra, false
}

func (e Estado) buscarSesion(sesionID string) (Sesion, bool) {
	for _, s := range e.Sesiones {
		if s.ID == sesionID {
			return s, true
		}
	}
	return Sesion{}, false
}

func (e Estado) saltarPregunta(ahora time.Time) Transicion {
	n := e.clonar()
	n.Revision++
	rondaID := n.Ronda.ID
	n.Ronda = nil
	n.Resultado = nil
	n.limpiarReloj()
	var eventos []Evento
	if n.HayPreguntaPendiente() && n.CantidadJugadoresActivos() >= MinJugadores {
		n.abrirSiguienteRonda(ahora)
		eventos = append(eventos, Evento{
			Tipo: EventoRondaSaltada, Revision: n.Revision, Fase: n.Fase, RondaID: rondaID,
		}, Evento{
			Tipo: EventoRondaAbierta, Revision: n.Revision, Fase: n.Fase, RondaID: n.Ronda.ID,
		})
	} else {
		n.Fase = FaseEsperaPregunta
		eventos = append(eventos, Evento{
			Tipo: EventoRondaSaltada, Revision: n.Revision, Fase: n.Fase, RondaID: rondaID,
		}, Evento{
			Tipo: EventoEsperaPregunta, Revision: n.Revision, Fase: n.Fase,
		})
	}
	return aceptar(n, eventos...)
}

func (e Estado) cerrarRonda() Transicion {
	n := e.clonar()
	n.Revision++
	return n.cerrarRondaEnRevisionActual()
}

func (n Estado) cerrarRondaEnRevisionActual() Transicion {
	rondaID := n.cerrarRondaActual()
	return aceptar(n, Evento{
		Tipo: EventoRondaCerrada, Revision: n.Revision, Fase: n.Fase, RondaID: rondaID,
	})
}

func (e Estado) siguiente(ahora time.Time) Transicion {
	if e.Fase == FaseResultado && !e.HayPreguntaPendiente() {
		n := e.clonar()
		n.Revision++
		n.Resultado = nil
		n.limpiarReloj()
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
	n.abrirSiguienteRonda(ahora)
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
	n.tonosPreferente = nil
	n.tonosBase = nil
	n.limpiarReloj()
	n.Fase = FaseFinalizado
	n.Clasificacion = n.calcularClasificacion()
	return aceptar(n, Evento{
		Tipo: EventoPartidaFinalizada, Revision: n.Revision, Fase: n.Fase,
	})
}

func (n *Estado) abrirSiguienteRonda(ahora time.Time) {
	pregunta, tono, ok := n.consumirSiguientePregunta()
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
		votos:      make(map[string]string),
		tono:       tono,
	}
	n.Resultado = nil
	n.limpiarReloj()
	n.Fase = FaseTurnoAbierto
	if n.TemporizadorS != nil {
		n.VenceEn = ahora.Add(time.Duration(*n.TemporizadorS) * time.Second)
	}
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
		ronda.votos = copiarVotos(e.Ronda.votos)
		n.Ronda = &ronda
	}
	if e.Resultado != nil {
		resultado := *e.Resultado
		resultado.Podio = append([]EntradaPodio(nil), e.Resultado.Podio...)
		resultado.votos = copiarVotos(e.Resultado.votos)
		resultado.afectados = append([]string(nil), e.Resultado.afectados...)
		n.Resultado = &resultado
	}
	n.Clasificacion = append([]EntradaClasificacion(nil), e.Clasificacion...)
	n.colaPreferente = append([]string(nil), e.colaPreferente...)
	n.colaBase = append([]string(nil), e.colaBase...)
	n.tonosPreferente = append([]Tono(nil), e.tonosPreferente...)
	n.tonosBase = append([]Tono(nil), e.tonosBase...)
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
	case ComandoIniciarPartida, ComandoAportarPregunta, ComandoVotar,
		ComandoCambiarVoto, ComandoPausar, ComandoReanudar, ComandoSaltarPregunta,
		ComandoCerrarRonda, ComandoSiguiente, ComandoFinalizar:
		return true
	default:
		return false
	}
}

func permisoComando(sesion Sesion, nombre NombreComando) bool {
	switch nombre {
	case ComandoAportarPregunta:
		return rolPuedeAportar(sesion.Rol)
	case ComandoVotar, ComandoCambiarVoto:
		return rolPuedeVotar(sesion.Rol) && sesion.EsJugadorParticipante()
	default:
		return sesion.EsAnfitrion()
	}
}

func rolPuedeVotar(rol Rol) bool {
	return rol == RolJugador || rol == RolAnfitrionJugador
}

func copiarVotos(origen map[string]string) map[string]string {
	if origen == nil {
		return nil
	}
	copia := make(map[string]string, len(origen))
	for votante, candidato := range origen {
		copia[votante] = candidato
	}
	return copia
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
