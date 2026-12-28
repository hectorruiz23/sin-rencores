package dominio

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestProyeccionLobbyCoincideConEjemploAlta(t *testing.T) {
	data, err := os.ReadFile("../../testdata/protocol/alta.json")
	if err != nil {
		t.Fatalf("leer ejemplo de alta: %v", err)
	}
	var archivo struct {
		Salida struct {
			Cuerpo struct {
				Snapshot Snapshot `json:"snapshot"`
			} `json:"cuerpo"`
		} `json:"salida"`
	}
	if err := json.Unmarshal(data, &archivo); err != nil {
		t.Fatalf("decodificar ejemplo de alta: %v", err)
	}

	estado, errDominio := NuevaSala(Configuracion{
		PIN:           "K7M2QX",
		Modalidad:     ModalidadAnfitrionJugador,
		TemporizadorS: TemporizadorPorDefecto(),
		Anfitrion:     &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:        FuenteCatalogo,
	})
	if errDominio != nil {
		t.Fatalf("NuevaSala: %v", errDominio)
	}
	for _, jugador := range []struct {
		nombre string
		avatar string
	}{
		{"María", "lechuza"},
		{"Pablo", "oso"},
		{"Laura", "tortuga"},
		{"Carlos", "gato"},
	} {
		estado, _ = altaJugadorOK(t, estado, jugador.nombre, jugador.avatar)
	}
	sesionCarlos := estado.Sesiones[len(estado.Sesiones)-1]
	ahora := time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)
	snapshot, ok := Proyectar(estado, sesionCarlos.ID, ahora)
	if !ok {
		t.Fatal("Proyectar no encontró la sesión de Carlos")
	}

	esperado := archivo.Salida.Cuerpo.Snapshot
	for i := range esperado.Lobby.Jugadores {
		esperado.Lobby.Jugadores[i].ID = fmt.Sprintf("j-%d", i+1)
	}
	esperado.Tu.Jugador.ID = snapshot.Tu.Jugador.ID
	if !reflect.DeepEqual(snapshot, esperado) {
		obtenidoJSON, _ := json.MarshalIndent(snapshot, "", "  ")
		esperadoJSON, _ := json.MarshalIndent(esperado, "", "  ")
		t.Fatalf("la proyección de alta no coincide con el ejemplo compartido\nobtenido:\n%s\nesperado:\n%s", obtenidoJSON, esperadoJSON)
	}
}

func TestProyeccionPorRolYFase(t *testing.T) {
	ahora := time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)
	for _, fase := range []Fase{
		FaseLobby,
		FaseTurnoAbierto,
		FaseResultado,
		FaseEsperaPregunta,
		FaseFinalizado,
	} {
		t.Run(string(fase), func(t *testing.T) {
			estado := prepararFase(t, ModalidadAnfitrionJugador, fase)
			host := sesionPorRol(t, estado, RolAnfitrionJugador)
			jugador := sesionPorRol(t, estado, RolJugador)
			observador := sesionPorRol(t, estado, RolObservador)

			hostSnap, ok := Proyectar(estado, host.ID, ahora)
			if !ok {
				t.Fatal("Proyectar no encontró al anfitrión")
			}
			jugadorSnap, ok := Proyectar(estado, jugador.ID, ahora)
			if !ok {
				t.Fatal("Proyectar no encontró al jugador")
			}
			observadorSnap, ok := Proyectar(estado, observador.ID, ahora)
			if !ok {
				t.Fatal("Proyectar no encontró al observador")
			}

			// Campos públicos idénticos para todos los roles.
			publicoHost := hostSnap
			publicoHost.Tu = TuSnapshot{}
			publicoJugador := jugadorSnap
			publicoJugador.Tu = TuSnapshot{}
			publicoObservador := observadorSnap
			publicoObservador.Tu = TuSnapshot{}
			if !reflect.DeepEqual(publicoHost, publicoJugador) || !reflect.DeepEqual(publicoHost, publicoObservador) {
				t.Fatalf("la parte pública difiere entre roles en %s", fase)
			}

			if hostSnap.Tu.Rol != RolAnfitrionJugador || hostSnap.Tu.Jugador == nil || hostSnap.Tu.Controles == nil {
				t.Fatalf("tu del anfitrión jugador incorrecto: %+v", hostSnap.Tu)
			}
			if jugadorSnap.Tu.Rol != RolJugador || jugadorSnap.Tu.Jugador == nil || jugadorSnap.Tu.Controles != nil {
				t.Fatalf("tu del jugador incorrecto: %+v", jugadorSnap.Tu)
			}
			if observadorSnap.Tu.Rol != RolObservador || observadorSnap.Tu.Jugador != nil ||
				observadorSnap.Tu.Voto != nil || observadorSnap.Tu.Controles != nil ||
				observadorSnap.Tu.PuedeVotar || observadorSnap.Tu.PuedeAportar {
				t.Fatalf("tu del observador incorrecto: %+v", observadorSnap.Tu)
			}
			esperaAportar := fase != FaseFinalizado
			if hostSnap.Tu.PuedeAportar != esperaAportar || jugadorSnap.Tu.PuedeAportar != esperaAportar {
				t.Fatalf("puede_aportar incoherente en %s", fase)
			}
			if fase == FaseFinalizado {
				if hostSnap.Tu.PuedeVotar || jugadorSnap.Tu.PuedeVotar {
					t.Fatalf("no se puede votar en finalizado")
				}
				if hostSnap.Tu.Controles == nil || *hostSnap.Tu.Controles != (ControlesSnapshot{}) {
					t.Fatalf("controles de anfitrión activos en finalizado: %+v", hostSnap.Tu.Controles)
				}
			}

			var controlesEsperados ControlesSnapshot
			switch fase {
			case FaseLobby:
				controlesEsperados.Iniciar = true
			case FaseTurnoAbierto:
				controlesEsperados.Pausar = true
				controlesEsperados.Saltar = true
				controlesEsperados.Finalizar = true
				controlesEsperados.CerrarRonda = estado.TemporizadorS == nil
			case FaseResultado:
				controlesEsperados.Siguiente = true
				controlesEsperados.Finalizar = true
			case FaseEsperaPregunta:
				controlesEsperados.Finalizar = true
			case FaseFinalizado:
			}
			if hostSnap.Tu.Controles == nil || *hostSnap.Tu.Controles != controlesEsperados {
				t.Fatalf("controles de anfitrión en %s = %+v, esperaba %+v", fase, hostSnap.Tu.Controles, controlesEsperados)
			}

			switch fase {
			case FaseLobby:
				if hostSnap.Lobby == nil || jugadorSnap.Lobby == nil || observadorSnap.Lobby == nil {
					t.Fatalf("falta lobby en %s", fase)
				}
				if hostSnap.Ronda != nil || hostSnap.Plazo != nil || hostSnap.Progreso != nil || hostSnap.Resultado != nil || hostSnap.Clasificacion != nil {
					t.Fatalf("campos de otra fase presentes en %s", fase)
				}
			case FaseTurnoAbierto:
				if hostSnap.Ronda == nil || hostSnap.Plazo == nil {
					t.Fatalf("falta ronda o plazo en %s", fase)
				}
				if hostSnap.Progreso == nil || *hostSnap.Progreso != (ProgresoSnapshot{Emitidos: 0, Total: len(hostSnap.Ronda.Candidatos)}) {
					t.Fatalf("progreso inicial en %s = %+v", fase, hostSnap.Progreso)
				}
				if !hostSnap.Tu.PuedeVotar || !jugadorSnap.Tu.PuedeVotar {
					t.Fatalf("los jugadores deberían poder votar en %s", fase)
				}
			case FaseResultado:
				if hostSnap.Resultado == nil || hostSnap.Resultado.Podio == nil {
					t.Fatalf("falta resultado en %s", fase)
				}
				if hostSnap.Progreso != nil {
					t.Fatalf("resultado no debe exponer progreso de ronda")
				}
			case FaseEsperaPregunta:
				if hostSnap.Lobby != nil || hostSnap.Ronda != nil || hostSnap.Resultado != nil || hostSnap.Plazo != nil || hostSnap.Progreso != nil || hostSnap.Clasificacion != nil {
					t.Fatalf("espera_pregunta con campos de otra fase")
				}
			case FaseFinalizado:
				if hostSnap.Clasificacion == nil || jugadorSnap.Clasificacion == nil || observadorSnap.Clasificacion == nil {
					t.Fatalf("falta clasificación final")
				}
				if hostSnap.Progreso != nil || jugadorSnap.Progreso != nil || observadorSnap.Progreso != nil {
					t.Fatalf("finalizado no debe exponer progreso de ronda")
				}
				if !reflect.DeepEqual(hostSnap.Clasificacion, jugadorSnap.Clasificacion) ||
					!reflect.DeepEqual(hostSnap.Clasificacion, observadorSnap.Clasificacion) {
					t.Fatalf("la clasificación final debe ser idéntica para todos los roles")
				}
			}

			for _, snapshot := range []Snapshot{hostSnap, jugadorSnap, observadorSnap} {
				datos, err := json.Marshal(snapshot)
				if err != nil {
					t.Fatalf("serializar snapshot: %v", err)
				}
				if strings.Contains(string(datos), "sr_") {
					t.Fatalf("el snapshot contiene un secreto con prefijo sr_: %s", datos)
				}
			}
		})
	}
}

func TestProyeccionAnfitrionDirector(t *testing.T) {
	ahora := time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)
	estado, err := NuevaSala(Configuracion{
		PIN:              "K7M2QX",
		Modalidad:        ModalidadAnfitrionDirector,
		TemporizadorS:    intPtr(30),
		Fuente:           FuentePropias,
		PreguntasPropias: "¿Pregunta uno?\n¿Pregunta dos?",
	})
	if err != nil {
		t.Fatalf("NuevaSala director: %v", err)
	}
	estado, _ = altaJugadorOK(t, estado, "María", "gato")
	estado, _ = altaJugadorOK(t, estado, "Pablo", "oso")
	estado, _ = altaJugadorOK(t, estado, "Laura", "tortuga")

	snapLobby, ok := Proyectar(estado, estado.AnfitrionSesionID, ahora)
	if !ok {
		t.Fatal("Proyectar no encontró al anfitrión director")
	}
	if snapLobby.Tu.Rol != RolAnfitrionDirector || snapLobby.Tu.Jugador != nil || snapLobby.Tu.Voto != nil {
		t.Fatalf("tu del director en lobby incorrecto: %+v", snapLobby.Tu)
	}
	if snapLobby.Lobby == nil || len(snapLobby.Lobby.Jugadores) != 3 {
		t.Fatalf("lobby del director debe listar solo jugadores: %+v", snapLobby.Lobby)
	}
	for _, jugador := range snapLobby.Lobby.Jugadores {
		if jugador.Anfitrion {
			t.Fatalf("el director no debe figurar como jugador anfitrión: %+v", jugador)
		}
	}
	if snapLobby.Tu.Controles == nil || !snapLobby.Tu.Controles.Iniciar {
		t.Fatalf("el director debería poder iniciar con 3 jugadores: %+v", snapLobby.Tu.Controles)
	}

	hostID := estado.AnfitrionSesionID
	trInicio := estado.AplicarEn(ahora, Comando{Nombre: ComandoIniciarPartida, SesionID: hostID})
	if !trInicio.Aceptada {
		t.Fatalf("iniciar partida: %+v", trInicio.Error)
	}
	estado = trInicio.Estado
	snapTurno, _ := Proyectar(estado, hostID, ahora.Add(5*time.Second))
	if snapTurno.Tu.PuedeVotar || snapTurno.Tu.Voto != nil {
		t.Fatalf("el director no puede votar: %+v", snapTurno.Tu)
	}
	if snapTurno.Plazo == nil || snapTurno.Plazo.Tipo != "temporizado" ||
		snapTurno.Plazo.RestanteMS == nil || *snapTurno.Plazo.RestanteMS != 25000 {
		t.Fatalf("plazo del director incorrecto: %+v", snapTurno.Plazo)
	}
	if snapTurno.Tu.Controles == nil || !snapTurno.Tu.Controles.Pausar ||
		!snapTurno.Tu.Controles.Saltar || snapTurno.Tu.Controles.CerrarRonda ||
		!snapTurno.Tu.Controles.Finalizar {
		t.Fatalf("controles del director en turno abierto incorrectos: %+v", snapTurno.Tu.Controles)
	}

	trFinal := estado.AplicarEn(ahora.Add(10*time.Second), Comando{Nombre: ComandoFinalizar, SesionID: hostID})
	if !trFinal.Aceptada {
		t.Fatalf("finalizar: %+v", trFinal.Error)
	}
	estado = trFinal.Estado
	snapFinal, _ := Proyectar(estado, hostID, ahora.Add(10*time.Second))
	if snapFinal.Clasificacion == nil || len(snapFinal.Clasificacion) != 3 {
		t.Fatalf("clasificación final del director debe excluirlo: %+v", snapFinal.Clasificacion)
	}
	for _, entrada := range snapFinal.Clasificacion {
		if entrada.Nombre == "Director" {
			t.Fatalf("el director no debe figurar en la clasificación")
		}
	}
}

func TestProyeccionTurnoPausaVotoPropioYTardia(t *testing.T) {
	t0 := time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)
	partida, err := NuevaPartida(Configuracion{
		PIN:              "K7M2QX",
		Modalidad:        ModalidadAnfitrionJugador,
		TemporizadorS:    intPtr(30),
		Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:           FuentePropias,
		PreguntasPropias: "¿Pregunta uno?\n¿Pregunta dos?",
	})
	if err != nil {
		t.Fatalf("NuevaPartida: %v", err)
	}
	partida.AltaJugador(SolicitudAltaJugador{Nombre: "María", Avatar: "gata"})
	partida.AltaJugador(SolicitudAltaJugador{Nombre: "Pablo", Avatar: "oso"})
	partida.AltaObservador()
	estado := partida.Estado()
	hostID := estado.AnfitrionSesionID
	sesiones := sesionesPorNombre(t, estado)
	observador := sesionPorRol(t, estado, RolObservador)
	trInicio := partida.AplicarEn(t0, Comando{Nombre: ComandoIniciarPartida, SesionID: hostID})
	if !trInicio.Aceptada {
		t.Fatalf("iniciar partida: %+v", trInicio.Error)
	}
	estado = partida.Estado()
	rondaID := estado.Ronda.ID
	mariaID := estado.Jugadores[1].ID
	pabloID := estado.Jugadores[2].ID

	// Turno abierto temporizado: restante y voto propio.
	hostSnap, _ := Proyectar(estado, hostID, t0.Add(2*time.Second))
	if hostSnap.Plazo == nil || hostSnap.Plazo.VenceEn == nil ||
		*hostSnap.Plazo.VenceEn != "2026-11-18T18:00:30.000Z" ||
		hostSnap.Plazo.RestanteMS == nil || *hostSnap.Plazo.RestanteMS != 28000 {
		t.Fatalf("plazo en turno abierto incorrecto: %+v", hostSnap.Plazo)
	}
	if !hostSnap.Tu.PuedeVotar {
		t.Fatal("el anfitrión jugador debe poder votar en turno abierto")
	}
	if hostSnap.Progreso == nil || *hostSnap.Progreso != (ProgresoSnapshot{Emitidos: 0, Total: 3}) {
		t.Fatalf("progreso inicial del turno incorrecto: %+v", hostSnap.Progreso)
	}
	trVoto := partida.AplicarEn(t0.Add(2*time.Second), Comando{
		Nombre: ComandoVotar, SesionID: sesiones["María"], RondaID: rondaID, CandidatoID: pabloID,
	})
	if !trVoto.Aceptada {
		t.Fatalf("voto de María: %+v", trVoto.Error)
	}
	estado = partida.Estado()
	mariaSnap, _ := Proyectar(estado, sesiones["María"], t0.Add(3*time.Second))
	hostSnap, _ = Proyectar(estado, hostID, t0.Add(3*time.Second))
	pabloSnap, _ := Proyectar(estado, sesiones["Pablo"], t0.Add(3*time.Second))
	if mariaSnap.Tu.Voto == nil || mariaSnap.Tu.Voto.RondaID != rondaID || mariaSnap.Tu.Voto.CandidatoID != pabloID {
		t.Fatalf("tu.voto propio incorrecto: %+v", mariaSnap.Tu.Voto)
	}
	if hostSnap.Tu.Voto != nil || pabloSnap.Tu.Voto != nil {
		t.Fatalf("el voto ajeno no debe aparecer en otro snapshot")
	}
	for nombre, snap := range map[string]Snapshot{"María": mariaSnap, "Héctor": hostSnap, "Pablo": pabloSnap} {
		if snap.Progreso == nil || *snap.Progreso != (ProgresoSnapshot{Emitidos: 1, Total: 3}) {
			t.Fatalf("progreso agregado de %s incorrecto: %+v", nombre, snap.Progreso)
		}
	}

	// Al vencer el plazo exacto ya no se puede votar y el restante queda a cero.
	vencido, _ := Proyectar(estado, hostID, t0.Add(30*time.Second))
	if vencido.Tu.PuedeVotar || vencido.Plazo == nil ||
		vencido.Plazo.RestanteMS == nil || *vencido.Plazo.RestanteMS != 0 {
		t.Fatalf("snapshot en el vencimiento incorrecto: puede_votar=%v plazo=%+v", vencido.Tu.PuedeVotar, vencido.Plazo)
	}

	// Alta tardía durante el turno abierto: no es candidata ni puede votar.
	trTardio := partida.AltaJugador(SolicitudAltaJugador{Nombre: "Tardío", Avatar: "buho"})
	if !trTardio.Aceptada {
		t.Fatalf("alta tardía: %+v", trTardio.Error)
	}
	estado = partida.Estado()
	tardioSesion := estado.Sesiones[len(estado.Sesiones)-1].ID
	tardioSnap, _ := Proyectar(estado, tardioSesion, t0.Add(3*time.Second))
	if tardioSnap.Fase != FaseTurnoAbierto || tardioSnap.Ronda == nil {
		t.Fatalf("la alta tardía debe recibir la ronda activa: %+v", tardioSnap)
	}
	if tardioSnap.Tu.PuedeVotar || tardioSnap.Tu.Voto != nil || !tardioSnap.Tu.PuedeAportar {
		t.Fatalf("tu de alta tardía incorrecto: %+v", tardioSnap.Tu)
	}
	if tardioSnap.Progreso == nil || *tardioSnap.Progreso != (ProgresoSnapshot{Emitidos: 1, Total: 3}) {
		t.Fatalf("el alta tardía no debe alterar el total de votantes congelados: %+v", tardioSnap.Progreso)
	}
	for _, candidato := range tardioSnap.Ronda.Candidatos {
		if candidato.Nombre == "Tardío" {
			t.Fatalf("el alta tardía no debe entrar en los candidatos de la ronda activa")
		}
	}
	revisionAntes := estado.Revision
	rechazo := partida.AplicarEn(t0.Add(3*time.Second), Comando{
		Nombre: ComandoVotar, SesionID: tardioSesion, RondaID: rondaID, CandidatoID: mariaID,
	})
	if rechazo.Aceptada || rechazo.Error == nil || rechazo.Error.Codigo != CodigoJugadorNoElegible {
		t.Fatalf("el alta tardía no debe poder votar: %+v", rechazo)
	}
	if partida.Estado().Revision != revisionAntes {
		t.Fatal("el rechazo del alta tardía no debe cambiar la revisión")
	}

	// Pausa: tiempo congelado, voto propio conservado y sin voto ajeno.
	trPausa := partida.AplicarEn(t0.Add(5*time.Second), Comando{
		Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID,
	})
	if !trPausa.Aceptada {
		t.Fatalf("pausar: %+v", trPausa.Error)
	}
	estado = partida.Estado()
	pausaHost, _ := Proyectar(estado, hostID, t0.Add(20*time.Second))
	pausaMaria, _ := Proyectar(estado, sesiones["María"], t0.Add(20*time.Second))
	pausaObservador, _ := Proyectar(estado, observador.ID, t0.Add(20*time.Second))
	if pausaHost.Fase != FasePausa || !pausaHost.Pausa.Activa || pausaHost.Pausa.Desde == nil ||
		*pausaHost.Pausa.Desde != "2026-11-18T18:00:05.000Z" {
		t.Fatalf("pausa incorrecta: %+v", pausaHost.Pausa)
	}
	if pausaHost.Plazo == nil || pausaHost.Plazo.Tipo != "temporizado" ||
		pausaHost.Plazo.VenceEn != nil || pausaHost.Plazo.RestanteMS == nil ||
		*pausaHost.Plazo.RestanteMS != 25000 {
		t.Fatalf("plazo congelado incorrecto: %+v", pausaHost.Plazo)
	}
	if pausaHost.Tu.PuedeVotar || pausaMaria.Tu.PuedeVotar {
		t.Fatal("en pausa no se puede votar")
	}
	if pausaHost.Tu.Voto != nil {
		t.Fatalf("el anfitrión no debe ver el voto de María: %+v", pausaHost.Tu.Voto)
	}
	if pausaMaria.Tu.Voto == nil || pausaMaria.Tu.Voto.CandidatoID != pabloID {
		t.Fatalf("María debe conservar su voto en pausa: %+v", pausaMaria.Tu.Voto)
	}
	if pausaHost.Progreso == nil || *pausaHost.Progreso != (ProgresoSnapshot{Emitidos: 1, Total: 3}) ||
		pausaMaria.Progreso == nil || *pausaMaria.Progreso != *pausaHost.Progreso ||
		pausaObservador.Progreso == nil || *pausaObservador.Progreso != *pausaHost.Progreso {
		t.Fatalf("progreso congelado en pausa incorrecto: host=%+v maria=%+v obs=%+v",
			pausaHost.Progreso, pausaMaria.Progreso, pausaObservador.Progreso)
	}
	if pausaObservador.Tu.Jugador != nil || pausaObservador.Tu.Voto != nil ||
		pausaObservador.Tu.Controles != nil || pausaObservador.Tu.PuedeAportar ||
		pausaObservador.Tu.PuedeVotar {
		t.Fatalf("tu del observador en pausa incorrecto: %+v", pausaObservador.Tu)
	}
	if pausaHost.Tu.Controles == nil || !pausaHost.Tu.Controles.Reanudar ||
		!pausaHost.Tu.Controles.Saltar || !pausaHost.Tu.Controles.Finalizar ||
		pausaHost.Tu.Controles.CerrarRonda || pausaHost.Tu.Controles.Pausar {
		t.Fatalf("controles de anfitrión en pausa incorrectos: %+v", pausaHost.Tu.Controles)
	}
}

func sesionesPorNombre(t *testing.T, estado Estado) map[string]string {
	t.Helper()
	resultado := make(map[string]string, len(estado.Jugadores))
	for _, jugador := range estado.Jugadores {
		resultado[jugador.Nombre] = jugador.SesionID
	}
	return resultado
}

func TestProyectarPlazoUsaMilisegundosCoherentes(t *testing.T) {
	estado, err := NuevaSala(Configuracion{
		PIN:           "K7M2QX",
		Modalidad:     ModalidadAnfitrionJugador,
		TemporizadorS: intPtr(30),
		Preguntas:     []string{"¿Pregunta?"},
		Anfitrion:     &Perfil{Nombre: "Héctor", Avatar: "zorro"},
	})
	if err != nil {
		t.Fatalf("NuevaSala: %v", err)
	}
	estado = completarJugadores(t, estado, MinJugadores)
	inicio := time.Date(2026, 11, 18, 18, 0, 0, 123456789, time.UTC)
	tr := estado.AplicarEn(inicio, Comando{Nombre: ComandoIniciarPartida, SesionID: estado.AnfitrionSesionID})
	if !tr.Aceptada {
		t.Fatalf("inicio rechazado: %+v", tr.Error)
	}
	snap, ok := Proyectar(tr.Estado, estado.AnfitrionSesionID, inicio.Add(1500*time.Microsecond))
	if !ok || snap.Plazo == nil || snap.Plazo.VenceEn == nil || snap.Plazo.RestanteMS == nil {
		t.Fatalf("snapshot sin plazo: %+v", snap.Plazo)
	}
	hora, errHora := time.Parse(time.RFC3339Nano, snap.HoraServidor)
	vence, errVence := time.Parse(time.RFC3339Nano, *snap.Plazo.VenceEn)
	if errHora != nil || errVence != nil {
		t.Fatalf("horas inválidas: %q %q", snap.HoraServidor, *snap.Plazo.VenceEn)
	}
	if dif := int(vence.Sub(hora).Milliseconds()); dif != *snap.Plazo.RestanteMS {
		t.Fatalf("restante_ms=%d no coincide con vence_en - hora_servidor=%d", *snap.Plazo.RestanteMS, dif)
	}
}
