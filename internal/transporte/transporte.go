// Package transporte expone por HTTP el registro de salas en memoria según el
// contrato de docs/PROTOCOL.md. No contiene reglas de juego: valida la forma de
// la petición, autentica credenciales y proyecta snapshots del dominio.
package transporte

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
	"github.com/hectorruiz23/sin-rencores/internal/salas"
)

const (
	codigoErrorInterno    dominio.CodigoError = "error_interno"
	codigoServicioOcupado dominio.CodigoError = "servicio_ocupado"
)

// Opciones configura límites y logging del manejador HTTP. Los valores cero
// usan los valores por defecto documentados.
type Opciones struct {
	Logger              *log.Logger
	LimiteCuerpo        int64
	Rafaga              int
	Recarga             float64
	TiempoAutenticacion time.Duration
	TiempoEscritura     time.Duration
}

// Handler atiende los endpoints `/api/salas` y mantiene las credenciales
// privadas de cada sesión. La credencial se guarda solo como huella SHA-256 y
// queda ligada a su sala, sesión y rol.
type Handler struct {
	registro            *salas.Registro
	logger              *log.Logger
	limiteCuerpo        int64
	limitador           *limitador
	credenciales        *almacenCredenciales
	tiempoAutenticacion time.Duration
	tiempoEscritura     time.Duration
}

// Nuevo construye un manejador HTTP sobre el registro de salas indicado.
func Nuevo(registro *salas.Registro, opciones Opciones) *Handler {
	if opciones.Logger == nil {
		opciones.Logger = log.New(io.Discard, "", 0)
	}
	if opciones.LimiteCuerpo <= 0 {
		opciones.LimiteCuerpo = limiteCuerpoPorDefecto
	}
	if opciones.TiempoAutenticacion <= 0 {
		opciones.TiempoAutenticacion = tiempoAutenticacionPorDefecto
	}
	if opciones.TiempoEscritura <= 0 {
		opciones.TiempoEscritura = tiempoEscrituraPorDefecto
	}
	return &Handler{
		registro:            registro,
		logger:              opciones.Logger,
		limiteCuerpo:        opciones.LimiteCuerpo,
		limitador:           nuevoLimitador(opciones.Rafaga, opciones.Recarga, registro.Ahora),
		credenciales:        nuevoAlmacenCredenciales(),
		tiempoAutenticacion: opciones.TiempoAutenticacion,
		tiempoEscritura:     opciones.TiempoEscritura,
	}
}

type tipoRuta int

const (
	rutaCrearSala tipoRuta = iota
	rutaAltaJugador
	rutaAltaObservador
	rutaReanudar
	rutaWebSocket
)

type rutaAPI struct {
	tipo      tipoRuta
	pin       string
	operacion string
}

func analizarRuta(path string) (rutaAPI, bool) {
	if path == "/api/salas" {
		return rutaAPI{tipo: rutaCrearSala, operacion: "crear_sala"}, true
	}
	if !strings.HasPrefix(path, "/api/salas/") {
		return rutaAPI{}, false
	}
	partes := strings.Split(strings.TrimPrefix(path, "/api/salas/"), "/")
	if len(partes) != 2 || partes[0] == "" {
		return rutaAPI{}, false
	}
	pin, accion := partes[0], partes[1]
	switch accion {
	case "jugadores":
		return rutaAPI{tipo: rutaAltaJugador, pin: pin, operacion: "alta_jugador"}, true
	case "observadores":
		return rutaAPI{tipo: rutaAltaObservador, pin: pin, operacion: "alta_observador"}, true
	case "reanudar":
		return rutaAPI{tipo: rutaReanudar, pin: pin, operacion: "reanudar"}, true
	case "ws":
		return rutaAPI{tipo: rutaWebSocket, pin: pin, operacion: "websocket"}, true
	default:
		return rutaAPI{}, false
	}
}

func formatoPIN(pin string) bool {
	if len(pin) != 6 {
		return false
	}
	for i := 0; i < len(pin); i++ {
		c := pin[i]
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func (h *Handler) buscarSala(pin string) (*salas.Sala, bool) {
	if !formatoPIN(pin) {
		return nil, false
	}
	return h.registro.Obtener(pin)
}

// ServeHTTP enruta las peticiones POST del protocolo HTTP de identidad.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ruta, ok := analizarRuta(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if ruta.tipo == rutaWebSocket {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		h.atenderWebSocket(w, r, ruta)
		return
	}
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	if permitido, espera := h.limitador.permitir(claveCliente(r.RemoteAddr)); !permitido {
		w.Header().Set("Retry-After", strconv.Itoa(segundosDeEspera(espera)))
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoDemasiadasPeticiones))
		return
	}

	switch ruta.tipo {
	case rutaCrearSala:
		h.crearSala(w, r, ruta)
	case rutaAltaJugador:
		h.altaJugador(w, r, ruta)
	case rutaAltaObservador:
		h.altaObservador(w, r, ruta)
	case rutaReanudar:
		h.reanudar(w, r, ruta)
	}
}

func segundosDeEspera(espera time.Duration) int {
	if espera <= 0 {
		return 1
	}
	segundos := (espera + time.Second - 1) / time.Second
	if segundos < 1 {
		return 1
	}
	return int(segundos)
}

type cuerpoError struct {
	Error errorJSON `json:"error"`
}

type errorJSON struct {
	Codigo       string `json:"codigo"`
	Mensaje      string `json:"mensaje"`
	Reintentable bool   `json:"reintentable"`
}

func (h *Handler) escribirJSON(w http.ResponseWriter, estado int, cuerpo any) {
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	_, _ = w.Write(datos)
}

func (h *Handler) responderExito(w http.ResponseWriter, operacion string, estado int, cuerpo any, revision int, fase dominio.Fase) {
	h.escribirJSON(w, estado, cuerpo)
	h.registrar(operacion, estado, "", revision, fase)
}

func (h *Handler) responderError(w http.ResponseWriter, operacion string, err *dominio.ErrorDominio) {
	if err == nil {
		err = errorInterno()
	}
	estado := estadoParaError(err.Codigo)
	h.escribirJSON(w, estado, cuerpoError{Error: errorJSON{
		Codigo:       string(err.Codigo),
		Mensaje:      err.Mensaje,
		Reintentable: err.Reintentable,
	}})
	h.registrar(operacion, estado, err.Codigo, 0, "")
}

func (h *Handler) responderErrorDe(w http.ResponseWriter, operacion string, err error) {
	if err == nil {
		h.responderError(w, operacion, errorInterno())
		return
	}
	switch {
	case errors.Is(err, salas.ErrSesionDesconocida):
		h.responderError(w, operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida))
	case errors.Is(err, salas.ErrColaSaturada), errors.Is(err, salas.ErrRegistroCerrado):
		h.responderError(w, operacion, errorServicioOcupado())
	default:
		var dominioErr *dominio.ErrorDominio
		if errors.As(err, &dominioErr) {
			h.responderError(w, operacion, dominioErr)
			return
		}
		h.responderError(w, operacion, errorInterno())
	}
}

func estadoParaError(codigo dominio.CodigoError) int {
	switch codigo {
	case dominio.CodigoFormatoInvalido, dominio.CodigoEntradaInvalida, dominio.CodigoPreguntaInvalida:
		return http.StatusBadRequest
	case dominio.CodigoCredencialInvalida, dominio.CodigoNoAutenticado:
		return http.StatusUnauthorized
	case dominio.CodigoSalaNoEncontrada:
		return http.StatusNotFound
	case dominio.CodigoSalaLlena, dominio.CodigoNombreDuplicado, dominio.CodigoPartidaFinalizada:
		return http.StatusConflict
	case dominio.CodigoCuerpoDemasiadoGrande:
		return http.StatusRequestEntityTooLarge
	case dominio.CodigoDemasiadasPeticiones:
		return http.StatusTooManyRequests
	case codigoServicioOcupado:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func errorInterno() *dominio.ErrorDominio {
	return &dominio.ErrorDominio{
		Codigo:       codigoErrorInterno,
		Mensaje:      "No se pudo completar la operación.",
		Reintentable: true,
	}
}

func errorServicioOcupado() *dominio.ErrorDominio {
	return &dominio.ErrorDominio{
		Codigo:       codigoServicioOcupado,
		Mensaje:      "El servidor está ocupado. Inténtalo de nuevo.",
		Reintentable: true,
	}
}

// registrar escribe únicamente metadatos de la petición: operación, estado
// HTTP, código de rechazo, revisión y fase. Nunca incluye PIN, ruta concreta,
// cabeceras, cuerpo, credenciales ni identidades.
func (h *Handler) registrar(operacion string, estado int, codigo dominio.CodigoError, revision int, fase dominio.Fase) {
	if h.logger == nil {
		return
	}
	if codigo != "" {
		h.logger.Printf("transporte operacion=%s estado=%d codigo=%s", operacion, estado, codigo)
		return
	}
	if revision > 0 && fase != "" {
		h.logger.Printf("transporte operacion=%s estado=%d revision=%d fase=%s", operacion, estado, revision, fase)
		return
	}
	h.logger.Printf("transporte operacion=%s estado=%d", operacion, estado)
}

func (h *Handler) leerCuerpo(r *http.Request) ([]byte, *dominio.ErrorDominio) {
	if r.Body == nil {
		return nil, nil
	}
	datos, err := io.ReadAll(io.LimitReader(r.Body, h.limiteCuerpo+1))
	if err != nil {
		return nil, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	if int64(len(datos)) > h.limiteCuerpo {
		return nil, dominio.ErrorDeCodigo(dominio.CodigoCuerpoDemasiadoGrande)
	}
	return datos, nil
}

// decodificarObjeto decodifica un único objeto JSON UTF-8 sin campos
// desconocidos ni contenido extra. Cualquier desviación es formato_invalido.
func decodificarObjeto(datos []byte, destino any) *dominio.ErrorDominio {
	recorte := bytes.TrimSpace(datos)
	if len(recorte) == 0 || recorte[0] != '{' || !utf8.Valid(recorte) {
		return dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	dec := json.NewDecoder(bytes.NewReader(recorte))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	return nil
}

func campoVacio(raw json.RawMessage) bool {
	return len(bytes.TrimSpace(raw)) == 0
}

func campoNulo(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func (h *Handler) nuevaCredencial() (string, [32]byte, error) {
	credencial, huella, err := generarCredencial()
	if err != nil {
		return "", huella, err
	}
	if _, existe := h.credenciales.buscar(huella); existe {
		return "", huella, errSinEntropia
	}
	return credencial, huella, nil
}
