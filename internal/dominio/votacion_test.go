package dominio

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// relojFalso es un reloj controlable de pruebas: no usa goroutines ni sleeps
// reales, solo avanza cuando la prueba lo pide.
type relojFalso struct {
	ahora time.Time
}

func nuevoRelojFalso() *relojFalso {
	return &relojFalso{ahora: time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)}
}

func (r *relojFalso) Ahora() time.Time { return r.ahora }

func (r *relojFalso) Avanzar(d time.Duration) { r.ahora = r.ahora.Add(d) }

func crearSalaConTemporizador(t *testing.T, segundos *int, preguntas []string) Estado {
	t.Helper()
	cfg := Configuracion{
		PIN:           "K7M2QX",
		Modalidad:     ModalidadAnfitrionJugador,
		TemporizadorS: segundos,
		Anfitrion:     &Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Preguntas:     preguntas,
	}
	e, err := NuevaSala(cfg)
	if err != nil {
		t.Fatalf("NuevaSala: %+v", err)
	}
	return completarJugadores(t, e, MinJugadores)
}

func prepararPartidaConReloj(t *testing.T, segundos *int, preguntas []string) (Estado, *relojFalso) {
	t.Helper()
	e := crearSalaConTemporizador(t, segundos, preguntas)
	reloj := nuevoRelojFalso()
	tr := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID})
	if !tr.Aceptada {
		t.Fatalf("iniciar partida rechazado: %+v", tr.Error)
	}
	return tr.Estado, reloj
}

func comprobarRechazoIntacto(t *testing.T, tr Transicion, antes Estado, codigo CodigoError) {
	t.Helper()
	if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != codigo {
		t.Fatalf("resultado = %+v, esperaba rechazo %s", tr, codigo)
	}
	if tr.Estado.Revision != antes.Revision {
		t.Errorf("revisión cambió de %d a %d en un rechazo", antes.Revision, tr.Estado.Revision)
	}
	if !reflect.DeepEqual(tr.Estado, antes) {
		t.Errorf("el rechazo %s alteró el estado", codigo)
	}
	if len(tr.Eventos) != 0 {
		t.Errorf("el rechazo %s emitió eventos: %+v", codigo, tr.Eventos)
	}
}

func TestTemporizadoresAdmitidosYPlazoDelServidor(t *testing.T) {
	if TemporizadorPorDefectoS != 30 {
		t.Fatalf("temporizador por defecto = %d, esperaba 30", TemporizadorPorDefectoS)
	}
	if porDefecto := TemporizadorPorDefecto(); porDefecto == nil || *porDefecto != 30 {
		t.Fatalf("temporizador por defecto devuelto = %v, esperaba 30", porDefecto)
	}
	casos := []struct {
		nombre   string
		segundos *int
		duracion time.Duration
	}{
		{nombre: "15 segundos", segundos: intPtr(15), duracion: 15 * time.Second},
		{nombre: "30 segundos", segundos: intPtr(30), duracion: 30 * time.Second},
		{nombre: "45 segundos", segundos: intPtr(45), duracion: 45 * time.Second},
		{nombre: "60 segundos", segundos: intPtr(60), duracion: 60 * time.Second},
		{nombre: "ilimitado", segundos: nil, duracion: 0},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			e, reloj := prepararPartidaConReloj(t, caso.segundos, []string{"¿Pregunta uno?"})
			rondaID := e.Ronda.ID
			if caso.segundos == nil {
				if !e.VenceEn.IsZero() {
					t.Fatalf("ronda ilimitada con vencimiento %v", e.VenceEn)
				}
				tr := e.CumplirPlazo(rondaID, reloj.Ahora().Add(24*time.Hour))
				if !tr.Ignorada || tr.Aceptada || tr.Error != nil || !reflect.DeepEqual(tr.Estado, e) {
					t.Fatalf("aviso de plazo en ronda ilimitada debía ignorarse: %+v", tr)
				}
				cierre := e.AplicarEn(reloj.Ahora().Add(24*time.Hour), Comando{
					Nombre: ComandoCerrarRonda, SesionID: e.AnfitrionSesionID, RondaID: rondaID,
				})
				if !cierre.Aceptada || cierre.Estado.Fase != FaseResultado {
					t.Fatalf("cierre manual ilimitado rechazado: %+v", cierre.Error)
				}
				return
			}
			if !e.VenceEn.Equal(reloj.Ahora().Add(caso.duracion)) {
				t.Fatalf("vencimiento = %v, esperaba %v", e.VenceEn, reloj.Ahora().Add(caso.duracion))
			}
			reloj.Avanzar(caso.duracion - time.Millisecond)
			if tr := e.CumplirPlazo(rondaID, reloj.Ahora()); !tr.Ignorada || !reflect.DeepEqual(tr.Estado, e) {
				t.Fatalf("aviso antes del vencimiento debía ignorarse: %+v", tr)
			}
			reloj.Avanzar(time.Millisecond)
			tr := e.CumplirPlazo(rondaID, reloj.Ahora())
			if !tr.Aceptada || tr.Estado.Fase != FaseResultado {
				t.Fatalf("aviso en el vencimiento debía cerrar: %+v", tr)
			}
		})
	}
}

func TestRelojFalsoVotoYCambioAntesDelCierre(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	rondaID := e.Ronda.ID
	hostID := e.AnfitrionSesionID
	jHost := e.Jugadores[0].ID
	j2, s2 := e.Jugadores[1].ID, e.Jugadores[1].SesionID

	reloj.Avanzar(1 * time.Second)
	tr := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
	})
	if !tr.Aceptada {
		t.Fatalf("autovoto rechazado: %+v", tr.Error)
	}
	if tr.Estado.Revision != e.Revision+1 {
		t.Errorf("revisión tras voto = %d, esperaba %d", tr.Estado.Revision, e.Revision+1)
	}
	if got := tr.Estado.Ronda.votos[j2]; got != j2 || len(tr.Estado.Ronda.votos) != 1 {
		t.Fatalf("voto guardado = %q (%d votos), esperaba autovoto %q", got, len(tr.Estado.Ronda.votos), j2)
	}
	if len(tr.Eventos) != 1 || tr.Eventos[0].Tipo != EventoVotoEmitido {
		t.Fatalf("eventos de voto inesperados: %+v", tr.Eventos)
	}
	e = tr.Estado

	reloj.Avanzar(4 * time.Second)
	tr = e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: s2, RondaID: rondaID, CandidatoID: jHost,
	})
	if !tr.Aceptada {
		t.Fatalf("cambio de voto rechazado: %+v", tr.Error)
	}
	if tr.Estado.Revision != e.Revision+1 {
		t.Errorf("revisión tras cambio = %d, esperaba %d", tr.Estado.Revision, e.Revision+1)
	}
	if len(tr.Estado.Ronda.votos) != 1 || tr.Estado.Ronda.votos[j2] != jHost {
		t.Fatalf("el cambio debía sustituir el voto: %v", tr.Estado.Ronda.votos)
	}
	if len(tr.Eventos) != 1 || tr.Eventos[0].Tipo != EventoVotoCambiado {
		t.Fatalf("eventos de cambio inesperados: %+v", tr.Eventos)
	}
	e = tr.Estado

	reloj.Avanzar(24 * time.Second)
	tr = e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: hostID, RondaID: rondaID, CandidatoID: jHost,
	})
	if !tr.Aceptada {
		t.Fatalf("voto del anfitrión rechazado antes del cierre: %+v", tr.Error)
	}
	e = tr.Estado

	reloj.Avanzar(1 * time.Second)
	cierre := e.CumplirPlazo(rondaID, reloj.Ahora())
	if !cierre.Aceptada || cierre.Estado.Fase != FaseResultado || cierre.Estado.Ronda != nil {
		t.Fatalf("cierre por plazo incorrecto: %+v", cierre)
	}
	if cierre.Estado.Resultado == nil || cierre.Estado.Resultado.Pregunta != "¿Pregunta uno?" {
		t.Fatalf("resultado tras cierre incorrecto: %+v", cierre.Estado.Resultado)
	}
	if len(cierre.Estado.Resultado.votos) != 2 || cierre.Estado.Resultado.votos[j2] != jHost {
		t.Fatalf("el resultado no conserva el último voto interno: %v", cierre.Estado.Resultado.votos)
	}
	repetido := cierre.Estado.CumplirPlazo(rondaID, reloj.Ahora().Add(time.Second))
	if !repetido.Ignorada || repetido.Aceptada || repetido.Error != nil || repetido.Estado.Revision != cierre.Estado.Revision {
		t.Fatalf("aviso repetido debía ignorarse: %+v", repetido)
	}
}

func TestRechazoEnElPlazoExactoYCierreUnico(t *testing.T) {
	for _, retraso := range []time.Duration{0, time.Millisecond} {
		t.Run(fmt.Sprintf("retraso_%s", retraso), func(t *testing.T) {
			e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
			rondaID := e.Ronda.ID
			j2, s2 := e.Jugadores[1].ID, e.Jugadores[1].SesionID
			antes := e.Revision
			reloj.Avanzar(30*time.Second + retraso)

			tr := e.AplicarEn(reloj.Ahora(), Comando{
				Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
			})
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPlazoCumplido {
				t.Fatalf("voto en el plazo exacto = %+v, esperaba plazo_cumplido", tr)
			}
			if tr.Estado.Fase != FaseResultado || tr.Estado.Ronda != nil || tr.Estado.Resultado == nil {
				t.Fatalf("el rechazo debía cerrar la ronda atómicamente: fase=%s ronda=%v", tr.Estado.Fase, tr.Estado.Ronda)
			}
			if tr.Estado.Revision != antes+1 {
				t.Errorf("revisión tras cierre atómico = %d, esperaba %d", tr.Estado.Revision, antes+1)
			}
			if len(tr.Eventos) != 1 || tr.Eventos[0].Tipo != EventoRondaCerrada ||
				tr.Eventos[0].RondaID != rondaID || tr.Eventos[0].Revision != tr.Estado.Revision {
				t.Fatalf("eventos de cierre inesperados: %+v", tr.Eventos)
			}
			if len(tr.Estado.Resultado.votos) != 0 {
				t.Fatalf("el voto rechazado no debe contarse: %v", tr.Estado.Resultado.votos)
			}

			aviso := tr.Estado.CumplirPlazo(rondaID, reloj.Ahora())
			if !aviso.Ignorada || aviso.Estado.Revision != tr.Estado.Revision {
				t.Fatalf("el aviso posterior al cierre debía ignorarse: %+v", aviso)
			}
			otroVoto := tr.Estado.AplicarEn(reloj.Ahora(), Comando{
				Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
			})
			if otroVoto.Aceptada || otroVoto.Estado.Revision != tr.Estado.Revision || len(otroVoto.Eventos) != 0 {
				t.Fatalf("un voto posterior no puede producir otro cierre: %+v", otroVoto)
			}
			if otroVoto.Estado.Fase != FaseResultado || otroVoto.Estado.Ronda != nil {
				t.Fatalf("el segundo rechazo alteró el resultado: fase=%s", otroVoto.Estado.Fase)
			}
		})
	}
}

func TestPausaCongelaRestanteYReanudaConRelojFalso(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	rondaID := e.Ronda.ID
	hostID := e.AnfitrionSesionID
	j1, j2, j3 := e.Jugadores[0].ID, e.Jugadores[1].ID, e.Jugadores[2].ID
	s2 := e.Jugadores[1].SesionID

	reloj.Avanzar(10 * time.Second)
	tr := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: hostID, RondaID: rondaID, CandidatoID: j1,
	})
	if !tr.Aceptada {
		t.Fatalf("voto previo a la pausa rechazado: %+v", tr.Error)
	}
	e = tr.Estado

	reloj.Avanzar(13 * time.Second) // 7 s restantes
	pausa := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID,
	})
	if !pausa.Aceptada {
		t.Fatalf("pausa rechazada: %+v", pausa.Error)
	}
	e = pausa.Estado
	if e.Fase != FasePausa || !e.PausaDesde.Equal(reloj.Ahora()) {
		t.Fatalf("estado de pausa incorrecto: fase=%s desde=%v", e.Fase, e.PausaDesde)
	}
	if e.RestanteMS != 7000 || !e.VenceEn.IsZero() {
		t.Fatalf("plazo congelado incorrecto: restante=%d vence=%v", e.RestanteMS, e.VenceEn)
	}
	if len(e.Ronda.votos) != 1 || e.Ronda.votos[j1] != j1 {
		t.Fatalf("la pausa perdió el voto previo: %v", e.Ronda.votos)
	}
	if len(pausa.Eventos) != 1 || pausa.Eventos[0].Tipo != EventoTurnoPausado {
		t.Fatalf("eventos de pausa inesperados: %+v", pausa.Eventos)
	}

	// La pausa dura 20 s: ni el reloj ni los votos avanzan ni se pierden.
	reloj.Avanzar(20 * time.Second)
	if e.RestanteMS != 7000 {
		t.Fatalf("el restante cambió durante la pausa: %d", e.RestanteMS)
	}
	if aviso := e.CumplirPlazo(rondaID, reloj.Ahora()); !aviso.Ignorada || !reflect.DeepEqual(aviso.Estado, e) {
		t.Fatalf("un aviso de plazo durante la pausa debía ignorarse: %+v", aviso)
	}
	comandosBloqueados := []Comando{
		{Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1},
		{Nombre: ComandoCambiarVoto, SesionID: hostID, RondaID: rondaID, CandidatoID: j2},
		{Nombre: ComandoCerrarRonda, SesionID: hostID, RondaID: rondaID},
	}
	for _, cmd := range comandosBloqueados {
		tr := e.AplicarEn(reloj.Ahora(), cmd)
		comprobarRechazoIntacto(t, tr, e, CodigoTurnoEnPausa)
	}
	comprobarRechazoIntacto(t, e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID,
	}), e, CodigoFaseInvalida)

	reanudar := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoReanudar, SesionID: hostID, RondaID: rondaID,
	})
	if !reanudar.Aceptada {
		t.Fatalf("reanudar rechazado: %+v", reanudar.Error)
	}
	e = reanudar.Estado
	if e.Fase != FaseTurnoAbierto || !e.PausaDesde.IsZero() || e.RestanteMS != 0 {
		t.Fatalf("reanudación incorrecta: fase=%s pausa=%v restante=%d", e.Fase, e.PausaDesde, e.RestanteMS)
	}
	deadlineEsperado := reloj.Ahora().Add(7 * time.Second)
	if !e.VenceEn.Equal(deadlineEsperado) {
		t.Fatalf("nuevo vencimiento = %v, esperaba %v", e.VenceEn, deadlineEsperado)
	}
	if len(reanudar.Eventos) != 1 || reanudar.Eventos[0].Tipo != EventoTurnoReanudado {
		t.Fatalf("eventos de reanudación inesperados: %+v", reanudar.Eventos)
	}

	reloj.Avanzar(time.Second)
	cambio := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: hostID, RondaID: rondaID, CandidatoID: j3,
	})
	if !cambio.Aceptada {
		t.Fatalf("cambio tras reanudar rechazado: %+v", cambio.Error)
	}
	e = cambio.Estado
	votoTardio := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j3,
	})
	if !votoTardio.Aceptada {
		t.Fatalf("voto tras reanudar rechazado: %+v", votoTardio.Error)
	}
	e = votoTardio.Estado

	reloj.Avanzar(6 * time.Second) // 7 s exactos desde reanudar
	exacto := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
	})
	if exacto.Aceptada || exacto.Error == nil || exacto.Error.Codigo != CodigoPlazoCumplido {
		t.Fatalf("voto en el nuevo vencimiento = %+v, esperaba plazo_cumplido", exacto)
	}
	if exacto.Estado.Fase != FaseResultado || exacto.Estado.Ronda != nil || len(exacto.Eventos) != 1 {
		t.Fatalf("cierre tras reanudación incorrecto: fase=%s eventos=%+v", exacto.Estado.Fase, exacto.Eventos)
	}
	if len(exacto.Estado.Resultado.votos) != 2 || exacto.Estado.Resultado.votos[j1] != j3 || exacto.Estado.Resultado.votos[j2] != j3 {
		t.Fatalf("votos finales tras pausa incorrectos: %v", exacto.Estado.Resultado.votos)
	}
}

func TestPausaEnRondaIlimitadaSinPlazo(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?"})
	rondaID := e.Ronda.ID
	hostID := e.AnfitrionSesionID
	pausa := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID})
	if !pausa.Aceptada {
		t.Fatalf("pausa ilimitada rechazada: %+v", pausa.Error)
	}
	e = pausa.Estado
	if e.Fase != FasePausa || !e.VenceEn.IsZero() || e.RestanteMS != 0 {
		t.Fatalf("pausa ilimitada incorrecta: fase=%s vence=%v restante=%d", e.Fase, e.VenceEn, e.RestanteMS)
	}
	reloj.Avanzar(time.Hour)
	reanudar := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoReanudar, SesionID: hostID, RondaID: rondaID})
	if !reanudar.Aceptada || reanudar.Estado.Fase != FaseTurnoAbierto || !reanudar.Estado.VenceEn.IsZero() {
		t.Fatalf("reanudación ilimitada incorrecta: %+v", reanudar)
	}
}

func TestUltimoVotoSimultaneoConTimeoutUnSoloCierre(t *testing.T) {
	contarCierres := func(transiciones ...Transicion) int {
		total := 0
		for _, tr := range transiciones {
			for _, ev := range tr.Eventos {
				if ev.Tipo == EventoRondaCerrada {
					total++
				}
			}
		}
		return total
	}

	t.Run("voto un milisegundo antes y timeout cierran con ese voto", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
		rondaID := e.Ronda.ID
		j1, j2, s2 := e.Jugadores[0].ID, e.Jugadores[1].ID, e.Jugadores[1].SesionID
		reloj.Avanzar(30*time.Second - time.Millisecond)
		voto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
		})
		if !voto.Aceptada {
			t.Fatalf("último voto antes del plazo rechazado: %+v", voto.Error)
		}
		reloj.Avanzar(time.Millisecond)
		plazo := voto.Estado.CumplirPlazo(rondaID, reloj.Ahora())
		if !plazo.Aceptada || plazo.Estado.Fase != FaseResultado {
			t.Fatalf("timeout no cerró: %+v", plazo)
		}
		if len(plazo.Estado.Resultado.votos) != 1 || plazo.Estado.Resultado.votos[j2] != j1 {
			t.Fatalf("el último voto no quedó en el resultado interno: %v", plazo.Estado.Resultado.votos)
		}
		if contarCierres(voto, plazo) != 1 {
			t.Fatalf("debe existir un solo cierre por ronda")
		}
		if plazo.Estado.Revision != e.Revision+2 {
			t.Errorf("revisión = %d, esperaba %d", plazo.Estado.Revision, e.Revision+2)
		}
	})

	t.Run("timeout primero y voto tardío no duplican cierre", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
		rondaID := e.Ronda.ID
		j2, s2 := e.Jugadores[1].ID, e.Jugadores[1].SesionID
		reloj.Avanzar(30 * time.Second)
		plazo := e.CumplirPlazo(rondaID, reloj.Ahora())
		if !plazo.Aceptada {
			t.Fatalf("timeout rechazado: %+v", plazo)
		}
		revisionCierre := plazo.Estado.Revision
		voto := plazo.Estado.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
		})
		if voto.Aceptada || voto.Estado.Revision != revisionCierre || len(voto.Eventos) != 0 {
			t.Fatalf("voto tardío tras timeout no debe cambiar el cierre: %+v", voto)
		}
		if contarCierres(plazo, voto) != 1 {
			t.Fatalf("debe existir un solo cierre por ronda")
		}
	})

	t.Run("voto en el instante límite cierra y el aviso posterior se ignora", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
		rondaID := e.Ronda.ID
		j2, s2 := e.Jugadores[1].ID, e.Jugadores[1].SesionID
		reloj.Avanzar(30 * time.Second)
		voto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
		})
		if voto.Aceptada || voto.Error == nil || voto.Error.Codigo != CodigoPlazoCumplido {
			t.Fatalf("voto simultáneo al timeout = %+v, esperaba plazo_cumplido", voto)
		}
		plazo := voto.Estado.CumplirPlazo(rondaID, reloj.Ahora())
		if !plazo.Ignorada {
			t.Fatalf("aviso posterior al cierre atómico debía ignorarse: %+v", plazo)
		}
		if contarCierres(voto, plazo) != 1 {
			t.Fatalf("debe existir un solo cierre por ronda")
		}
		if plazo.Estado.Revision != e.Revision+1 || plazo.Estado.Fase != FaseResultado {
			t.Fatalf("estado final incorrecto: revisión=%d fase=%s", plazo.Estado.Revision, plazo.Estado.Fase)
		}
	})
}

func TestMensajesRepetidosNoDuplicanVotoNiCierre(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
	rondaID := e.Ronda.ID
	hostID := e.AnfitrionSesionID
	j1, j2 := e.Jugadores[0].ID, e.Jugadores[1].ID
	s2 := e.Jugadores[1].SesionID
	reloj.Avanzar(time.Second)

	voto := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
	})
	if !voto.Aceptada {
		t.Fatalf("voto inicial rechazado: %+v", voto.Error)
	}
	e = voto.Estado

	repetido := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
	})
	comprobarRechazoIntacto(t, repetido, e, CodigoYaVoto)
	if len(e.Ronda.votos) != 1 {
		t.Fatalf("votos tras mensaje repetido = %d, esperaba 1", len(e.Ronda.votos))
	}

	noop := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
	})
	if !noop.Aceptada || !noop.SinCambio || noop.Error != nil ||
		noop.Estado.Revision != e.Revision || len(noop.Eventos) != 0 {
		t.Fatalf("cambiar al mismo candidato debe ser no-op sin revisión: %+v", noop)
	}
	if !reflect.DeepEqual(noop.Estado, e) {
		t.Fatal("el no-op de cambiar_voto alteró el estado")
	}

	cambio := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: s2, RondaID: rondaID, CandidatoID: j2,
	})
	if !cambio.Aceptada || cambio.Estado.Revision != e.Revision+1 {
		t.Fatalf("cambio de voto rechazado: %+v", cambio)
	}
	e = cambio.Estado
	if len(e.Ronda.votos) != 1 || e.Ronda.votos[j2] != j2 {
		t.Fatalf("votos tras cambio = %v", e.Ronda.votos)
	}

	pausa := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID})
	if !pausa.Aceptada {
		t.Fatalf("pausa rechazada: %+v", pausa.Error)
	}
	e = pausa.Estado
	pausaRepetida := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID})
	comprobarRechazoIntacto(t, pausaRepetida, e, CodigoFaseInvalida)

	reanudar := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoReanudar, SesionID: hostID, RondaID: rondaID})
	if !reanudar.Aceptada {
		t.Fatalf("reanudar rechazado: %+v", reanudar.Error)
	}
	e = reanudar.Estado
	reanudarRepetido := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoReanudar, SesionID: hostID, RondaID: rondaID})
	comprobarRechazoIntacto(t, reanudarRepetido, e, CodigoFaseInvalida)

	restante := e.VenceEn.Sub(reloj.Ahora())
	if restante <= 0 {
		t.Fatalf("vencimiento tras reanudar inválido: %v", e.VenceEn)
	}
	reloj.Avanzar(restante)
	cierre := e.CumplirPlazo(rondaID, reloj.Ahora())
	if !cierre.Aceptada || cierre.Estado.Fase != FaseResultado {
		t.Fatalf("cierre por plazo rechazado: %+v", cierre)
	}
	cierreRepetido := cierre.Estado.CumplirPlazo(rondaID, reloj.Ahora())
	if !cierreRepetido.Ignorada || cierreRepetido.Estado.Revision != cierre.Estado.Revision {
		t.Fatalf("cierre repetido debía ignorarse: %+v", cierreRepetido)
	}
	if len(cierre.Estado.Resultado.votos) != 1 {
		t.Fatalf("votos finales = %d, esperaba 1", len(cierre.Estado.Resultado.votos))
	}
}

func TestIDRondaViejoYAvisoDeRelojObsoleto(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	ronda1 := e.Ronda.ID
	hostID := e.AnfitrionSesionID
	j2, s2 := e.Jugadores[1].ID, e.Jugadores[1].SesionID
	reloj.Avanzar(5 * time.Second)
	salto := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoSaltarPregunta, SesionID: hostID, RondaID: ronda1,
	})
	if !salto.Aceptada || salto.Estado.Ronda == nil {
		t.Fatalf("salto que abre ronda 2 rechazado: %+v", salto)
	}
	e = salto.Estado
	ronda2 := e.Ronda.ID
	if ronda2 == ronda1 {
		t.Fatalf("la ronda 2 reutilizó el ID %s", ronda1)
	}

	votoViejo := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: ronda1, CandidatoID: j2,
	})
	comprobarRechazoIntacto(t, votoViejo, e, CodigoRondaInvalida)
	cambioViejo := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoCambiarVoto, SesionID: s2, RondaID: ronda1, CandidatoID: j2,
	})
	comprobarRechazoIntacto(t, cambioViejo, e, CodigoRondaInvalida)
	pausaVieja := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoPausar, SesionID: hostID, RondaID: ronda1,
	})
	comprobarRechazoIntacto(t, pausaVieja, e, CodigoRondaInvalida)

	// El aviso de la ronda 1 llega cuando ya está abierta la ronda 2.
	reloj.Avanzar(26 * time.Second) // +31 s desde el inicio, vencimiento de ronda 1
	avisoObsoleto := e.CumplirPlazo(ronda1, reloj.Ahora())
	if !avisoObsoleto.Ignorada || !reflect.DeepEqual(avisoObsoleto.Estado, e) {
		t.Fatalf("aviso de ronda vieja debía ignorarse: %+v", avisoObsoleto)
	}
	votoValido := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: ronda2, CandidatoID: j2,
	})
	if !votoValido.Aceptada {
		t.Fatalf("voto en la ronda 2 antes de su plazo rechazado: %+v", votoValido.Error)
	}
	e = votoValido.Estado

	// La ronda 2 (abierta en +5 s) vence en +35 s.
	reloj.Avanzar(4 * time.Second)
	cierre := e.CumplirPlazo(ronda2, reloj.Ahora())
	if !cierre.Aceptada || cierre.Estado.Fase != FaseResultado {
		t.Fatalf("cierre de ronda 2 rechazado: %+v", cierre)
	}
	if cierre.Estado.Revision != e.Revision+1 {
		t.Fatalf("revisión de cierre = %d, esperaba %d", cierre.Estado.Revision, e.Revision+1)
	}
}

func TestRondaIlimitadaConBajaHostPuedeSaltar(t *testing.T) {
	e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	rondaID := e.Ronda.ID
	hostID := e.AnfitrionSesionID
	j1, s2 := e.Jugadores[0].ID, e.Jugadores[1].SesionID
	voto := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
	})
	if !voto.Aceptada {
		t.Fatalf("voto rechazado: %+v", voto.Error)
	}
	e = voto.Estado
	baja := e.DesconectarSesion(s2)
	if !baja.Aceptada {
		t.Fatalf("baja rechazada: %+v", baja.Error)
	}
	e = baja.Estado
	if e.CantidadJugadoresActivos() != MinJugadores-1 {
		t.Fatalf("activos = %d, esperaba %d", e.CantidadJugadoresActivos(), MinJugadores-1)
	}
	if e.VenceEn != (time.Time{}) {
		t.Fatalf("ronda ilimitada con vencimiento %v", e.VenceEn)
	}

	reloj.Avanzar(time.Hour)
	salto := e.AplicarEn(reloj.Ahora(), Comando{
		Nombre: ComandoSaltarPregunta, SesionID: hostID, RondaID: rondaID,
	})
	if !salto.Aceptada {
		t.Fatalf("el host no pudo saltar la ronda ilimitada tras la baja: %+v", salto.Error)
	}
	if salto.Estado.Fase != FaseEsperaPregunta || salto.Estado.Ronda != nil || salto.Estado.Resultado != nil {
		t.Fatalf("salto bajo mínimo = fase=%s ronda=%v resultado=%v",
			salto.Estado.Fase, salto.Estado.Ronda, salto.Estado.Resultado)
	}
	if !salto.Estado.HayPreguntaPendiente() {
		t.Fatal("la pregunta pendiente debe conservarse en espera")
	}
	if len(salto.Estado.Jugadores) != MinJugadores {
		t.Fatalf("jugadores = %d, esperaba conservar la baja en el histórico", len(salto.Estado.Jugadores))
	}
	fin := salto.Estado.AplicarEn(reloj.Ahora().Add(time.Hour), Comando{
		Nombre: ComandoFinalizar, SesionID: hostID,
	})
	if !fin.Aceptada || fin.Estado.Fase != FaseFinalizado || len(fin.Estado.Clasificacion) != MinJugadores {
		t.Fatalf("finalizar tras espera rechazado: %+v", fin)
	}
}

func TestSaltarOFinalizarDuranteRondaDescartaVotosAbiertos(t *testing.T) {
	t.Run("saltar en turno abierto abre ronda limpia", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, nil, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
		rondaID := e.Ronda.ID
		j1, s2 := e.Jugadores[0].ID, e.Jugadores[1].SesionID
		voto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
		})
		if !voto.Aceptada {
			t.Fatalf("voto rechazado: %+v", voto.Error)
		}
		e = voto.Estado
		salto := e.AplicarEn(reloj.Ahora().Add(time.Second), Comando{
			Nombre: ComandoSaltarPregunta, SesionID: e.AnfitrionSesionID, RondaID: rondaID,
		})
		if !salto.Aceptada || salto.Estado.Fase != FaseTurnoAbierto || salto.Estado.Resultado != nil {
			t.Fatalf("salto incorrecto: %+v", salto)
		}
		if salto.Estado.Ronda.ID == rondaID {
			t.Fatal("el salto reutilizó el ID de ronda")
		}
		if len(salto.Estado.Ronda.votos) != 0 {
			t.Fatalf("la ronda nueva heredó votos: %v", salto.Estado.Ronda.votos)
		}
	})

	t.Run("saltar en pausa descarta votos y reabre con plazo nuevo", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
		rondaID := e.Ronda.ID
		hostID := e.AnfitrionSesionID
		j1, s2 := e.Jugadores[0].ID, e.Jugadores[1].SesionID
		reloj.Avanzar(10 * time.Second)
		voto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
		})
		if !voto.Aceptada {
			t.Fatalf("voto rechazado: %+v", voto.Error)
		}
		e = voto.Estado
		pausa := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID})
		if !pausa.Aceptada {
			t.Fatalf("pausa rechazada: %+v", pausa.Error)
		}
		e = pausa.Estado
		reloj.Avanzar(2 * time.Second)
		salto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoSaltarPregunta, SesionID: hostID, RondaID: rondaID,
		})
		if !salto.Aceptada {
			t.Fatalf("salto en pausa rechazado: %+v", salto.Error)
		}
		estado := salto.Estado
		if estado.Fase != FaseTurnoAbierto || estado.Resultado != nil || estado.Ronda == nil || len(estado.Ronda.votos) != 0 {
			t.Fatalf("estado tras salto en pausa incorrecto: fase=%s votos=%v", estado.Fase, estado.Ronda.votos)
		}
		if estado.PausaDesde != (time.Time{}) || estado.RestanteMS != 0 {
			t.Fatalf("la pausa sobrevivió al salto: desde=%v restante=%d", estado.PausaDesde, estado.RestanteMS)
		}
		if !estado.VenceEn.Equal(reloj.Ahora().Add(30 * time.Second)) {
			t.Fatalf("plazo de ronda nueva = %v, esperaba %v", estado.VenceEn, reloj.Ahora().Add(30*time.Second))
		}
	})

	t.Run("finalizar en turno abierto descarta votos", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
		rondaID := e.Ronda.ID
		j1, s2 := e.Jugadores[0].ID, e.Jugadores[1].SesionID
		voto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
		})
		if !voto.Aceptada {
			t.Fatalf("voto rechazado: %+v", voto.Error)
		}
		e = voto.Estado
		reloj.Avanzar(5 * time.Second)
		fin := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoFinalizar, SesionID: e.AnfitrionSesionID,
		})
		if !fin.Aceptada {
			t.Fatalf("finalizar rechazado: %+v", fin.Error)
		}
		estado := fin.Estado
		if estado.Fase != FaseFinalizado || estado.Ronda != nil || estado.Resultado != nil {
			t.Fatalf("estado final incorrecto: fase=%s ronda=%v resultado=%v",
				estado.Fase, estado.Ronda, estado.Resultado)
		}
		if !estado.VenceEn.IsZero() || estado.RestanteMS != 0 || !estado.PausaDesde.IsZero() {
			t.Fatalf("el reloj sobrevivió al final: vence=%v restante=%d pausa=%v",
				estado.VenceEn, estado.RestanteMS, estado.PausaDesde)
		}
		for _, entrada := range estado.Clasificacion {
			if entrada.Aciertos != 0 {
				t.Errorf("ronda descartada repartió puntos: %+v", entrada)
			}
		}
	})

	t.Run("finalizar en pausa descarta votos", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?", "¿Pregunta dos?"})
		rondaID := e.Ronda.ID
		hostID := e.AnfitrionSesionID
		j1, s2 := e.Jugadores[0].ID, e.Jugadores[1].SesionID
		reloj.Avanzar(10 * time.Second)
		voto := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
		})
		if !voto.Aceptada {
			t.Fatalf("voto rechazado: %+v", voto.Error)
		}
		e = voto.Estado
		pausa := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoPausar, SesionID: hostID, RondaID: rondaID})
		if !pausa.Aceptada {
			t.Fatalf("pausa rechazada: %+v", pausa.Error)
		}
		e = pausa.Estado
		reloj.Avanzar(5 * time.Second)
		fin := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoFinalizar, SesionID: hostID})
		if !fin.Aceptada {
			t.Fatalf("finalizar en pausa rechazado: %+v", fin.Error)
		}
		estado := fin.Estado
		if estado.Fase != FaseFinalizado || estado.Ronda != nil || estado.Resultado != nil {
			t.Fatalf("estado final desde pausa incorrecto: fase=%s ronda=%v resultado=%v",
				estado.Fase, estado.Ronda, estado.Resultado)
		}
		if !estado.VenceEn.IsZero() || estado.RestanteMS != 0 || !estado.PausaDesde.IsZero() {
			t.Fatalf("la pausa sobrevivió al final: vence=%v restante=%d pausa=%v",
				estado.VenceEn, estado.RestanteMS, estado.PausaDesde)
		}
		for _, entrada := range estado.Clasificacion {
			if entrada.Aciertos != 0 {
				t.Errorf("ronda en pausa descartada repartió puntos: %+v", entrada)
			}
		}
	})
}

func TestVotoSoloElegibleYCandidatoDeLaRonda(t *testing.T) {
	t.Run("director y observador no votan", func(t *testing.T) {
		e := crearSalaConTemporizador(t, intPtr(30), []string{"¿Pregunta uno?"})
		cfg := Configuracion{
			PIN:           "K7M2QX",
			Modalidad:     ModalidadAnfitrionDirector,
			TemporizadorS: intPtr(30),
			Preguntas:     []string{"¿Pregunta uno?"},
		}
		director, err := NuevaSala(cfg)
		if err != nil {
			t.Fatalf("NuevaSala director: %+v", err)
		}
		director = completarJugadores(t, director, MinJugadores)
		director, observadorID := altaObservadorOK(t, director)
		reloj := nuevoRelojFalso()
		inicio := director.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: director.AnfitrionSesionID})
		if !inicio.Aceptada {
			t.Fatalf("inicio director rechazado: %+v", inicio.Error)
		}
		director = inicio.Estado
		tr := director.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: director.AnfitrionSesionID, RondaID: director.Ronda.ID, CandidatoID: director.Ronda.Candidatos[0],
		})
		comprobarRechazoIntacto(t, tr, director, CodigoPermisoDenegado)
		tr = director.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: observadorID, RondaID: director.Ronda.ID, CandidatoID: director.Ronda.Candidatos[0],
		})
		comprobarRechazoIntacto(t, tr, director, CodigoPermisoDenegado)

		e = completarJugadores(t, e, MinJugadores)
		e, observadorJugadorID := altaObservadorOK(t, e)
		inicio = e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID})
		if !inicio.Aceptada {
			t.Fatalf("inicio jugador rechazado: %+v", inicio.Error)
		}
		e = inicio.Estado
		tr = e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: observadorJugadorID, RondaID: e.Ronda.ID, CandidatoID: e.Ronda.Candidatos[0],
		})
		comprobarRechazoIntacto(t, tr, e, CodigoPermisoDenegado)
	})

	t.Run("alta tardía y candidato ajeno se rechazan", func(t *testing.T) {
		e, reloj := prepararPartidaConReloj(t, intPtr(30), []string{"¿Pregunta uno?"})
		rondaID := e.Ronda.ID
		hostID := e.AnfitrionSesionID
		j1, s2 := e.Jugadores[0].ID, e.Jugadores[1].SesionID

		e, tardioID := altaJugadorOK(t, e, "Tarde", "oso")
		tardio := e.Jugadores[len(e.Jugadores)-1]
		tr := e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: tardio.SesionID, RondaID: rondaID, CandidatoID: j1,
		})
		comprobarRechazoIntacto(t, tr, e, CodigoJugadorNoElegible)

		tr = e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: tardioID,
		})
		comprobarRechazoIntacto(t, tr, e, CodigoCandidatoInvalido)

		tr = e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoCambiarVoto, SesionID: s2, RondaID: rondaID, CandidatoID: j1,
		})
		comprobarRechazoIntacto(t, tr, e, CodigoNoHaVotado)

		tr = e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: s2, RondaID: rondaID, CandidatoID: "j-inexistente",
		})
		comprobarRechazoIntacto(t, tr, e, CodigoCandidatoInvalido)

		tr = e.AplicarEn(reloj.Ahora(), Comando{
			Nombre: ComandoVotar, SesionID: hostID, RondaID: "", CandidatoID: j1,
		})
		comprobarRechazoIntacto(t, tr, e, CodigoRondaInvalida)
	})
}

func TestUltimoVotanteCierraSinEsperar(t *testing.T) {
	segundos := 60
	for _, plazo := range []*int{&segundos, nil} {
		e, reloj := prepararPartidaConReloj(t, plazo, []string{"¿Quién?"})
		id := e.Ronda.ID
		for i, j := range e.Jugadores {
			tr := e.AplicarEn(reloj.Ahora(), Comando{Nombre: ComandoVotar, SesionID: j.SesionID, RondaID: id, CandidatoID: j.ID})
			if !tr.Aceptada || tr.Estado.Revision != e.Revision+1 {
				t.Fatalf("voto %d: %+v", i, tr)
			}
			e = tr.Estado
			if i < len(e.Jugadores)-1 && e.Fase != FaseTurnoAbierto {
				t.Fatal("cierre anticipado")
			}
		}
		if e.Fase != FaseResultado || e.Ronda != nil || len(e.Resultado.votos) != len(e.Jugadores) {
			t.Fatal("el último voto debe cerrar y contar en el podio")
		}
		for _, j := range e.Jugadores {
			if j.Aciertos != 1 {
				t.Fatalf("empate mal puntuado: %+v", j)
			}
		}
		if !e.CumplirPlazo(id, reloj.Ahora().Add(time.Minute)).Ignorada {
			t.Fatal("el plazo no debe cerrar dos veces")
		}
	}
}
