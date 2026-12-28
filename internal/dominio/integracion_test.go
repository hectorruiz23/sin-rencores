package dominio

import (
	"reflect"
	"testing"
	"time"
)

type miembroIntegracion struct {
	Jugador Jugador
	Sesion  Sesion
}

func nuevaPartidaIntegracion(t *testing.T, cfg Configuracion) (*Partida, *relojFalso) {
	t.Helper()
	p, err := NuevaPartida(cfg)
	if err != nil {
		t.Fatalf("NuevaPartida: %+v", err)
	}
	return p, nuevoRelojFalso()
}

func aplicarIntegracion(t *testing.T, p *Partida, ahora time.Time, c Comando) Transicion {
	t.Helper()
	antes := p.Estado().Revision
	tr := p.AplicarEn(ahora, c)
	if !tr.Aceptada || tr.Error != nil {
		t.Fatalf("comando %s rechazado: %+v", c.Nombre, tr.Error)
	}
	if tr.Estado.Revision != p.Estado().Revision {
		t.Fatalf("la partida no conserva el estado de %s", c.Nombre)
	}
	if tr.SinCambio {
		if tr.Estado.Revision != antes {
			t.Fatalf("%s no-op cambió la revisión de %d a %d", c.Nombre, antes, tr.Estado.Revision)
		}
	} else if tr.Estado.Revision != antes+1 {
		t.Fatalf("revisión tras %s = %d, esperaba %d", c.Nombre, tr.Estado.Revision, antes+1)
	}
	return tr
}

func comprobarEventosIntegracion(t *testing.T, tr Transicion, tipos ...string) {
	t.Helper()
	if len(tr.Eventos) != len(tipos) {
		t.Fatalf("eventos = %+v, esperaba tipos %v", tr.Eventos, tipos)
	}
	for i, tipo := range tipos {
		if tr.Eventos[i].Tipo != tipo || tr.Eventos[i].Revision != tr.Estado.Revision {
			t.Errorf("evento[%d] = %+v, esperaba %s en revisión %d", i, tr.Eventos[i], tipo, tr.Estado.Revision)
		}
	}
}

func altaJugadorIntegracion(t *testing.T, p *Partida, nombre, avatar string) Transicion {
	t.Helper()
	antes := p.Estado().Revision
	tr := p.AltaJugador(SolicitudAltaJugador{Nombre: nombre, Avatar: avatar})
	if !tr.Aceptada || tr.Error != nil {
		t.Fatalf("alta de %q rechazada: %+v", nombre, tr.Error)
	}
	if tr.Estado.Revision != antes+1 {
		t.Fatalf("revisión tras alta de %q = %d, esperaba %d", nombre, tr.Estado.Revision, antes+1)
	}
	comprobarEventosIntegracion(t, tr, EventoJugadorEntrado)
	return tr
}

func miembroPorNombre(t *testing.T, p *Partida, nombre string) miembroIntegracion {
	t.Helper()
	e := p.Estado()
	for _, j := range e.Jugadores {
		if j.Nombre != nombre {
			continue
		}
		for _, s := range e.Sesiones {
			if s.ID == j.SesionID {
				return miembroIntegracion{Jugador: j, Sesion: s}
			}
		}
	}
	t.Fatalf("no existe el jugador %q en la partida", nombre)
	return miembroIntegracion{}
}

func nombresJugadoresIntegracion(e Estado) []string {
	nombres := make([]string, 0, len(e.Jugadores))
	for _, j := range e.Jugadores {
		nombres = append(nombres, j.Nombre)
	}
	return nombres
}

func nombresIDsIntegracion(e Estado, ids []string) []string {
	nombres := make([]string, 0, len(ids))
	for _, id := range ids {
		j, ok := e.BuscarJugador(id)
		if !ok {
			nombres = append(nombres, "desconocido:"+id)
			continue
		}
		nombres = append(nombres, j.Nombre)
	}
	return nombres
}

func aciertosIntegracion(e Estado) map[string]int {
	aciertos := make(map[string]int, len(e.Jugadores))
	for _, j := range e.Jugadores {
		aciertos[j.Nombre] = j.Aciertos
	}
	return aciertos
}

func comprobarPodioIntegracion(t *testing.T, res *Resultado, pregunta string, esperado []EntradaPodio) {
	t.Helper()
	if res == nil {
		t.Fatal("el resultado es nil")
	}
	if res.Pregunta != pregunta {
		t.Errorf("pregunta del resultado = %q, esperaba %q", res.Pregunta, pregunta)
	}
	if len(res.Podio) != len(esperado) {
		t.Fatalf("podio has %d entradas (%+v), esperaba %d", len(res.Podio), res.Podio, len(esperado))
	}
	for i, quiero := range esperado {
		got := res.Podio[i]
		if got.Nombre != quiero.Nombre || got.Avatar != quiero.Avatar || got.Porcentaje != quiero.Porcentaje {
			t.Errorf("podio[%d] = {%s %s %d%%}, esperaba {%s %s %d%%}",
				i, got.Nombre, got.Avatar, got.Porcentaje,
				quiero.Nombre, quiero.Avatar, quiero.Porcentaje)
		}
	}
}

func votarIntegracion(t *testing.T, p *Partida, ahora time.Time, sesionID, rondaID, candidatoID string) Transicion {
	t.Helper()
	tr := aplicarIntegracion(t, p, ahora, Comando{
		Nombre:      ComandoVotar,
		SesionID:    sesionID,
		RondaID:     rondaID,
		CandidatoID: candidatoID,
	})
	comprobarEventosIntegracion(t, tr, EventoVotoEmitido)
	return tr
}

func TestIntegracionPartidaCompletaCincoJugadores(t *testing.T) {
	const (
		q1         = "¿Quién es más probable que organice el plan del fin de semana?"
		qSugerida  = "¿Quién aparecería con el plan ya reservado?"
		q2         = "¿Quién llegaría primero a una quedada?"
		pin        = "K7M2QX"
		textoSuger = "  ¿Quién   aparecería con el plan ya reservado?  "
	)

	p, reloj := nuevaPartidaIntegracion(t, Configuracion{
		PIN:              pin,
		Modalidad:        ModalidadAnfitrionJugador,
		TemporizadorS:    intPtr(30),
		Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:           FuentePropias,
		PreguntasPropias: q1 + "\n" + q2,
	})

	altas := []SolicitudAltaJugador{
		{Nombre: "María", Avatar: "gata"},
		{Nombre: "Pablo", Avatar: "mapache"},
		{Nombre: "Laura", Avatar: "coneja"},
		{Nombre: "Carlos", Avatar: "perro"},
	}
	for _, alta := range altas {
		altaJugadorIntegracion(t, p, alta.Nombre, alta.Avatar)
	}

	ordenEsperado := []string{"Héctor", "María", "Pablo", "Laura", "Carlos"}
	if got := nombresJugadoresIntegracion(p.Estado()); !reflect.DeepEqual(got, ordenEsperado) {
		t.Fatalf("orden de jugadores = %v, esperaba %v", got, ordenEsperado)
	}
	if p.Estado().PIN != pin || p.Estado().Fase != FaseLobby {
		t.Fatalf("sala inicial = PIN %q, fase %s; esperaba PIN %q en lobby", p.Estado().PIN, p.Estado().Fase, pin)
	}

	hostID := p.Estado().AnfitrionSesionID
	inicio := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoIniciarPartida,
		SesionID: hostID,
	})
	comprobarEventosIntegracion(t, inicio, EventoPartidaIniciada, EventoRondaAbierta)

	e := p.Estado()
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil {
		t.Fatalf("estado tras iniciar = fase %s ronda %+v", e.Fase, e.Ronda)
	}
	if e.Ronda.ID != "r-1" || e.Ronda.Numero != 1 || e.Ronda.Pregunta != q1 {
		t.Fatalf("ronda 1 = %+v, esperaba r-1 con %q", e.Ronda, q1)
	}
	if got := nombresIDsIntegracion(e, e.Ronda.Candidatos); !reflect.DeepEqual(got, ordenEsperado) {
		t.Fatalf("candidatos ronda 1 = %v, esperaba %v", got, ordenEsperado)
	}
	if !e.VenceEn.Equal(reloj.Ahora().Add(30 * time.Second)) {
		t.Fatalf("vencimiento ronda 1 = %v", e.VenceEn)
	}

	// Una sugerencia de un invitado durante la ronda entra en el carril
	// preferente y no sustituye la pregunta activa.
	reloj.Avanzar(5 * time.Second)
	laura := miembroPorNombre(t, p, "Laura")
	aporte := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoAportarPregunta,
		SesionID: laura.Sesion.ID,
		Texto:    textoSuger,
	})
	comprobarEventosIntegracion(t, aporte, EventoPreguntaAportada)
	if p.Estado().Ronda == nil || p.Estado().Ronda.ID != "r-1" || p.Estado().Ronda.Pregunta != q1 {
		t.Fatalf("la sugerencia alteró la ronda activa: %+v", p.Estado().Ronda)
	}

	// Ronda 1: ejemplo_base de testdata/partidas.json.
	votos1 := []struct{ votante, candidato string }{
		{"Héctor", "María"},
		{"María", "María"},
		{"Pablo", "Héctor"},
		{"Laura", "María"},
		{"Carlos", "Pablo"},
	}
	for _, voto := range votos1 {
		votante := miembroPorNombre(t, p, voto.votante)
		candidato := miembroPorNombre(t, p, voto.candidato)
		votarIntegracion(t, p, reloj.Ahora(), votante.Sesion.ID, "r-1", candidato.Jugador.ID)
	}

	reloj.Avanzar(25 * time.Second) // 30 s exactos desde el inicio
	cierre1 := p.CumplirPlazo("r-1", reloj.Ahora())
	if !cierre1.Aceptada || cierre1.Error != nil {
		t.Fatalf("cierre por plazo de ronda 1 rechazado: %+v", cierre1)
	}
	comprobarEventosIntegracion(t, cierre1, EventoRondaCerrada)
	comprobarPodioIntegracion(t, p.Estado().Resultado, q1, []EntradaPodio{
		{Nombre: "María", Avatar: "gata", Porcentaje: 60},
		{Nombre: "Héctor", Avatar: "zorro", Porcentaje: 20},
		{Nombre: "Pablo", Avatar: "mapache", Porcentaje: 20},
	})
	esperados1 := map[string]int{"Héctor": 1, "María": 1, "Pablo": 0, "Laura": 1, "Carlos": 0}
	if got := aciertosIntegracion(p.Estado()); !reflect.DeepEqual(got, esperados1) {
		t.Fatalf("aciertos tras ronda 1 = %v, esperaba %v", got, esperados1)
	}
	if len(p.Estado().Clasificacion) != 0 {
		t.Fatal("la clasificación no debe existir antes de finalizar")
	}

	// El resultado espera al anfitrión: aunque el reloj avance, no se avanza
	// ni se recalcula el podio por sí solo.
	revisionResultado1 := p.Estado().Revision
	reloj.Avanzar(2 * time.Minute)
	avisoViejo := p.CumplirPlazo("r-1", reloj.Ahora())
	if !avisoViejo.Ignorada || p.Estado().Fase != FaseResultado ||
		p.Estado().Revision != revisionResultado1 || p.Estado().Resultado == nil {
		t.Fatalf("el resultado no permaneció controlado manualmente: %+v", avisoViejo)
	}

	// Avance manual: la sugerencia preferente pasa antes que la pregunta base q2.
	siguiente1 := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoSiguiente,
		SesionID: hostID,
	})
	comprobarEventosIntegracion(t, siguiente1, EventoRondaAbierta)
	e = p.Estado()
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.ID != "r-2" ||
		e.Ronda.Numero != 2 || e.Ronda.Pregunta != qSugerida || e.Resultado != nil {
		t.Fatalf("ronda 2 = %+v, esperaba sugerencia %q sin resultado", e.Ronda, qSugerida)
	}
	if got := nombresIDsIntegracion(e, e.Ronda.Candidatos); !reflect.DeepEqual(got, ordenEsperado) {
		t.Fatalf("candidatos ronda 2 = %v, esperaba %v", got, ordenEsperado)
	}
	if !e.VenceEn.Equal(reloj.Ahora().Add(30 * time.Second)) {
		t.Fatalf("vencimiento ronda 2 = %v", e.VenceEn)
	}

	// Ronda 2: empate_primero de testdata/partidas.json.
	votos2 := []struct{ votante, candidato string }{
		{"Héctor", "María"},
		{"María", "Pablo"},
		{"Pablo", "María"},
		{"Laura", "Pablo"},
		{"Carlos", "Héctor"},
	}
	for _, voto := range votos2 {
		votante := miembroPorNombre(t, p, voto.votante)
		candidato := miembroPorNombre(t, p, voto.candidato)
		votarIntegracion(t, p, reloj.Ahora(), votante.Sesion.ID, "r-2", candidato.Jugador.ID)
	}
	reloj.Avanzar(30 * time.Second)
	cierre2 := p.CumplirPlazo("r-2", reloj.Ahora())
	if !cierre2.Aceptada || cierre2.Error != nil {
		t.Fatalf("cierre por plazo de ronda 2 rechazado: %+v", cierre2)
	}
	comprobarEventosIntegracion(t, cierre2, EventoRondaCerrada)
	comprobarPodioIntegracion(t, p.Estado().Resultado, qSugerida, []EntradaPodio{
		{Nombre: "María", Avatar: "gata", Porcentaje: 40},
		{Nombre: "Pablo", Avatar: "mapache", Porcentaje: 40},
		{Nombre: "Héctor", Avatar: "zorro", Porcentaje: 20},
	})
	esperados2 := map[string]int{"Héctor": 2, "María": 2, "Pablo": 1, "Laura": 2, "Carlos": 0}
	if got := aciertosIntegracion(p.Estado()); !reflect.DeepEqual(got, esperados2) {
		t.Fatalf("aciertos tras ronda 2 = %v, esperaba %v", got, esperados2)
	}
	aciertosAntesDelTercero := aciertosIntegracion(p.Estado())

	reloj.Avanzar(1 * time.Minute)
	if aviso := p.CumplirPlazo("r-2", reloj.Ahora()); !aviso.Ignorada || p.Estado().Fase != FaseResultado {
		t.Fatalf("el resultado de la ronda 2 debía esperar al anfitrión: %+v", aviso)
	}

	// Avance manual a la pregunta base pendiente.
	siguiente2 := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoSiguiente,
		SesionID: hostID,
	})
	comprobarEventosIntegracion(t, siguiente2, EventoRondaAbierta)
	e = p.Estado()
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.ID != "r-3" ||
		e.Ronda.Numero != 3 || e.Ronda.Pregunta != q2 || e.Resultado != nil {
		t.Fatalf("ronda 3 = %+v, esperaba pregunta base %q", e.Ronda, q2)
	}
	if got := nombresIDsIntegracion(e, e.Ronda.Candidatos); !reflect.DeepEqual(got, ordenEsperado) {
		t.Fatalf("candidatos ronda 3 = %v, esperaba %v", got, ordenEsperado)
	}

	// Ronda 3: hay votos abiertos, pero el anfitrión finaliza manualmente antes
	// del cierre. La ronda se descarta y no modifica el ranking acumulado.
	carlos := miembroPorNombre(t, p, "Carlos")
	for _, nombre := range ordenEsperado {
		votante := miembroPorNombre(t, p, nombre)
		votarIntegracion(t, p, reloj.Ahora(), votante.Sesion.ID, "r-3", carlos.Jugador.ID)
	}
	reloj.Avanzar(5 * time.Second)
	fin := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoFinalizar,
		SesionID: hostID,
	})
	comprobarEventosIntegracion(t, fin, EventoPartidaFinalizada)
	e = p.Estado()
	if e.Fase != FaseFinalizado || e.Ronda != nil || e.Resultado != nil {
		t.Fatalf("estado final incorrecto: fase=%s ronda=%+v resultado=%+v", e.Fase, e.Ronda, e.Resultado)
	}

	type filaEsperada struct {
		posicion int
		nombre   string
		avatar   string
		aciertos int
	}
	clasificacionEsperada := []filaEsperada{
		{1, "Héctor", "zorro", 2},
		{1, "María", "gata", 2},
		{1, "Laura", "coneja", 2},
		{4, "Pablo", "mapache", 1},
		{5, "Carlos", "perro", 0},
	}
	if len(e.Clasificacion) != len(clasificacionEsperada) {
		t.Fatalf("clasificación = %+v, esperaba %d entradas", e.Clasificacion, len(clasificacionEsperada))
	}
	for i, quiero := range clasificacionEsperada {
		got := e.Clasificacion[i]
		if got.Posicion != quiero.posicion || got.Nombre != quiero.nombre ||
			got.Avatar != quiero.avatar || got.Aciertos != quiero.aciertos {
			t.Errorf("clasificación[%d] = {%d %s %s %d}, esperaba {%d %s %s %d}",
				i, got.Posicion, got.Nombre, got.Avatar, got.Aciertos,
				quiero.posicion, quiero.nombre, quiero.avatar, quiero.aciertos)
		}
	}
	if got := aciertosIntegracion(e); !reflect.DeepEqual(got, aciertosAntesDelTercero) {
		t.Fatalf("la ronda 3 modificó los aciertos: %v, esperaba %v", got, aciertosAntesDelTercero)
	}

	// Terminal: ni comandos, ni altas, ni desconexiones alteran la partida.
	antesFinal := p.Estado()
	comandosFinales := []Comando{
		{Nombre: ComandoVotar, SesionID: hostID, RondaID: "r-3", CandidatoID: carlos.Jugador.ID},
		{Nombre: ComandoAportarPregunta, SesionID: hostID, Texto: "¿Pregunta tardía?"},
		{Nombre: ComandoFinalizar, SesionID: hostID},
	}
	for _, c := range comandosFinales {
		var tr Transicion
		if c.Nombre == ComandoFinalizar {
			tr = p.Aplicar(Comando{Nombre: c.Nombre, SesionID: c.SesionID, Ahora: reloj.Ahora()})
		} else {
			tr = p.AplicarEn(reloj.Ahora(), c)
		}
		comprobarRechazoIntacto(t, tr, antesFinal, CodigoPartidaFinalizada)
		if p.Estado().Revision != antesFinal.Revision {
			t.Fatalf("un comando terminal modificó la partida: %+v", p.Estado())
		}
	}
	if tr := p.AltaJugador(SolicitudAltaJugador{Nombre: "Tarde", Avatar: "oso"}); tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
		t.Fatalf("alta tras finalizar = %+v, esperaba partida_finalizada", tr)
	}
	if tr := p.AltaObservador(); tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
		t.Fatalf("observador tras finalizar = %+v, esperaba partida_finalizada", tr)
	}
}

func TestIntegracionSaltarYAgotarPreguntas(t *testing.T) {
	t.Run("saltar consume la activa y abre la siguiente pendiente", func(t *testing.T) {
		const (
			qA = "¿Pregunta A?"
			qB = "¿Pregunta B?"
			qC = "¿Pregunta C?"
			qD = "¿Pregunta aportada D?"
		)
		p, reloj := nuevaPartidaIntegracion(t, Configuracion{
			PIN:              "K7M2QX",
			Modalidad:        ModalidadAnfitrionJugador,
			TemporizadorS:    intPtr(30),
			Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
			Fuente:           FuentePropias,
			PreguntasPropias: qA + "\n" + qB + "\n" + qC,
		})
		altaJugadorIntegracion(t, p, "María", "gata")
		altaJugadorIntegracion(t, p, "Pablo", "mapache")
		hostID := p.Estado().AnfitrionSesionID
		maria := miembroPorNombre(t, p, "María")

		inicio := aplicarIntegracion(t, p, reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: hostID})
		comprobarEventosIntegracion(t, inicio, EventoPartidaIniciada, EventoRondaAbierta)
		if p.Estado().Ronda == nil || p.Estado().Ronda.ID != "r-1" || p.Estado().Ronda.Pregunta != qA {
			t.Fatalf("ronda 1 incorrecta: %+v", p.Estado().Ronda)
		}
		hector := miembroPorNombre(t, p, "Héctor")
		votarIntegracion(t, p, reloj.Ahora(), maria.Sesion.ID, "r-1", hector.Jugador.ID)

		salto1 := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoSaltarPregunta,
			SesionID: hostID,
			RondaID:  "r-1",
		})
		comprobarEventosIntegracion(t, salto1, EventoRondaSaltada, EventoRondaAbierta)
		if p.Estado().Fase != FaseTurnoAbierto || p.Estado().Ronda == nil ||
			p.Estado().Ronda.ID != "r-2" || p.Estado().Ronda.Pregunta != qB {
			t.Fatalf("tras saltar qA debía abrirse qB: %+v", p.Estado().Ronda)
		}
		if len(p.Estado().Ronda.votos) != 0 || p.Estado().Resultado != nil {
			t.Fatalf("el salto no descartó votos/podio: %+v", p.Estado().Ronda)
		}
		for nombre, aciertos := range aciertosIntegracion(p.Estado()) {
			if aciertos != 0 {
				t.Errorf("el salto repartió puntos a %s: %d", nombre, aciertos)
			}
		}

		salto2 := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoSaltarPregunta,
			SesionID: hostID,
			RondaID:  "r-2",
		})
		comprobarEventosIntegracion(t, salto2, EventoRondaSaltada, EventoRondaAbierta)
		if p.Estado().Ronda == nil || p.Estado().Ronda.ID != "r-3" || p.Estado().Ronda.Pregunta != qC {
			t.Fatalf("tras saltar qB debía abrirse qC: %+v", p.Estado().Ronda)
		}

		salto3 := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoSaltarPregunta,
			SesionID: hostID,
			RondaID:  "r-3",
		})
		comprobarEventosIntegracion(t, salto3, EventoRondaSaltada, EventoEsperaPregunta)
		if p.Estado().Fase != FaseEsperaPregunta || p.Estado().Ronda != nil ||
			p.Estado().Resultado != nil || p.Estado().HayPreguntaPendiente() {
			t.Fatalf("al agotar la cola debía entrar en espera: %+v", p.Estado())
		}

		antes := p.Estado()
		sinPendiente := p.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: hostID})
		comprobarRechazoIntacto(t, sinPendiente, antes, CodigoSinPreguntaPendiente)

		aporte := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoAportarPregunta,
			SesionID: maria.Sesion.ID,
			Texto:    qD,
		})
		comprobarEventosIntegracion(t, aporte, EventoPreguntaAportada)
		if p.Estado().Fase != FaseEsperaPregunta || p.Estado().Ronda != nil || !p.Estado().HayPreguntaPendiente() {
			t.Fatalf("una aportación en espera no debe abrir ronda por sí sola: %+v", p.Estado())
		}
		reloj.Avanzar(time.Hour)
		if p.Estado().Fase != FaseEsperaPregunta || p.Estado().Ronda != nil {
			t.Fatalf("la espera no debe avanzar sola: %+v", p.Estado())
		}

		continuar := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoSiguiente,
			SesionID: hostID,
		})
		comprobarEventosIntegracion(t, continuar, EventoRondaAbierta)
		if p.Estado().Fase != FaseTurnoAbierto || p.Estado().Ronda == nil ||
			p.Estado().Ronda.ID != "r-4" || p.Estado().Ronda.Pregunta != qD ||
			!p.Estado().VenceEn.Equal(reloj.Ahora().Add(30*time.Second)) {
			t.Fatalf("siguiente desde espera no abrió la pregunta aportada: %+v", p.Estado().Ronda)
		}
	})

	t.Run("cerrar la última pregunta entra en espera y permite finalizar", func(t *testing.T) {
		const qUnica = "¿Única pregunta?"
		p, reloj := nuevaPartidaIntegracion(t, Configuracion{
			PIN:              "K7M2QX",
			Modalidad:        ModalidadAnfitrionJugador,
			TemporizadorS:    nil,
			Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
			Fuente:           FuentePropias,
			PreguntasPropias: qUnica,
		})
		altaJugadorIntegracion(t, p, "María", "gata")
		altaJugadorIntegracion(t, p, "Pablo", "mapache")
		hostID := p.Estado().AnfitrionSesionID

		aplicarIntegracion(t, p, reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: hostID})
		cierre := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoCerrarRonda,
			SesionID: hostID,
			RondaID:  p.Estado().Ronda.ID,
		})
		comprobarEventosIntegracion(t, cierre, EventoRondaCerrada)
		if p.Estado().Fase != FaseResultado || p.Estado().Resultado == nil ||
			len(p.Estado().Resultado.Podio) != 0 || p.Estado().Resultado.Pregunta != qUnica {
			t.Fatalf("resultado sin votos incorrecto: %+v", p.Estado().Resultado)
		}
		for nombre, aciertos := range aciertosIntegracion(p.Estado()) {
			if aciertos != 0 {
				t.Errorf("cero votos repartió puntos a %s: %d", nombre, aciertos)
			}
		}

		siguiente := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoSiguiente,
			SesionID: hostID,
		})
		comprobarEventosIntegracion(t, siguiente, EventoEsperaPregunta)
		if p.Estado().Fase != FaseEsperaPregunta || p.Estado().Resultado != nil ||
			p.Estado().Ronda != nil || p.Estado().HayPreguntaPendiente() {
			t.Fatalf("sin preguntas pendientes debía quedar en espera: %+v", p.Estado())
		}

		fin := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
			Nombre:   ComandoFinalizar,
			SesionID: hostID,
		})
		comprobarEventosIntegracion(t, fin, EventoPartidaFinalizada)
		if p.Estado().Fase != FaseFinalizado || len(p.Estado().Clasificacion) != 3 {
			t.Fatalf("final desde espera incorrecto: %+v", p.Estado().Clasificacion)
		}
		for i, nombre := range []string{"Héctor", "María", "Pablo"} {
			got := p.Estado().Clasificacion[i]
			if got.Nombre != nombre || got.Aciertos != 0 || got.Posicion != 1 {
				t.Errorf("clasificación[%d] = %+v, esperaba %s con 0 aciertos y posición 1", i, got, nombre)
			}
		}
	})
}

func TestIntegracionAnfitrionDirectorSinVoto(t *testing.T) {
	const q1 = "¿Quién organiza?"
	const q2 = "¿Quién llega tarde?"
	p, reloj := nuevaPartidaIntegracion(t, Configuracion{
		PIN:              "K7M2QX",
		Modalidad:        ModalidadAnfitrionDirector,
		TemporizadorS:    nil,
		Fuente:           FuentePropias,
		PreguntasPropias: q1 + "\n" + q2,
	})
	for _, alta := range []SolicitudAltaJugador{
		{Nombre: "Ana", Avatar: "zorro"},
		{Nombre: "Bruno", Avatar: "gata"},
		{Nombre: "Carla", Avatar: "mapache"},
	} {
		altaJugadorIntegracion(t, p, alta.Nombre, alta.Avatar)
	}
	observador := p.AltaObservador()
	if !observador.Aceptada || p.Estado().Revision != 5 {
		t.Fatalf("alta de observador rechazada: %+v", observador)
	}
	comprobarEventosIntegracion(t, observador, EventoObservadorEntrado)

	if got := nombresJugadoresIntegracion(p.Estado()); !reflect.DeepEqual(got, []string{"Ana", "Bruno", "Carla"}) {
		t.Fatalf("el director no debe ocupar plaza: %v", got)
	}
	directorID := p.Estado().AnfitrionSesionID
	var director Sesion
	var observadorID string
	for _, s := range p.Estado().Sesiones {
		switch {
		case s.ID == directorID:
			director = s
		case s.Rol == RolObservador:
			observadorID = s.ID
		}
	}
	if director.Rol != RolAnfitrionDirector || director.Participacion != ParticipacionNinguna || director.JugadorID != "" {
		t.Fatalf("sesión del director incorrecta: %+v", director)
	}
	if observadorID == "" {
		t.Fatal("no se encontró la sesión observadora")
	}

	inicio := aplicarIntegracion(t, p, reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: directorID})
	comprobarEventosIntegracion(t, inicio, EventoPartidaIniciada, EventoRondaAbierta)
	rondaID := p.Estado().Ronda.ID
	if got := nombresIDsIntegracion(p.Estado(), p.Estado().Ronda.Candidatos); !reflect.DeepEqual(got, []string{"Ana", "Bruno", "Carla"}) {
		t.Fatalf("candidatos con director = %v", got)
	}
	if !p.Estado().VenceEn.IsZero() {
		t.Fatalf("ronda ilimitada con vencimiento %v", p.Estado().VenceEn)
	}

	ana := miembroPorNombre(t, p, "Ana")
	bruno := miembroPorNombre(t, p, "Bruno")
	carla := miembroPorNombre(t, p, "Carla")

	// El director aporta preguntas, pero no vota; el observador tampoco.
	antes := p.Estado()
	permitidos := []struct {
		nombre  NombreComando
		sesion  string
		rondaID string
		texto   string
	}{
		{ComandoVotar, directorID, rondaID, ""},
		{ComandoVotar, observadorID, rondaID, ""},
		{ComandoAportarPregunta, observadorID, "", "¿Pregunta de la TV?"},
	}
	for _, caso := range permitidos {
		tr := p.AplicarEn(reloj.Ahora(), Comando{
			Nombre:      caso.nombre,
			SesionID:    caso.sesion,
			RondaID:     caso.rondaID,
			CandidatoID: ana.Jugador.ID,
			Texto:       caso.texto,
		})
		comprobarRechazoIntacto(t, tr, antes, CodigoPermisoDenegado)
		if p.Estado().Revision != antes.Revision {
			t.Fatalf("un rechazo de permiso modificó la partida")
		}
	}

	aporteDirector := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoAportarPregunta,
		SesionID: directorID,
		Texto:    "¿Pregunta del director?",
	})
	comprobarEventosIntegracion(t, aporteDirector, EventoPreguntaAportada)
	if p.Estado().Ronda == nil || p.Estado().Ronda.Pregunta != q1 {
		t.Fatalf("el aporte del director sustituyó la pregunta activa: %+v", p.Estado().Ronda)
	}

	votarIntegracion(t, p, reloj.Ahora(), ana.Sesion.ID, rondaID, bruno.Jugador.ID)
	votarIntegracion(t, p, reloj.Ahora(), bruno.Sesion.ID, rondaID, ana.Jugador.ID)
	votarIntegracion(t, p, reloj.Ahora(), carla.Sesion.ID, rondaID, ana.Jugador.ID)

	cierre := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoCerrarRonda,
		SesionID: directorID,
		RondaID:  rondaID,
	})
	comprobarEventosIntegracion(t, cierre, EventoRondaCerrada)
	comprobarPodioIntegracion(t, p.Estado().Resultado, q1, []EntradaPodio{
		{Nombre: "Ana", Avatar: "zorro", Porcentaje: 67},
		{Nombre: "Bruno", Avatar: "gata", Porcentaje: 33},
	})

	fin := aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre:   ComandoFinalizar,
		SesionID: directorID,
	})
	comprobarEventosIntegracion(t, fin, EventoPartidaFinalizada)
	e := p.Estado()
	if e.Fase != FaseFinalizado || e.Ronda != nil || e.Resultado != nil || e.HayPreguntaPendiente() {
		t.Fatalf("estado final con director incorrecto: %+v", e)
	}
	esperada := []EntradaClasificacion{
		{Posicion: 1, Nombre: "Bruno", Avatar: "gata", Aciertos: 1},
		{Posicion: 1, Nombre: "Carla", Avatar: "mapache", Aciertos: 1},
		{Posicion: 3, Nombre: "Ana", Avatar: "zorro", Aciertos: 0},
	}
	if len(e.Clasificacion) != len(esperada) {
		t.Fatalf("clasificación con director = %+v, esperaba %d entradas", e.Clasificacion, len(esperada))
	}
	for i, quiero := range esperada {
		got := e.Clasificacion[i]
		if got.Posicion != quiero.Posicion || got.Nombre != quiero.Nombre ||
			got.Avatar != quiero.Avatar || got.Aciertos != quiero.Aciertos {
			t.Errorf("clasificación[%d] = %+v, esperaba %+v", i, got, quiero)
		}
	}
}

func TestIntegracionFinalConEmpateAltaTardiaSalidaYTurnoDescartado(t *testing.T) {
	const (
		q1 = "¿Quién organiza la primera quedada?"
		q2 = "¿Quién propone el siguiente plan?"
		q3 = "¿Quién llega más tarde?"
		q4 = "¿Quién cierra la cuenta?"
	)
	p, reloj := nuevaPartidaIntegracion(t, Configuracion{
		PIN:              "K7M2QX",
		Modalidad:        ModalidadAnfitrionJugador,
		TemporizadorS:    nil,
		Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:           FuentePropias,
		PreguntasPropias: q1 + "\n" + q2 + "\n" + q3 + "\n" + q4,
	})
	for _, alta := range []SolicitudAltaJugador{
		{Nombre: "Ana", Avatar: "gato"},
		{Nombre: "Bruno", Avatar: "oso"},
		{Nombre: "Carla", Avatar: "tortuga"},
	} {
		altaJugadorIntegracion(t, p, alta.Nombre, alta.Avatar)
	}
	altaObservador := p.AltaObservador()
	if !altaObservador.Aceptada || altaObservador.Error != nil {
		t.Fatalf("alta de observador rechazada: %+v", altaObservador.Error)
	}
	comprobarEventosIntegracion(t, altaObservador, EventoObservadorEntrado)
	observadorID := ""
	for _, s := range p.Estado().Sesiones {
		if s.Rol == RolObservador {
			observadorID = s.ID
		}
	}
	if observadorID == "" {
		t.Fatal("no se encontró la sesión observadora")
	}
	host := miembroPorNombre(t, p, "Héctor")

	comprobarEventosIntegracion(t, aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre: ComandoIniciarPartida, SesionID: host.Sesion.ID,
	}), EventoPartidaIniciada, EventoRondaAbierta)
	ronda1 := p.Estado().Ronda.ID

	// Alta tardía durante el turno abierto: entra en la partida, pero no es
	// votante ni candidata de esta ronda.
	altaJugadorIntegracion(t, p, "Daniel", "lechuza")
	daniel := miembroPorNombre(t, p, "Daniel")
	if p.Estado().Ronda.IncluyeVotante(daniel.Jugador.ID) || p.Estado().Ronda.IncluyeCandidato(daniel.Jugador.ID) {
		t.Fatalf("el alta tardía entró en la ronda abierta: %+v", p.Estado().Ronda)
	}
	antesVotoTardio := p.Estado()
	votoTardio := p.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: daniel.Sesion.ID, RondaID: ronda1, CandidatoID: host.Jugador.ID,
	})
	comprobarRechazoIntacto(t, votoTardio, antesVotoTardio, CodigoJugadorNoElegible)

	ana := miembroPorNombre(t, p, "Ana")
	bruno := miembroPorNombre(t, p, "Bruno")
	carla := miembroPorNombre(t, p, "Carla")
	for _, votante := range []miembroIntegracion{host, ana, bruno, carla} {
		votarIntegracion(t, p, reloj.Ahora(), votante.Sesion.ID, ronda1, ana.Jugador.ID)
	}

	// Carla sale antes de cerrar la primera ronda; su voto y su acierto se
	// conservan para la clasificación final.
	comprobarEventosIntegracion(t, p.DesconectarSesionEn(reloj.Ahora(), carla.Sesion.ID), EventoSesionDesconectada)
	comprobarEventosIntegracion(t, aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: host.Sesion.ID, RondaID: ronda1,
	}), EventoRondaCerrada)
	comprobarPodioIntegracion(t, p.Estado().Resultado, q1, []EntradaPodio{
		{Nombre: "Ana", Avatar: "gato", Porcentaje: 100},
	})
	esperados1 := map[string]int{"Héctor": 1, "Ana": 1, "Bruno": 1, "Carla": 1, "Daniel": 0}
	if got := aciertosIntegracion(p.Estado()); !reflect.DeepEqual(got, esperados1) {
		t.Fatalf("aciertos tras ronda 1 = %v, esperaba %v", got, esperados1)
	}

	// Segunda ronda con Carla ausente y Daniel ya elegible. Ana, Héctor y
	// Daniel votan a Bruno; Bruno vota a Ana: Héctor y Ana empatan en cabeza.
	comprobarEventosIntegracion(t, aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre: ComandoSiguiente, SesionID: host.Sesion.ID,
	}), EventoRondaAbierta)
	e := p.Estado()
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.Pregunta != q2 || e.Ronda.Numero != 2 {
		t.Fatalf("ronda 2 inesperada: %+v", e.Ronda)
	}
	if e.Ronda.IncluyeVotante(carla.Jugador.ID) || e.Ronda.IncluyeCandidato(carla.Jugador.ID) {
		t.Fatal("Carla, ausente, no debe entrar en la ronda 2")
	}
	if !e.Ronda.IncluyeVotante(daniel.Jugador.ID) || !e.Ronda.IncluyeCandidato(daniel.Jugador.ID) {
		t.Fatal("Daniel debe entrar en la ronda 2 tras el alta tardía")
	}
	ronda2 := e.Ronda.ID
	for _, voto := range []struct {
		votante, candidato miembroIntegracion
	}{
		{host, bruno},
		{ana, bruno},
		{daniel, bruno},
		{bruno, ana},
	} {
		votarIntegracion(t, p, reloj.Ahora(), voto.votante.Sesion.ID, ronda2, voto.candidato.Jugador.ID)
	}
	comprobarEventosIntegracion(t, aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: host.Sesion.ID, RondaID: ronda2,
	}), EventoRondaCerrada)
	comprobarPodioIntegracion(t, p.Estado().Resultado, q2, []EntradaPodio{
		{Nombre: "Bruno", Avatar: "oso", Porcentaje: 75},
		{Nombre: "Ana", Avatar: "gato", Porcentaje: 25},
	})
	esperados2 := map[string]int{"Héctor": 2, "Ana": 2, "Bruno": 1, "Carla": 1, "Daniel": 1}
	if got := aciertosIntegracion(p.Estado()); !reflect.DeepEqual(got, esperados2) {
		t.Fatalf("aciertos tras ronda 2 = %v, esperaba %v", got, esperados2)
	}

	// Tercera ronda abierta: hay votos, pero finalizar durante la pregunta la
	// descarta sin sumar y consume también la cola pendiente.
	comprobarEventosIntegracion(t, aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre: ComandoSiguiente, SesionID: host.Sesion.ID,
	}), EventoRondaAbierta)
	ronda3 := p.Estado().Ronda.ID
	if p.Estado().Ronda.Pregunta != q3 {
		t.Fatalf("ronda 3 = %q, esperaba %q", p.Estado().Ronda.Pregunta, q3)
	}
	for _, votante := range []miembroIntegracion{host, ana, bruno, daniel} {
		votarIntegracion(t, p, reloj.Ahora(), votante.Sesion.ID, ronda3, daniel.Jugador.ID)
	}
	comprobarEventosIntegracion(t, aplicarIntegracion(t, p, reloj.Ahora(), Comando{
		Nombre: ComandoFinalizar, SesionID: host.Sesion.ID,
	}), EventoPartidaFinalizada)
	e = p.Estado()
	if e.Fase != FaseFinalizado || e.Ronda != nil || e.Resultado != nil || e.HayPreguntaPendiente() {
		t.Fatalf("estado final incorrecto: fase=%s ronda=%v resultado=%v cola=%v",
			e.Fase, e.Ronda, e.Resultado, e.HayPreguntaPendiente())
	}
	if got := aciertosIntegracion(e); !reflect.DeepEqual(got, esperados2) {
		t.Fatalf("la ronda abierta sumó aciertos: %v, esperaba %v", got, esperados2)
	}

	esperada := []EntradaClasificacion{
		{Posicion: 1, Nombre: "Héctor", Avatar: "zorro", Aciertos: 2},
		{Posicion: 1, Nombre: "Ana", Avatar: "gato", Aciertos: 2},
		{Posicion: 3, Nombre: "Bruno", Avatar: "oso", Aciertos: 1},
		{Posicion: 3, Nombre: "Carla", Avatar: "tortuga", Aciertos: 1},
		{Posicion: 3, Nombre: "Daniel", Avatar: "lechuza", Aciertos: 1},
	}
	if len(e.Clasificacion) != len(esperada) {
		t.Fatalf("clasificación = %+v, esperaba %d entradas", e.Clasificacion, len(esperada))
	}
	for i, quiero := range esperada {
		got := e.Clasificacion[i]
		if got.Posicion != quiero.Posicion || got.Nombre != quiero.Nombre ||
			got.Avatar != quiero.Avatar || got.Aciertos != quiero.Aciertos {
			t.Errorf("clasificación[%d] = %+v, esperaba %+v", i, got, quiero)
		}
	}

	// Todos los roles, incluida Carla desconectada y la TV, reciben la misma
	// clasificación; ningún otro campo de fase sobrevive.
	esperadaSnap := make([]ClasificacionSnapshot, 0, len(esperada))
	for _, fila := range esperada {
		esperadaSnap = append(esperadaSnap, ClasificacionSnapshot{
			Posicion: fila.Posicion, Nombre: fila.Nombre, Avatar: fila.Avatar, Aciertos: fila.Aciertos,
		})
	}
	for _, sesionID := range []string{
		host.Sesion.ID, ana.Sesion.ID, bruno.Sesion.ID, carla.Sesion.ID, daniel.Sesion.ID, observadorID,
	} {
		snap, ok := Proyectar(e, sesionID, reloj.Ahora())
		if !ok {
			t.Fatalf("no se pudo proyectar la sesión %q", sesionID)
		}
		if !reflect.DeepEqual(snap.Clasificacion, esperadaSnap) {
			t.Errorf("clasificación de %q = %+v, esperaba %+v", sesionID, snap.Clasificacion, esperadaSnap)
		}
		if snap.Lobby != nil || snap.Ronda != nil || snap.Resultado != nil || snap.Plazo != nil ||
			snap.Progreso != nil || snap.Tu.Voto != nil || snap.Tu.PuedeVotar || snap.Tu.PuedeAportar {
			t.Errorf("snapshot final de %q con datos de otra fase o acciones: %+v", sesionID, snap)
		}
		if sesionID == host.Sesion.ID {
			if snap.Tu.Controles == nil || *snap.Tu.Controles != (ControlesSnapshot{}) {
				t.Errorf("controles del anfitrión en final = %+v", snap.Tu.Controles)
			}
		} else if snap.Tu.Controles != nil {
			t.Errorf("controles ajenos al anfitrión en %q: %+v", sesionID, snap.Tu.Controles)
		}
		if sesionID == observadorID && snap.Tu.Jugador != nil {
			t.Errorf("el observador conserva identidad en final: %+v", snap.Tu.Jugador)
		}
	}

	// Tras finalizar ningún comando de juego, alta o baja altera la sala.
	antesFinal := p.Estado()
	comandos := []Comando{
		{Nombre: ComandoIniciarPartida, SesionID: host.Sesion.ID},
		{Nombre: ComandoAportarPregunta, SesionID: host.Sesion.ID, Texto: "¿Pregunta tardía?"},
		{Nombre: ComandoVotar, SesionID: host.Sesion.ID, RondaID: ronda3, CandidatoID: ana.Jugador.ID},
		{Nombre: ComandoCambiarVoto, SesionID: host.Sesion.ID, RondaID: ronda3, CandidatoID: ana.Jugador.ID},
		{Nombre: ComandoPausar, SesionID: host.Sesion.ID, RondaID: ronda3},
		{Nombre: ComandoReanudar, SesionID: host.Sesion.ID, RondaID: ronda3},
		{Nombre: ComandoSaltarPregunta, SesionID: host.Sesion.ID, RondaID: ronda3},
		{Nombre: ComandoCerrarRonda, SesionID: host.Sesion.ID, RondaID: ronda3},
		{Nombre: ComandoSiguiente, SesionID: host.Sesion.ID},
		{Nombre: ComandoFinalizar, SesionID: host.Sesion.ID},
		{Nombre: ComandoVotar, SesionID: daniel.Sesion.ID, RondaID: ronda3, CandidatoID: ana.Jugador.ID},
		{Nombre: ComandoAportarPregunta, SesionID: daniel.Sesion.ID, Texto: "¿Otra tardía?"},
	}
	for _, c := range comandos {
		tr := p.AplicarEn(reloj.Ahora(), c)
		comprobarRechazoIntacto(t, tr, antesFinal, CodigoPartidaFinalizada)
	}
	comprobarRechazoIntacto(t, p.AltaJugador(SolicitudAltaJugador{Nombre: "Tardío", Avatar: "buho"}),
		antesFinal, CodigoPartidaFinalizada)
	comprobarRechazoIntacto(t, p.AltaObservador(), antesFinal, CodigoPartidaFinalizada)
	comprobarRechazoIntacto(t, p.DesconectarSesionEn(reloj.Ahora(), daniel.Sesion.ID),
		antesFinal, CodigoPartidaFinalizada)
	if !reflect.DeepEqual(p.Estado(), antesFinal) {
		t.Fatal("los rechazos tras finalizar alteraron la partida")
	}
}

func TestIntegracionDosSalasConEstadosDistintos(t *testing.T) {
	relojA := nuevoRelojFalso()
	relojB := nuevoRelojFalso()
	relojB.Avanzar(10 * time.Second)

	pA, err := NuevaPartida(Configuracion{
		PIN:              "K7M2QX",
		Modalidad:        ModalidadAnfitrionJugador,
		TemporizadorS:    intPtr(30),
		Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:           FuentePropias,
		PreguntasPropias: "¿Pregunta A1?\n¿Pregunta A2?",
	})
	if err != nil {
		t.Fatalf("NuevaPartida A: %+v", err)
	}
	altaJugadorIntegracion(t, pA, "María", "gata")
	altaJugadorIntegracion(t, pA, "Pablo", "mapache")
	hostA := pA.Estado().AnfitrionSesionID
	aplicarIntegracion(t, pA, relojA.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: hostA})
	hectorA := miembroPorNombre(t, pA, "Héctor")
	mariaA := miembroPorNombre(t, pA, "María")
	pabloA := miembroPorNombre(t, pA, "Pablo")
	for _, m := range []miembroIntegracion{hectorA, mariaA, pabloA} {
		votarIntegracion(t, pA, relojA.Ahora(), m.Sesion.ID, pA.Estado().Ronda.ID, mariaA.Jugador.ID)
	}
	aplicarIntegracion(t, pA, relojA.Ahora(), Comando{
		Nombre:   ComandoAportarPregunta,
		SesionID: mariaA.Sesion.ID,
		Texto:    "¿Sugerencia de la sala A?",
	})
	estadoAAntesDeB := pA.Estado()

	pB, err := NuevaPartida(Configuracion{
		PIN:              "Q3W8ER",
		Modalidad:        ModalidadAnfitrionDirector,
		TemporizadorS:    nil,
		Fuente:           FuentePropias,
		PreguntasPropias: "¿Pregunta B1?",
	})
	if err != nil {
		t.Fatalf("NuevaPartida B: %+v", err)
	}
	for _, alta := range []SolicitudAltaJugador{
		{Nombre: "Ana", Avatar: "zorro"},
		{Nombre: "Bruno", Avatar: "gata"},
		{Nombre: "Carla", Avatar: "mapache"},
	} {
		altaJugadorIntegracion(t, pB, alta.Nombre, alta.Avatar)
	}
	hostB := pB.Estado().AnfitrionSesionID
	aplicarIntegracion(t, pB, relojB.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: hostB})
	rondaB := pB.Estado().Ronda.ID
	anaB := miembroPorNombre(t, pB, "Ana")
	brunoB := miembroPorNombre(t, pB, "Bruno")
	carlaB := miembroPorNombre(t, pB, "Carla")
	for _, m := range []miembroIntegracion{anaB, brunoB, carlaB} {
		votarIntegracion(t, pB, relojB.Ahora(), m.Sesion.ID, rondaB, carlaB.Jugador.ID)
	}
	cierreB := aplicarIntegracion(t, pB, relojB.Ahora(), Comando{
		Nombre:   ComandoCerrarRonda,
		SesionID: hostB,
		RondaID:  rondaB,
	})
	comprobarEventosIntegracion(t, cierreB, EventoRondaCerrada)

	if pA.Estado().Fase != FaseTurnoAbierto || pA.Estado().Ronda == nil ||
		pA.Estado().Ronda.Pregunta != "¿Pregunta A1?" {
		t.Fatalf("sala A debía seguir en turno abierto: %+v", pA.Estado())
	}
	if pB.Estado().Fase != FaseResultado || pB.Estado().Resultado == nil ||
		pB.Estado().Resultado.Pregunta != "¿Pregunta B1?" {
		t.Fatalf("sala B debía estar en resultado: %+v", pB.Estado())
	}
	comprobarPodioIntegracion(t, pB.Estado().Resultado, "¿Pregunta B1?", []EntradaPodio{
		{Nombre: "Carla", Avatar: "mapache", Porcentaje: 100},
	})
	if pA.Estado().PIN == pB.Estado().PIN ||
		reflect.DeepEqual(pA.Estado().Jugadores, pB.Estado().Jugadores) ||
		reflect.DeepEqual(pA.Estado().Sesiones, pB.Estado().Sesiones) {
		t.Fatal("las dos salas comparten PIN, jugadores o sesiones")
	}
	if !reflect.DeepEqual(pA.Estado(), estadoAAntesDeB) {
		t.Fatal("operar en la sala B modificó la sala A")
	}

	estadoBAntesDeA := pB.Estado()

	// Cerrar A por plazo no toca B, y el avance manual de A consume su
	// sugerencia preferente mientras B sigue en su propio resultado.
	relojA.Avanzar(30 * time.Second)
	cierreA := pA.CumplirPlazo("r-1", relojA.Ahora())
	if !cierreA.Aceptada || pA.Estado().Fase != FaseResultado {
		t.Fatalf("cierre de la sala A rechazado: %+v", cierreA)
	}
	comprobarPodioIntegracion(t, pA.Estado().Resultado, "¿Pregunta A1?", []EntradaPodio{
		{Nombre: "María", Avatar: "gata", Porcentaje: 100},
	})
	siguienteA := aplicarIntegracion(t, pA, relojA.Ahora(), Comando{
		Nombre:   ComandoSiguiente,
		SesionID: hostA,
	})
	comprobarEventosIntegracion(t, siguienteA, EventoRondaAbierta)
	if pA.Estado().Ronda == nil || pA.Estado().Ronda.Pregunta != "¿Sugerencia de la sala A?" {
		t.Fatalf("la sala A no abrió su sugerencia pendiente: %+v", pA.Estado().Ronda)
	}
	if !reflect.DeepEqual(pB.Estado(), estadoBAntesDeA) {
		t.Fatal("operar en la sala A modificó la sala B")
	}

	// Finalizar B mientras A sigue en turno abierto deja estados distintos.
	finB := aplicarIntegracion(t, pB, relojB.Ahora(), Comando{
		Nombre:   ComandoFinalizar,
		SesionID: hostB,
	})
	comprobarEventosIntegracion(t, finB, EventoPartidaFinalizada)
	if pB.Estado().Fase != FaseFinalizado || len(pB.Estado().Clasificacion) != 3 {
		t.Fatalf("final de la sala B incorrecto: %+v", pB.Estado())
	}
	if pA.Estado().Fase != FaseTurnoAbierto || pA.Estado().Ronda == nil ||
		pA.Estado().Ronda.Numero != 2 || pA.Estado().PIN != "K7M2QX" {
		t.Fatalf("finalizar B alteró la sala A: %+v", pA.Estado())
	}
}
