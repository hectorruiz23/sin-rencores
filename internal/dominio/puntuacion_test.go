package dominio

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

type archivoPartidasPuntuacion struct {
	Version     int                        `json:"version"`
	Descripcion string                     `json:"descripcion"`
	Partidas    []partidaPuntuacionEjemplo `json:"partidas"`
}

type partidaPuntuacionEjemplo struct {
	ID          string                      `json:"id"`
	Descripcion string                      `json:"descripcion"`
	Pregunta    string                      `json:"pregunta"`
	Jugadores   []string                    `json:"jugadores"`
	Votos       []votoPuntuacionEjemplo     `json:"votos"`
	Esperado    resultadoPuntuacionEsperado `json:"esperado"`
}

type votoPuntuacionEjemplo struct {
	Votante   string `json:"votante"`
	Candidato string `json:"candidato"`
}

type resultadoPuntuacionEsperado struct {
	TotalVotos   int                      `json:"total_votos"`
	Abstenciones []string                 `json:"abstenciones"`
	Podio        []podioPuntuacionEjemplo `json:"podio"`
	Puntos       []int                    `json:"puntos"`
}

type podioPuntuacionEjemplo struct {
	Nombre     string `json:"nombre"`
	Votos      int    `json:"votos"`
	Porcentaje int    `json:"porcentaje"`
}

func cargarPartidasPuntuacion(t *testing.T) archivoPartidasPuntuacion {
	t.Helper()
	data, err := os.ReadFile("../../testdata/partidas.json")
	if err != nil {
		t.Fatalf("leer testdata/partidas.json: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var archivo archivoPartidasPuntuacion
	if err := dec.Decode(&archivo); err != nil {
		t.Fatalf("decodificar testdata/partidas.json: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("testdata/partidas.json debe contener un único valor JSON; sobra contenido (error: %v)", err)
	}
	return archivo
}

func jugadorPorNombre(t *testing.T, e Estado, nombre string) Jugador {
	t.Helper()
	for _, j := range e.Jugadores {
		if j.Nombre == nombre {
			return j
		}
	}
	t.Fatalf("no existe el jugador %q en %v", nombre, e.Jugadores)
	return Jugador{}
}

func sesionDeJugador(t *testing.T, e Estado, jugadorID string) Sesion {
	t.Helper()
	for _, s := range e.Sesiones {
		if s.JugadorID == jugadorID {
			return s
		}
	}
	t.Fatalf("no existe sesión para el jugador %q", jugadorID)
	return Sesion{}
}

func montarSalaDePartida(t *testing.T, p partidaPuntuacionEjemplo) (Estado, map[string]Jugador, map[string]Sesion) {
	t.Helper()
	cfg := Configuracion{
		PIN:       "K7M2QX",
		Modalidad: ModalidadAnfitrionJugador,
		Anfitrion: &Perfil{Nombre: p.Jugadores[0], Avatar: "zorro"},
		Preguntas: []string{p.Pregunta},
	}
	e, err := NuevaSala(cfg)
	if err != nil {
		t.Fatalf("NuevaSala: %+v", err)
	}
	for _, nombre := range p.Jugadores[1:] {
		tr := e.AltaJugador(SolicitudAltaJugador{Nombre: nombre, Avatar: "gato"})
		if !tr.Aceptada {
			t.Fatalf("alta de %q rechazada: %+v", nombre, tr.Error)
		}
		e = tr.Estado
	}
	jugadores := make(map[string]Jugador, len(e.Jugadores))
	sesiones := make(map[string]Sesion, len(e.Jugadores))
	for _, j := range e.Jugadores {
		jugadores[j.Nombre] = j
		sesiones[j.Nombre] = sesionDeJugador(t, e, j.ID)
	}
	return e, jugadores, sesiones
}

func emitirVotosDePartida(t *testing.T, e Estado, reloj *relojFalso, rondaID string, votos []votoPuntuacionEjemplo, jugadores map[string]Jugador, sesiones map[string]Sesion) Estado {
	t.Helper()
	for _, voto := range votos {
		candidato := jugadores[voto.Candidato]
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre:      ComandoVotar,
			SesionID:    sesiones[voto.Votante].ID,
			RondaID:     rondaID,
			CandidatoID: candidato.ID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto de %q a %q rechazado: %+v", voto.Votante, voto.Candidato, tr.Error)
		}
		e = tr.Estado
	}
	return e
}

func TestPuntuacionContraEjemplosCompartidos(t *testing.T) {
	archivo := cargarPartidasPuntuacion(t)
	if archivo.Version != 1 {
		t.Fatalf("version de testdata/partidas.json = %d, esperaba 1", archivo.Version)
	}
	for _, p := range archivo.Partidas {
		t.Run(p.ID, func(t *testing.T) {
			e, jugadores, sesiones := montarSalaDePartida(t, p)
			reloj := nuevoRelojFalso()
			inicio := e.AplicarEn(reloj.Ahora(), Comando{
				Nombre:   ComandoIniciarPartida,
				SesionID: e.AnfitrionSesionID,
			})
			if !inicio.Aceptada {
				t.Fatalf("iniciar partida rechazado: %+v", inicio.Error)
			}
			e = emitirVotosDePartida(t, inicio.Estado, reloj, inicio.Estado.Ronda.ID, p.Votos, jugadores, sesiones)

			cierre := e.AplicarEn(reloj.Ahora(), Comando{
				Nombre:   ComandoCerrarRonda,
				SesionID: e.AnfitrionSesionID,
				RondaID:  e.Ronda.ID,
			})
			if !cierre.Aceptada {
				t.Fatalf("cerrar ronda rechazado: %+v", cierre.Error)
			}
			e = cierre.Estado
			if e.Fase != FaseResultado || e.Resultado == nil {
				t.Fatalf("estado tras cerrar = fase %s resultado %+v", e.Fase, e.Resultado)
			}
			res := e.Resultado
			if len(res.votos) != p.Esperado.TotalVotos {
				t.Fatalf("votos válidos = %d, esperaba %d", len(res.votos), p.Esperado.TotalVotos)
			}

			abstenciones := make([]string, 0)
			for _, j := range e.Jugadores {
				if _, voto := res.votos[j.ID]; !voto {
					abstenciones = append(abstenciones, j.Nombre)
				}
			}
			if !reflect.DeepEqual(abstenciones, p.Esperado.Abstenciones) {
				t.Errorf("abstenciones = %v, esperaba %v", abstenciones, p.Esperado.Abstenciones)
			}

			conteo := make(map[string]int)
			for _, candidatoID := range res.votos {
				conteo[candidatoID]++
			}
			if len(res.Podio) != len(p.Esperado.Podio) {
				t.Fatalf("entradas del podio = %d (%+v), esperaba %d", len(res.Podio), res.Podio, len(p.Esperado.Podio))
			}
			for i, esperada := range p.Esperado.Podio {
				got := res.Podio[i]
				jugador := jugadores[esperada.Nombre]
				if got.Nombre != esperada.Nombre || got.Porcentaje != esperada.Porcentaje {
					t.Errorf("podio[%d] = %s %d%%, esperaba %s %d%%",
						i, got.Nombre, got.Porcentaje, esperada.Nombre, esperada.Porcentaje)
				}
				if got.JugadorID != jugador.ID || got.Avatar != jugador.Avatar {
					t.Errorf("podio[%d] con identidad/avatar incorrectos: %+v", i, got)
				}
				if conteo[jugador.ID] != esperada.Votos {
					t.Errorf("podio[%d] %s tiene %d votos reales, esperaba %d",
						i, esperada.Nombre, conteo[jugador.ID], esperada.Votos)
				}
				if got.Porcentaje == 0 {
					t.Errorf("el podio no debe mostrar ceros: %+v", got)
				}
			}
			for _, entrada := range res.Podio {
				if conteo[jugadores[entrada.Nombre].ID] == 0 {
					t.Errorf("entrada del podio sin votos: %+v", entrada)
				}
			}

			for i, esperado := range p.Esperado.Puntos {
				j := e.Jugadores[i]
				if j.Nombre != p.Jugadores[i] {
					t.Errorf("orden de jugadores[%d] = %q, esperaba %q", i, j.Nombre, p.Jugadores[i])
				}
				if j.Aciertos != esperado {
					t.Errorf("aciertos[%d] %s = %d, esperaba %d", i, j.Nombre, j.Aciertos, esperado)
				}
			}

			fin := e.AplicarEn(reloj.Ahora().Add(time.Second), Comando{
				Nombre:   ComandoFinalizar,
				SesionID: e.AnfitrionSesionID,
			})
			if !fin.Aceptada || fin.Estado.Fase != FaseFinalizado {
				t.Fatalf("finalizar rechazado: %+v", fin.Error)
			}
			if len(fin.Estado.Clasificacion) != len(p.Jugadores) {
				t.Fatalf("clasificación = %d, esperaba %d", len(fin.Estado.Clasificacion), len(p.Jugadores))
			}
		})
	}
}

func TestRedondeoPorcentajeSueloMasMedio(t *testing.T) {
	casos := []struct {
		votos, total, esperado int
	}{
		{votos: 2, total: 3, esperado: 67},
		{votos: 1, total: 3, esperado: 33},
		{votos: 1, total: 2, esperado: 50},
		{votos: 1, total: 6, esperado: 17},
		{votos: 5, total: 6, esperado: 83},
		{votos: 1, total: 8, esperado: 13},
		{votos: 3, total: 8, esperado: 38},
		{votos: 1, total: 12, esperado: 8},
		{votos: 2, total: 12, esperado: 17},
		{votos: 3, total: 12, esperado: 25},
		{votos: 4, total: 12, esperado: 33},
		{votos: 199, total: 200, esperado: 100},
	}
	for _, caso := range casos {
		if got := porcentajePodio(caso.votos, caso.total); got != caso.esperado {
			t.Errorf("porcentajePodio(%d, %d) = %d, esperaba %d", caso.votos, caso.total, got, caso.esperado)
		}
	}
}

func TestCierreDuplicadoNoSumaDosVeces(t *testing.T) {
	t.Run("cierre manual repetido", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?"})
		rondaID := e.Ronda.ID
		hostSesion := e.AnfitrionSesionID
		j1, j2, j3 := e.Jugadores[0], e.Jugadores[1], e.Jugadores[2]

		for _, paso := range []struct {
			sesionID, candidatoID string
		}{
			{hostSesion, j2.ID},
			{j2.SesionID, j2.ID},
			{j3.SesionID, j1.ID},
		} {
			tr := e.AplicarEn(reloj.Ahora(), Comando{
				Nombre: ComandoVotar, SesionID: paso.sesionID, RondaID: rondaID, CandidatoID: paso.candidatoID,
			})
			if !tr.Aceptada {
				t.Fatalf("voto rechazado: %+v", tr.Error)
			}
			e = tr.Estado
		}
		cierre := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: rondaID,
		})
		if !cierre.Aceptada {
			t.Fatalf("cierre rechazado: %+v", cierre.Error)
		}
		e = cierre.Estado
		if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 1, 0}) {
			t.Fatalf("aciertos tras cerrar = %v, esperaba [1 1 0]", got)
		}
		podioAntes := append([]EntradaPodio(nil), e.Resultado.Podio...)

		repetido := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: rondaID,
		})
		comprobarRechazoIntacto(t, repetido, e, CodigoFaseInvalida)
		tardio := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: j3.SesionID, RondaID: rondaID, CandidatoID: j1.ID,
		})
		comprobarRechazoIntacto(t, tardio, e, CodigoFaseInvalida)
		if got := aciertosDeJugadores(repetido.Estado); !reflect.DeepEqual(got, []int{1, 1, 0}) {
			t.Errorf("un cierre repetido duplicó puntos: %v", got)
		}
		if !reflect.DeepEqual(repetido.Estado.Resultado.Podio, podioAntes) {
			t.Errorf("un cierre repetido recalculó el podio: %+v -> %+v", podioAntes, repetido.Estado.Resultado.Podio)
		}
	})

	t.Run("cierre por plazo repetido", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
		rondaID := e.Ronda.ID
		j1, j2, j3 := e.Jugadores[0], e.Jugadores[1], e.Jugadores[2]
		for _, paso := range []struct {
			sesionID, candidatoID string
		}{
			{e.AnfitrionSesionID, j1.ID},
			{j2.SesionID, j2.ID},
			{j3.SesionID, j3.ID},
		} {
			tr := e.AplicarEn(reloj.Ahora(), Comando{
				Nombre: ComandoVotar, SesionID: paso.sesionID, RondaID: rondaID, CandidatoID: paso.candidatoID,
			})
			if !tr.Aceptada {
				t.Fatalf("voto rechazado: %+v", tr.Error)
			}
			e = tr.Estado
		}
		reloj.Avanzar(30 * time.Second)
		cierre := e.CumplirPlazo(rondaID, reloj.Ahora())
		if !cierre.Aceptada || cierre.Estado.Fase != FaseResultado {
			t.Fatalf("cierre por plazo rechazado: %+v", cierre)
		}
		e = cierre.Estado
		if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 1, 1}) {
			t.Fatalf("aciertos tras plazo = %v, esperaba [1 1 1]", got)
		}
		repetido := e.CumplirPlazo(rondaID, reloj.Ahora().Add(time.Second))
		if !repetido.Ignorada || repetido.Aceptada || repetido.Error != nil {
			t.Fatalf("aviso de plazo repetido debía ignorarse: %+v", repetido)
		}
		if !reflect.DeepEqual(repetido.Estado, e) || !reflect.DeepEqual(aciertosDeJugadores(repetido.Estado), []int{1, 1, 1}) {
			t.Fatalf("el cierre repetido alteró puntos o estado: aciertos=%v estado=%+v",
				aciertosDeJugadores(repetido.Estado), repetido.Estado)
		}
		// Si el plazo hubiera empatado a 1 voto cada uno, los tres serían
		// ganadores; aquí cada uno recibió un voto y acertó su propio voto.
		if len(e.Resultado.Podio) != 3 {
			t.Errorf("podio = %+v, esperaba tres entradas", e.Resultado.Podio)
		}
	})
}

func TestNadieSumaDosVecesPorRondaNiPorRecibirVotos(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?"})
	rondaID := e.Ronda.ID
	hostSesion := e.AnfitrionSesionID
	j2, j3 := e.Jugadores[1], e.Jugadores[2]

	votar := func(sesionID, candidatoID string) {
		t.Helper()
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: sesionID, RondaID: rondaID, CandidatoID: candidatoID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}
	votar(hostSesion, j3.ID)
	cambio := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: hostSesion, RondaID: rondaID, CandidatoID: j2.ID,
	})
	if !cambio.Aceptada {
		t.Fatalf("cambio de voto rechazado: %+v", cambio.Error)
	}
	e = cambio.Estado
	votar(j2.SesionID, j3.ID)
	votar(j3.SesionID, j2.ID)

	cierre := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: rondaID,
	})
	if !cierre.Aceptada {
		t.Fatalf("cierre rechazado: %+v", cierre.Error)
	}
	e = cierre.Estado
	// j2 recibe 2 votos y es el máximo, pero votó a j3: recibir votos no puntúa.
	if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 0, 1}) {
		t.Fatalf("aciertos = %v, esperaba [1 0 1]", got)
	}
	if len(e.Resultado.Podio) != 2 ||
		e.Resultado.Podio[0].Nombre != j2.Nombre || e.Resultado.Podio[0].Porcentaje != 67 ||
		e.Resultado.Podio[1].Nombre != j3.Nombre || e.Resultado.Podio[1].Porcentaje != 33 {
		t.Fatalf("podio inesperado: %+v", e.Resultado.Podio)
	}
}

func TestPerderConexionNoEliminaPuntos(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?"})
	rondaID := e.Ronda.ID
	hostSesion := e.AnfitrionSesionID
	j1, j2, j3 := e.Jugadores[0], e.Jugadores[1], e.Jugadores[2]

	for _, paso := range []struct {
		sesionID, candidatoID string
	}{
		{hostSesion, j2.ID},
		{j2.SesionID, j2.ID},
		{j3.SesionID, j3.ID},
	} {
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: paso.sesionID, RondaID: rondaID, CandidatoID: paso.candidatoID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}

	baja := e.DesconectarSesion(j2.SesionID)
	if !baja.Aceptada {
		t.Fatalf("baja rechazada: %+v", baja.Error)
	}
	e = baja.Estado

	cierre := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: rondaID,
	})
	if !cierre.Aceptada {
		t.Fatalf("cierre rechazado: %+v", cierre.Error)
	}
	e = cierre.Estado
	// El voto de j2 se conservó al desconectarse: j2 tiene 2 votos y gana.
	if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 1, 0}) {
		t.Fatalf("aciertos tras baja = %v, esperaba [1 1 0]", got)
	}
	if len(e.Resultado.Podio) != 2 ||
		e.Resultado.Podio[0].Nombre != j2.Nombre || e.Resultado.Podio[0].Porcentaje != 67 ||
		e.Resultado.Podio[1].Nombre != j3.Nombre || e.Resultado.Podio[1].Porcentaje != 33 {
		t.Fatalf("podio tras baja inesperado: %+v", e.Resultado.Podio)
	}

	fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: hostSesion})
	if !fin.Aceptada {
		t.Fatalf("finalizar rechazado: %+v", fin.Error)
	}
	encontrado := false
	for _, entrada := range fin.Estado.Clasificacion {
		if entrada.Nombre == j2.Nombre {
			encontrado = true
			if entrada.Aciertos != 1 || entrada.Posicion != 1 {
				t.Errorf("clasificación del jugador desconectado = %+v, esperaba 1 acierto en posición 1", entrada)
			}
		}
		if entrada.Nombre == j1.Nombre && entrada.Aciertos != 1 {
			t.Errorf("aciertos de j1 = %d, esperaba 1", entrada.Aciertos)
		}
	}
	if !encontrado {
		t.Fatal("el jugador que perdió la conexión desapareció de la clasificación final")
	}
}

func TestAltaTardiaNoGanaPorPorcentaje(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	rondaID := e.Ronda.ID
	hostSesion := e.AnfitrionSesionID
	j1, j2, j3 := e.Jugadores[0], e.Jugadores[1], e.Jugadores[2]

	e, tardioID := altaJugadorOK(t, e, "Tarde", "oso")
	tardio, _ := e.BuscarJugador(tardioID)
	if tardio.Aciertos != 0 || e.Ronda.IncluyeVotante(tardioID) || e.Ronda.IncluyeCandidato(tardioID) {
		t.Fatalf("el alta tardía entró en la ronda o nació con puntos: %+v", tardio)
	}
	tr := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: tardio.SesionID, RondaID: rondaID, CandidatoID: j1.ID,
	})
	comprobarRechazoIntacto(t, tr, e, CodigoJugadorNoElegible)
	tr = e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: hostSesion, RondaID: rondaID, CandidatoID: tardioID,
	})
	comprobarRechazoIntacto(t, tr, e, CodigoCandidatoInvalido)

	for _, sesionID := range []string{hostSesion, j2.SesionID, j3.SesionID} {
		tr = e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: sesionID, RondaID: rondaID, CandidatoID: j2.ID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}
	cierre := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: rondaID,
	})
	if !cierre.Aceptada {
		t.Fatalf("cierre rechazado: %+v", cierre.Error)
	}
	e = cierre.Estado
	if len(e.Resultado.Podio) != 1 ||
		e.Resultado.Podio[0].Nombre != j2.Nombre || e.Resultado.Podio[0].Porcentaje != 100 {
		t.Fatalf("podio con alta tardía inesperado: %+v", e.Resultado.Podio)
	}
	for _, entrada := range e.Resultado.Podio {
		if entrada.JugadorID == tardioID {
			t.Fatalf("el alta tardía apareció en el podio de una ronda en la que no era candidato: %+v", entrada)
		}
	}
	if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 1, 1, 0}) {
		t.Fatalf("aciertos con alta tardía = %v, esperaba [1 1 1 0]", got)
	}

	e, tardioResultadoID := altaJugadorOK(t, e, "Muy Tarde", "lechuza")
	res, _ := e.BuscarJugador(tardioResultadoID)
	if res.Aciertos != 0 {
		t.Fatalf("el alta tardía durante resultado recibió puntos retroactivos: %+v", res)
	}
	if len(e.Resultado.Podio) != 1 || e.Resultado.Podio[0].JugadorID == tardioResultadoID {
		t.Fatalf("el alta tardía durante resultado alteró el podio: %+v", e.Resultado.Podio)
	}

	fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: hostSesion})
	if !fin.Aceptada {
		t.Fatalf("finalizar rechazado: %+v", fin.Error)
	}
	for _, entrada := range fin.Estado.Clasificacion {
		if (entrada.JugadorID == tardioID || entrada.JugadorID == tardioResultadoID) && entrada.Aciertos != 0 {
			t.Errorf("alta tardía con puntos retroactivos en clasificación: %+v", entrada)
		}
	}
}

func TestFinalConRondaIncompletaConservaSoloPuntosCerrados(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	hostSesion := e.AnfitrionSesionID
	j2, j3 := e.Jugadores[1], e.Jugadores[2]

	ronda1 := e.Ronda.ID
	for _, sesionID := range []string{hostSesion, j2.SesionID, j3.SesionID} {
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: sesionID, RondaID: ronda1, CandidatoID: j2.ID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto de ronda 1 rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}
	cierre1 := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: ronda1,
	})
	if !cierre1.Aceptada {
		t.Fatalf("cierre de ronda 1 rechazado: %+v", cierre1.Error)
	}
	e = cierre1.Estado
	if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 1, 1}) {
		t.Fatalf("aciertos tras ronda 1 = %v, esperaba [1 1 1]", got)
	}

	siguiente := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: hostSesion})
	if !siguiente.Aceptada || siguiente.Estado.Fase != FaseTurnoAbierto {
		t.Fatalf("siguiente rechazado: %+v", siguiente)
	}
	e = siguiente.Estado
	ronda2 := e.Ronda.ID
	for _, paso := range []struct {
		sesionID, candidatoID string
	}{
		{hostSesion, j3.ID},
		{j2.SesionID, j3.ID},
	} {
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: paso.sesionID, RondaID: ronda2, CandidatoID: paso.candidatoID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto de ronda 2 rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}

	fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: hostSesion})
	if !fin.Aceptada {
		t.Fatalf("finalizar con ronda incompleta rechazado: %+v", fin.Error)
	}
	estado := fin.Estado
	if estado.Fase != FaseFinalizado || estado.Ronda != nil || estado.Resultado != nil {
		t.Fatalf("estado final incorrecto: fase=%s ronda=%v resultado=%v",
			estado.Fase, estado.Ronda, estado.Resultado)
	}
	if got := aciertosDeJugadores(estado); !reflect.DeepEqual(got, []int{1, 1, 1}) {
		t.Errorf("la ronda incompleta repartió puntos: %v", got)
	}
	if len(estado.Clasificacion) != 3 {
		t.Fatalf("clasificación = %d, esperaba 3", len(estado.Clasificacion))
	}
	for _, entrada := range estado.Clasificacion {
		if entrada.Aciertos != 1 || entrada.Posicion != 1 {
			t.Errorf("clasificación tras descartar ronda incompleta = %+v, esperaba 1 acierto en posición 1", entrada)
		}
	}
}

func TestFinalOrdenaAciertosAcumuladosConEmpatesCompartidos(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	hostSesion := e.AnfitrionSesionID
	j1, j2, j3 := e.Jugadores[0], e.Jugadores[1], e.Jugadores[2]

	votar := func(rondaID, sesionID, candidatoID string) {
		t.Helper()
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: sesionID, RondaID: rondaID, CandidatoID: candidatoID,
		})
		if !tr.Aceptada {
			t.Fatalf("voto rechazado: %+v", tr.Error)
		}
		e = tr.Estado
	}

	ronda1 := e.Ronda.ID
	votar(ronda1, hostSesion, j2.ID)
	votar(ronda1, j2.SesionID, j2.ID)
	votar(ronda1, j3.SesionID, j2.ID)
	cierre1 := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: ronda1,
	})
	if !cierre1.Aceptada {
		t.Fatalf("cierre ronda 1 rechazado: %+v", cierre1.Error)
	}
	e = cierre1.Estado
	siguiente := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoSiguiente, SesionID: hostSesion})
	if !siguiente.Aceptada {
		t.Fatalf("siguiente rechazado: %+v", siguiente.Error)
	}
	e = siguiente.Estado
	ronda2 := e.Ronda.ID
	votar(ronda2, hostSesion, j3.ID)
	votar(ronda2, j2.SesionID, j1.ID)
	votar(ronda2, j3.SesionID, j1.ID)
	cierre2 := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCerrarRonda, SesionID: hostSesion, RondaID: ronda2,
	})
	if !cierre2.Aceptada {
		t.Fatalf("cierre ronda 2 rechazado: %+v", cierre2.Error)
	}
	e = cierre2.Estado
	if got := aciertosDeJugadores(e); !reflect.DeepEqual(got, []int{1, 2, 2}) {
		t.Fatalf("aciertos acumulados = %v, esperaba [1 2 2]", got)
	}
	if len(e.Resultado.Podio) != 2 ||
		e.Resultado.Podio[0].Nombre != j1.Nombre || e.Resultado.Podio[0].Porcentaje != 67 ||
		e.Resultado.Podio[1].Nombre != j3.Nombre || e.Resultado.Podio[1].Porcentaje != 33 {
		t.Fatalf("podio de ronda 2 inesperado: %+v", e.Resultado.Podio)
	}

	fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: hostSesion})
	if !fin.Aceptada {
		t.Fatalf("finalizar rechazado: %+v", fin.Error)
	}
	esperado := []struct {
		nombre   string
		posicion int
		aciertos int
	}{
		{nombre: j2.Nombre, posicion: 1, aciertos: 2},
		{nombre: j3.Nombre, posicion: 1, aciertos: 2},
		{nombre: j1.Nombre, posicion: 3, aciertos: 1},
	}
	if len(fin.Estado.Clasificacion) != len(esperado) {
		t.Fatalf("clasificación = %d, esperaba %d", len(fin.Estado.Clasificacion), len(esperado))
	}
	for i, fila := range esperado {
		got := fin.Estado.Clasificacion[i]
		if got.Nombre != fila.nombre || got.Posicion != fila.posicion || got.Aciertos != fila.aciertos {
			t.Errorf("clasificación[%d] = %+v, esperaba %+v", i, got, fila)
		}
	}
}

func aciertosDeJugadores(e Estado) []int {
	aciertos := make([]int, len(e.Jugadores))
	for i, j := range e.Jugadores {
		aciertos[i] = j.Aciertos
	}
	return aciertos
}
