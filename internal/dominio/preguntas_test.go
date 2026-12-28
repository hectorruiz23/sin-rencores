package dominio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

type aleatorioPrueba struct {
	llamadas int
	fn       func(n int) int
}

func (a *aleatorioPrueba) Intn(n int) int {
	a.llamadas++
	return a.fn(n)
}

func crearSalaConConfig(t *testing.T, cfg Configuracion) Estado {
	t.Helper()
	e, err := NuevaSala(cfg)
	if err != nil {
		t.Fatalf("NuevaSala: %+v", err)
	}
	return e
}

func TestCatalogoEmbebido(t *testing.T) {
	catalogo := Catalogo()
	if len(catalogo) < 12 {
		t.Fatalf("el catálogo embebido tiene %d preguntas, necesita al menos 12", len(catalogo))
	}
	vistas := make(map[string]bool, len(catalogo))
	for _, pregunta := range catalogo {
		normalizada, ok := normalizarPregunta(pregunta)
		if !ok {
			t.Errorf("pregunta de catálogo inválida: %q", pregunta)
		}
		if normalizada != pregunta {
			t.Errorf("pregunta de catálogo sin normalizar: %q -> %q", pregunta, normalizada)
		}
		clave := strings.ToLower(pregunta)
		if vistas[clave] {
			t.Errorf("pregunta de catálogo duplicada: %q", pregunta)
		}
		vistas[clave] = true
	}

	catalogo[0] = "mutada"
	if Catalogo()[0] == "mutada" {
		t.Error("Catalogo debe devolver una copia del catálogo embebido")
	}
}

func TestFuentesDePreguntasYBarajadoInyectable(t *testing.T) {
	catalogo := Catalogo()

	t.Run("lista propia por líneas conserva orden y normaliza", func(t *testing.T) {
		e := crearSalaConConfig(t, Configuracion{
			PIN:              "K7M2QX",
			Modalidad:        ModalidadAnfitrionDirector,
			Fuente:           FuentePropias,
			PreguntasPropias: "\r\n  ¿Primera   pregunta?  \n\n¿Segunda pregunta?\n   \n",
		})
		esperado := []string{"¿Primera pregunta?", "¿Segunda pregunta?"}
		if !reflect.DeepEqual(e.colaBase, esperado) || len(e.colaPreferente) != 0 {
			t.Fatalf("cola base = %v, esperaba %v", e.colaBase, esperado)
		}
	})

	t.Run("lista propia explícita conserva orden", func(t *testing.T) {
		e := crearSalaConConfig(t, Configuracion{
			PIN:       "K7M2QX",
			Modalidad: ModalidadAnfitrionDirector,
			Preguntas: []string{"  ¿Uno?  ", "¿Dos?"},
		})
		esperado := []string{"¿Uno?", "¿Dos?"}
		if !reflect.DeepEqual(e.colaBase, esperado) {
			t.Fatalf("cola base = %v, esperaba %v", e.colaBase, esperado)
		}
	})

	t.Run("catálogo se baraja una sola vez con aleatoriedad inyectable", func(t *testing.T) {
		identidad := &aleatorioPrueba{fn: func(n int) int { return n - 1 }}
		e := crearSalaConConfig(t, Configuracion{
			PIN:       "K7M2QX",
			Modalidad: ModalidadAnfitrionDirector,
			Fuente:    FuenteCatalogo,
			Aleatorio: identidad,
		})
		if !reflect.DeepEqual(e.colaBase, catalogo) {
			t.Fatalf("con identidad la cola debe conservar el orden del catálogo")
		}
		if identidad.llamadas != len(catalogo)-1 {
			t.Fatalf("llamadas al azar = %d, esperaba %d", identidad.llamadas, len(catalogo)-1)
		}

		cero := &aleatorioPrueba{fn: func(n int) int { return 0 }}
		e = crearSalaConConfig(t, Configuracion{
			PIN:       "K7M2QX",
			Modalidad: ModalidadAnfitrionDirector,
			Fuente:    FuenteCatalogo,
			Aleatorio: cero,
		})
		rotado := append(append([]string(nil), catalogo[1:]...), catalogo[0])
		if !reflect.DeepEqual(e.colaBase, rotado) {
			t.Fatalf("barajado determinista = %v, esperaba %v", e.colaBase, rotado)
		}

		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		e = aplicarOK(t, e, ComandoSaltarPregunta, e.AnfitrionSesionID, e.Ronda.ID).Estado
		if cero.llamadas != len(catalogo)-1 {
			t.Fatalf("el catálogo no debe volver a barajarse al consumir: llamadas=%d", cero.llamadas)
		}
	})

	t.Run("mezcla usa lista propia en orden y después catálogo barajado", func(t *testing.T) {
		cero := &aleatorioPrueba{fn: func(n int) int { return 0 }}
		e := crearSalaConConfig(t, Configuracion{
			PIN:              "K7M2QX",
			Modalidad:        ModalidadAnfitrionDirector,
			Fuente:           FuenteMezcla,
			PreguntasPropias: "¿Propia uno?\n¿Propia dos?",
			Aleatorio:        cero,
		})
		rotado := append(append([]string(nil), catalogo[1:]...), catalogo[0])
		esperado := append([]string{"¿Propia uno?", "¿Propia dos?"}, rotado...)
		if !reflect.DeepEqual(e.colaBase, esperado) {
			t.Fatalf("cola mezcla = %v, esperaba %v", e.colaBase, esperado)
		}
		if cero.llamadas != len(catalogo)-1 {
			t.Fatalf("llamadas al azar = %d, esperaba %d", cero.llamadas, len(catalogo)-1)
		}
	})

	t.Run("configuraciones inválidas de preguntas", func(t *testing.T) {
		casos := []Configuracion{
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuentePropias},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuenteMezcla},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuenteCatalogo, Preguntas: []string{"¿Una pregunta?"}},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Preguntas: []string{"¿Una pregunta?"}, PreguntasPropias: "¿Otra pregunta?"},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuentePropias, PreguntasPropias: "¿Válida?\nab"},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuentePropias, PreguntasPropias: strings.Repeat("a", MaxPregunta+1)},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuentePropias, PreguntasPropias: "¿Mal\tcontrol?"},
			{PIN: "K7M2QX", Modalidad: ModalidadAnfitrionDirector, Fuente: FuentePreguntas("invalida")},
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

func TestAportesPrioritariosTresOrigenesFinDeColaYPrivacidad(t *testing.T) {
	catalogo := Catalogo()
	A := catalogo[0]
	B := catalogo[1]

	aleatorio := &aleatorioPrueba{fn: func(n int) int { return n - 1 }}
	e := crearSalaConConfig(t, Configuracion{
		PIN:       "K7M2QX",
		Modalidad: ModalidadAnfitrionJugador,
		Anfitrion: &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:    FuenteCatalogo,
		Aleatorio: aleatorio,
	})
	e = completarJugadores(t, e, MinJugadores)
	e, observadorID := altaObservadorOK(t, e)
	hostID := e.AnfitrionSesionID
	invitadoID := sesionPorRol(t, e, RolJugador).ID

	e = aplicarOK(t, e, ComandoIniciarPartida, hostID, "").Estado
	if e.Ronda == nil || e.Ronda.Pregunta != A {
		t.Fatalf("pregunta activa inicial = %+v, esperaba %q", e.Ronda, A)
	}
	rondaInicial := e.Ronda.ID

	const aporteHost = "  ¿Aporte   del anfitrión?  "
	const aporteInvitado = "¿Aporte del invitado?"
	X := "¿Aporte del anfitrión?"
	Y := aporteInvitado

	// El comando lleva texto en Texto; se envía con Aplicar directamente.
	trHost := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: hostID, Texto: aporteHost})
	if !trHost.Aceptada {
		t.Fatalf("aporte del anfitrión rechazado: %+v", trHost.Error)
	}
	if trHost.Estado.Revision != e.Revision+1 {
		t.Errorf("revisión tras aporte = %d, esperaba %d", trHost.Estado.Revision, e.Revision+1)
	}
	if len(trHost.Eventos) != 1 || trHost.Eventos[0].Tipo != EventoPreguntaAportada {
		t.Fatalf("eventos de aporte inesperados: %+v", trHost.Eventos)
	}
	if trHost.Estado.Ronda == nil || trHost.Estado.Ronda.ID != rondaInicial || trHost.Estado.Ronda.Pregunta != A {
		t.Fatalf("un aporte no puede sustituir la pregunta activa: %+v", trHost.Estado.Ronda)
	}
	e = trHost.Estado

	trInvitado := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: invitadoID, Texto: aporteInvitado})
	if !trInvitado.Aceptada {
		t.Fatalf("aporte del invitado rechazado: %+v", trInvitado.Error)
	}
	e = trInvitado.Estado
	if e.Ronda == nil || e.Ronda.ID != rondaInicial || e.Ronda.Pregunta != A {
		t.Fatalf("el aporte del invitado tampoco puede sustituir la pregunta activa: %+v", e.Ronda)
	}

	// El observador nunca puede aportar y el rechazo no altera el estado.
	antesObservador := e
	trObservador := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: observadorID, Texto: "¿Pregunta de la TV?"})
	if trObservador.Aceptada || trObservador.Error == nil || trObservador.Error.Codigo != CodigoPermisoDenegado {
		t.Fatalf("el observador debía ser rechazado con permiso_denegado: %+v", trObservador)
	}
	if !reflect.DeepEqual(trObservador.Estado, antesObservador) || trObservador.Estado.Revision != antesObservador.Revision {
		t.Fatal("el rechazo al observador alteró el estado")
	}
	if len(trObservador.Eventos) != 0 {
		t.Fatalf("el rechazo al observador emitió eventos: %+v", trObservador.Eventos)
	}

	// El estado serializado solo contiene la pregunta activa: ni autores ni
	// preguntas pendientes (B, X e Y siguen pendientes en este punto).
	bruto, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("serializar estado: %v", err)
	}
	for _, secreto := range []string{B, X, Y, "autor"} {
		if strings.Contains(string(bruto), secreto) {
			t.Errorf("el estado serializado expone un dato pendiente o de autor %q: %s", secreto, bruto)
		}
	}
	eventosJSON, err := json.Marshal(trHost.Eventos)
	if err != nil {
		t.Fatalf("serializar eventos: %v", err)
	}
	if strings.Contains(string(eventosJSON), X) || strings.Contains(string(eventosJSON), "autor") {
		t.Errorf("los eventos exponen texto o autor del aporte: %s", eventosJSON)
	}

	// A (catálogo), X (anfitrión), Y (invitado) y B (catálogo) salen en orden A→X→Y→B.
	reproducidas := []string{e.Ronda.Pregunta}
	for e.Fase == FaseTurnoAbierto {
		rondaID := e.Ronda.ID
		e = aplicarOK(t, e, ComandoSaltarPregunta, hostID, rondaID).Estado
		if e.Fase == FaseTurnoAbierto {
			reproducidas = append(reproducidas, e.Ronda.Pregunta)
		}
	}
	esperadas := append([]string{A, X, Y, B}, catalogo[2:]...)
	if !reflect.DeepEqual(reproducidas, esperadas) {
		t.Fatalf("orden reproducido = %v, esperaba %v", reproducidas, esperadas)
	}
	if e.Fase != FaseEsperaPregunta || e.Ronda != nil || e.HayPreguntaPendiente() {
		t.Fatalf("tras agotar la cola debía quedar espera_pregunta sin pendientes: fase=%s ronda=%v", e.Fase, e.Ronda)
	}

	// Ninguna entrada consumida vuelve automáticamente.
	consumidas := make(map[string]bool, len(reproducidas))
	for _, pregunta := range reproducidas {
		if consumidas[pregunta] {
			t.Errorf("pregunta consumida repetida: %q", pregunta)
		}
		consumidas[pregunta] = true
	}
	if len(consumidas) != len(catalogo)+2 {
		t.Fatalf("preguntas únicas reproducidas = %d, esperaba %d", len(consumidas), len(catalogo)+2)
	}

	// Sin pendientes, siguiente rechaza y no repite la última.
	antesEspera := e
	trSinPendiente := e.Aplicar(Comando{Nombre: ComandoSiguiente, SesionID: hostID})
	if trSinPendiente.Aceptada || trSinPendiente.Error == nil || trSinPendiente.Error.Codigo != CodigoSinPreguntaPendiente {
		t.Fatalf("siguiente sin pendientes debía ser sin_pregunta_pendiente: %+v", trSinPendiente)
	}
	if !reflect.DeepEqual(trSinPendiente.Estado, antesEspera) {
		t.Fatal("el rechazo sin pendientes alteró el estado")
	}

	// Nueva aportación tras agotarse: no abre ronda por sí sola y luego continúa.
	const Z = "¿Nueva aportación tras agotarse?"
	trZ := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: invitadoID, Texto: Z})
	if !trZ.Aceptada {
		t.Fatalf("nueva aportación tras agotarse rechazada: %+v", trZ.Error)
	}
	e = trZ.Estado
	if e.Fase != FaseEsperaPregunta || e.Ronda != nil || !e.HayPreguntaPendiente() {
		t.Fatalf("una aportación no debe abrir ronda por sí sola: fase=%s ronda=%v", e.Fase, e.Ronda)
	}
	e = aplicarOK(t, e, ComandoSiguiente, hostID, "").Estado
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.Pregunta != Z {
		t.Fatalf("siguiente debía abrir solo la nueva aportación Z: %+v fase=%s", e.Ronda, e.Fase)
	}
	e = aplicarOK(t, e, ComandoSaltarPregunta, hostID, e.Ronda.ID).Estado
	if e.Fase != FaseEsperaPregunta || e.Ronda != nil || e.HayPreguntaPendiente() {
		t.Fatalf("la cola debía volver a quedar agotada: fase=%s ronda=%v", e.Fase, e.Ronda)
	}
}

func TestAportarPreguntaFasesPermisosYLimites(t *testing.T) {
	fases := []Fase{FaseLobby, FaseTurnoAbierto, FasePausa, FaseResultado, FaseEsperaPregunta, FaseFinalizado}
	for _, fase := range fases {
		t.Run(string(fase), func(t *testing.T) {
			var e Estado
			if fase == FasePausa {
				e = prepararFase(t, ModalidadAnfitrionJugador, FaseTurnoAbierto)
				e = e.clonar()
				e.Fase = FasePausa
			} else {
				e = prepararFase(t, ModalidadAnfitrionJugador, fase)
			}
			hostID := e.AnfitrionSesionID
			invitadoID := sesionPorRol(t, e, RolJugador).ID
			observadorID := sesionPorRol(t, e, RolObservador).ID
			rondaAntes := e.Ronda

			for _, sesionID := range []string{hostID, invitadoID} {
				antes := e
				tr := e.Aplicar(Comando{
					Nombre:   ComandoAportarPregunta,
					SesionID: sesionID,
					Texto:    "  Aporte   válido de " + sesionID + "  ",
				})
				if fase == FaseFinalizado {
					if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
						t.Fatalf("en finalizado esperaba partida_finalizada: %+v", tr)
					}
					if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision {
						t.Fatal("el rechazo en finalizado alteró el estado")
					}
					continue
				}
				if !tr.Aceptada {
					t.Fatalf("aporte rechazado en %s: %+v", fase, tr.Error)
				}
				esperado := "Aporte válido de " + sesionID
				pendientesEsperadas := preguntasPendientes(e) + 1
				if tr.Estado.Revision != antes.Revision+1 {
					t.Errorf("revisión = %d, esperaba %d", tr.Estado.Revision, antes.Revision+1)
				}
				if tr.Estado.Fase != fase {
					t.Errorf("el aporte cambió la fase de %s a %s", fase, tr.Estado.Fase)
				}
				if preguntasPendientes(tr.Estado) != pendientesEsperadas {
					t.Errorf("pendientes = %d, esperaba %d", preguntasPendientes(tr.Estado), pendientesEsperadas)
				}
				if len(tr.Estado.colaPreferente) == 0 || tr.Estado.colaPreferente[len(tr.Estado.colaPreferente)-1] != esperado {
					t.Errorf("el aporte no entró en el carril preferente normalizado: %v", tr.Estado.colaPreferente)
				}
				if rondaAntes != nil {
					if tr.Estado.Ronda == nil || tr.Estado.Ronda.ID != rondaAntes.ID || tr.Estado.Ronda.Pregunta != rondaAntes.Pregunta {
						t.Errorf("el aporte alteró la ronda activa: %+v", tr.Estado.Ronda)
					}
				}
				if len(tr.Eventos) != 1 || tr.Eventos[0].Tipo != EventoPreguntaAportada {
					t.Errorf("eventos inesperados: %+v", tr.Eventos)
				}
				e = tr.Estado
			}

			// El observador siempre es rechazado por permiso.
			antesObservador := e
			trObs := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: observadorID, Texto: "¿Aporte de la TV?"})
			if trObs.Aceptada || trObs.Error == nil || trObs.Error.Codigo != CodigoPermisoDenegado {
				t.Fatalf("observador: esperaba permiso_denegado, obtuve %+v", trObs)
			}
			if !reflect.DeepEqual(trObs.Estado, antesObservador) {
				t.Fatal("el rechazo al observador alteró el estado")
			}
		})
	}

	t.Run("director también aporta en lobby", func(t *testing.T) {
		e := prepararFase(t, ModalidadAnfitrionDirector, FaseLobby)
		tr := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: e.AnfitrionSesionID, Texto: "¿Aporte del director?"})
		if !tr.Aceptada {
			t.Fatalf("director no pudo aportar: %+v", tr.Error)
		}
	})

	t.Run("texto vacío, corto, largo o con controles se rechaza", func(t *testing.T) {
		e := prepararFase(t, ModalidadAnfitrionJugador, FaseLobby)
		hostID := e.AnfitrionSesionID
		invalidos := []string{
			"",
			"   \t  ",
			"ab",
			strings.Repeat("a", MaxPregunta+1),
			"¿Mal\ncontrol?",
			"¿Mal\ttabulador?",
		}
		for _, texto := range invalidos {
			antes := e
			tr := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: hostID, Texto: texto})
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPreguntaInvalida {
				t.Errorf("texto %q: resultado = %+v, esperaba pregunta_invalida", texto, tr)
			}
			if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision || len(tr.Eventos) != 0 {
				t.Errorf("texto %q: el rechazo alteró el estado o emitió eventos", texto)
			}
		}

		validos := map[string]string{
			"  corto   válido  ":             "corto válido",
			strings.Repeat("a", MaxPregunta): strings.Repeat("a", MaxPregunta),
		}
		for texto, esperado := range validos {
			tr := e.Aplicar(Comando{Nombre: ComandoAportarPregunta, SesionID: hostID, Texto: texto})
			if !tr.Aceptada {
				t.Fatalf("texto válido rechazado: %q -> %+v", texto, tr.Error)
			}
			ultimo := tr.Estado.colaPreferente[len(tr.Estado.colaPreferente)-1]
			if ultimo != esperado {
				t.Errorf("texto normalizado = %q, esperaba %q", ultimo, esperado)
			}
			e = tr.Estado
		}
	})

	t.Run("aportar con ronda_id no nulo se rechaza", func(t *testing.T) {
		e := prepararFase(t, ModalidadAnfitrionJugador, FaseLobby)
		antes := e
		tr := e.Aplicar(Comando{
			Nombre:   ComandoAportarPregunta,
			SesionID: e.AnfitrionSesionID,
			RondaID:  "r-1",
			Texto:    "¿Pregunta con ronda?",
		})
		if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoRondaInvalida {
			t.Fatalf("esperaba ronda_invalida: %+v", tr)
		}
		if !reflect.DeepEqual(tr.Estado, antes) {
			t.Fatal("el rechazo por ronda alteró el estado")
		}
	})
}
