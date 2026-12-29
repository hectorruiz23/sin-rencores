package dominio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func crearPartidaEgo(t *testing.T, segundos *int, preguntas []PreguntaConTono, totalJugadores int) (Estado, *relojFalso) {
	t.Helper()
	cfg := Configuracion{
		PIN:              "K7M2QX",
		Modalidad:        ModalidadAnfitrionJugador,
		TemporizadorS:    segundos,
		Anfitrion:        &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:           FuentePropias,
		PreguntasConTono: preguntas,
	}
	e, err := NuevaSala(cfg)
	if err != nil {
		t.Fatalf("NuevaSala: %+v", err)
	}
	e = completarJugadores(t, e, totalJugadores)
	reloj := nuevoRelojFalso()
	tr := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID})
	if !tr.Aceptada {
		t.Fatalf("iniciar partida rechazado: %+v", tr.Error)
	}
	return tr.Estado, reloj
}

func votarEgo(t *testing.T, e Estado, reloj *relojFalso, sesionID, rondaID, candidatoID string) Estado {
	t.Helper()
	tr := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre:      ComandoVotar,
		SesionID:    sesionID,
		RondaID:     rondaID,
		CandidatoID: candidatoID,
	})
	if !tr.Aceptada {
		t.Fatalf("voto rechazado: %+v", tr.Error)
	}
	return tr.Estado
}

func cerrarRondaEgo(t *testing.T, e Estado, reloj *relojFalso, rondaID string) Estado {
	t.Helper()
	tr := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre:   ComandoCerrarRonda,
		SesionID: e.AnfitrionSesionID,
		RondaID:  rondaID,
	})
	if !tr.Aceptada {
		t.Fatalf("cierre manual rechazado: %+v", tr.Error)
	}
	return tr.Estado
}

func egosEgo(e Estado) []int {
	egos := make([]int, 0, len(e.Jugadores))
	for _, j := range e.Jugadores {
		egos = append(egos, j.ego)
	}
	return egos
}

func votarTodosEgo(t *testing.T, e Estado, reloj *relojFalso, candidatoID string) Estado {
	t.Helper()
	rondaID := e.Ronda.ID
	for _, j := range e.Jugadores {
		e = votarEgo(t, e, reloj, j.SesionID, rondaID, candidatoID)
	}
	return e
}

func TestTonoOpcionalNeutralPorDefectoYValidacion(t *testing.T) {
	t.Run("listas y preguntas sin tono son neutras", func(t *testing.T) {
		listaLineas, err := NuevaSala(Configuracion{
			PIN:              "K7M2QX",
			Modalidad:        ModalidadAnfitrionDirector,
			Fuente:           FuentePropias,
			PreguntasPropias: "¿Una?\n¿Dos?",
		})
		if err != nil {
			t.Fatalf("NuevaSala propias: %+v", err)
		}
		if len(listaLineas.tonosBase) != 2 || listaLineas.tonosBase[0] != TonoNeutra || listaLineas.tonosBase[1] != TonoNeutra {
			t.Fatalf("tonos de lista propia = %v, esperaba neutras", listaLineas.tonosBase)
		}

		listaSlice, err := NuevaSala(Configuracion{
			PIN:       "K7M2QX",
			Modalidad: ModalidadAnfitrionDirector,
			Preguntas: []string{"¿Una?", "¿Dos?"},
		})
		if err != nil {
			t.Fatalf("NuevaSala slice: %+v", err)
		}
		if len(listaSlice.tonosBase) != 2 || listaSlice.tonosBase[0] != TonoNeutra || listaSlice.tonosBase[1] != TonoNeutra {
			t.Fatalf("tonos de lista explícita = %v, esperaba neutras", listaSlice.tonosBase)
		}

		sinTono, err := NuevaSala(Configuracion{
			PIN:       "K7M2QX",
			Modalidad: ModalidadAnfitrionDirector,
			Fuente:    FuentePropias,
			PreguntasConTono: []PreguntaConTono{{
				Texto: "¿Sin tono?",
			}},
		})
		if err != nil {
			t.Fatalf("NuevaSala sin tono: %+v", err)
		}
		if len(sinTono.tonosBase) != 1 || sinTono.tonosBase[0] != TonoNeutra {
			t.Fatalf("pregunta sin tono = %v, esperaba neutra", sinTono.tonosBase)
		}
	})

	t.Run("configuraciones inválidas de tono", func(t *testing.T) {
		casos := []Configuracion{
			{
				PIN:       "K7M2QX",
				Modalidad: ModalidadAnfitrionDirector,
				Fuente:    FuentePropias,
				PreguntasConTono: []PreguntaConTono{{
					Texto: "¿Válida?",
					Tono:  Tono("golpe"),
				}},
			},
			{
				PIN:       "K7M2QX",
				Modalidad: ModalidadAnfitrionDirector,
				Fuente:    FuentePropias,
				PreguntasConTono: []PreguntaConTono{{
					Texto: "ab",
					Tono:  TonoPulla,
				}},
			},
			{
				PIN:       "K7M2QX",
				Modalidad: ModalidadAnfitrionDirector,
				Preguntas: []string{"¿Una?"},
				PreguntasConTono: []PreguntaConTono{{
					Texto: "¿Dos?",
					Tono:  TonoPulla,
				}},
			},
			{
				PIN:              "K7M2QX",
				Modalidad:        ModalidadAnfitrionDirector,
				PreguntasPropias: "¿Una?",
				PreguntasConTono: []PreguntaConTono{{
					Texto: "¿Dos?",
					Tono:  TonoCarino,
				}},
			},
			{
				PIN:       "K7M2QX",
				Modalidad: ModalidadAnfitrionDirector,
				Fuente:    FuenteCatalogo,
				PreguntasConTono: []PreguntaConTono{{
					Texto: "¿Una?",
					Tono:  TonoPulla,
				}},
			},
		}
		for i, cfg := range casos {
			e, err := NuevaSala(cfg)
			if err == nil || err.Codigo != CodigoEntradaInvalida {
				t.Errorf("caso %d: error = %+v, esperaba %s", i, err, CodigoEntradaInvalida)
			}
			if !reflect.DeepEqual(e, Estado{}) {
				t.Errorf("caso %d: una configuración inválida no debe crear sala", i)
			}
		}
	})
}

func TestEfectosEgoPorConsenso(t *testing.T) {
	casos := []struct {
		nombre    string
		votos     []int
		efecto    int
		esperados []int
	}{
		{
			nombre:    "sin votos no altera",
			votos:     nil,
			efecto:    0,
			esperados: []int{100, 100, 100, 100, 100},
		},
		{
			nombre:    "un único voto cuenta como efecto mínimo",
			votos:     []int{0},
			efecto:    10,
			esperados: []int{90, 100, 100, 100, 100},
		},
		{
			nombre:    "apoyo inferior al 50 por ciento",
			votos:     []int{0, 0, 1, 2, 3},
			efecto:    10,
			esperados: []int{90, 100, 100, 100, 100},
		},
		{
			nombre:    "empate a 33 por ciento queda por debajo del 50",
			votos:     []int{0, 1, 2},
			efecto:    10,
			esperados: []int{90, 90, 90, 100, 100},
		},
		{
			nombre:    "apoyo desde el 50 por ciento en empate a dos",
			votos:     []int{0, 1},
			efecto:    15,
			esperados: []int{85, 85, 100, 100, 100},
		},
		{
			nombre:    "apoyo desde el 50 por ciento con 3 de 5",
			votos:     []int{0, 0, 0, 1, 2},
			efecto:    15,
			esperados: []int{85, 100, 100, 100, 100},
		},
		{
			nombre:    "apoyo desde el 75 por ciento",
			votos:     []int{0, 0, 0, 1},
			efecto:    20,
			esperados: []int{80, 100, 100, 100, 100},
		},
		{
			nombre:    "apoyo del 80 por ciento",
			votos:     []int{0, 0, 0, 0, 1},
			efecto:    20,
			esperados: []int{80, 100, 100, 100, 100},
		},
		{
			nombre:    "unanimidad con dos votos y tres abstenciones",
			votos:     []int{0, 0},
			efecto:    30,
			esperados: []int{70, 100, 100, 100, 100},
		},
		{
			nombre:    "unanimidad con tres votos y dos abstenciones",
			votos:     []int{0, 0, 0},
			efecto:    30,
			esperados: []int{70, 100, 100, 100, 100},
		},
		{
			nombre:    "unanimidad con cinco votos",
			votos:     []int{0, 0, 0, 0, 0},
			efecto:    30,
			esperados: []int{70, 100, 100, 100, 100},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
				Texto: "¿Pregunta base?",
				Tono:  TonoPulla,
			}}, 5)
			rondaID := e.Ronda.ID
			for i, candidatoIdx := range caso.votos {
				e = votarEgo(t, e, reloj,
					e.Jugadores[i].SesionID, rondaID, e.Jugadores[candidatoIdx].ID)
			}
			if e.Fase == FaseTurnoAbierto {
				e = cerrarRondaEgo(t, e, reloj, rondaID)
			}
			if e.Fase != FaseResultado || e.Resultado == nil {
				t.Fatalf("estado tras cerrar = fase %s resultado %+v", e.Fase, e.Resultado)
			}
			if e.Resultado.tono != TonoPulla {
				t.Errorf("tono del resultado = %q, esperaba %q", e.Resultado.tono, TonoPulla)
			}
			if e.Resultado.efecto != caso.efecto {
				t.Errorf("efecto = %d, esperaba %d", e.Resultado.efecto, caso.efecto)
			}
			if got := egosEgo(e); !reflect.DeepEqual(got, caso.esperados) {
				t.Errorf("egos = %v, esperaba %v", got, caso.esperados)
			}
		})
	}
}

func TestEgoTaponesRecuperacionDesdeCeroYNadieEliminado(t *testing.T) {
	preguntas := []PreguntaConTono{
		{Texto: "¿Pulla uno?", Tono: TonoPulla},
		{Texto: "¿Pulla dos?", Tono: TonoPulla},
		{Texto: "¿Pulla tres?", Tono: TonoPulla},
		{Texto: "¿Pulla cuatro?", Tono: TonoPulla},
		{Texto: "¿Pulla cinco?", Tono: TonoPulla},
		{Texto: "¿Neutra?", Tono: TonoNeutra},
		{Texto: "¿Cariño uno?", Tono: TonoCarino},
		{Texto: "¿Cariño dos?", Tono: TonoCarino},
		{Texto: "¿Cariño tres?", Tono: TonoCarino},
		{Texto: "¿Cariño cuatro?", Tono: TonoCarino},
		{Texto: "¿Cariño cinco?", Tono: TonoCarino},
	}
	esperados := []int{70, 40, 10, 0, 0, 0, 30, 60, 90, 100, 100}
	tonos := []Tono{
		TonoPulla, TonoPulla, TonoPulla, TonoPulla, TonoPulla,
		TonoNeutra,
		TonoCarino, TonoCarino, TonoCarino, TonoCarino, TonoCarino,
	}

	e, reloj := crearPartidaEgo(t, nil, preguntas, 3)
	host := e.Jugadores[0]
	for i, esperado := range esperados {
		if e.Fase != FaseTurnoAbierto || e.Ronda == nil {
			t.Fatalf("ronda %d: fase=%s ronda=%v", i+1, e.Fase, e.Ronda)
		}
		if i == 4 {
			// El ego llegó a 0 en la ronda anterior: sigue siendo candidato,
			// votante y clasificable, y puede votar con normalidad.
			if !e.Ronda.IncluyeCandidato(host.ID) || !e.Ronda.IncluyeVotante(host.ID) {
				t.Fatalf("el jugador con ego 0 quedó fuera de la ronda: %+v", e.Ronda)
			}
		}
		e = votarTodosEgo(t, e, reloj, host.ID)
		if e.Fase != FaseResultado || e.Resultado == nil {
			t.Fatalf("ronda %d: no cerró en resultado: fase=%s resultado=%v", i+1, e.Fase, e.Resultado)
		}
		if e.Resultado.tono != tonos[i] {
			t.Errorf("ronda %d: tono = %q, esperaba %q", i+1, e.Resultado.tono, tonos[i])
		}
		efectoEsperado := 30
		if tonos[i] == TonoNeutra {
			efectoEsperado = 0
		}
		if e.Resultado.efecto != efectoEsperado {
			t.Errorf("ronda %d: efecto = %d, esperaba %d", i+1, e.Resultado.efecto, efectoEsperado)
		}
		if got := e.Jugadores[0].ego; got != esperado {
			t.Fatalf("ronda %d: ego = %d, esperaba %d", i+1, got, esperado)
		}
		for idx := 1; idx < len(e.Jugadores); idx++ {
			if e.Jugadores[idx].ego != EgoMaximo {
				t.Errorf("ronda %d: el ego ajeno al líder cambió a %d", i+1, e.Jugadores[idx].ego)
			}
		}
		if i < len(esperados)-1 {
			tr := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
			if !tr.Aceptada {
				t.Fatalf("siguiente tras ronda %d rechazado: %+v", i+1, tr.Error)
			}
			e = tr.Estado
		}
	}

	fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: e.AnfitrionSesionID})
	if !fin.Aceptada || fin.Estado.Fase != FaseFinalizado {
		t.Fatalf("finalizar rechazado: %+v", fin.Error)
	}
	if len(fin.Estado.Clasificacion) != 3 {
		t.Fatalf("clasificación = %d entradas, esperaba 3", len(fin.Estado.Clasificacion))
	}
	for _, entrada := range fin.Estado.Clasificacion {
		if entrada.Posicion != 1 || entrada.Aciertos != len(esperados) {
			t.Errorf("clasificación = %+v, esperaba posición 1 con %d aciertos", entrada, len(esperados))
		}
	}
}

func TestAbstencionesYUnicoVotoEnEgo(t *testing.T) {
	t.Run("un único voto con abstenciones da efecto mínimo", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
			Texto: "¿Pregunta base?",
			Tono:  TonoPulla,
		}}, 4)
		rondaID := e.Ronda.ID
		e = votarEgo(t, e, reloj, e.Jugadores[0].SesionID, rondaID, e.Jugadores[0].ID)
		e = cerrarRondaEgo(t, e, reloj, rondaID)
		if e.Resultado.efecto != EgoEfectoMinimo {
			t.Fatalf("efecto con un voto = %d, esperaba %d", e.Resultado.efecto, EgoEfectoMinimo)
		}
		if got := egosEgo(e); !reflect.DeepEqual(got, []int{90, 100, 100, 100}) {
			t.Fatalf("egos = %v, esperaba [90 100 100 100]", got)
		}
	})

	t.Run("las abstenciones no entran en el denominador", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
			Texto: "¿Pregunta base?",
			Tono:  TonoPulla,
		}}, 4)
		rondaID := e.Ronda.ID
		for i := 0; i < 3; i++ {
			e = votarEgo(t, e, reloj, e.Jugadores[i].SesionID, rondaID, e.Jugadores[0].ID)
		}
		// El cuarto jugador se abstiene.
		e = cerrarRondaEgo(t, e, reloj, rondaID)
		if e.Resultado.efecto != EgoEfectoUnanime {
			t.Fatalf("efecto con 3 votos válidos y 1 abstención = %d, esperaba %d",
				e.Resultado.efecto, EgoEfectoUnanime)
		}
		if got := egosEgo(e); !reflect.DeepEqual(got, []int{70, 100, 100, 100}) {
			t.Fatalf("egos = %v, esperaba [70 100 100 100]", got)
		}
		if len(e.Resultado.Podio) != 1 || e.Resultado.Podio[0].Porcentaje != 100 {
			t.Fatalf("podio inesperado: %+v", e.Resultado.Podio)
		}
	})
}

func TestEmpateDeCuatroLideresAfectaATodosAunquePodioMuestreTres(t *testing.T) {
	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
		Texto: "¿Pregunta base?",
		Tono:  TonoPulla,
	}}, 4)
	rondaID := e.Ronda.ID
	for i := range e.Jugadores {
		e = votarEgo(t, e, reloj,
			e.Jugadores[i].SesionID, rondaID, e.Jugadores[i].ID)
	}
	if e.Fase != FaseResultado || e.Resultado == nil {
		t.Fatalf("la ronda no cerró con el último voto: fase=%s resultado=%v", e.Fase, e.Resultado)
	}
	if e.Resultado.efecto != EgoEfectoMinimo {
		t.Errorf("efecto del empate de cuatro = %d, esperaba %d",
			e.Resultado.efecto, EgoEfectoMinimo)
	}
	if len(e.Resultado.afectados) != 4 {
		t.Fatalf("líderes afectados = %v, esperaba los cuatro", e.Resultado.afectados)
	}
	for _, j := range e.Jugadores {
		if j.ego != 90 {
			t.Errorf("ego de %s = %d, esperaba 90", j.Nombre, j.ego)
		}
		if !contieneID(e.Resultado.afectados, j.ID) {
			t.Errorf("el líder %s no figura entre los afectados: %v", j.Nombre, e.Resultado.afectados)
		}
	}
	if len(e.Resultado.Podio) != 3 {
		t.Fatalf("podio = %d entradas, esperaba solo 3: %+v", len(e.Resultado.Podio), e.Resultado.Podio)
	}
	for i, entrada := range e.Resultado.Podio {
		if entrada.JugadorID != e.Jugadores[i].ID {
			t.Errorf("podio[%d] = %s, esperaba %s por orden de entrada",
				i, entrada.Nombre, e.Jugadores[i].Nombre)
		}
	}
	for _, entrada := range e.Resultado.Podio {
		if entrada.JugadorID == e.Jugadores[3].ID {
			t.Errorf("el cuarto líder no debe verse en el podio: %+v", e.Resultado.Podio)
		}
	}
	if len(e.Jugadores) != 4 {
		t.Fatalf("jugadores = %d, nadie debe quedar eliminado", len(e.Jugadores))
	}
	// Todos votaron a un líder empatado en cabeza: mantienen su punto.
	for _, j := range e.Jugadores {
		if j.Aciertos != 1 {
			t.Errorf("aciertos de %s = %d, esperaba 1", j.Nombre, j.Aciertos)
		}
	}
}

func TestCancelacionNoAplicaEgo(t *testing.T) {
	t.Run("saltar pregunta descarta la ronda sin tocar el ego", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{
			{Texto: "¿Pulla uno?", Tono: TonoPulla},
			{Texto: "¿Pulla dos?", Tono: TonoPulla},
		}, 3)
		ronda1 := e.Ronda.ID
		for i := 0; i < 2; i++ {
			e = votarEgo(t, e, reloj, e.Jugadores[i].SesionID, ronda1, e.Jugadores[0].ID)
		}
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoSaltarPregunta, SesionID: e.AnfitrionSesionID, RondaID: ronda1,
		})
		if !tr.Aceptada || tr.Estado.Fase != FaseTurnoAbierto || tr.Estado.Ronda == nil {
			t.Fatalf("saltar pregunta rechazado o no abrió la siguiente: %+v", tr)
		}
		e = tr.Estado
		if e.Resultado != nil {
			t.Fatalf("saltar dejó un resultado: %+v", e.Resultado)
		}
		for _, j := range e.Jugadores {
			if j.ego != EgoMaximo || j.Aciertos != 0 {
				t.Errorf("saltar alteró a %s: ego=%d aciertos=%d", j.Nombre, j.ego, j.Aciertos)
			}
		}
	})

	t.Run("finalizar durante ronda abierta descarta sin tocar el ego", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
			Texto: "¿Pulla?",
			Tono:  TonoPulla,
		}}, 3)
		rondaID := e.Ronda.ID
		for i := 0; i < 2; i++ {
			e = votarEgo(t, e, reloj, e.Jugadores[i].SesionID, rondaID, e.Jugadores[0].ID)
		}
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoFinalizar, SesionID: e.AnfitrionSesionID,
		})
		if !tr.Aceptada || tr.Estado.Fase != FaseFinalizado {
			t.Fatalf("finalizar rechazado: %+v", tr.Error)
		}
		e = tr.Estado
		if e.Ronda != nil || e.Resultado != nil {
			t.Fatalf("finalizar conservó ronda o resultado: %+v %+v", e.Ronda, e.Resultado)
		}
		for _, j := range e.Jugadores {
			if j.ego != EgoMaximo || j.Aciertos != 0 {
				t.Errorf("finalizar alteró a %s: ego=%d aciertos=%d", j.Nombre, j.ego, j.Aciertos)
			}
		}
		if len(e.Clasificacion) != 3 {
			t.Fatalf("clasificación = %d, todos deben seguir presentes", len(e.Clasificacion))
		}
		for _, entrada := range e.Clasificacion {
			if entrada.Aciertos != 0 || entrada.Posicion != 1 {
				t.Errorf("clasificación inesperada: %+v", entrada)
			}
		}
	})
}

func TestUltimoVotoPlazoYCierreManualResuelvenEgoUnaSolaVez(t *testing.T) {
	t.Run("último voto con cambio previo", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
			Texto: "¿Pregunta base?",
			Tono:  TonoPulla,
		}}, 3)
		rondaID := e.Ronda.ID
		host := e.Jugadores[0]
		j2 := e.Jugadores[1]
		j3 := e.Jugadores[2]

		e = votarEgo(t, e, reloj, host.SesionID, rondaID, j2.ID)
		e = votarEgo(t, e, reloj, j2.SesionID, rondaID, j2.ID)
		cambio := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoCambiarVoto, SesionID: host.SesionID,
			RondaID: rondaID, CandidatoID: host.ID,
		})
		if !cambio.Aceptada {
			t.Fatalf("cambio de voto rechazado: %+v", cambio.Error)
		}
		e = cambio.Estado
		if e.Fase != FaseTurnoAbierto || e.Jugadores[0].ego != EgoMaximo {
			t.Fatalf("el ego cambió antes del último voto: fase=%s ego=%d", e.Fase, e.Jugadores[0].ego)
		}

		e = votarEgo(t, e, reloj, j3.SesionID, rondaID, host.ID)
		if e.Fase != FaseResultado || e.Resultado == nil {
			t.Fatalf("el último voto no cerró la ronda: fase=%s resultado=%v", e.Fase, e.Resultado)
		}
		if e.Resultado.efecto != EgoEfectoMayoria {
			t.Fatalf("efecto con 2 de 3 votos = %d, esperaba %d",
				e.Resultado.efecto, EgoEfectoMayoria)
		}
		if got := egosEgo(e); !reflect.DeepEqual(got, []int{85, 100, 100}) {
			t.Fatalf("egos = %v, esperaba [85 100 100]", got)
		}
		aciertos := []int{e.Jugadores[0].Aciertos, e.Jugadores[1].Aciertos, e.Jugadores[2].Aciertos}
		if !reflect.DeepEqual(aciertos, []int{1, 0, 1}) {
			t.Fatalf("aciertos = %v, esperaba [1 0 1]", aciertos)
		}

		tardia := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoCambiarVoto, SesionID: j3.SesionID,
			RondaID: rondaID, CandidatoID: j2.ID,
		})
		comprobarRechazoIntacto(t, tardia, e, CodigoFaseInvalida)
		if e.Jugadores[0].ego != 85 {
			t.Fatalf("un mensaje tardío volvió a alterar el ego: %d", e.Jugadores[0].ego)
		}

		fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: e.AnfitrionSesionID})
		if !fin.Aceptada || fin.Estado.Fase != FaseFinalizado {
			t.Fatalf("finalizar rechazado: %+v", fin.Error)
		}
		if fin.Estado.Jugadores[0].ego != 85 {
			t.Errorf("finalizar volvió a resolver el ego: %d", fin.Estado.Jugadores[0].ego)
		}
		if len(fin.Estado.Clasificacion) != 3 {
			t.Fatalf("clasificación = %d, esperaba 3", len(fin.Estado.Clasificacion))
		}
	})

	t.Run("plazo", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, intPtr(30), []PreguntaConTono{{
			Texto: "¿Pregunta base?",
			Tono:  TonoPulla,
		}}, 3)
		rondaID := e.Ronda.ID
		e = votarEgo(t, e, reloj, e.Jugadores[0].SesionID, rondaID, e.Jugadores[0].ID)
		e = votarEgo(t, e, reloj, e.Jugadores[1].SesionID, rondaID, e.Jugadores[0].ID)
		reloj.Avanzar(30 * time.Second)
		cierre := e.CumplirPlazo(rondaID, reloj.Ahora())
		if !cierre.Aceptada || cierre.Estado.Fase != FaseResultado {
			t.Fatalf("cierre por plazo rechazado: %+v", cierre)
		}
		e = cierre.Estado
		if e.Resultado.efecto != EgoEfectoUnanime {
			t.Fatalf("efecto por plazo = %d, esperaba %d", e.Resultado.efecto, EgoEfectoUnanime)
		}
		if e.Jugadores[0].ego != 70 {
			t.Fatalf("ego tras plazo = %d, esperaba 70", e.Jugadores[0].ego)
		}
		repetido := e.CumplirPlazo(rondaID, reloj.Ahora().Add(time.Second))
		if !repetido.Ignorada || !reflect.DeepEqual(repetido.Estado, e) {
			t.Fatalf("un plazo repetido alteró el estado o el ego: %+v", repetido)
		}
		if e.Jugadores[0].ego != 70 {
			t.Fatalf("el plazo repetido volvió a aplicar ego: %d", e.Jugadores[0].ego)
		}
	})

	t.Run("cierre manual", func(t *testing.T) {
		e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
			Texto: "¿Pregunta base?",
			Tono:  TonoPulla,
		}}, 3)
		rondaID := e.Ronda.ID
		e = votarEgo(t, e, reloj, e.Jugadores[0].SesionID, rondaID, e.Jugadores[0].ID)
		e = cerrarRondaEgo(t, e, reloj, rondaID)
		if e.Resultado.efecto != EgoEfectoMinimo {
			t.Fatalf("efecto con un voto = %d, esperaba %d", e.Resultado.efecto, EgoEfectoMinimo)
		}
		if e.Jugadores[0].ego != 90 {
			t.Fatalf("ego tras cierre manual = %d, esperaba 90", e.Jugadores[0].ego)
		}
		repetido := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoCerrarRonda, SesionID: e.AnfitrionSesionID, RondaID: rondaID,
		})
		comprobarRechazoIntacto(t, repetido, e, CodigoFaseInvalida)
		if e.Jugadores[0].ego != 90 {
			t.Fatalf("el cierre manual repetido volvió a aplicar ego: %d", e.Jugadores[0].ego)
		}
	})
}

func TestColaConservaTonoYLosAportesSonNeutros(t *testing.T) {
	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{
		{Texto: "¿Pulla base?", Tono: TonoPulla},
		{Texto: "¿Neutra base?", Tono: TonoNeutra},
		{Texto: "¿Cariño base?", Tono: TonoCarino},
	}, 3)
	host := e.Jugadores[0]

	aporte := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoAportarPregunta, SesionID: host.SesionID, Texto: "¿Aporte de usuario?",
	})
	if !aporte.Aceptada {
		t.Fatalf("aporte rechazado: %+v", aporte.Error)
	}
	e = aporte.Estado

	cerrar := func(esperadoTono Tono, esperadoEfecto, esperadoEgo int) {
		t.Helper()
		if e.Fase != FaseTurnoAbierto || e.Ronda == nil {
			t.Fatalf("fase=%s ronda=%v, esperaba turno abierto", e.Fase, e.Ronda)
		}
		if e.Ronda.tono != esperadoTono {
			t.Errorf("tono de ronda %q = %q, esperaba %q", e.Ronda.Pregunta, e.Ronda.tono, esperadoTono)
		}
		e = votarTodosEgo(t, e, reloj, host.ID)
		if e.Fase != FaseResultado || e.Resultado == nil {
			t.Fatalf("no cerró la ronda: fase=%s resultado=%v", e.Fase, e.Resultado)
		}
		if e.Resultado.tono != esperadoTono || e.Resultado.efecto != esperadoEfecto {
			t.Errorf("resultado = (tono %q, efecto %d), esperaba (%q, %d)",
				e.Resultado.tono, e.Resultado.efecto, esperadoTono, esperadoEfecto)
		}
		if e.Jugadores[0].ego != esperadoEgo {
			t.Errorf("ego = %d, esperaba %d", e.Jugadores[0].ego, esperadoEgo)
		}
	}
	siguiente := func(pregunta string) {
		t.Helper()
		tr := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
		if !tr.Aceptada {
			t.Fatalf("siguiente rechazado: %+v", tr.Error)
		}
		e = tr.Estado
		if e.Ronda == nil || e.Ronda.Pregunta != pregunta {
			t.Fatalf("ronda = %+v, esperaba %q", e.Ronda, pregunta)
		}
	}

	// Ronda 1: pulla base. El aporte de usuario entra preferente y es neutro.
	cerrar(TonoPulla, EgoEfectoUnanime, 70)
	siguiente("¿Aporte de usuario?")
	cerrar(TonoNeutra, 0, 70)
	if len(e.Resultado.afectados) != 0 {
		t.Errorf("un tono neutro no debe afectar a nadie: %v", e.Resultado.afectados)
	}
	siguiente("¿Neutra base?")
	cerrar(TonoNeutra, 0, 70)
	siguiente("¿Cariño base?")
	cerrar(TonoCarino, EgoEfectoUnanime, 100)
}

func TestProyeccionNoExponeEgoNiTono(t *testing.T) {
	e, reloj := crearPartidaEgo(t, nil, []PreguntaConTono{{
		Texto: "¿Pregunta base?",
		Tono:  TonoPulla,
	}}, 3)
	host := e.Jugadores[0]
	e = votarTodosEgo(t, e, reloj, host.ID)

	bruto, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("serializar estado: %v", err)
	}
	for _, prohibido := range []string{"pulla", "carino", "ego", "tono", "efecto", "afectados"} {
		if strings.Contains(string(bruto), prohibido) {
			t.Errorf("el estado serializado expone %q: %s", prohibido, bruto)
		}
	}

	for _, fase := range []Estado{e} {
		snap, ok := Proyectar(fase, host.SesionID, reloj.Ahora())
		if !ok {
			t.Fatal("Proyectar devolvió false para el anfitrión")
		}
		snapJSON, err := json.Marshal(snap)
		if err != nil {
			t.Fatalf("serializar snapshot: %v", err)
		}
		for _, prohibido := range []string{"pulla", "carino", "ego", "tono", "efecto", "afectados"} {
			if strings.Contains(string(snapJSON), prohibido) {
				t.Errorf("el snapshot expone %q: %s", prohibido, snapJSON)
			}
		}
	}
}

func TestIntegracionTonosCatalogo(t *testing.T) {
	tonos := make(map[string]Tono)
	totales := make(map[Tono]int)
	for _, p := range catalogoBase {
		tonos[p.texto] = p.tono
		totales[p.tono]++
	}
	if !reflect.DeepEqual(totales, map[Tono]int{TonoPulla: 72, TonoCarino: 39, TonoNeutra: 20}) {
		t.Fatalf("reparto de tonos inesperado: %v", totales)
	}
	for _, fuente := range []FuentePreguntas{FuenteCatalogo, FuenteMezcla} {
		t.Run(string(fuente), func(t *testing.T) {
			cfg := Configuracion{
				PIN:       "K7M2QX",
				Modalidad: ModalidadAnfitrionJugador,
				Anfitrion: &Perfil{Nombre: "Héctor", Avatar: "zorro"},
				Fuente:    fuente,
				Aleatorio: &aleatorioPrueba{fn: func(int) int { return 0 }},
			}
			if fuente == FuenteMezcla {
				// Una pulla copiada por el anfitrión debe ser neutra.
				cfg.PreguntasPropias = "¿Quién es más probable que diga «voy saliendo» y todavía esté en la ducha?"
				if tonos[cfg.PreguntasPropias] != TonoPulla {
					t.Fatal("se esperaba una pulla en el catálogo")
				}
			}
			e := completarJugadores(t, crearSalaConConfig(t, cfg), 3)
			reloj := nuevoRelojFalso()
			e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
			reacciones := map[Tono]Reaccion{TonoPulla: ReaccionPalazo, TonoCarino: ReaccionCuracion, TonoNeutra: ReaccionNinguna}
			for i := 0; ; i++ {
				pregunta := e.Ronda.Pregunta
				tono := tonos[pregunta]
				if i == 0 && fuente == FuenteMezcla {
					tono = TonoNeutra
				}
				e = votarTodosEgo(t, e, reloj, e.Jugadores[0].ID)
				if e.Resultado.reaccion != reacciones[tono] {
					t.Fatalf("%s: reacción %q, esperaba %q", pregunta, e.Resultado.reaccion, reacciones[tono])
				}
				if len(e.colaBase) == 0 {
					break
				}
				e = aplicarOK(t, e, ComandoSiguiente, e.AnfitrionSesionID, "").Estado
			}
		})
	}
}
