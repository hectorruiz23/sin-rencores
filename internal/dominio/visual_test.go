package dominio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestAspectoPublicoDerivaDelEgoYLaReaccionSoloExisteAlRevelar(t *testing.T) {
	for _, caso := range []struct {
		ego    int
		quiero Aspecto
	}{
		{100, AspectoFeliz},
		{90, AspectoFeliz},
		{89, AspectoTirita},
		{70, AspectoTirita},
		{69, AspectoOjoMorado},
		{50, AspectoOjoMorado},
		{49, AspectoVendas},
		{30, AspectoVendas},
		{29, AspectoAlma},
		{0, AspectoAlma},
	} {
		if got := aspectoDesdeEgo(caso.ego); got != caso.quiero {
			t.Errorf("aspectoDesdeEgo(%d) = %q, esperaba %q", caso.ego, got, caso.quiero)
		}
	}

	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{
		{Texto: "¿Pulla base?", Tono: TonoPulla},
		{Texto: "¿Cariño base?", Tono: TonoCarino},
		{Texto: "¿Neutra base?", Tono: TonoNeutra},
		{Texto: "¿Sin votos?", Tono: TonoPulla},
	}, 3)
	host := e.Jugadores[0]
	hostSesion := host.SesionID
	hostID := host.ID

	// Antes del podio no se anticipa ninguna reacción y todos empiezan felices.
	previa, ok := Proyectar(e, hostSesion, reloj.Ahora())
	if !ok || previa.Ronda == nil {
		t.Fatalf("snapshot previo al cierre inesperado: %+v", previa)
	}
	if previa.Resultado != nil {
		t.Fatalf("no debe haber resultado antes del cierre: %+v", previa.Resultado)
	}
	for _, candidato := range previa.Ronda.Candidatos {
		if candidato.Aspecto != AspectoFeliz {
			t.Errorf("aspecto inicial de %s = %q, esperaba feliz", candidato.Nombre, candidato.Aspecto)
		}
	}
	previaJSON, _ := json.Marshal(previa)
	if strings.Contains(string(previaJSON), "reaccion") || strings.Contains(string(previaJSON), "palazo") || strings.Contains(string(previaJSON), "curacion") {
		t.Fatalf("la reacción se anticipó antes del podio: %s", previaJSON)
	}

	siguiente := func() Estado {
		t.Helper()
		tr := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
		if !tr.Aceptada {
			t.Fatalf("siguiente rechazado: %+v", tr.Error)
		}
		return tr.Estado
	}

	// Ronda 1 (pulla): el líder baja a ego 70 y su aspecto cambia a tirita.
	ronda1 := e.Ronda.ID
	e = votarTodosEgo(t, e, reloj, hostID)
	if e.Fase != FaseResultado || e.Resultado == nil || e.Resultado.rondaID != ronda1 {
		t.Fatalf("cierre de ronda 1 inesperado: fase=%s resultado=%+v", e.Fase, e.Resultado)
	}
	if e.Resultado.reaccion != ReaccionPalazo || e.Resultado.efecto != EgoEfectoUnanime || e.Jugadores[0].ego != 70 {
		t.Fatalf("resolución de pulla inesperada: reaccion=%q efecto=%d ego=%d",
			e.Resultado.reaccion, e.Resultado.efecto, e.Jugadores[0].ego)
	}
	snap1, _ := Proyectar(e, hostSesion, reloj.Ahora())
	if snap1.Resultado == nil || snap1.Resultado.RondaID != ronda1 || len(snap1.Resultado.Podio) != 1 {
		t.Fatalf("resultado de pulla inesperado: %+v", snap1.Resultado)
	}
	if got := snap1.Resultado.Podio[0]; got.Nombre != host.Nombre || got.Porcentaje != 100 ||
		got.Aspecto != AspectoTirita || got.Reaccion != ReaccionPalazo {
		t.Fatalf("podio de pulla inesperado: %+v", got)
	}

	// Ronda 2 (cariño): el aspecto resultante de la ronda anterior se conserva
	// en los candidatos de la siguiente antes de resolver el nuevo efecto.
	e = siguiente()
	snapRonda2, _ := Proyectar(e, hostSesion, reloj.Ahora())
	if snapRonda2.Ronda == nil {
		t.Fatalf("la ronda 2 no tiene candidatos: %+v", snapRonda2)
	}
	for _, candidato := range snapRonda2.Ronda.Candidatos {
		if candidato.ID == hostID && candidato.Aspecto != AspectoTirita {
			t.Errorf("aspecto de %s en la ronda siguiente = %q, esperaba tirita", candidato.Nombre, candidato.Aspecto)
		}
	}
	ronda2 := e.Ronda.ID
	e = votarTodosEgo(t, e, reloj, hostID)
	if e.Resultado.reaccion != ReaccionCuracion || e.Jugadores[0].ego != EgoMaximo {
		t.Fatalf("resolución de cariño inesperada: reaccion=%q ego=%d", e.Resultado.reaccion, e.Jugadores[0].ego)
	}
	snap2, _ := Proyectar(e, hostSesion, reloj.Ahora())
	if snap2.Resultado == nil || snap2.Resultado.RondaID != ronda2 {
		t.Fatalf("resultado de cariño inesperado: %+v", snap2.Resultado)
	}
	if got := snap2.Resultado.Podio[0]; got.Aspecto != AspectoFeliz || got.Reaccion != ReaccionCuracion {
		t.Fatalf("podio de cariño inesperado: %+v", got)
	}

	// Ronda 3 (neutra): sin reacción y sin cambio de aspecto; el líder ya
	// recuperado conserva el aspecto feliz en la nueva ronda.
	e = siguiente()
	snapRonda3, _ := Proyectar(e, hostSesion, reloj.Ahora())
	if snapRonda3.Ronda == nil {
		t.Fatalf("la ronda 3 no tiene candidatos: %+v", snapRonda3)
	}
	for _, candidato := range snapRonda3.Ronda.Candidatos {
		if candidato.ID == hostID && candidato.Aspecto != AspectoFeliz {
			t.Errorf("aspecto de %s en la ronda 3 = %q, esperaba feliz", candidato.Nombre, candidato.Aspecto)
		}
	}
	ronda3 := e.Ronda.ID
	e = votarTodosEgo(t, e, reloj, hostID)
	if e.Resultado.reaccion != ReaccionNinguna || e.Resultado.efecto != 0 || e.Jugadores[0].ego != EgoMaximo {
		t.Fatalf("resolución neutra inesperada: reaccion=%q efecto=%d ego=%d",
			e.Resultado.reaccion, e.Resultado.efecto, e.Jugadores[0].ego)
	}
	snap3, _ := Proyectar(e, hostSesion, reloj.Ahora())
	if snap3.Resultado == nil || snap3.Resultado.RondaID != ronda3 ||
		snap3.Resultado.Podio[0].Reaccion != ReaccionNinguna ||
		snap3.Resultado.Podio[0].Aspecto != AspectoFeliz {
		t.Fatalf("resultado neutro inesperado: %+v", snap3.Resultado)
	}

	// Ronda 4 (pulla sin votos): sin líderes ni reacción ni podio.
	e = siguiente()
	ronda4 := e.Ronda.ID
	e = cerrarRondaEgo(t, e, reloj, ronda4)
	if e.Resultado.reaccion != ReaccionNinguna || len(e.Resultado.Podio) != 0 || e.Jugadores[0].ego != EgoMaximo {
		t.Fatalf("cierre sin votos inesperado: reaccion=%q podio=%d ego=%d",
			e.Resultado.reaccion, len(e.Resultado.Podio), e.Jugadores[0].ego)
	}
	snap4, _ := Proyectar(e, hostSesion, reloj.Ahora())
	if snap4.Resultado == nil || snap4.Resultado.RondaID != ronda4 || len(snap4.Resultado.Podio) != 0 {
		t.Fatalf("resultado sin votos inesperado: %+v", snap4.Resultado)
	}
}

func TestReaccionSoloEnLideresVisiblesYLimiteDeTresEnPodio(t *testing.T) {
	// Dos líderes empatados y un tercer puesto no líder: solo los líderes reaccionan.
	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{Texto: "¿Pulla?", Tono: TonoPulla}}, 4)
	rondaID := e.Ronda.ID
	host := e.Jugadores[0]
	segundo := e.Jugadores[1]
	tercero := e.Jugadores[2]
	cuarto := e.Jugadores[3]
	e = votarEgo(t, e, reloj, host.SesionID, rondaID, host.ID)
	e = votarEgo(t, e, reloj, segundo.SesionID, rondaID, host.ID)
	e = votarEgo(t, e, reloj, tercero.SesionID, rondaID, tercero.ID)
	e = votarEgo(t, e, reloj, cuarto.SesionID, rondaID, host.ID)

	snap, _ := Proyectar(e, host.SesionID, reloj.Ahora())
	if snap.Resultado == nil || len(snap.Resultado.Podio) != 2 {
		t.Fatalf("podio inesperado: %+v", snap.Resultado)
	}
	podio := snap.Resultado.Podio
	if podio[0].Nombre != host.Nombre || podio[0].Porcentaje != 75 ||
		podio[0].Aspecto != AspectoTirita || podio[0].Reaccion != ReaccionPalazo {
		t.Fatalf("líder inesperado en podio: %+v", podio[0])
	}
	if podio[1].Nombre != tercero.Nombre || podio[1].Porcentaje != 25 ||
		podio[1].Aspecto != AspectoFeliz || podio[1].Reaccion != ReaccionNinguna {
		t.Fatalf("no líder no debe reaccionar: %+v", podio[1])
	}

	// Cuatro líderes empatados: solo caben tres en el podio, pero todos reciben
	// el efecto interno una sola vez y los tres visibles reaccionan.
	e2, reloj2 := crearPartidaEgo(t, nil, []PreguntaConTono{{Texto: "¿Pulla empatada?", Tono: TonoPulla}}, 4)
	ronda2 := e2.Ronda.ID
	for _, j := range e2.Jugadores {
		e2 = votarEgo(t, e2, reloj2, j.SesionID, ronda2, j.ID)
	}
	if len(e2.Resultado.afectados) != 4 {
		t.Fatalf("afectados internos = %d, esperaba 4 líderes", len(e2.Resultado.afectados))
	}
	for _, j := range e2.Jugadores {
		if j.ego != EgoMaximo-EgoEfectoMinimo {
			t.Errorf("ego de %s = %d, esperaba %d", j.Nombre, j.ego, EgoMaximo-EgoEfectoMinimo)
		}
	}
	snap2, _ := Proyectar(e2, e2.AnfitrionSesionID, reloj2.Ahora())
	if snap2.Resultado == nil || len(snap2.Resultado.Podio) != 3 {
		t.Fatalf("podio con cuatro líderes debe limitarse a tres: %+v", snap2.Resultado)
	}
	for _, entrada := range snap2.Resultado.Podio {
		if entrada.Reaccion != ReaccionPalazo {
			t.Errorf("líder visible del empate sin reacción: %+v", entrada)
		}
	}

	// Puntos normales y clasificación intacta tras la reacción.
	trFin := e2.AplicarEn(reloj2.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: e2.AnfitrionSesionID})
	if !trFin.Aceptada || trFin.Estado.Resultado != nil {
		t.Fatalf("finalizar tras reacción inesperado: %+v", trFin)
	}
	for _, fila := range trFin.Estado.Clasificacion {
		if fila.Aciertos != 1 {
			t.Errorf("%s con %d aciertos, esperaba 1 (cada uno votó a un líder empatado)", fila.Nombre, fila.Aciertos)
		}
	}
}

func TestProyeccionVisualPorRolPrivacidadYReconexion(t *testing.T) {
	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{Texto: "¿Pulla base?", Tono: TonoPulla}}, 3)
	hostJugador := e.Jugadores[0]
	guestJugador := e.Jugadores[1]
	tercerJugador := e.Jugadores[2]
	hostSesion, _ := e.BuscarSesion(hostJugador.SesionID)
	guestSesion, _ := e.BuscarSesion(guestJugador.SesionID)
	tercerSesion, _ := e.BuscarSesion(tercerJugador.SesionID)
	e = e.AltaObservador().Estado
	obs := sesionPorRol(t, e, RolObservador)

	rondaID := e.Ronda.ID
	e = votarEgo(t, e, reloj, hostJugador.SesionID, rondaID, hostJugador.ID)
	e = votarEgo(t, e, reloj, guestJugador.SesionID, rondaID, hostJugador.ID)
	e = votarEgo(t, e, reloj, tercerJugador.SesionID, rondaID, hostJugador.ID)

	// La parte pública del resultado es idéntica para los tres roles de la sala.
	resultadoEsperado := &ResultadoSnapshot{
		RondaID:  rondaID,
		Pregunta: "¿Pulla base?",
		Podio: []PodioSnapshot{{
			Nombre:     hostJugador.Nombre,
			Avatar:     hostJugador.Avatar,
			Porcentaje: 100,
			Aspecto:    AspectoTirita,
			Reaccion:   ReaccionPalazo,
		}},
	}
	for _, sesion := range []Sesion{hostSesion, guestSesion, tercerSesion, obs} {
		snap, ok := Proyectar(e, sesion.ID, reloj.Ahora())
		if !ok || snap.Fase != FaseResultado || snap.Resultado == nil {
			t.Fatalf("resultado de %s inesperado: %+v", sesion.Rol, snap)
		}
		if !reflect.DeepEqual(snap.Resultado, resultadoEsperado) {
			t.Errorf("resultado de %s = %+v, esperaba %+v", sesion.Rol, snap.Resultado, resultadoEsperado)
		}
		if snap.Tu.Rol == RolJugador || snap.Tu.Rol == RolAnfitrionJugador {
			esperado := AspectoFeliz
			if sesion.ID == hostSesion.ID {
				esperado = AspectoTirita
			}
			if snap.Tu.Jugador == nil || snap.Tu.Jugador.Aspecto != esperado {
				t.Errorf("aspecto propio de %s inesperado: %+v", sesion.Rol, snap.Tu.Jugador)
			}
		} else if snap.Tu.Jugador != nil {
			t.Errorf("%s no debe tener tu.jugador: %+v", sesion.Rol, snap.Tu.Jugador)
		}
		comprobarSinDatosPrivadosVisuales(t, snap, false)
	}

	// El anfitrión director también recibe la misma clase de proyección, sin
	// identidad ni voto propios y sin exponer cifras de ego o daño.
	director, err := NuevaSala(Configuracion{
		PIN:           "M8N3PQ",
		Modalidad:     ModalidadAnfitrionDirector,
		TemporizadorS: intPtr(30),
		Fuente:        FuentePropias,
		PreguntasConTono: []PreguntaConTono{{
			Texto: "¿Pulla de director?", Tono: TonoPulla,
		}},
	})
	if err != nil {
		t.Fatalf("NuevaSala director: %+v", err)
	}
	for _, nombre := range []string{"Ana", "Bruno", "Carla"} {
		director, _ = altaJugadorOK(t, director, nombre, "gato")
	}
	relojDirector := nuevoRelojFalso()
	start := director.AplicarEn(relojDirector.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: director.AnfitrionSesionID})
	if !start.Aceptada {
		t.Fatalf("inicio director rechazado: %+v", start.Error)
	}
	director = start.Estado
	rondaDirector := director.Ronda.ID
	candidato := director.Jugadores[0]
	for _, j := range director.Jugadores {
		director = votarEgo(t, director, relojDirector, j.SesionID, rondaDirector, candidato.ID)
	}
	snapDirector, _ := Proyectar(director, director.AnfitrionSesionID, relojDirector.Ahora())
	if snapDirector.Tu.Rol != RolAnfitrionDirector || snapDirector.Tu.Jugador != nil ||
		snapDirector.Tu.Voto != nil || snapDirector.Resultado == nil ||
		snapDirector.Resultado.Podio[0].Aspecto != AspectoTirita ||
		snapDirector.Resultado.Podio[0].Reaccion != ReaccionPalazo {
		t.Fatalf("proyección de resultado del director inesperada: %+v", snapDirector)
	}
	comprobarSinDatosPrivadosVisuales(t, snapDirector, false)

	// Reconexión durante el resultado: mismo aspecto y misma reacción ligada al
	// mismo ronda_id, sin volver a aplicar el ego ni cambiar el podio.
	resumenAntes := e.Resultado
	egosAntes := egosEgo(e)
	trBaja := e.DesconectarSesion(hostSesion.ID)
	if !trBaja.Aceptada {
		t.Fatalf("baja en resultado rechazada: %+v", trBaja.Error)
	}
	e = trBaja.Estado
	trVuelta := e.ReconectarSesion(hostSesion.ID)
	if !trVuelta.Aceptada {
		t.Fatalf("reconexión en resultado rechazada: %+v", trVuelta.Error)
	}
	e = trVuelta.Estado
	if !reflect.DeepEqual(e.Resultado, resumenAntes) {
		t.Fatalf("la reconexión alteró el resultado: %+v", e.Resultado)
	}
	if !reflect.DeepEqual(egosEgo(e), egosAntes) {
		t.Fatalf("la reconexión repitió el impacto: egos %v -> %v", egosAntes, egosEgo(e))
	}
	snapReconectado, _ := Proyectar(e, hostSesion.ID, reloj.Ahora())
	if snapReconectado.Resultado == nil ||
		snapReconectado.Resultado.RondaID != rondaID ||
		snapReconectado.Resultado.Podio[0].Aspecto != AspectoTirita ||
		snapReconectado.Resultado.Podio[0].Reaccion != ReaccionPalazo {
		t.Fatalf("la reconexión no recuperó aspecto y reacción: %+v", snapReconectado.Resultado)
	}

	// Al finalizar, la clasificación conserva el aspecto decidido por el
	// servidor y ya no expone ninguna reacción.
	trFin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: hostSesion.ID})
	if !trFin.Aceptada {
		t.Fatalf("finalizar rechazado: %+v", trFin.Error)
	}
	e = trFin.Estado
	snapFin, _ := Proyectar(e, hostSesion.ID, reloj.Ahora())
	if snapFin.Fase != FaseFinalizado || snapFin.Clasificacion == nil {
		t.Fatalf("final inesperado: %+v", snapFin)
	}
	for _, fila := range snapFin.Clasificacion {
		if fila.Nombre == hostJugador.Nombre && fila.Aspecto != AspectoTirita {
			t.Errorf("aspecto final de %s = %q, esperaba tirita", fila.Nombre, fila.Aspecto)
		}
	}
	comprobarSinDatosPrivadosVisuales(t, snapFin, true)
}

func TestCarinoMuestraReaccionAfectuosaAunqueElEgoYaEsteAlMaximo(t *testing.T) {
	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{
		{Texto: "¿Cariño en el tope?", Tono: TonoCarino},
	}, 3)
	host := e.Jugadores[0]
	if host.ego != EgoMaximo {
		t.Fatalf("ego inicial = %d, esperaba %d", host.ego, EgoMaximo)
	}
	rondaID := e.Ronda.ID
	e = votarTodosEgo(t, e, reloj, host.ID)
	if e.Resultado == nil || e.Resultado.rondaID != rondaID {
		t.Fatalf("cierre inesperado: %+v", e.Resultado)
	}
	if e.Jugadores[0].ego != EgoMaximo {
		t.Errorf("el cariño superó el tope: ego = %d", e.Jugadores[0].ego)
	}
	if e.Resultado.reaccion != ReaccionCuracion {
		t.Errorf("reaccion = %q, esperaba %q", e.Resultado.reaccion, ReaccionCuracion)
	}
	snap, _ := Proyectar(e, host.SesionID, reloj.Ahora())
	if snap.Resultado == nil || len(snap.Resultado.Podio) != 1 {
		t.Fatalf("podio inesperado: %+v", snap.Resultado)
	}
	entrada := snap.Resultado.Podio[0]
	if entrada.Aspecto != AspectoFeliz || entrada.Reaccion != ReaccionCuracion {
		t.Fatalf("podio de cariño en el tope inesperado: %+v", entrada)
	}
	comprobarSinDatosPrivadosVisuales(t, snap, false)
}

func comprobarSinDatosPrivadosVisuales(t *testing.T, snap Snapshot, finalizado bool) {
	t.Helper()
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("serializar snapshot: %v", err)
	}
	texto := string(raw)
	for _, prohibido := range []string{
		`"ego"`, `"dano"`, `"daño"`, `"delta"`, `"deltas"`, `"autor"`, `"autores"`,
		`"total_votos"`, `"distribucion"`, `"pulla"`, `"carino"`, `"afectados"`,
	} {
		if strings.Contains(texto, prohibido) {
			t.Errorf("el snapshot expone %s: %s", prohibido, texto)
		}
	}
	if !finalizado && !strings.Contains(texto, `"reaccion"`) {
		t.Errorf("el resultado debe incluir reaccion: %s", texto)
	}
	if finalizado && (strings.Contains(texto, `"reaccion"`) || strings.Contains(texto, "palazo")) {
		t.Errorf("finalizado no debe exponer reacciones: %s", texto)
	}
}
