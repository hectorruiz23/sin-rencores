package dominio

import (
	"reflect"
	"testing"
	"time"
)

func TestCaidaHostPausaAutomaticaYReanudacionManual(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	host := e.AnfitrionSesionID
	rondaID := e.Ronda.ID
	candidato := e.Jugadores[1].ID

	voto := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: host, RondaID: rondaID, CandidatoID: candidato,
	})
	if !voto.Aceptada {
		t.Fatalf("voto del anfitrión rechazado: %+v", voto.Error)
	}
	e = voto.Estado

	reloj.Avanzar(7 * time.Second)
	baja := e.DesconectarSesionEn(reloj.Ahora(), host)
	if !baja.Aceptada {
		t.Fatalf("baja del anfitrión rechazada: %+v", baja.Error)
	}
	if baja.Estado.Revision != e.Revision+1 {
		t.Fatalf("la baja con pausa automática debe ser una sola transición: %d != %d", baja.Estado.Revision, e.Revision+1)
	}
	e = baja.Estado
	if e.Fase != FasePausa || !e.PausaDesde.Equal(reloj.Ahora()) || !e.VenceEn.IsZero() {
		t.Fatalf("la caída del host no pausó el turno: fase=%s pausa=%v vence=%v", e.Fase, e.PausaDesde, e.VenceEn)
	}
	if e.RestanteMS != 23000 {
		t.Fatalf("restante congelado = %d ms, esperaba 23000", e.RestanteMS)
	}
	if len(baja.Eventos) != 2 || baja.Eventos[0].Tipo != EventoSesionDesconectada ||
		baja.Eventos[1].Tipo != EventoTurnoPausado {
		t.Fatalf("eventos de la caída del host = %+v", baja.Eventos)
	}
	sesionHost, _ := e.BuscarSesion(host)
	if sesionHost.Conectada {
		t.Fatal("la sesión del anfitrión debía quedar desconectada")
	}
	if e.Ronda.votos[sesionHost.JugadorID] != candidato {
		t.Fatal("la pausa automática perdió el voto previo del anfitrión")
	}

	// El tiempo en pausa no descuenta el restante congelado.
	reloj.Avanzar(90 * time.Second)
	reconexion := e.ReconectarSesion(host)
	if !reconexion.Aceptada || reconexion.Error != nil {
		t.Fatalf("reconexión rechazada: %+v", reconexion.Error)
	}
	e = reconexion.Estado
	if e.Fase != FasePausa || e.RestanteMS != 23000 {
		t.Fatalf("reconectar no debe reanudar ni cambiar el restante: fase=%s restante=%d", e.Fase, e.RestanteMS)
	}
	snapHost, ok := Proyectar(e, host, reloj.Ahora())
	if !ok || snapHost.Tu.Voto == nil || snapHost.Tu.Voto.CandidatoID != candidato {
		t.Fatalf("la reconexión no conservó el voto propio: %+v", snapHost.Tu.Voto)
	}
	if snapHost.Tu.PuedeVotar || snapHost.Tu.Controles == nil || !snapHost.Tu.Controles.Reanudar {
		t.Fatalf("en pausa reconectada se exige reanudación manual: %+v", snapHost.Tu)
	}

	reanudar := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoReanudar, SesionID: host, RondaID: rondaID,
	})
	if !reanudar.Aceptada {
		t.Fatalf("reanudación manual rechazada: %+v", reanudar.Error)
	}
	e = reanudar.Estado
	if e.Fase != FaseTurnoAbierto || !e.VenceEn.Equal(reloj.Ahora().Add(23*time.Second)) {
		t.Fatalf("reanudación manual inesperada: fase=%s vence=%v", e.Fase, e.VenceEn)
	}
	if e.Ronda.votos[sesionHost.JugadorID] != candidato {
		t.Fatal("la reanudación manual perdió el voto del anfitrión")
	}
}

func TestBajaElegibleEnTurnoActualYExcluidaDelSiguiente(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	// Un cuarto jugador permite abrir la siguiente ronda con tres activos
	// aunque el jugador dado de baja siga ausente.
	altaCuarto := e.AltaJugador(SolicitudAltaJugador{Nombre: "Cuarto", Avatar: "oso"})
	if !altaCuarto.Aceptada {
		t.Fatalf("alta del cuarto jugador rechazada: %+v", altaCuarto.Error)
	}
	e = altaCuarto.Estado
	ronda1 := e.Ronda.ID
	host := e.AnfitrionSesionID
	j1 := e.Jugadores[0]
	j2 := e.Jugadores[1]
	j3 := e.Jugadores[2]

	for _, votante := range []string{j2.SesionID, j3.SesionID} {
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: votante, RondaID: ronda1, CandidatoID: j1.ID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}

	baja := e.DesconectarSesionEn(reloj.Ahora(), j2.SesionID)
	if !baja.Aceptada {
		t.Fatalf("baja rechazada: %+v", baja.Error)
	}
	e = baja.Estado
	if !e.Ronda.IncluyeVotante(j2.ID) || !e.Ronda.IncluyeCandidato(j2.ID) {
		t.Fatal("la baja sigue siendo elegible en la ronda ya abierta")
	}
	if e.Ronda.votos[j2.ID] != j1.ID {
		t.Fatal("la baja borró el voto ya emitido")
	}
	offline := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: j2.SesionID, RondaID: ronda1, CandidatoID: j3.ID,
	})
	comprobarRechazoIntacto(t, offline, e, CodigoJugadorNoElegible)

	reconexion := e.ReconectarSesion(j2.SesionID)
	if !reconexion.Aceptada {
		t.Fatalf("reconexión rechazada: %+v", reconexion.Error)
	}
	e = reconexion.Estado
	snapJ2, ok := Proyectar(e, j2.SesionID, reloj.Ahora())
	if !ok || snapJ2.Tu.Jugador == nil || snapJ2.Tu.Jugador.ID != j2.ID ||
		snapJ2.Tu.Voto == nil || snapJ2.Tu.Voto.CandidatoID != j1.ID ||
		!snapJ2.Tu.PuedeVotar {
		t.Fatalf("reconectar durante el turno actual no restaura identidad, voto y voto vigente: %+v", snapJ2.Tu)
	}

	// Vuelve a caer y permanece ausente al cerrar y abrir la ronda siguiente.
	baja = e.DesconectarSesionEn(reloj.Ahora(), j2.SesionID)
	if !baja.Aceptada {
		t.Fatalf("segunda baja rechazada: %+v", baja.Error)
	}
	e = baja.Estado
	cierre := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: host, RondaID: ronda1,
	})
	if !cierre.Aceptada {
		t.Fatalf("cierre rechazado: %+v", cierre.Error)
	}
	e = cierre.Estado
	if len(e.Resultado.Podio) != 1 || e.Resultado.Podio[0].Nombre != j1.Nombre || e.Resultado.Podio[0].Porcentaje != 100 {
		t.Fatalf("podio inesperado: %+v", e.Resultado.Podio)
	}
	aciertos := aciertosDeJugadores(e)
	if !reflect.DeepEqual(aciertos, []int{0, 1, 1, 0}) {
		t.Fatalf("aciertos tras la baja = %v, esperaba [0 1 1 0]", aciertos)
	}

	// Un alta durante el resultado empieza a cero y entra en la ronda siguiente.
	tardio := e.AltaJugador(SolicitudAltaJugador{Nombre: "Tardío", Avatar: "buho"})
	if !tardio.Aceptada {
		t.Fatalf("alta tardía rechazada: %+v", tardio.Error)
	}
	e = tardio.Estado
	ultimo := e.Sesiones[len(e.Sesiones)-1]
	jugadorTardio, _ := e.BuscarJugador(ultimo.JugadorID)
	if jugadorTardio.Aciertos != 0 {
		t.Fatalf("el alta nueva debe empezar a cero: %+v", jugadorTardio)
	}

	siguiente := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: host})
	if !siguiente.Aceptada {
		t.Fatalf("avance rechazado: %+v", siguiente.Error)
	}
	e = siguiente.Estado
	if e.Ronda.IncluyeVotante(j2.ID) || e.Ronda.IncluyeCandidato(j2.ID) {
		t.Fatal("la baja ausente debe quedar excluida de la siguiente ronda")
	}
	if !e.Ronda.IncluyeVotante(jugadorTardio.ID) || !e.Ronda.IncluyeCandidato(jugadorTardio.ID) {
		t.Fatal("el alta nueva debe ser elegible en la siguiente ronda")
	}

	// Reconectar durante la siguiente ronda no la incorpora retroactivamente.
	reconexion = e.ReconectarSesion(j2.SesionID)
	if !reconexion.Aceptada {
		t.Fatalf("reconexión tardía rechazada: %+v", reconexion.Error)
	}
	e = reconexion.Estado
	if e.Ronda.IncluyeVotante(j2.ID) || e.Ronda.IncluyeCandidato(j2.ID) {
		t.Fatal("reconectar en la ronda siguiente no debe alterar sus candidatos congelados")
	}
	votoTardioRonda := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: j2.SesionID, RondaID: e.Ronda.ID, CandidatoID: j1.ID,
	})
	comprobarRechazoIntacto(t, votoTardioRonda, e, CodigoJugadorNoElegible)

	fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: host})
	if !fin.Aceptada {
		t.Fatalf("finalizar rechazado: %+v", fin.Error)
	}
	e = fin.Estado
	if len(e.Clasificacion) != 5 {
		t.Fatalf("clasificación = %d jugadores, esperaba 5 sin duplicados", len(e.Clasificacion))
	}
	vecesJ2 := 0
	for _, fila := range e.Clasificacion {
		if fila.JugadorID == j2.ID {
			vecesJ2++
			if fila.Aciertos != 1 {
				t.Fatalf("la baja reconectada perdió sus puntos: %+v", fila)
			}
		}
		if fila.JugadorID == jugadorTardio.ID && fila.Aciertos != 0 {
			t.Fatalf("el alta nueva obtuvo puntos retroactivos: %+v", fila)
		}
	}
	if vecesJ2 != 1 {
		t.Fatalf("el jugador reconectado aparece %d veces en la clasificación", vecesJ2)
	}
}
