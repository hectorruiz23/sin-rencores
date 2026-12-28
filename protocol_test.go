package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var (
	patronPIN    = regexp.MustCompile(`^[A-Z0-9]{6}$`)
	patronAvatar = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
)

type archivoProtocolo struct {
	Version     int              `json:"version"`
	Caso        string           `json:"caso"`
	Descripcion string           `json:"descripcion"`
	Entrada     entradaProtocolo `json:"entrada"`
	Salida      salidaProtocolo  `json:"salida"`
}

type entradaProtocolo struct {
	Transporte string          `json:"transporte"`
	Metodo     string          `json:"metodo"`
	Ruta       string          `json:"ruta"`
	Cuerpo     json.RawMessage `json:"cuerpo"`
	Mensaje    json.RawMessage `json:"mensaje"`
}

type salidaProtocolo struct {
	Estado   int               `json:"estado"`
	Cuerpo   json.RawMessage   `json:"cuerpo"`
	Mensajes []json.RawMessage `json:"mensajes"`
}

type comandoProtocolo struct {
	Tipo    string          `json:"tipo"`
	ID      string          `json:"id"`
	Nombre  string          `json:"nombre"`
	RondaID *string         `json:"ronda_id"`
	Version int             `json:"version"`
	Datos   json.RawMessage `json:"datos"`
}

type confirmacionProtocolo struct {
	Tipo     string  `json:"tipo"`
	ID       string  `json:"id"`
	Comando  string  `json:"comando"`
	RondaID  *string `json:"ronda_id"`
	Revision int     `json:"revision"`
}

type errorProtocolo struct {
	Tipo         string  `json:"tipo"`
	ID           *string `json:"id"`
	Codigo       string  `json:"codigo"`
	Mensaje      string  `json:"mensaje"`
	Revision     *int    `json:"revision"`
	Reintentable bool    `json:"reintentable"`
}

type snapshotProtocolo struct {
	Tipo          string                   `json:"tipo"`
	Revision      int                      `json:"revision"`
	HoraServidor  string                   `json:"hora_servidor"`
	Fase          string                   `json:"fase"`
	Sala          salaProtocolo            `json:"sala"`
	Plazo         *plazoProtocolo          `json:"plazo"`
	Progreso      *progresoProtocolo       `json:"progreso"`
	Pausa         pausaProtocolo           `json:"pausa"`
	Lobby         *lobbyProtocolo          `json:"lobby"`
	Ronda         *rondaProtocolo          `json:"ronda"`
	Resultado     *resultadoProtocolo      `json:"resultado"`
	Clasificacion []clasificacionProtocolo `json:"clasificacion"`
	Tu            tuProtocolo              `json:"tu"`
}

type salaProtocolo struct {
	Pin           string `json:"pin"`
	Modalidad     string `json:"modalidad"`
	TemporizadorS *int   `json:"temporizador_s"`
	URLPublica    string `json:"url_publica"`
}

type plazoProtocolo struct {
	Tipo       string  `json:"tipo"`
	VenceEn    *string `json:"vence_en"`
	RestanteMS *int    `json:"restante_ms"`
}

type progresoProtocolo struct {
	Emitidos int `json:"emitidos"`
	Total    int `json:"total"`
}

type pausaProtocolo struct {
	Activa bool    `json:"activa"`
	Desde  *string `json:"desde"`
}

type lobbyProtocolo struct {
	Jugadores []jugadorLobbyProtocolo `json:"jugadores"`
}

type jugadorLobbyProtocolo struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Avatar    string `json:"avatar"`
	Aspecto   string `json:"aspecto"`
	Anfitrion bool   `json:"anfitrion"`
}

type rondaProtocolo struct {
	ID         string               `json:"id"`
	Numero     int                  `json:"numero"`
	Pregunta   string               `json:"pregunta"`
	Candidatos []candidatoProtocolo `json:"candidatos"`
}

type candidatoProtocolo struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Avatar  string `json:"avatar"`
	Aspecto string `json:"aspecto"`
}

type resultadoProtocolo struct {
	RondaID  string           `json:"ronda_id"`
	Pregunta string           `json:"pregunta"`
	Podio    []podioProtocolo `json:"podio"`
}

type podioProtocolo struct {
	Nombre     string `json:"nombre"`
	Avatar     string `json:"avatar"`
	Porcentaje int    `json:"porcentaje"`
	Aspecto    string `json:"aspecto"`
	Reaccion   string `json:"reaccion"`
}

type clasificacionProtocolo struct {
	Posicion int    `json:"posicion"`
	Nombre   string `json:"nombre"`
	Avatar   string `json:"avatar"`
	Aspecto  string `json:"aspecto"`
	Aciertos int    `json:"aciertos"`
}

type tuProtocolo struct {
	Rol          string              `json:"rol"`
	Jugador      *jugadorProtocolo   `json:"jugador"`
	Voto         *votoProtocolo      `json:"voto"`
	PuedeVotar   bool                `json:"puede_votar"`
	PuedeAportar bool                `json:"puede_aportar"`
	Controles    *controlesProtocolo `json:"controles"`
}

type jugadorProtocolo struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Avatar  string `json:"avatar"`
	Aspecto string `json:"aspecto"`
}

type votoProtocolo struct {
	RondaID     string `json:"ronda_id"`
	CandidatoID string `json:"candidato_id"`
}

type controlesProtocolo struct {
	Iniciar     bool `json:"iniciar"`
	Pausar      bool `json:"pausar"`
	Reanudar    bool `json:"reanudar"`
	Saltar      bool `json:"saltar"`
	CerrarRonda bool `json:"cerrar_ronda"`
	Siguiente   bool `json:"siguiente"`
	Finalizar   bool `json:"finalizar"`
}

type respuestaAltaHTTP struct {
	Credencial string            `json:"credencial"`
	Snapshot   snapshotProtocolo `json:"snapshot"`
}

type mensajeDecodificado struct {
	Tipo         string
	Comando      *comandoProtocolo
	Confirmacion *confirmacionProtocolo
	Error        *errorProtocolo
	Snapshot     *snapshotProtocolo
}

func decodificarEstricto(data []byte, destino any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return fmt.Errorf("sobra más de un valor JSON")
		}
		return fmt.Errorf("contenido extra tras el JSON: %w", err)
	}
	return nil
}

func mapaJSON(data []byte) (map[string]json.RawMessage, error) {
	var objeto map[string]json.RawMessage
	if err := json.Unmarshal(data, &objeto); err != nil {
		return nil, err
	}
	if objeto == nil {
		return nil, fmt.Errorf("se esperaba un objeto JSON")
	}
	return objeto, nil
}

func validarClavesExactas(data []byte, donde string, esperadas ...string) error {
	objeto, err := mapaJSON(data)
	if err != nil {
		return fmt.Errorf("%s: %w", donde, err)
	}
	if len(objeto) != len(esperadas) {
		return fmt.Errorf("%s: %d campos, esperaba %d (%v)", donde, len(objeto), len(esperadas), esperadas)
	}
	for _, clave := range esperadas {
		if _, ok := objeto[clave]; !ok {
			return fmt.Errorf("%s: falta el campo %q", donde, clave)
		}
	}
	return nil
}

func decodificarMensaje(data []byte) (mensajeDecodificado, error) {
	var sobre struct {
		Tipo string `json:"tipo"`
	}
	if err := json.Unmarshal(data, &sobre); err != nil {
		return mensajeDecodificado{}, fmt.Errorf("mensaje JSON inválido: %w", err)
	}
	switch sobre.Tipo {
	case "comando":
		if err := validarClavesExactas(data, "comando", "tipo", "id", "nombre", "ronda_id", "version", "datos"); err != nil {
			return mensajeDecodificado{}, err
		}
		var cmd comandoProtocolo
		if err := decodificarEstricto(data, &cmd); err != nil {
			return mensajeDecodificado{}, fmt.Errorf("comando: %w", err)
		}
		if cmd.ID == "" || cmd.Nombre == "" {
			return mensajeDecodificado{}, fmt.Errorf("comando: id y nombre son obligatorios")
		}
		if cmd.Version < 0 {
			return mensajeDecodificado{}, fmt.Errorf("comando %s: version negativa", cmd.ID)
		}
		if err := validarDatosComando(cmd); err != nil {
			return mensajeDecodificado{}, err
		}
		return mensajeDecodificado{Tipo: cmd.Tipo, Comando: &cmd}, nil
	case "confirmacion":
		if err := validarClavesExactas(data, "confirmacion", "tipo", "id", "comando", "ronda_id", "revision"); err != nil {
			return mensajeDecodificado{}, err
		}
		var conf confirmacionProtocolo
		if err := decodificarEstricto(data, &conf); err != nil {
			return mensajeDecodificado{}, fmt.Errorf("confirmacion: %w", err)
		}
		if conf.ID == "" || conf.Comando == "" || conf.Revision <= 0 {
			return mensajeDecodificado{}, fmt.Errorf("confirmacion incompleta: %+v", conf)
		}
		return mensajeDecodificado{Tipo: conf.Tipo, Confirmacion: &conf}, nil
	case "error":
		if err := validarClavesExactas(data, "error", "tipo", "id", "codigo", "mensaje", "revision", "reintentable"); err != nil {
			return mensajeDecodificado{}, err
		}
		var fallo errorProtocolo
		if err := decodificarEstricto(data, &fallo); err != nil {
			return mensajeDecodificado{}, fmt.Errorf("error: %w", err)
		}
		if fallo.Codigo == "" || fallo.Mensaje == "" {
			return mensajeDecodificado{}, fmt.Errorf("error sin codigo o mensaje")
		}
		if fallo.Revision != nil && *fallo.Revision <= 0 {
			return mensajeDecodificado{}, fmt.Errorf("error con revision invalida")
		}
		return mensajeDecodificado{Tipo: fallo.Tipo, Error: &fallo}, nil
	case "snapshot":
		if err := validarClavesExactas(data, "snapshot",
			"tipo", "revision", "hora_servidor", "fase", "sala", "plazo", "progreso", "pausa",
			"lobby", "ronda", "resultado", "clasificacion", "tu"); err != nil {
			return mensajeDecodificado{}, err
		}
		var snap snapshotProtocolo
		if err := decodificarEstricto(data, &snap); err != nil {
			return mensajeDecodificado{}, fmt.Errorf("snapshot: %w", err)
		}
		if err := validarSnapshot(&snap); err != nil {
			return mensajeDecodificado{}, err
		}
		return mensajeDecodificado{Tipo: snap.Tipo, Snapshot: &snap}, nil
	default:
		return mensajeDecodificado{}, fmt.Errorf("tipo de mensaje desconocido: %q", sobre.Tipo)
	}
}

func validarDatosComando(cmd comandoProtocolo) error {
	if bytes.Equal(bytes.TrimSpace(cmd.Datos), []byte("null")) || len(bytes.TrimSpace(cmd.Datos)) == 0 {
		return fmt.Errorf("comando %s: datos debe ser un objeto", cmd.ID)
	}
	datos, err := mapaJSON(cmd.Datos)
	if err != nil {
		return fmt.Errorf("comando %s: datos: %w", cmd.ID, err)
	}
	switch cmd.Nombre {
	case "iniciar_partida", "pausar", "reanudar", "saltar_pregunta", "cerrar_ronda", "siguiente", "finalizar":
		if len(datos) != 0 {
			return fmt.Errorf("comando %s: datos debe ser {}", cmd.ID)
		}
	case "votar", "cambiar_voto":
		if len(datos) != 1 {
			return fmt.Errorf("comando %s: datos debe contener solo candidato_id", cmd.ID)
		}
		bruto, ok := datos["candidato_id"]
		if !ok {
			return fmt.Errorf("comando %s: falta candidato_id", cmd.ID)
		}
		var candidato string
		if err := json.Unmarshal(bruto, &candidato); err != nil || candidato == "" {
			return fmt.Errorf("comando %s: candidato_id invalido", cmd.ID)
		}
	case "aportar_pregunta":
		if len(datos) != 1 {
			return fmt.Errorf("comando %s: datos debe contener solo texto", cmd.ID)
		}
		bruto, ok := datos["texto"]
		if !ok {
			return fmt.Errorf("comando %s: falta texto", cmd.ID)
		}
		var texto string
		if err := json.Unmarshal(bruto, &texto); err != nil || strings.TrimSpace(texto) == "" {
			return fmt.Errorf("comando %s: texto invalido", cmd.ID)
		}
	default:
		return fmt.Errorf("comando desconocido: %q", cmd.Nombre)
	}
	return nil
}

func validarSnapshot(s *snapshotProtocolo) error {
	if s.Tipo != "snapshot" {
		return fmt.Errorf("tipo de snapshot = %q", s.Tipo)
	}
	if s.Revision < 1 {
		return fmt.Errorf("revision = %d", s.Revision)
	}
	hora, err := time.Parse(time.RFC3339Nano, s.HoraServidor)
	if err != nil || !strings.HasSuffix(s.HoraServidor, "Z") {
		return fmt.Errorf("hora_servidor invalida: %q", s.HoraServidor)
	}
	if !patronPIN.MatchString(s.Sala.Pin) {
		return fmt.Errorf("pin invalido: %q", s.Sala.Pin)
	}
	if s.Sala.Modalidad != "anfitrion_jugador" && s.Sala.Modalidad != "anfitrion_director" {
		return fmt.Errorf("modalidad invalida: %q", s.Sala.Modalidad)
	}
	if s.Sala.TemporizadorS != nil {
		switch *s.Sala.TemporizadorS {
		case 15, 30, 45, 60:
		default:
			return fmt.Errorf("temporizador_s invalido: %d", *s.Sala.TemporizadorS)
		}
	}
	if s.Sala.URLPublica != "/j/"+s.Sala.Pin {
		return fmt.Errorf("url_publica invalida: %q", s.Sala.URLPublica)
	}

	switch s.Fase {
	case "lobby", "turno_abierto", "pausa", "resultado", "espera_pregunta", "finalizado":
	default:
		return fmt.Errorf("fase invalida: %q", s.Fase)
	}

	if s.Pausa.Activa != (s.Fase == "pausa") {
		return fmt.Errorf("pausa.activa=%v incoherente con fase=%q", s.Pausa.Activa, s.Fase)
	}
	if s.Pausa.Activa {
		if s.Pausa.Desde == nil {
			return fmt.Errorf("pausa activa sin desde")
		}
		desde, err := time.Parse(time.RFC3339Nano, *s.Pausa.Desde)
		if err != nil || desde.After(hora) {
			return fmt.Errorf("pausa.desde invalido: %q", *s.Pausa.Desde)
		}
	} else if s.Pausa.Desde != nil {
		return fmt.Errorf("pausa inactiva con desde")
	}

	switch s.Tu.Rol {
	case "anfitrion_jugador", "anfitrion_director":
		if s.Sala.Modalidad != s.Tu.Rol {
			return fmt.Errorf("rol %q incoherente con modalidad %q", s.Tu.Rol, s.Sala.Modalidad)
		}
	case "jugador", "observador":
	default:
		return fmt.Errorf("rol invalido: %q", s.Tu.Rol)
	}

	esJugador := s.Tu.Rol == "jugador" || s.Tu.Rol == "anfitrion_jugador"
	esAnfitrion := s.Tu.Rol == "anfitrion_jugador" || s.Tu.Rol == "anfitrion_director"
	if esJugador {
		if s.Tu.Jugador == nil || s.Tu.Jugador.ID == "" || strings.TrimSpace(s.Tu.Jugador.Nombre) == "" ||
			!patronAvatar.MatchString(s.Tu.Jugador.Avatar) || !aspectoValido(s.Tu.Jugador.Aspecto) {
			return fmt.Errorf("tu.jugador invalido para rol %q", s.Tu.Rol)
		}
	} else if s.Tu.Jugador != nil {
		return fmt.Errorf("rol %q no debe tener tu.jugador", s.Tu.Rol)
	}
	if esAnfitrion != (s.Tu.Controles != nil) {
		return fmt.Errorf("controles incoherentes con rol %q", s.Tu.Rol)
	}
	aportarEsperado := s.Fase != "finalizado" && s.Tu.Rol != "observador"
	if s.Tu.PuedeAportar != aportarEsperado {
		return fmt.Errorf("puede_aportar=%v en fase %q y rol %q", s.Tu.PuedeAportar, s.Fase, s.Tu.Rol)
	}
	if s.Tu.PuedeVotar {
		if !esJugador || s.Fase != "turno_abierto" || s.Pausa.Activa || s.Ronda == nil {
			return fmt.Errorf("puede_votar=true invalido en fase %q y rol %q", s.Fase, s.Tu.Rol)
		}
	}

	switch s.Fase {
	case "lobby":
		if s.Plazo != nil || s.Ronda != nil || s.Resultado != nil || s.Clasificacion != nil {
			return fmt.Errorf("snapshot de lobby con campos de otra fase")
		}
		if s.Lobby == nil || len(s.Lobby.Jugadores) == 0 {
			return fmt.Errorf("lobby sin jugadores")
		}
		if err := validarLobby(s); err != nil {
			return err
		}
	case "turno_abierto":
		if s.Lobby != nil || s.Ronda == nil || s.Resultado != nil || s.Clasificacion != nil || s.Plazo == nil {
			return fmt.Errorf("snapshot de turno_abierto con campos incoherentes")
		}
		if err := validarRonda(s.Ronda); err != nil {
			return err
		}
		if err := validarPlazo(s, s.Plazo, false, hora); err != nil {
			return err
		}
		if s.Progreso != nil && s.Progreso.Total != len(s.Ronda.Candidatos) {
			return fmt.Errorf("progreso.total=%d no coincide con candidatos=%d", s.Progreso.Total, len(s.Ronda.Candidatos))
		}
	case "pausa":
		if s.Lobby != nil || s.Ronda == nil || s.Resultado != nil || s.Clasificacion != nil || s.Plazo == nil {
			return fmt.Errorf("snapshot de pausa con campos incoherentes")
		}
		if err := validarRonda(s.Ronda); err != nil {
			return err
		}
		if err := validarPlazo(s, s.Plazo, true, hora); err != nil {
			return err
		}
		if s.Progreso != nil && s.Progreso.Total != len(s.Ronda.Candidatos) {
			return fmt.Errorf("progreso.total=%d no coincide con candidatos=%d", s.Progreso.Total, len(s.Ronda.Candidatos))
		}
	case "resultado":
		if s.Lobby != nil || s.Ronda != nil || s.Resultado == nil || s.Clasificacion != nil || s.Plazo != nil {
			return fmt.Errorf("snapshot de resultado con campos incoherentes")
		}
		if err := validarResultado(s.Resultado); err != nil {
			return err
		}
	case "espera_pregunta":
		if s.Lobby != nil || s.Ronda != nil || s.Resultado != nil || s.Clasificacion != nil || s.Plazo != nil {
			return fmt.Errorf("snapshot de espera_pregunta con campos incoherentes")
		}
	case "finalizado":
		if s.Lobby != nil || s.Ronda != nil || s.Resultado != nil || s.Plazo != nil || len(s.Clasificacion) == 0 {
			return fmt.Errorf("snapshot finalizado con campos incoherentes")
		}
		if err := validarClasificacion(s.Clasificacion); err != nil {
			return err
		}
	}

	if s.Tu.Voto != nil {
		if !esJugador || (s.Fase != "turno_abierto" && s.Fase != "pausa") || s.Ronda == nil {
			return fmt.Errorf("tu.voto presente fuera de ronda activa o para rol sin voto")
		}
		if s.Tu.Voto.RondaID != s.Ronda.ID {
			return fmt.Errorf("tu.voto.ronda_id=%q no coincide con ronda=%q", s.Tu.Voto.RondaID, s.Ronda.ID)
		}
		if !contieneCandidato(s.Ronda.Candidatos, s.Tu.Voto.CandidatoID) {
			return fmt.Errorf("tu.voto.candidato_id=%q no esta en candidatos", s.Tu.Voto.CandidatoID)
		}
	}

	if esAnfitrion {
		if err := validarControles(s); err != nil {
			return err
		}
	}
	return nil
}

func validarLobby(s *snapshotProtocolo) error {
	nombres := make(map[string]bool, len(s.Lobby.Jugadores))
	anfitriones := 0
	for i, j := range s.Lobby.Jugadores {
		if j.ID == "" || strings.TrimSpace(j.Nombre) == "" || !patronAvatar.MatchString(j.Avatar) || !aspectoValido(j.Aspecto) {
			return fmt.Errorf("lobby.jugadores[%d] invalido", i)
		}
		clave := strings.ToLower(strings.Join(strings.Fields(j.Nombre), " "))
		if nombres[clave] {
			return fmt.Errorf("nombre duplicado en lobby: %q", j.Nombre)
		}
		nombres[clave] = true
		if j.Anfitrion {
			anfitriones++
		}
	}
	if s.Sala.Modalidad == "anfitrion_jugador" && anfitriones != 1 {
		return fmt.Errorf("lobby con modalidad anfitrion_jugador y %d anfitriones", anfitriones)
	}
	if s.Sala.Modalidad == "anfitrion_director" && anfitriones != 0 {
		return fmt.Errorf("lobby con modalidad anfitrion_director y %d anfitriones", anfitriones)
	}
	if len(s.Lobby.Jugadores) > 20 {
		return fmt.Errorf("lobby con %d jugadores", len(s.Lobby.Jugadores))
	}
	return nil
}

func validarRonda(r *rondaProtocolo) error {
	if r.ID == "" || r.Numero < 1 || strings.TrimSpace(r.Pregunta) == "" {
		return fmt.Errorf("ronda incompleta: %+v", r)
	}
	if len(r.Candidatos) == 0 {
		return fmt.Errorf("ronda sin candidatos")
	}
	vistos := make(map[string]bool, len(r.Candidatos))
	for _, c := range r.Candidatos {
		if c.ID == "" || strings.TrimSpace(c.Nombre) == "" || !patronAvatar.MatchString(c.Avatar) || !aspectoValido(c.Aspecto) {
			return fmt.Errorf("candidato invalido en ronda %q: %+v", r.ID, c)
		}
		if vistos[c.ID] {
			return fmt.Errorf("candidato duplicado en ronda: %q", c.ID)
		}
		vistos[c.ID] = true
	}
	return nil
}

func validarPlazo(s *snapshotProtocolo, p *plazoProtocolo, enPausa bool, hora time.Time) error {
	temporizada := s.Sala.TemporizadorS != nil
	switch p.Tipo {
	case "temporizado":
		if !temporizada {
			return fmt.Errorf("plazo temporizado en sala ilimitada")
		}
		if p.RestanteMS == nil || *p.RestanteMS < 0 || *p.RestanteMS > *s.Sala.TemporizadorS*1000 {
			return fmt.Errorf("restante_ms invalido: %v", p.RestanteMS)
		}
		if enPausa {
			if p.VenceEn != nil {
				return fmt.Errorf("plazo en pausa no debe tener vence_en")
			}
		} else {
			if p.VenceEn == nil {
				return fmt.Errorf("plazo abierto sin vence_en")
			}
			vence, err := time.Parse(time.RFC3339Nano, *p.VenceEn)
			if err != nil {
				return fmt.Errorf("vence_en invalido: %q", *p.VenceEn)
			}
			if vence.Sub(hora) != time.Duration(*p.RestanteMS)*time.Millisecond {
				return fmt.Errorf("vence_en y restante_ms incoherentes con hora_servidor")
			}
		}
	case "ilimitado":
		if temporizada {
			return fmt.Errorf("plazo ilimitado en sala temporizada")
		}
		if p.VenceEn != nil || p.RestanteMS != nil {
			return fmt.Errorf("plazo ilimitado con vencimiento o restante")
		}
	default:
		return fmt.Errorf("plazo.tipo invalido: %q", p.Tipo)
	}
	return nil
}

func validarResultado(r *resultadoProtocolo) error {
	if r.RondaID == "" {
		return fmt.Errorf("resultado sin ronda_id")
	}
	if strings.TrimSpace(r.Pregunta) == "" {
		return fmt.Errorf("resultado sin pregunta")
	}
	if len(r.Podio) > 3 {
		return fmt.Errorf("podio con %d entradas", len(r.Podio))
	}
	nombres := make(map[string]bool, len(r.Podio))
	for _, entrada := range r.Podio {
		if strings.TrimSpace(entrada.Nombre) == "" || !patronAvatar.MatchString(entrada.Avatar) {
			return fmt.Errorf("entrada de podio invalida: %+v", entrada)
		}
		if entrada.Porcentaje < 0 || entrada.Porcentaje > 100 {
			return fmt.Errorf("porcentaje invalido: %d", entrada.Porcentaje)
		}
		if !aspectoValido(entrada.Aspecto) || !reaccionValida(entrada.Reaccion) {
			return fmt.Errorf("aspecto o reaccion invalidos en podio: %+v", entrada)
		}
		if nombres[entrada.Nombre] {
			return fmt.Errorf("nombre duplicado en podio: %q", entrada.Nombre)
		}
		nombres[entrada.Nombre] = true
	}
	return nil
}

func validarClasificacion(clasificacion []clasificacionProtocolo) error {
	nombres := make(map[string]bool, len(clasificacion))
	for i, entrada := range clasificacion {
		if strings.TrimSpace(entrada.Nombre) == "" || !patronAvatar.MatchString(entrada.Avatar) || !aspectoValido(entrada.Aspecto) {
			return fmt.Errorf("entrada de clasificacion invalida: %+v", entrada)
		}
		if entrada.Aciertos < 0 || entrada.Posicion < 1 {
			return fmt.Errorf("posicion o aciertos invalidos: %+v", entrada)
		}
		if nombres[entrada.Nombre] {
			return fmt.Errorf("nombre duplicado en clasificacion: %q", entrada.Nombre)
		}
		nombres[entrada.Nombre] = true
		if i == 0 {
			if entrada.Posicion != 1 {
				return fmt.Errorf("la primera posicion debe ser 1")
			}
			continue
		}
		anterior := clasificacion[i-1]
		if entrada.Aciertos == anterior.Aciertos {
			if entrada.Posicion != anterior.Posicion {
				return fmt.Errorf("empate con posicion distinta: %+v", entrada)
			}
		} else {
			if entrada.Aciertos > anterior.Aciertos {
				return fmt.Errorf("clasificacion no ordenada por aciertos descendentes")
			}
			if entrada.Posicion != i+1 {
				return fmt.Errorf("posicion tras empate = %d, esperaba %d", entrada.Posicion, i+1)
			}
		}
	}
	return nil
}

func validarControles(s *snapshotProtocolo) error {
	var esperado controlesProtocolo
	switch s.Fase {
	case "lobby":
		esperado.Iniciar = s.Lobby != nil && len(s.Lobby.Jugadores) >= 3 && len(s.Lobby.Jugadores) <= 20
	case "turno_abierto":
		esperado.Pausar = true
		esperado.Saltar = true
		esperado.Finalizar = true
		esperado.CerrarRonda = s.Sala.TemporizadorS == nil
	case "pausa":
		esperado.Reanudar = true
		esperado.Saltar = true
		esperado.Finalizar = true
	case "resultado":
		esperado.Siguiente = true
		esperado.Finalizar = true
	case "espera_pregunta":
		esperado.Siguiente = s.Tu.Controles.Siguiente
		esperado.Finalizar = true
	case "finalizado":
	}
	if *s.Tu.Controles != esperado {
		return fmt.Errorf("controles=%+v, esperaba %+v en fase %q", *s.Tu.Controles, esperado, s.Fase)
	}
	return nil
}

func aspectoValido(aspecto string) bool {
	switch aspecto {
	case "feliz", "tirita", "ojo_morado", "vendas", "alma":
		return true
	default:
		return false
	}
}

func reaccionValida(reaccion string) bool {
	switch reaccion {
	case "palazo", "curacion", "ninguna":
		return true
	default:
		return false
	}
}

func contieneCandidato(candidatos []candidatoProtocolo, id string) bool {
	for _, c := range candidatos {
		if c.ID == id {
			return true
		}
	}
	return false
}

func validarClavesProhibidas(t *testing.T, data []byte, donde string, prohibidas ...string) {
	t.Helper()
	var valor any
	if err := json.Unmarshal(data, &valor); err != nil {
		t.Fatalf("%s: JSON inválido: %v", donde, err)
	}
	for _, clave := range clavesRecursivas(valor) {
		for _, prohibida := range prohibidas {
			if clave == prohibida {
				t.Errorf("%s: contiene la clave prohibida %q", donde, clave)
			}
		}
	}
}

func clavesRecursivas(valor any) []string {
	var claves []string
	switch v := valor.(type) {
	case map[string]any:
		for clave, sub := range v {
			claves = append(claves, clave)
			claves = append(claves, clavesRecursivas(sub)...)
		}
	case []any:
		for _, sub := range v {
			claves = append(claves, clavesRecursivas(sub)...)
		}
	}
	return claves
}

func TestProtocoloEjemplosValidos(t *testing.T) {
	entradas, err := os.ReadDir("testdata/protocol")
	if err != nil {
		t.Fatalf("leer testdata/protocol: %v", err)
	}
	requeridos := []string{"alta", "voto", "cambio", "pausa", "error", "resultado", "final"}
	vistos := make(map[string]bool, len(requeridos))
	for _, entrada := range entradas {
		if entrada.IsDir() || !strings.HasSuffix(entrada.Name(), ".json") {
			continue
		}
		caso := strings.TrimSuffix(entrada.Name(), ".json")
		vistos[caso] = true
		ruta := filepath.Join("testdata/protocol", entrada.Name())
		t.Run(caso, func(t *testing.T) {
			validarArchivoProtocolo(t, ruta, caso)
		})
	}
	for _, requerido := range requeridos {
		if !vistos[requerido] {
			t.Errorf("falta el ejemplo obligatorio testdata/protocol/%s.json", requerido)
		}
	}
}

func validarArchivoProtocolo(t *testing.T, ruta, casoEsperado string) {
	t.Helper()
	data, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer %s: %v", ruta, err)
	}
	if err := validarClavesExactas(data, "archivo", "version", "caso", "descripcion", "entrada", "salida"); err != nil {
		t.Fatal(err)
	}
	var archivo archivoProtocolo
	if err := decodificarEstricto(data, &archivo); err != nil {
		t.Fatalf("decodificar %s: %v", ruta, err)
	}
	if archivo.Version != 1 {
		t.Fatalf("version = %d, esperaba 1", archivo.Version)
	}
	if archivo.Caso != casoEsperado {
		t.Fatalf("caso = %q, no coincide con el fichero %q", archivo.Caso, casoEsperado)
	}
	if strings.TrimSpace(archivo.Descripcion) == "" {
		t.Fatal("descripcion vacía")
	}

	var bruto map[string]json.RawMessage
	if err := json.Unmarshal(data, &bruto); err != nil {
		t.Fatalf("mapa raíz: %v", err)
	}
	var entradaMapa, salidaMapa map[string]json.RawMessage
	if err := json.Unmarshal(bruto["entrada"], &entradaMapa); err != nil {
		t.Fatalf("mapa entrada: %v", err)
	}
	if err := json.Unmarshal(bruto["salida"], &salidaMapa); err != nil {
		t.Fatalf("mapa salida: %v", err)
	}

	var transporte string
	if err := json.Unmarshal(entradaMapa["transporte"], &transporte); err != nil {
		t.Fatalf("transporte: %v", err)
	}
	switch transporte {
	case "http":
		if err := validarClavesExactas(bruto["entrada"], "entrada", "transporte", "metodo", "ruta", "cuerpo"); err != nil {
			t.Fatal(err)
		}
		if err := validarClavesExactas(bruto["salida"], "salida", "estado", "cuerpo"); err != nil {
			t.Fatal(err)
		}
		if archivo.Entrada.Metodo == "" || archivo.Entrada.Ruta == "" || len(archivo.Entrada.Cuerpo) == 0 {
			t.Fatal("entrada HTTP incompleta")
		}
		if archivo.Salida.Estado < 200 || len(archivo.Salida.Cuerpo) == 0 {
			t.Fatal("salida HTTP incompleta")
		}
	case "ws":
		if err := validarClavesExactas(bruto["entrada"], "entrada", "transporte", "ruta", "mensaje"); err != nil {
			t.Fatal(err)
		}
		if err := validarClavesExactas(bruto["salida"], "salida", "mensajes"); err != nil {
			t.Fatal(err)
		}
		if archivo.Entrada.Ruta == "" || len(archivo.Entrada.Mensaje) == 0 {
			t.Fatal("entrada WS incompleta")
		}
		if len(archivo.Salida.Mensajes) == 0 {
			t.Fatal("salida WS sin mensajes")
		}
	default:
		t.Fatalf("transporte desconocido: %q", transporte)
	}

	if casoEsperado != "alta" {
		prohibidas := []string{
			"votos", "total_votos", "abstenciones", "distribucion", "autor", "autores",
			"credencial", "secretos", "token", "pendientes", "siguiente_pregunta",
			"ego", "dano", "daño", "delta", "deltas",
		}
		if casoEsperado != "resultado" {
			prohibidas = append(prohibidas, "reaccion")
			if bytes.Contains(bruto["salida"], []byte("palazo")) || bytes.Contains(bruto["salida"], []byte("curacion")) {
				t.Errorf("%s: reacción anticipada fuera del podio", ruta)
			}
		}
		validarClavesProhibidas(t, bruto["salida"], "salida", prohibidas...)
		if bytes.Contains(bruto["salida"], []byte(`"sr_`)) {
			t.Errorf("%s: la salida no debe contener credenciales", ruta)
		}
	}

	switch casoEsperado {
	case "alta":
		validarAlta(t, archivo)
	case "voto":
		validarVoto(t, archivo)
	case "cambio":
		validarCambio(t, archivo)
	case "pausa":
		validarPausa(t, archivo)
	case "error":
		validarError(t, archivo)
	case "resultado":
		validarResultadoCaso(t, archivo, bruto["salida"])
	case "final":
		validarFinal(t, archivo, bruto["salida"])
	}
}

func validarAlta(t *testing.T, archivo archivoProtocolo) {
	t.Helper()
	if archivo.Entrada.Transporte != "http" {
		t.Fatalf("transporte de alta = %q", archivo.Entrada.Transporte)
	}
	if archivo.Entrada.Metodo != "POST" {
		t.Fatalf("metodo de alta = %q", archivo.Entrada.Metodo)
	}
	if !strings.HasPrefix(archivo.Entrada.Ruta, "/api/salas/") || !strings.HasSuffix(archivo.Entrada.Ruta, "/jugadores") {
		t.Fatalf("ruta de alta inesperada: %q", archivo.Entrada.Ruta)
	}
	var cuerpo struct {
		Nombre string `json:"nombre"`
		Avatar string `json:"avatar"`
	}
	if err := validarClavesExactas(archivo.Entrada.Cuerpo, "entrada.cuerpo", "nombre", "avatar"); err != nil {
		t.Fatal(err)
	}
	if err := decodificarEstricto(archivo.Entrada.Cuerpo, &cuerpo); err != nil {
		t.Fatalf("cuerpo de alta: %v", err)
	}
	if strings.TrimSpace(cuerpo.Nombre) == "" || !patronAvatar.MatchString(cuerpo.Avatar) {
		t.Fatalf("cuerpo de alta invalido: %+v", cuerpo)
	}
	if archivo.Salida.Estado != 201 {
		t.Fatalf("estado de alta = %d, esperaba 201", archivo.Salida.Estado)
	}
	if err := validarClavesExactas(archivo.Salida.Cuerpo, "salida.cuerpo", "credencial", "snapshot"); err != nil {
		t.Fatal(err)
	}
	var respuesta respuestaAltaHTTP
	if err := decodificarEstricto(archivo.Salida.Cuerpo, &respuesta); err != nil {
		t.Fatalf("respuesta de alta: %v", err)
	}
	if !strings.HasPrefix(respuesta.Credencial, "sr_") || len(respuesta.Credencial) < 32 {
		t.Fatalf("credencial de alta invalida: %q", respuesta.Credencial)
	}
	if strings.Contains(respuesta.Credencial, respuesta.Snapshot.Sala.Pin) {
		t.Fatal("la credencial no debe derivarse del PIN")
	}
	if strings.Contains(archivo.Entrada.Ruta, respuesta.Credencial) {
		t.Fatal("la ruta no debe contener la credencial")
	}
	snapshotJSON, err := json.Marshal(respuesta.Snapshot)
	if err != nil {
		t.Fatalf("serializar snapshot de alta: %v", err)
	}
	if bytes.Contains(snapshotJSON, []byte(respuesta.Credencial)) {
		t.Fatal("el snapshot no debe contener la credencial")
	}
	if bytes.Contains(snapshotJSON, []byte("sr_")) {
		t.Fatal("el snapshot no debe contener secretos con prefijo sr_")
	}
	snap := &respuesta.Snapshot
	if snap.Fase != "lobby" || snap.Tu.Rol != "jugador" {
		t.Fatalf("snapshot de alta inesperado: fase=%q rol=%q", snap.Fase, snap.Tu.Rol)
	}
	if snap.Lobby == nil || len(snap.Lobby.Jugadores) < 3 {
		t.Fatal("snapshot de alta sin lobby valido")
	}
	if snap.Tu.Jugador == nil || snap.Tu.Jugador.Nombre != cuerpo.Nombre || snap.Tu.Jugador.Avatar != cuerpo.Avatar ||
		snap.Tu.Jugador.Aspecto != "feliz" {
		t.Fatalf("tu.jugador de alta no coincide con el cuerpo: %+v", snap.Tu.Jugador)
	}
	if !snap.Tu.PuedeAportar || snap.Tu.PuedeVotar || snap.Tu.Voto != nil || snap.Tu.Controles != nil {
		t.Fatalf("tu de alta inesperado: %+v", snap.Tu)
	}
}

func decodificarComandoYRespuesta(t *testing.T, archivo archivoProtocolo) (*comandoProtocolo, []mensajeDecodificado) {
	t.Helper()
	if archivo.Entrada.Transporte != "ws" {
		t.Fatalf("transporte = %q, esperaba ws", archivo.Entrada.Transporte)
	}
	if err := validarClavesExactas(archivo.Entrada.Mensaje, "entrada.mensaje", "tipo", "id", "nombre", "ronda_id", "version", "datos"); err != nil {
		t.Fatal(err)
	}
	mensaje, err := decodificarMensaje(archivo.Entrada.Mensaje)
	if err != nil {
		t.Fatalf("mensaje de entrada: %v", err)
	}
	if mensaje.Comando == nil {
		t.Fatalf("la entrada debe ser un comando, es %q", mensaje.Tipo)
	}
	salida := make([]mensajeDecodificado, 0, len(archivo.Salida.Mensajes))
	for i, bruto := range archivo.Salida.Mensajes {
		decodificado, err := decodificarMensaje(bruto)
		if err != nil {
			t.Fatalf("salida.mensajes[%d]: %v", i, err)
		}
		salida = append(salida, decodificado)
	}
	return mensaje.Comando, salida
}

func exigirConfirmacionYSnapshot(t *testing.T, cmd *comandoProtocolo, salida []mensajeDecodificado) (*confirmacionProtocolo, *snapshotProtocolo) {
	t.Helper()
	if len(salida) != 2 {
		t.Fatalf("salida con %d mensajes, esperaba confirmacion y snapshot", len(salida))
	}
	if salida[0].Confirmacion == nil || salida[1].Snapshot == nil {
		t.Fatalf("orden de salida inesperado: %q y %q", salida[0].Tipo, salida[1].Tipo)
	}
	conf := salida[0].Confirmacion
	snap := salida[1].Snapshot
	if conf.ID != cmd.ID || conf.Comando != cmd.Nombre {
		t.Fatalf("confirmacion %+v no corresponde al comando %+v", conf, cmd)
	}
	if conf.Revision != snap.Revision {
		t.Fatalf("revision de confirmacion %d != snapshot %d", conf.Revision, snap.Revision)
	}
	if conf.RondaID == nil || cmd.RondaID == nil || *conf.RondaID != *cmd.RondaID {
		t.Fatalf("ronda de confirmacion no coincide con el comando")
	}
	if snap.Revision <= cmd.Version {
		t.Fatalf("la revision del snapshot (%d) debe ser mayor que version (%d)", snap.Revision, cmd.Version)
	}
	return conf, snap
}

func validarVoto(t *testing.T, archivo archivoProtocolo) {
	t.Helper()
	cmd, salida := decodificarComandoYRespuesta(t, archivo)
	if cmd.Nombre != "votar" || cmd.RondaID == nil {
		t.Fatalf("comando de voto inesperado: %+v", cmd)
	}
	_, snap := exigirConfirmacionYSnapshot(t, cmd, salida)
	if snap.Fase != "turno_abierto" || snap.Ronda == nil || snap.Ronda.ID != *cmd.RondaID {
		t.Fatalf("snapshot de voto fuera de turno abierto: %+v", snap)
	}
	if snap.Tu.Voto == nil {
		t.Fatal("el votante debe recibir su propio tu.voto")
	}
	var datos struct {
		CandidatoID string `json:"candidato_id"`
	}
	if err := decodificarEstricto(cmd.Datos, &datos); err != nil {
		t.Fatalf("datos de voto: %v", err)
	}
	if snap.Tu.Voto.CandidatoID != datos.CandidatoID || snap.Tu.Voto.RondaID != snap.Ronda.ID {
		t.Fatalf("tu.voto %+v no coincide con el comando", snap.Tu.Voto)
	}
	if !snap.Tu.PuedeVotar {
		t.Fatal("el votante debe poder cambiar su voto en turno abierto")
	}
	if snap.Tu.Controles != nil {
		t.Fatal("un jugador no debe recibir controles de anfitrion")
	}
	if snap.Progreso == nil || *snap.Progreso != (progresoProtocolo{Emitidos: 1, Total: 5}) {
		t.Fatalf("progreso agregado tras el voto inesperado: %+v", snap.Progreso)
	}
}

func validarCambio(t *testing.T, archivo archivoProtocolo) {
	t.Helper()
	cmd, salida := decodificarComandoYRespuesta(t, archivo)
	if cmd.Nombre != "cambiar_voto" || cmd.RondaID == nil {
		t.Fatalf("comando de cambio inesperado: %+v", cmd)
	}
	_, snap := exigirConfirmacionYSnapshot(t, cmd, salida)
	if snap.Fase != "turno_abierto" || snap.Ronda == nil || snap.Tu.Voto == nil {
		t.Fatalf("snapshot de cambio invalido: %+v", snap)
	}
	var datos struct {
		CandidatoID string `json:"candidato_id"`
	}
	if err := decodificarEstricto(cmd.Datos, &datos); err != nil {
		t.Fatalf("datos de cambio: %v", err)
	}
	if snap.Tu.Voto.CandidatoID != datos.CandidatoID {
		t.Fatalf("tu.voto tras cambio = %q, esperaba %q", snap.Tu.Voto.CandidatoID, datos.CandidatoID)
	}
	if !snap.Tu.PuedeVotar || snap.Tu.Controles != nil {
		t.Fatal("salida de cambio con permisos inesperados")
	}
	if snap.Progreso == nil || *snap.Progreso != (progresoProtocolo{Emitidos: 1, Total: 5}) {
		t.Fatalf("el cambio de voto no debe duplicar el progreso: %+v", snap.Progreso)
	}
}

func validarPausa(t *testing.T, archivo archivoProtocolo) {
	t.Helper()
	cmd, salida := decodificarComandoYRespuesta(t, archivo)
	if cmd.Nombre != "pausar" || cmd.RondaID == nil {
		t.Fatalf("comando de pausa inesperado: %+v", cmd)
	}
	_, snap := exigirConfirmacionYSnapshot(t, cmd, salida)
	if snap.Fase != "pausa" || !snap.Pausa.Activa || snap.Pausa.Desde == nil {
		t.Fatalf("snapshot de pausa invalido: fase=%q pausa=%+v", snap.Fase, snap.Pausa)
	}
	if snap.Plazo == nil || snap.Plazo.Tipo != "temporizado" || snap.Plazo.VenceEn != nil || snap.Plazo.RestanteMS == nil || *snap.Plazo.RestanteMS != 7000 {
		t.Fatalf("plazo congelado inesperado: %+v", snap.Plazo)
	}
	if snap.Tu.Rol != "anfitrion_jugador" || snap.Tu.Voto == nil || snap.Tu.Voto.CandidatoID != "j-maria" {
		t.Fatalf("el anfitrion debe conservar su voto propio en pausa: %+v", snap.Tu)
	}
	if snap.Tu.PuedeVotar {
		t.Fatal("no se puede votar en pausa")
	}
	if snap.Tu.Controles == nil || !snap.Tu.Controles.Reanudar || !snap.Tu.Controles.Saltar || !snap.Tu.Controles.Finalizar {
		t.Fatalf("controles de pausa inesperados: %+v", snap.Tu.Controles)
	}
	if snap.Progreso == nil || *snap.Progreso != (progresoProtocolo{Emitidos: 2, Total: 5}) {
		t.Fatalf("progreso congelado en pausa inesperado: %+v", snap.Progreso)
	}
}

func validarError(t *testing.T, archivo archivoProtocolo) {
	t.Helper()
	cmd, salida := decodificarComandoYRespuesta(t, archivo)
	if cmd.Nombre != "cambiar_voto" {
		t.Fatalf("comando de error inesperado: %+v", cmd)
	}
	if len(salida) != 1 || salida[0].Error == nil {
		t.Fatalf("la salida de error debe contener solo un error, tiene %d mensajes", len(salida))
	}
	fallo := salida[0].Error
	if fallo.ID == nil || *fallo.ID != cmd.ID {
		t.Fatalf("error.id = %v, esperaba %q", fallo.ID, cmd.ID)
	}
	if fallo.Codigo != "turno_en_pausa" {
		t.Fatalf("codigo = %q, esperaba turno_en_pausa", fallo.Codigo)
	}
	if fallo.Revision == nil || *fallo.Revision != cmd.Version {
		t.Fatalf("un rechazo no debe cambiar la revision: error=%v version=%d", fallo.Revision, cmd.Version)
	}
	if !fallo.Reintentable {
		t.Fatal("turno_en_pausa debe ser reintentable al reanudar")
	}
	if strings.TrimSpace(fallo.Mensaje) == "" {
		t.Fatal("error sin mensaje para la persona usuaria")
	}
}

func validarResultadoCaso(t *testing.T, archivo archivoProtocolo, salidaBruta json.RawMessage) {
	t.Helper()
	cmd, salida := decodificarComandoYRespuesta(t, archivo)
	if cmd.Nombre != "cerrar_ronda" {
		t.Fatalf("comando de resultado inesperado: %+v", cmd)
	}
	_, snap := exigirConfirmacionYSnapshot(t, cmd, salida)
	if snap.Fase != "resultado" || snap.Resultado == nil || snap.Ronda != nil || snap.Clasificacion != nil || snap.Plazo != nil {
		t.Fatalf("snapshot de resultado inesperado: %+v", snap)
	}
	if snap.Tu.Voto != nil {
		t.Fatal("el resultado no debe exponer votos individuales")
	}
	if snap.Tu.Controles == nil || !snap.Tu.Controles.Siguiente || !snap.Tu.Controles.Finalizar {
		t.Fatalf("controles de resultado inesperados: %+v", snap.Tu.Controles)
	}
	if snap.Resultado.RondaID != "r-1" {
		t.Fatalf("ronda_id de resultado inesperado: %q", snap.Resultado.RondaID)
	}
	podio := snap.Resultado.Podio
	if len(podio) != 3 ||
		podio[0].Nombre != "María" || podio[0].Porcentaje != 60 ||
		podio[1].Nombre != "Héctor" || podio[1].Porcentaje != 20 ||
		podio[2].Nombre != "Pablo" || podio[2].Porcentaje != 20 {
		t.Fatalf("podio de resultado inesperado: %+v", podio)
	}
	for _, entrada := range podio {
		if entrada.Aspecto != "feliz" || entrada.Reaccion != "ninguna" {
			t.Fatalf("aspecto o reaccion inesperados en podio neutro: %+v", entrada)
		}
	}
	validarClavesProhibidas(t, salidaBruta, "resultado",
		"votos", "total_votos", "abstenciones", "distribucion", "autor", "autores",
		"credencial", "secretos", "token", "puntos", "aciertos", "ranking", "marcador",
		"pregunta_pendiente", "pendientes", "siguiente_pregunta",
		"ego", "dano", "daño", "delta", "deltas")
}

func validarFinal(t *testing.T, archivo archivoProtocolo, salidaBruta json.RawMessage) {
	t.Helper()
	cmd, salida := decodificarComandoYRespuesta(t, archivo)
	if cmd.Nombre != "finalizar" || cmd.RondaID != nil {
		t.Fatalf("comando de final inesperado: %+v", cmd)
	}
	if len(salida) != 2 || salida[0].Confirmacion == nil || salida[1].Snapshot == nil {
		t.Fatal("el final debe devolver confirmacion y snapshot")
	}
	conf := salida[0].Confirmacion
	snap := salida[1].Snapshot
	if conf.ID != cmd.ID || conf.Comando != "finalizar" || conf.RondaID != nil || conf.Revision != snap.Revision {
		t.Fatalf("confirmacion de final inesperada: %+v", conf)
	}
	if snap.Revision <= cmd.Version {
		t.Fatalf("revision final %d no aumenta respecto a version %d", snap.Revision, cmd.Version)
	}
	if snap.Fase != "finalizado" || snap.Ronda != nil || snap.Resultado != nil || snap.Plazo != nil {
		t.Fatalf("snapshot final invalido: %+v", snap)
	}
	if snap.Tu.Voto != nil || snap.Tu.PuedeVotar || snap.Tu.PuedeAportar {
		t.Fatalf("el final no debe permitir acciones: %+v", snap.Tu)
	}
	if snap.Tu.Controles == nil || snap.Tu.Controles.Iniciar || snap.Tu.Controles.Pausar ||
		snap.Tu.Controles.Reanudar || snap.Tu.Controles.Saltar || snap.Tu.Controles.CerrarRonda ||
		snap.Tu.Controles.Siguiente || snap.Tu.Controles.Finalizar {
		t.Fatalf("controles finales inesperados: %+v", snap.Tu.Controles)
	}
	esperado := []clasificacionProtocolo{
		{Posicion: 1, Nombre: "Héctor", Avatar: "zorro", Aspecto: "feliz", Aciertos: 1},
		{Posicion: 1, Nombre: "María", Avatar: "lechuza", Aspecto: "feliz", Aciertos: 1},
		{Posicion: 1, Nombre: "Laura", Avatar: "tortuga", Aspecto: "feliz", Aciertos: 1},
		{Posicion: 4, Nombre: "Pablo", Avatar: "oso", Aspecto: "feliz", Aciertos: 0},
		{Posicion: 4, Nombre: "Carlos", Avatar: "gato", Aspecto: "feliz", Aciertos: 0},
	}
	if len(snap.Clasificacion) != len(esperado) {
		t.Fatalf("clasificacion con %d entradas, esperaba %d", len(snap.Clasificacion), len(esperado))
	}
	for i := range esperado {
		if snap.Clasificacion[i] != esperado[i] {
			t.Fatalf("clasificacion[%d] = %+v, esperaba %+v", i, snap.Clasificacion[i], esperado[i])
		}
	}
	validarClavesProhibidas(t, salidaBruta, "final",
		"votos", "total_votos", "abstenciones", "distribucion", "autor", "autores",
		"credencial", "secretos", "token", "ranking", "marcador",
		"pregunta_pendiente", "pendientes", "siguiente_pregunta")
	if bytes.Contains(salidaBruta, []byte(`"pregunta"`)) {
		t.Error("el snapshot final no debe contener preguntas")
	}
}
