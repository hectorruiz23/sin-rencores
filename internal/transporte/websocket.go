package transporte

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/hectorruiz23/sin-rencores/internal/dominio"
	"github.com/hectorruiz23/sin-rencores/internal/salas"
)

const (
	limiteMensajeWebSocket        = 16 * 1024
	tiempoAutenticacionPorDefecto = 5 * time.Second
	tiempoEscrituraPorDefecto     = 5 * time.Second
)

var (
	errConexionReemplazada = errors.New("transporte: conexión reemplazada")
	errSalaDesaparecida    = errors.New("transporte: sala desaparecida")
	errSuscripcionCerrada  = errors.New("transporte: suscripción cerrada")
)

func suscripcionCerrada(sub *salas.Suscripcion) (salas.MotivoCierre, bool) {
	select {
	case <-sub.Fin():
		return sub.Motivo(), true
	default:
		return "", false
	}
}

type mensajeConfirmacion struct {
	Tipo     string                `json:"tipo"`
	ID       string                `json:"id"`
	Comando  dominio.NombreComando `json:"comando"`
	RondaID  *string               `json:"ronda_id"`
	Revision int                   `json:"revision"`
}

type mensajeError struct {
	Tipo         string              `json:"tipo"`
	ID           *string             `json:"id"`
	Codigo       dominio.CodigoError `json:"codigo"`
	Mensaje      string              `json:"mensaje"`
	Revision     *int                `json:"revision"`
	Reintentable bool                `json:"reintentable"`
}

type lecturaWebSocket struct {
	datos []byte
	err   error
}

type errorFormaComando struct {
	err *dominio.ErrorDominio
	id  *string
}

func origenPermitidoWebSocket(r *http.Request) bool {
	valores := r.Header.Values("Origin")
	if len(valores) == 0 {
		return true
	}
	if len(valores) != 1 {
		return false
	}
	origen := strings.TrimSpace(valores[0])
	if origen == "" {
		return false
	}
	u, err := url.Parse(origen)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	esquema := "http"
	if r.TLS != nil || protoReenviadoHTTPS(r) {
		esquema = "https"
	}
	if !strings.EqualFold(u.Scheme, esquema) {
		return false
	}
	if u.Path != "" && u.Path != "/" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

// protoReenviadoHTTPS reconoce el TLS terminado en un túnel o proxy externo.
// El origen sigue teniendo que coincidir con Host, que el proxy debe conservar.
func protoReenviadoHTTPS(r *http.Request) bool {
	proto := r.Header.Get("X-Forwarded-Proto")
	if i := strings.IndexByte(proto, ','); i >= 0 {
		proto = proto[:i]
	}
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

func (h *Handler) atenderWebSocket(w http.ResponseWriter, r *http.Request, ruta rutaAPI) {
	if !origenPermitidoWebSocket(r) {
		w.WriteHeader(http.StatusForbidden)
		h.registrar(ruta.operacion, http.StatusForbidden, "", 0, "")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		h.registrar(ruta.operacion, http.StatusBadRequest, "", 0, "")
		return
	}
	conn.SetReadLimit(limiteMensajeWebSocket)

	cierreAutenticacion := make(chan struct{})
	temporizador := time.AfterFunc(h.tiempoAutenticacion, func() {
		_ = conn.Close(websocket.StatusCode(4408), "autenticacion agotada")
		close(cierreAutenticacion)
	})
	_, datos, errLectura := conn.Read(context.Background())
	if !temporizador.Stop() {
		<-cierreAutenticacion
		h.registrar(ruta.operacion, 4408, "", 0, "")
		return
	}
	if errLectura != nil {
		if errors.Is(errLectura, websocket.ErrMessageTooBig) {
			_ = conn.Close(websocket.StatusMessageTooBig, "mensaje demasiado grande")
			h.registrar(ruta.operacion, 1009, dominio.CodigoCuerpoDemasiadoGrande, 0, "")
			return
		}
		if websocket.CloseStatus(errLectura) == -1 {
			_ = conn.Close(websocket.StatusNormalClosure, "")
		}
		h.registrar(ruta.operacion, http.StatusBadRequest, "", 0, "")
		return
	}

	credencial, tipoNoAuth, errorFormato := parsearAutenticacionWebSocket(datos)
	if errorFormato {
		h.responderErrorWebSocketYCerrar(conn, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido), 4401)
		return
	}
	if tipoNoAuth {
		h.responderErrorWebSocketYCerrar(conn, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoNoAutenticado), 4401)
		return
	}

	sala, existe := h.buscarSala(ruta.pin)
	if !existe {
		h.responderErrorWebSocketYCerrar(conn, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoSalaNoEncontrada), 4404)
		return
	}
	if !credencialConFormato(credencial) {
		h.responderErrorWebSocketYCerrar(conn, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida), 4401)
		return
	}
	registro, existe := h.credenciales.buscar(hashCredencial(credencial))
	if !existe || registro.pin != sala.PIN() || registro.sala != sala {
		h.responderErrorWebSocketYCerrar(conn, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida), 4401)
		return
	}

	h.sesionWebSocket(conn, sala, registro, ruta.operacion)
}

func parsearAutenticacionWebSocket(datos []byte) (credencial string, tipoNoAuth bool, errorFormato bool) {
	var objeto map[string]json.RawMessage
	if err := decodificarObjeto(datos, &objeto); err != nil {
		return "", false, true
	}
	rawTipo, existe := objeto["tipo"]
	if !existe {
		return "", false, true
	}
	tipo, ok := leerCadenaJSON(rawTipo)
	if !ok {
		return "", false, true
	}
	if tipo != "autenticar" {
		return "", true, false
	}
	if !clavesExactas(objeto, "tipo", "credencial") {
		return "", false, true
	}
	rawCredencial, existe := objeto["credencial"]
	if !existe {
		return "", false, true
	}
	credencial, ok = leerCadenaJSON(rawCredencial)
	if !ok {
		return "", false, true
	}
	return credencial, false, false
}

func (h *Handler) responderErrorWebSocketYCerrar(conn *websocket.Conn, operacion string, err *dominio.ErrorDominio, codigoCierre websocket.StatusCode) {
	if err == nil {
		err = errorInterno()
	}
	mensaje := mensajeError{
		Tipo:         "error",
		ID:           nil,
		Codigo:       err.Codigo,
		Mensaje:      err.Mensaje,
		Revision:     nil,
		Reintentable: err.Reintentable,
	}
	_ = h.escribirWebSocket(conn, mensaje)
	_ = conn.Close(codigoCierre, string(err.Codigo))
	h.registrar(operacion, estadoWebSocketParaCodigo(err.Codigo, codigoCierre), err.Codigo, 0, "")
}

func estadoWebSocketParaCodigo(codigo dominio.CodigoError, cierre websocket.StatusCode) int {
	switch codigo {
	case dominio.CodigoCredencialInvalida, dominio.CodigoNoAutenticado:
		return int(cierre)
	case dominio.CodigoSalaNoEncontrada:
		return http.StatusNotFound
	default:
		return int(cierre)
	}
}

func (h *Handler) sesionWebSocket(conn *websocket.Conn, sala *salas.Sala, registro registroCredencial, operacion string) {
	sub, err := sala.Suscribir(registro.sesionID)
	if err != nil {
		switch {
		case errors.Is(err, salas.ErrSalaNoEncontrada):
			h.responderErrorWebSocketYCerrar(conn, operacion, dominio.ErrorDeCodigo(dominio.CodigoSalaNoEncontrada), 4404)
		case errors.Is(err, salas.ErrColaSaturada), errors.Is(err, salas.ErrRegistroCerrado):
			h.responderErrorWebSocketYCerrar(conn, operacion, errorServicioOcupado(), 1013)
		default:
			h.responderErrorWebSocketYCerrar(conn, operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida), 4401)
		}
		return
	}
	defer sub.Cerrar()
	h.registrar(operacion, http.StatusSwitchingProtocols, "", 0, "")

	ctxLectura, cancelarLectura := context.WithCancel(context.Background())
	defer cancelarLectura()
	eventos := make(chan lecturaWebSocket, 8)
	cerrando := make(chan struct{})
	var unaSync sync.Once
	marcarCerrando := func() {
		unaSync.Do(func() {
			close(cerrando)
		})
	}
	lectorListo := make(chan struct{})
	go leerWebSocket(ctxLectura, conn, eventos, cerrando, lectorListo)

	cerrado := false
	cerrar := func(codigo websocket.StatusCode, motivo string) {
		if cerrado {
			return
		}
		cerrado = true
		marcarCerrando()
		_ = conn.Close(codigo, motivo)
		cancelarLectura()
		<-lectorListo
	}
	defer func() {
		if !cerrado {
			cerrar(websocket.StatusNormalClosure, "")
		}
	}()

	ultimaRevision := 0
	enviarAviso := func(aviso salas.Aviso) error {
		if _, cerrada := suscripcionCerrada(sub); cerrada {
			return errSuscripcionCerrada
		}
		if aviso.Revision <= ultimaRevision {
			return nil
		}
		snapshot, ok := dominio.Proyectar(aviso.Estado, registro.sesionID, h.registro.Ahora())
		if !ok {
			return errSalaDesaparecida
		}
		if err := h.escribirWebSocket(conn, snapshot); err != nil {
			return err
		}
		ultimaRevision = aviso.Revision
		return nil
	}
	cerrarPorMotivo := func(motivo salas.MotivoCierre) {
		switch motivo {
		case salas.CierreReemplazada:
			cerrar(websocket.StatusCode(4409), "conexion reemplazada")
		case salas.CierreSaturacion:
			cerrar(websocket.StatusCode(1013), "conexion lenta")
		case salas.CierreSalaCerrada:
			cerrar(websocket.StatusCode(4404), "sala no encontrada")
		default:
			cerrar(websocket.StatusNormalClosure, "")
		}
	}

	for {
		select {
		case <-sub.Fin():
			cerrarPorMotivo(sub.Motivo())
			return
		default:
		}

		select {
		case <-sub.Fin():
			cerrarPorMotivo(sub.Motivo())
			return
		case aviso, ok := <-sub.C:
			if motivo, cerrada := suscripcionCerrada(sub); cerrada {
				cerrarPorMotivo(motivo)
				return
			}
			if !ok {
				cerrarPorMotivo(sub.Motivo())
				return
			}
			if err := enviarAviso(aviso); err != nil {
				if errors.Is(err, errSuscripcionCerrada) {
					cerrarPorMotivo(sub.Motivo())
					return
				}
				cerrar(websocket.StatusInternalError, "error interno")
				return
			}
		case evento := <-eventos:
			if evento.err != nil {
				if errors.Is(evento.err, websocket.ErrMessageTooBig) {
					cerrar(websocket.StatusMessageTooBig, "mensaje demasiado grande")
				} else {
					cerrar(websocket.StatusNormalClosure, "")
				}
				return
			}
			for {
				select {
				case <-sub.Fin():
					cerrarPorMotivo(sub.Motivo())
					return
				default:
				}
				select {
				case aviso, ok := <-sub.C:
					if motivo, cerrada := suscripcionCerrada(sub); cerrada {
						cerrarPorMotivo(motivo)
						return
					}
					if !ok {
						cerrarPorMotivo(sub.Motivo())
						return
					}
					if err := enviarAviso(aviso); err != nil {
						if errors.Is(err, errSuscripcionCerrada) {
							cerrarPorMotivo(sub.Motivo())
							return
						}
						cerrar(websocket.StatusInternalError, "error interno")
						return
					}
				default:
					goto procesar
				}
			}
		procesar:
			if err := h.procesarComandoWebSocket(conn, sala, registro, sub, evento.datos); err != nil {
				switch {
				case errors.Is(err, errConexionReemplazada):
					cerrar(websocket.StatusCode(4409), "conexion reemplazada")
				case errors.Is(err, errSalaDesaparecida):
					cerrar(websocket.StatusCode(4404), "sala no encontrada")
				default:
					cerrar(websocket.StatusInternalError, "error interno")
				}
				return
			}
		}
	}
}

func leerWebSocket(ctx context.Context, conn *websocket.Conn, eventos chan<- lecturaWebSocket, cerrando <-chan struct{}, listo chan<- struct{}) {
	defer close(listo)
	for {
		_, datos, err := conn.Read(ctx)
		if err != nil {
			select {
			case eventos <- lecturaWebSocket{err: err}:
			case <-cerrando:
			}
			return
		}
		select {
		case eventos <- lecturaWebSocket{datos: datos}:
		case <-cerrando:
			// Se descartan frames mientras se completa el cierre, pero se sigue
			// leyendo para responder al intercambio de cierre del par.
		}
	}
}

func (h *Handler) escribirWebSocket(conn *websocket.Conn, mensaje any) error {
	datos, err := json.Marshal(mensaje)
	if err != nil {
		return err
	}
	ctx, cancelar := context.WithTimeout(context.Background(), h.tiempoEscritura)
	defer cancelar()
	return conn.Write(ctx, websocket.MessageText, datos)
}

func (h *Handler) procesarComandoWebSocket(conn *websocket.Conn, sala *salas.Sala, registro registroCredencial, sub *salas.Suscripcion, datos []byte) error {
	solicitud, errorForma := construirSolicitudWebSocket(datos, registro.sesionID, sub)
	if errorForma != nil {
		revision := h.revisionWebSocket(sala)
		return h.escribirWebSocket(conn, mensajeError{
			Tipo:         "error",
			ID:           errorForma.id,
			Codigo:       errorForma.err.Codigo,
			Mensaje:      errorForma.err.Mensaje,
			Revision:     revision,
			Reintentable: errorForma.err.Reintentable,
		})
	}

	resultado, err := sala.AplicarConMeta(*solicitud)
	if err != nil {
		switch {
		case errors.Is(err, salas.ErrSalaNoEncontrada):
			return errSalaDesaparecida
		case errors.Is(err, salas.ErrSesionDesconocida):
			return errConexionReemplazada
		case errors.Is(err, salas.ErrColaSaturada), errors.Is(err, salas.ErrRegistroCerrado):
			id := solicitud.ID
			errOcupado := errorServicioOcupado()
			return h.escribirWebSocket(conn, mensajeError{
				Tipo:         "error",
				ID:           &id,
				Codigo:       errOcupado.Codigo,
				Mensaje:      errOcupado.Mensaje,
				Revision:     h.revisionWebSocket(sala),
				Reintentable: errOcupado.Reintentable,
			})
		default:
			return err
		}
	}
	if resultado.Reemplazada {
		return errConexionReemplazada
	}
	if resultado.Confirmacion != nil {
		return h.escribirWebSocket(conn, mensajeConfirmacion{
			Tipo:     "confirmacion",
			ID:       resultado.Confirmacion.ID,
			Comando:  resultado.Confirmacion.Comando,
			RondaID:  resultado.Confirmacion.RondaID,
			Revision: resultado.Confirmacion.Revision,
		})
	}
	if resultado.Error != nil {
		id := solicitud.ID
		revision := resultado.Revision
		return h.escribirWebSocket(conn, mensajeError{
			Tipo:         "error",
			ID:           &id,
			Codigo:       resultado.Error.Codigo,
			Mensaje:      resultado.Error.Mensaje,
			Revision:     &revision,
			Reintentable: resultado.Error.Reintentable,
		})
	}
	return nil
}

func (h *Handler) revisionWebSocket(sala *salas.Sala) *int {
	estado, err := sala.Estado()
	if err != nil {
		return nil
	}
	revision := estado.Revision
	return &revision
}

type contenidoHuella struct {
	Nombre      string  `json:"nombre"`
	RondaID     *string `json:"ronda_id"`
	Version     int64   `json:"version"`
	CandidatoID *string `json:"candidato_id"`
	Texto       *string `json:"texto"`
}

func construirSolicitudWebSocket(datos []byte, sesionID string, sub *salas.Suscripcion) (*salas.SolicitudComando, *errorFormaComando) {
	formato := func() (*salas.SolicitudComando, *errorFormaComando) {
		return nil, &errorFormaComando{err: dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)}
	}
	versionInvalida := func(id string) (*salas.SolicitudComando, *errorFormaComando) {
		copia := id
		return nil, &errorFormaComando{
			err: dominio.ErrorDeCodigo(dominio.CodigoVersionInvalida),
			id:  &copia,
		}
	}

	var objeto map[string]json.RawMessage
	if err := decodificarObjeto(datos, &objeto); err != nil {
		return formato()
	}
	if !clavesExactas(objeto, "tipo", "id", "nombre", "ronda_id", "version", "datos") {
		return formato()
	}
	tipo, ok := leerCadenaJSON(objeto["tipo"])
	if !ok || tipo != "comando" {
		return formato()
	}
	id, ok := leerCadenaJSON(objeto["id"])
	if !ok || !idComandoValido(id) {
		return formato()
	}
	nombreTexto, ok := leerCadenaJSON(objeto["nombre"])
	if !ok {
		return formato()
	}
	nombre, ok := nombreComandoValido(nombreTexto)
	if !ok {
		return formato()
	}

	var rondaID *string
	if !campoNulo(objeto["ronda_id"]) {
		ronda, ok := leerCadenaJSON(objeto["ronda_id"])
		if !ok {
			return formato()
		}
		rondaID = &ronda
	}

	rawVersion := bytes.TrimSpace(objeto["version"])
	if len(rawVersion) == 0 {
		return formato()
	}
	dec := json.NewDecoder(bytes.NewReader(rawVersion))
	dec.UseNumber()
	var valorVersion any
	if err := dec.Decode(&valorVersion); err != nil {
		return formato()
	}
	numero, ok := valorVersion.(json.Number)
	if !ok {
		return versionInvalida(id)
	}
	version, err := numero.Int64()
	if err != nil {
		return versionInvalida(id)
	}

	var datosMap map[string]json.RawMessage
	if err := decodificarObjeto(objeto["datos"], &datosMap); err != nil {
		return formato()
	}
	var candidatoID, texto string
	switch nombre {
	case dominio.ComandoVotar, dominio.ComandoCambiarVoto:
		if len(datosMap) != 1 {
			return formato()
		}
		raw, existe := datosMap["candidato_id"]
		if !existe {
			return formato()
		}
		candidatoID, ok = leerCadenaJSON(raw)
		if !ok {
			return formato()
		}
	case dominio.ComandoAportarPregunta:
		if len(datosMap) != 1 {
			return formato()
		}
		raw, existe := datosMap["texto"]
		if !existe {
			return formato()
		}
		texto, ok = leerCadenaJSON(raw)
		if !ok {
			return formato()
		}
	default:
		if len(datosMap) != 0 {
			return formato()
		}
	}

	huellaContenido := contenidoHuella{
		Nombre:  string(nombre),
		RondaID: rondaID,
		Version: version,
	}
	if nombre == dominio.ComandoVotar || nombre == dominio.ComandoCambiarVoto {
		copia := candidatoID
		huellaContenido.CandidatoID = &copia
	}
	if nombre == dominio.ComandoAportarPregunta {
		copia := texto
		huellaContenido.Texto = &copia
	}
	canonicos, errMarshal := json.Marshal(huellaContenido)
	if errMarshal != nil {
		return formato()
	}
	huella := sha256.Sum256(canonicos)

	ronda := ""
	if rondaID != nil {
		ronda = *rondaID
	}
	comando := dominio.Comando{
		Nombre:      nombre,
		SesionID:    sesionID,
		RondaID:     ronda,
		Texto:       texto,
		CandidatoID: candidatoID,
	}
	return &salas.SolicitudComando{
		Comando:     comando,
		ID:          id,
		Huella:      huella,
		Version:     version,
		RondaID:     rondaID,
		Suscripcion: sub,
	}, nil
}

func clavesExactas(objeto map[string]json.RawMessage, claves ...string) bool {
	if len(objeto) != len(claves) {
		return false
	}
	for _, clave := range claves {
		if _, existe := objeto[clave]; !existe {
			return false
		}
	}
	return true
}

func leerCadenaJSON(raw json.RawMessage) (string, bool) {
	recorte := bytes.TrimSpace(raw)
	if len(recorte) < 2 || recorte[0] != '"' {
		return "", false
	}
	var texto string
	if err := json.Unmarshal(recorte, &texto); err != nil {
		return "", false
	}
	return texto, true
}

func idComandoValido(id string) bool {
	if len(id) < 1 || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func nombreComandoValido(nombre string) (dominio.NombreComando, bool) {
	switch dominio.NombreComando(nombre) {
	case dominio.ComandoIniciarPartida,
		dominio.ComandoAportarPregunta,
		dominio.ComandoVotar,
		dominio.ComandoCambiarVoto,
		dominio.ComandoPausar,
		dominio.ComandoReanudar,
		dominio.ComandoSaltarPregunta,
		dominio.ComandoCerrarRonda,
		dominio.ComandoSiguiente,
		dominio.ComandoFinalizar:
		return dominio.NombreComando(nombre), true
	default:
		return "", false
	}
}
