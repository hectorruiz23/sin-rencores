package dominio

import "time"

const formatoHoraServidor = "2006-01-02T15:04:05.000Z"

// Snapshot es la proyección completa de una sala para una sesión y una fase.
// Es la única forma serializable de estado que se envía a un cliente.
type Snapshot struct {
	Tipo          string                  `json:"tipo"`
	Revision      int                     `json:"revision"`
	HoraServidor  string                  `json:"hora_servidor"`
	Fase          Fase                    `json:"fase"`
	Sala          SalaSnapshot            `json:"sala"`
	Plazo         *PlazoSnapshot          `json:"plazo"`
	Progreso      *ProgresoSnapshot       `json:"progreso"`
	Pausa         PausaSnapshot           `json:"pausa"`
	Lobby         *LobbySnapshot          `json:"lobby"`
	Ronda         *RondaSnapshot          `json:"ronda"`
	Resultado     *ResultadoSnapshot      `json:"resultado"`
	Clasificacion []ClasificacionSnapshot `json:"clasificacion"`
	Tu            TuSnapshot              `json:"tu"`
}

// SalaSnapshot contiene los datos públicos de la sala; nunca credenciales.
type SalaSnapshot struct {
	Pin           string    `json:"pin"`
	Modalidad     Modalidad `json:"modalidad"`
	TemporizadorS *int      `json:"temporizador_s"`
	URLPublica    string    `json:"url_publica"`
}

// PlazoSnapshot describe el temporizador visible de la ronda activa.
type PlazoSnapshot struct {
	Tipo       string  `json:"tipo"`
	VenceEn    *string `json:"vence_en"`
	RestanteMS *int    `json:"restante_ms"`
}

// ProgresoSnapshot resume cuántos votantes congelados de la ronda ya han
// emitido su voto. Es un agregado sin atribución: no dice quién ni a quién.
type ProgresoSnapshot struct {
	Emitidos int `json:"emitidos"`
	Total    int `json:"total"`
}

// PausaSnapshot indica si la sala está en pausa y desde cuándo.
type PausaSnapshot struct {
	Activa bool    `json:"activa"`
	Desde  *string `json:"desde"`
}

// LobbySnapshot lista los jugadores en orden de entrada.
type LobbySnapshot struct {
	Jugadores []JugadorLobbySnapshot `json:"jugadores"`
}

// JugadorLobbySnapshot es una fila del lobby.
type JugadorLobbySnapshot struct {
	ID        string  `json:"id"`
	Nombre    string  `json:"nombre"`
	Avatar    string  `json:"avatar"`
	Aspecto   Aspecto `json:"aspecto"`
	Anfitrion bool    `json:"anfitrion"`
}

// RondaSnapshot muestra la pregunta activa y sus candidatos congelados.
type RondaSnapshot struct {
	ID         string            `json:"id"`
	Numero     int               `json:"numero"`
	Pregunta   string            `json:"pregunta"`
	Candidatos []JugadorSnapshot `json:"candidatos"`
}

// JugadorSnapshot es la identidad pública de un participante.
type JugadorSnapshot struct {
	ID      string  `json:"id"`
	Nombre  string  `json:"nombre"`
	Avatar  string  `json:"avatar"`
	Aspecto Aspecto `json:"aspecto"`
}

// ResultadoSnapshot es el podio público agregado de una ronda cerrada.
type ResultadoSnapshot struct {
	RondaID  string          `json:"ronda_id"`
	Pregunta string          `json:"pregunta"`
	Podio    []PodioSnapshot `json:"podio"`
}

// PodioSnapshot es una entrada pública del podio.
type PodioSnapshot struct {
	Nombre     string   `json:"nombre"`
	Avatar     string   `json:"avatar"`
	Porcentaje int      `json:"porcentaje"`
	Aspecto    Aspecto  `json:"aspecto"`
	Reaccion   Reaccion `json:"reaccion"`
}

// ClasificacionSnapshot es una fila de la clasificación final.
type ClasificacionSnapshot struct {
	Posicion int     `json:"posicion"`
	Nombre   string  `json:"nombre"`
	Avatar   string  `json:"avatar"`
	Aspecto  Aspecto `json:"aspecto"`
	Aciertos int     `json:"aciertos"`
}

// TuSnapshot es la vista propia de la sesión que recibe el snapshot.
type TuSnapshot struct {
	Rol          Rol                `json:"rol"`
	Jugador      *JugadorSnapshot   `json:"jugador"`
	Voto         *VotoSnapshot      `json:"voto"`
	PuedeVotar   bool               `json:"puede_votar"`
	PuedeAportar bool               `json:"puede_aportar"`
	Controles    *ControlesSnapshot `json:"controles"`
}

// VotoSnapshot es el voto propio de un votante en la ronda activa.
type VotoSnapshot struct {
	RondaID     string `json:"ronda_id"`
	CandidatoID string `json:"candidato_id"`
}

// ControlesSnapshot son los controles disponibles del anfitrión.
type ControlesSnapshot struct {
	Iniciar     bool `json:"iniciar"`
	Pausar      bool `json:"pausar"`
	Reanudar    bool `json:"reanudar"`
	Saltar      bool `json:"saltar"`
	CerrarRonda bool `json:"cerrar_ronda"`
	Siguiente   bool `json:"siguiente"`
	Finalizar   bool `json:"finalizar"`
}

// Proyectar construye por lista blanca el snapshot de una sesión concreta a
// partir del estado autoritativo y la hora del servidor. No muta el estado y
// devuelve false si la sesión no existe en la sala.
func Proyectar(e Estado, sesionID string, ahora time.Time) (Snapshot, bool) {
	sesion, existe := e.buscarSesion(sesionID)
	if !existe {
		return Snapshot{}, false
	}

	snap := Snapshot{
		Tipo:         "snapshot",
		Revision:     e.Revision,
		HoraServidor: formatearHora(ahora),
		Fase:         e.Fase,
		Sala: SalaSnapshot{
			Pin:           e.PIN,
			Modalidad:     e.Modalidad,
			TemporizadorS: copiarTemporizador(e.TemporizadorS),
			URLPublica:    "/j/" + e.PIN,
		},
		Pausa: PausaSnapshot{Activa: e.Fase == FasePausa},
	}
	if e.Fase == FasePausa {
		if !e.PausaDesde.IsZero() {
			desde := formatearHora(e.PausaDesde)
			snap.Pausa.Desde = &desde
		}
	}

	switch e.Fase {
	case FaseLobby:
		snap.Lobby = proyectarLobby(e)
	case FaseTurnoAbierto, FasePausa:
		snap.Ronda = proyectarRonda(e)
		snap.Plazo = proyectarPlazo(e, ahora)
		snap.Progreso = proyectarProgreso(e)
	case FaseResultado:
		snap.Resultado = proyectarResultado(e)
	case FaseFinalizado:
		snap.Clasificacion = proyectarClasificacion(e)
	}

	snap.Tu = proyectarTu(e, sesion, ahora)
	return snap, true
}

func formatearHora(t time.Time) string {
	return t.UTC().Format(formatoHoraServidor)
}

func proyectarLobby(e Estado) *LobbySnapshot {
	jugadores := make([]JugadorLobbySnapshot, 0, len(e.Jugadores))
	for _, j := range e.Jugadores {
		anfitrion := false
		for _, s := range e.Sesiones {
			if s.JugadorID == j.ID && s.Rol == RolAnfitrionJugador {
				anfitrion = true
				break
			}
		}
		jugadores = append(jugadores, JugadorLobbySnapshot{
			ID:        j.ID,
			Nombre:    j.Nombre,
			Avatar:    j.Avatar,
			Aspecto:   aspectoDesdeEgo(j.ego),
			Anfitrion: anfitrion,
		})
	}
	return &LobbySnapshot{Jugadores: jugadores}
}

func proyectarRonda(e Estado) *RondaSnapshot {
	if e.Ronda == nil {
		return nil
	}
	candidatos := make([]JugadorSnapshot, 0, len(e.Ronda.Candidatos))
	for _, id := range e.Ronda.Candidatos {
		if jugador, existe := e.BuscarJugador(id); existe {
			candidatos = append(candidatos, JugadorSnapshot{
				ID:      jugador.ID,
				Nombre:  jugador.Nombre,
				Avatar:  jugador.Avatar,
				Aspecto: aspectoDesdeEgo(jugador.ego),
			})
		}
	}
	return &RondaSnapshot{
		ID:         e.Ronda.ID,
		Numero:     e.Ronda.Numero,
		Pregunta:   e.Ronda.Pregunta,
		Candidatos: candidatos,
	}
}

func proyectarPlazo(e Estado, ahora time.Time) *PlazoSnapshot {
	if e.TemporizadorS == nil {
		return &PlazoSnapshot{Tipo: "ilimitado"}
	}
	plazo := &PlazoSnapshot{Tipo: "temporizado"}
	if e.Fase == FasePausa {
		restante := int(e.RestanteMS)
		if restante < 0 {
			restante = 0
		}
		plazo.RestanteMS = &restante
		return plazo
	}
	if !e.VenceEn.IsZero() {
		// El protocolo publica horas con resolución de milisegundos y
		// restante_ms debe ser coherente con esa misma resolución.
		vence := formatearHora(e.VenceEn)
		plazo.VenceEn = &vence
		venceMS := e.VenceEn.UTC().Truncate(time.Millisecond)
		ahoraMS := ahora.UTC().Truncate(time.Millisecond)
		restante := int(venceMS.Sub(ahoraMS).Milliseconds())
		if restante < 0 {
			restante = 0
		}
		plazo.RestanteMS = &restante
	}
	return plazo
}

func proyectarProgreso(e Estado) *ProgresoSnapshot {
	if e.Ronda == nil {
		return nil
	}
	return &ProgresoSnapshot{
		Emitidos: len(e.Ronda.votos),
		Total:    len(e.Ronda.Votantes),
	}
}

func proyectarResultado(e Estado) *ResultadoSnapshot {
	if e.Resultado == nil {
		return nil
	}
	podio := make([]PodioSnapshot, 0, len(e.Resultado.Podio))
	for _, entrada := range e.Resultado.Podio {
		if len(podio) == 3 {
			break
		}
		aspecto := AspectoFeliz
		if jugador, existe := e.BuscarJugador(entrada.JugadorID); existe {
			aspecto = aspectoDesdeEgo(jugador.ego)
		}
		reaccion := ReaccionNinguna
		if contieneID(e.Resultado.afectados, entrada.JugadorID) {
			reaccion = e.Resultado.reaccion
		}
		podio = append(podio, PodioSnapshot{
			Nombre:     entrada.Nombre,
			Avatar:     entrada.Avatar,
			Porcentaje: entrada.Porcentaje,
			Aspecto:    aspecto,
			Reaccion:   reaccion,
		})
	}
	return &ResultadoSnapshot{
		RondaID:  e.Resultado.rondaID,
		Pregunta: e.Resultado.Pregunta,
		Podio:    podio,
	}
}

func proyectarClasificacion(e Estado) []ClasificacionSnapshot {
	clasificacion := make([]ClasificacionSnapshot, 0, len(e.Clasificacion))
	for _, entrada := range e.Clasificacion {
		aspecto := AspectoFeliz
		if jugador, existe := e.BuscarJugador(entrada.JugadorID); existe {
			aspecto = aspectoDesdeEgo(jugador.ego)
		}
		clasificacion = append(clasificacion, ClasificacionSnapshot{
			Posicion: entrada.Posicion,
			Nombre:   entrada.Nombre,
			Avatar:   entrada.Avatar,
			Aspecto:  aspecto,
			Aciertos: entrada.Aciertos,
		})
	}
	return clasificacion
}

func proyectarTu(e Estado, sesion Sesion, ahora time.Time) TuSnapshot {
	tu := TuSnapshot{
		Rol:          sesion.Rol,
		PuedeAportar: rolPuedeAportar(sesion.Rol) && e.Fase != FaseFinalizado,
	}

	esJugadorParticipante := sesion.EsJugadorParticipante() &&
		(sesion.Rol == RolJugador || sesion.Rol == RolAnfitrionJugador) &&
		sesion.JugadorID != ""
	var jugador Jugador
	jugadorExiste := false
	if esJugadorParticipante {
		jugador, jugadorExiste = e.BuscarJugador(sesion.JugadorID)
		if jugadorExiste {
			tu.Jugador = &JugadorSnapshot{
				ID:      jugador.ID,
				Nombre:  jugador.Nombre,
				Avatar:  jugador.Avatar,
				Aspecto: aspectoDesdeEgo(jugador.ego),
			}
		}
	}

	if esJugadorParticipante && jugadorExiste &&
		(e.Fase == FaseTurnoAbierto || e.Fase == FasePausa) && e.Ronda != nil {
		if candidatoID, voto := e.Ronda.votos[sesion.JugadorID]; voto {
			tu.Voto = &VotoSnapshot{RondaID: e.Ronda.ID, CandidatoID: candidatoID}
		}
	}

	if esJugadorParticipante && jugadorExiste &&
		e.Fase == FaseTurnoAbierto && e.Ronda != nil &&
		sesion.Conectada && jugador.Conectado &&
		e.Ronda.IncluyeVotante(sesion.JugadorID) {
		vigente := e.TemporizadorS == nil || (!e.VenceEn.IsZero() && ahora.Before(e.VenceEn))
		tu.PuedeVotar = vigente
	}

	if sesion.EsAnfitrion() {
		tu.Controles = proyectarControles(e)
	}
	return tu
}

func proyectarControles(e Estado) *ControlesSnapshot {
	controles := &ControlesSnapshot{}
	switch e.Fase {
	case FaseLobby:
		activos := e.CantidadJugadoresActivos()
		controles.Iniciar = activos >= MinJugadores && activos <= MaxJugadores
	case FaseTurnoAbierto:
		controles.Pausar = true
		controles.Saltar = true
		controles.CerrarRonda = e.TemporizadorS == nil
		controles.Finalizar = true
	case FasePausa:
		controles.Reanudar = true
		controles.Saltar = true
		controles.Finalizar = true
	case FaseResultado:
		controles.Siguiente = true
		controles.Finalizar = true
	case FaseEsperaPregunta:
		controles.Siguiente = e.HayPreguntaPendiente() && e.CantidadJugadoresActivos() >= MinJugadores
		controles.Finalizar = true
	case FaseFinalizado:
		// Todos los controles quedan desactivados.
	}
	return controles
}
