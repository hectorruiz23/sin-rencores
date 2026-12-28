package transporte

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

type respuestaCredencial struct {
	Credencial string           `json:"credencial"`
	Snapshot   dominio.Snapshot `json:"snapshot"`
}

type respuestaReanudar struct {
	Snapshot dominio.Snapshot `json:"snapshot"`
}

type peticionCrearSala struct {
	Modalidad     *string         `json:"modalidad"`
	TemporizadorS json.RawMessage `json:"temporizador_s"`
	Perfil        json.RawMessage `json:"perfil"`
	Preguntas     json.RawMessage `json:"preguntas"`
}

type peticionPerfil struct {
	Nombre *string `json:"nombre"`
	Avatar *string `json:"avatar"`
}

type peticionPreguntas struct {
	Fuente  *string         `json:"fuente"`
	Propias json.RawMessage `json:"propias"`
}

type peticionAltaJugador struct {
	Nombre *string `json:"nombre"`
	Avatar *string `json:"avatar"`
}

func (h *Handler) crearSala(w http.ResponseWriter, r *http.Request, ruta rutaAPI) {
	datos, err := h.leerCuerpo(r)
	if err != nil {
		h.responderError(w, ruta.operacion, err)
		return
	}
	cfg, err := configuracionCreacion(datos)
	if err != nil {
		h.responderError(w, ruta.operacion, err)
		return
	}

	credencial, huella, errGenerar := h.nuevaCredencial()
	if errGenerar != nil {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	sala, errCrear := h.registro.Crear(cfg)
	if errCrear != nil {
		h.responderErrorDe(w, ruta.operacion, errCrear)
		return
	}
	estado, errEstado := sala.Estado()
	if errEstado != nil {
		h.responderErrorDe(w, ruta.operacion, errEstado)
		return
	}
	sesion, existe := estado.BuscarSesion(estado.AnfitrionSesionID)
	if !existe {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	snapshot, ok := dominio.Proyectar(estado, sesion.ID, h.registro.Ahora())
	if !ok {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	h.credenciales.guardar(huella, registroCredencial{
		pin:       sala.PIN(),
		sesionID:  sesion.ID,
		rol:       sesion.Rol,
		jugadorID: sesion.JugadorID,
		sala:      sala,
	})
	h.responderExito(w, ruta.operacion, http.StatusCreated, respuestaCredencial{
		Credencial: credencial,
		Snapshot:   snapshot,
	}, snapshot.Revision, snapshot.Fase)
}

func configuracionCreacion(datos []byte) (dominio.Configuracion, *dominio.ErrorDominio) {
	var peticion peticionCrearSala
	if err := decodificarObjeto(datos, &peticion); err != nil {
		return dominio.Configuracion{}, err
	}
	if peticion.Modalidad == nil {
		return dominio.Configuracion{}, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	modalidad := dominio.Modalidad(*peticion.Modalidad)
	if modalidad != dominio.ModalidadAnfitrionJugador && modalidad != dominio.ModalidadAnfitrionDirector {
		return dominio.Configuracion{}, dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
	}

	temporizador, err := parsearTemporizador(peticion.TemporizadorS)
	if err != nil {
		return dominio.Configuracion{}, err
	}

	perfil, err := parsearPerfil(modalidad, peticion.Perfil)
	if err != nil {
		return dominio.Configuracion{}, err
	}

	fuente, propias, err := parsearPreguntas(peticion.Preguntas)
	if err != nil {
		return dominio.Configuracion{}, err
	}

	return aplicarPreguntasEscenario(dominio.Configuracion{
		Modalidad:        modalidad,
		TemporizadorS:    temporizador,
		Anfitrion:        perfil,
		Fuente:           fuente,
		PreguntasPropias: propias,
	}), nil
}

func parsearTemporizador(raw json.RawMessage) (*int, *dominio.ErrorDominio) {
	if campoVacio(raw) {
		return dominio.TemporizadorPorDefecto(), nil
	}
	if campoNulo(raw) {
		return nil, nil
	}
	var valor int
	if err := json.Unmarshal(raw, &valor); err != nil {
		return nil, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	switch valor {
	case 15, 30, 45, 60:
		copia := valor
		return &copia, nil
	default:
		return nil, dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
	}
}

func parsearPerfil(modalidad dominio.Modalidad, raw json.RawMessage) (*dominio.Perfil, *dominio.ErrorDominio) {
	presente := !campoVacio(raw)
	nulo := presente && campoNulo(raw)

	if modalidad == dominio.ModalidadAnfitrionJugador {
		if !presente {
			return nil, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
		}
		if nulo {
			return nil, dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
		}
		var peticion peticionPerfil
		if err := decodificarObjeto(raw, &peticion); err != nil {
			return nil, err
		}
		if peticion.Nombre == nil || peticion.Avatar == nil {
			return nil, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
		}
		return &dominio.Perfil{Nombre: *peticion.Nombre, Avatar: *peticion.Avatar}, nil
	}

	if !presente || nulo {
		return nil, nil
	}
	var peticion peticionPerfil
	if err := decodificarObjeto(raw, &peticion); err != nil {
		return nil, err
	}
	if peticion.Nombre == nil || peticion.Avatar == nil {
		return nil, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	return nil, dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
}

func parsearPreguntas(raw json.RawMessage) (dominio.FuentePreguntas, string, *dominio.ErrorDominio) {
	if campoVacio(raw) {
		return dominio.FuenteCatalogo, "", nil
	}
	if campoNulo(raw) {
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	var peticion peticionPreguntas
	if err := decodificarObjeto(raw, &peticion); err != nil {
		return "", "", err
	}
	if peticion.Fuente == nil {
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	fuente := dominio.FuentePreguntas(*peticion.Fuente)
	if fuente != dominio.FuenteCatalogo && fuente != dominio.FuentePropias && fuente != dominio.FuenteMezcla {
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
	}

	propiasPresente := !campoVacio(peticion.Propias)
	if !propiasPresente {
		if fuente == dominio.FuenteCatalogo {
			return fuente, "", nil
		}
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
	}
	if campoNulo(peticion.Propias) {
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	var propias string
	if err := json.Unmarshal(peticion.Propias, &propias); err != nil {
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
	}
	if fuente == dominio.FuenteCatalogo {
		return "", "", dominio.ErrorDeCodigo(dominio.CodigoEntradaInvalida)
	}
	return fuente, propias, nil
}

func (h *Handler) altaJugador(w http.ResponseWriter, r *http.Request, ruta rutaAPI) {
	sala, existe := h.buscarSala(ruta.pin)
	if !existe {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoSalaNoEncontrada))
		return
	}
	datos, err := h.leerCuerpo(r)
	if err != nil {
		h.responderError(w, ruta.operacion, err)
		return
	}
	var peticion peticionAltaJugador
	if err := decodificarObjeto(datos, &peticion); err != nil {
		h.responderError(w, ruta.operacion, err)
		return
	}
	if peticion.Nombre == nil || peticion.Avatar == nil {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido))
		return
	}

	credencial, huella, errGenerar := h.nuevaCredencial()
	if errGenerar != nil {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	transicion, errAlta := sala.AltaJugador(dominio.SolicitudAltaJugador{
		Nombre: *peticion.Nombre,
		Avatar: *peticion.Avatar,
	})
	if errAlta != nil {
		h.responderErrorDe(w, ruta.operacion, errAlta)
		return
	}
	if transicion.Error != nil {
		h.responderError(w, ruta.operacion, transicion.Error)
		return
	}
	if !transicion.Aceptada {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	sesion, ok := ultimaSesion(transicion.Estado)
	if !ok || sesion.Rol != dominio.RolJugador || sesion.JugadorID == "" {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	snapshot, ok := dominio.Proyectar(transicion.Estado, sesion.ID, h.registro.Ahora())
	if !ok {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	h.credenciales.guardar(huella, registroCredencial{
		pin:       sala.PIN(),
		sesionID:  sesion.ID,
		rol:       sesion.Rol,
		jugadorID: sesion.JugadorID,
		sala:      sala,
	})
	h.responderExito(w, ruta.operacion, http.StatusCreated, respuestaCredencial{
		Credencial: credencial,
		Snapshot:   snapshot,
	}, snapshot.Revision, snapshot.Fase)
}

func (h *Handler) altaObservador(w http.ResponseWriter, r *http.Request, ruta rutaAPI) {
	sala, existe := h.buscarSala(ruta.pin)
	if !existe {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoSalaNoEncontrada))
		return
	}
	datos, err := h.leerCuerpo(r)
	if err != nil {
		h.responderError(w, ruta.operacion, err)
		return
	}
	var cuerpo struct{}
	if errFormato := decodificarObjeto(datos, &cuerpo); errFormato != nil {
		h.responderError(w, ruta.operacion, errFormato)
		return
	}

	credencial, huella, errGenerar := h.nuevaCredencial()
	if errGenerar != nil {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	transicion, errAlta := sala.AltaObservador()
	if errAlta != nil {
		h.responderErrorDe(w, ruta.operacion, errAlta)
		return
	}
	if transicion.Error != nil {
		h.responderError(w, ruta.operacion, transicion.Error)
		return
	}
	if !transicion.Aceptada {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	sesion, ok := ultimaSesion(transicion.Estado)
	if !ok || sesion.Rol != dominio.RolObservador {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	snapshot, ok := dominio.Proyectar(transicion.Estado, sesion.ID, h.registro.Ahora())
	if !ok {
		h.responderError(w, ruta.operacion, errorInterno())
		return
	}
	h.credenciales.guardar(huella, registroCredencial{
		pin:       sala.PIN(),
		sesionID:  sesion.ID,
		rol:       sesion.Rol,
		jugadorID: sesion.JugadorID,
		sala:      sala,
	})
	h.responderExito(w, ruta.operacion, http.StatusCreated, respuestaCredencial{
		Credencial: credencial,
		Snapshot:   snapshot,
	}, snapshot.Revision, snapshot.Fase)
}

func (h *Handler) reanudar(w http.ResponseWriter, r *http.Request, ruta rutaAPI) {
	sala, existe := h.buscarSala(ruta.pin)
	if !existe {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoSalaNoEncontrada))
		return
	}
	datos, err := h.leerCuerpo(r)
	if err != nil {
		h.responderError(w, ruta.operacion, err)
		return
	}

	credencial, ok := credencialDeCabecera(r)
	if !ok {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida))
		return
	}
	registro, existe := h.credenciales.buscar(hashCredencial(credencial))
	if !existe || registro.pin != sala.PIN() || registro.sala != sala {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida))
		return
	}
	if len(datos) > 0 {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido))
		return
	}

	estado, errReanudar := sala.ReanudarSesion(registro.sesionID)
	if errReanudar != nil {
		h.responderErrorDe(w, ruta.operacion, errReanudar)
		return
	}
	snapshot, ok := dominio.Proyectar(estado, registro.sesionID, h.registro.Ahora())
	if !ok {
		h.responderError(w, ruta.operacion, dominio.ErrorDeCodigo(dominio.CodigoCredencialInvalida))
		return
	}
	h.responderExito(w, ruta.operacion, http.StatusOK, respuestaReanudar{Snapshot: snapshot}, snapshot.Revision, snapshot.Fase)
}

func ultimaSesion(estado dominio.Estado) (dominio.Sesion, bool) {
	if len(estado.Sesiones) == 0 {
		return dominio.Sesion{}, false
	}
	return estado.Sesiones[len(estado.Sesiones)-1], true
}

func credencialDeCabecera(r *http.Request) (string, bool) {
	valores := r.Header.Values("Authorization")
	if len(valores) != 1 {
		return "", false
	}
	partes := strings.SplitN(strings.TrimSpace(valores[0]), " ", 2)
	if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
		return "", false
	}
	credencial := strings.TrimSpace(partes[1])
	if credencial == "" || strings.ContainsAny(credencial, " \t\r\n") || !credencialConFormato(credencial) {
		return "", false
	}
	return credencial, true
}
