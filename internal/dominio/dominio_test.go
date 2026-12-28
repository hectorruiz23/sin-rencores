package dominio

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func intPtr(v int) *int { return &v }

func preguntasPendientes(e Estado) int {
	return len(e.colaPreferente) + len(e.colaBase)
}

func crearSala(t *testing.T, modalidad Modalidad, preguntas []string) Estado {
	t.Helper()
	cfg := Configuracion{
		PIN:       "K7M2QX",
		Modalidad: modalidad,
		Preguntas: preguntas,
	}
	if modalidad == ModalidadAnfitrionJugador {
		cfg.Anfitrion = &Perfil{Nombre: "Héctor", Avatar: "zorro"}
	}
	e, err := NuevaSala(cfg)
	if err != nil {
		t.Fatalf("NuevaSala(%s): %v", modalidad, err)
	}
	return e
}

func aplicarOK(t *testing.T, e Estado, nombre NombreComando, sesionID, rondaID string) Transicion {
	t.Helper()
	tr := e.Aplicar(Comando{Nombre: nombre, SesionID: sesionID, RondaID: rondaID})
	if !tr.Aceptada {
		t.Fatalf("comando %s rechazado: %+v", nombre, tr.Error)
	}
	return tr
}

func altaJugadorOK(t *testing.T, e Estado, nombre, avatar string) (Estado, string) {
	t.Helper()
	tr := e.AltaJugador(SolicitudAltaJugador{Nombre: nombre, Avatar: avatar})
	if !tr.Aceptada {
		t.Fatalf("alta de %q rechazada: %+v", nombre, tr.Error)
	}
	sesiones := tr.Estado.Sesiones
	return tr.Estado, sesiones[len(sesiones)-1].JugadorID
}

func altaObservadorOK(t *testing.T, e Estado) (Estado, string) {
	t.Helper()
	tr := e.AltaObservador()
	if !tr.Aceptada {
		t.Fatalf("alta de observador rechazada: %+v", tr.Error)
	}
	sesiones := tr.Estado.Sesiones
	return tr.Estado, sesiones[len(sesiones)-1].ID
}

func completarJugadores(t *testing.T, e Estado, total int) Estado {
	t.Helper()
	for len(e.Jugadores) < total {
		numero := len(e.Jugadores) + 1
		var nombre string
		if numero < 10 {
			nombre = fmt.Sprintf("Invitado 0%d", numero)
		} else {
			nombre = fmt.Sprintf("Invitado %d", numero)
		}
		e, _ = altaJugadorOK(t, e, nombre, "gato")
	}
	return e
}

func sesionPorRol(t *testing.T, e Estado, rol Rol) Sesion {
	t.Helper()
	for _, s := range e.Sesiones {
		if s.Rol == rol {
			return s
		}
	}
	t.Fatalf("no hay sesión con rol %s", rol)
	return Sesion{}
}

func prepararFase(t *testing.T, modalidad Modalidad, fase Fase) Estado {
	t.Helper()
	preguntas := []string{"¿Pregunta uno?", "¿Pregunta dos?", "¿Pregunta tres?"}
	if fase == FaseEsperaPregunta || fase == FaseFinalizado {
		preguntas = []string{"¿Pregunta única?"}
	}
	e := crearSala(t, modalidad, preguntas)
	e = completarJugadores(t, e, MinJugadores)
	e, _ = altaObservadorOK(t, e)
	e, _ = altaObservadorOK(t, e)
	host := e.AnfitrionSesionID

	switch fase {
	case FaseLobby:
		return e
	case FaseTurnoAbierto:
		return aplicarOK(t, e, ComandoIniciarPartida, host, "").Estado
	case FaseResultado:
		e = aplicarOK(t, e, ComandoIniciarPartida, host, "").Estado
		e = aplicarOK(t, e, ComandoCerrarRonda, host, e.Ronda.ID).Estado
		return e
	case FaseEsperaPregunta:
		e = aplicarOK(t, e, ComandoIniciarPartida, host, "").Estado
		e = aplicarOK(t, e, ComandoSaltarPregunta, host, e.Ronda.ID).Estado
		if e.Fase != FaseEsperaPregunta {
			t.Fatalf("fase = %s, esperaba %s", e.Fase, FaseEsperaPregunta)
		}
		return e
	case FaseFinalizado:
		e = aplicarOK(t, e, ComandoIniciarPartida, host, "").Estado
		e = aplicarOK(t, e, ComandoFinalizar, host, "").Estado
		return e
	default:
		t.Fatalf("fase no soportada en la prueba: %s", fase)
		return Estado{}
	}
}

func TestPermisosTabularesPorModalidadFaseRolYComando(t *testing.T) {
	fases := []Fase{FaseLobby, FaseTurnoAbierto, FaseResultado, FaseEsperaPregunta, FaseFinalizado}
	comandos := []NombreComando{
		ComandoIniciarPartida,
		ComandoSaltarPregunta,
		ComandoCerrarRonda,
		ComandoSiguiente,
		ComandoFinalizar,
	}

	esperarCodigo := func(esAnfitrion bool, fase Fase, comando NombreComando) CodigoError {
		if !esAnfitrion {
			return CodigoPermisoDenegado
		}
		if fase == FaseFinalizado {
			return CodigoPartidaFinalizada
		}
		switch comando {
		case ComandoIniciarPartida:
			if fase != FaseLobby {
				return CodigoFaseInvalida
			}
		case ComandoSaltarPregunta:
			if fase != FaseTurnoAbierto {
				return CodigoFaseInvalida
			}
		case ComandoCerrarRonda:
			if fase != FaseTurnoAbierto {
				return CodigoFaseInvalida
			}
		case ComandoSiguiente:
			if fase != FaseResultado && fase != FaseEsperaPregunta {
				return CodigoFaseInvalida
			}
			if fase == FaseEsperaPregunta {
				return CodigoSinPreguntaPendiente
			}
		case ComandoFinalizar:
			if fase == FaseLobby {
				return CodigoFaseInvalida
			}
		}
		return ""
	}

	for _, modalidad := range []Modalidad{ModalidadAnfitrionJugador, ModalidadAnfitrionDirector} {
		rolAnfitrion := RolAnfitrionJugador
		if modalidad == ModalidadAnfitrionDirector {
			rolAnfitrion = RolAnfitrionDirector
		}
		for _, fase := range fases {
			base := prepararFase(t, modalidad, fase)
			for _, rol := range []Rol{rolAnfitrion, RolJugador, RolObservador} {
				esAnfitrion := rol == rolAnfitrion
				sesionID := base.AnfitrionSesionID
				if !esAnfitrion {
					sesionID = sesionPorRol(t, base, rol).ID
				}
				for _, comando := range comandos {
					nombre := fmt.Sprintf("%s/%s/%s/%s", modalidad, fase, rol, comando)
					t.Run(nombre, func(t *testing.T) {
						rondaID := ""
						if (comando == ComandoSaltarPregunta || comando == ComandoCerrarRonda) &&
							base.Fase == FaseTurnoAbierto && base.Ronda != nil {
							rondaID = base.Ronda.ID
						}
						esperado := esperarCodigo(esAnfitrion, fase, comando)
						antes := base
						tr := base.Aplicar(Comando{Nombre: comando, SesionID: sesionID, RondaID: rondaID})
						if esperado == "" {
							if !tr.Aceptada {
								t.Fatalf("esperaba aceptación, obtuvo rechazo %+v", tr.Error)
							}
							if tr.Estado.Revision != base.Revision+1 {
								t.Errorf("revisión = %d, esperaba %d", tr.Estado.Revision, base.Revision+1)
							}
							if reflect.DeepEqual(tr.Estado, base) {
								t.Error("una transición aceptada debe cambiar el estado")
							}
							if len(tr.Eventos) == 0 {
								t.Error("una transición aceptada debe emitir eventos de dominio")
							}
							return
						}
						if tr.Aceptada {
							t.Fatalf("esperaba rechazo %s y fue aceptado", esperado)
						}
						if tr.Error == nil || tr.Error.Codigo != esperado {
							t.Fatalf("código = %+v, esperaba %s", tr.Error, esperado)
						}
						if tr.Estado.Revision != antes.Revision {
							t.Errorf("un rechazo cambió la revisión: %d -> %d", antes.Revision, tr.Estado.Revision)
						}
						if !reflect.DeepEqual(tr.Estado, antes) {
							t.Error("un rechazo no puede alterar el estado")
						}
						if len(tr.Eventos) != 0 {
							t.Errorf("un rechazo no debe emitir eventos: %+v", tr.Eventos)
						}
					})
				}
			}
		}
	}
}

func TestAnfitrionUnicoRolesYParticipacionIndependientes(t *testing.T) {
	for _, modalidad := range []Modalidad{ModalidadAnfitrionJugador, ModalidadAnfitrionDirector} {
		t.Run(string(modalidad), func(t *testing.T) {
			e := crearSala(t, modalidad, []string{"¿Pregunta válida?"})
			if len(e.Sesiones) != 1 {
				t.Fatalf("sesiones iniciales = %d, esperaba solo la del anfitrión", len(e.Sesiones))
			}
			host := e.Sesiones[0]
			if host.ID != e.AnfitrionSesionID || !host.EsAnfitrion() {
				t.Fatalf("la única sesión inicial debe ser el anfitrión: %+v", host)
			}
			if host.Rol != Rol(modalidad) {
				t.Errorf("rol del anfitrión = %s, esperaba %s", host.Rol, modalidad)
			}

			if modalidad == ModalidadAnfitrionJugador {
				if host.Participacion != ParticipacionJugador || !host.EsJugadorParticipante() {
					t.Errorf("anfitrión jugador debe participar como jugador: %+v", host)
				}
				if host.JugadorID == "" || len(e.Jugadores) != 1 || e.Jugadores[0].ID != host.JugadorID {
					t.Errorf("anfitrión jugador debe tener identidad de jugador estable: %+v", e.Jugadores)
				}
				if e.Jugadores[0].Nombre != "Héctor" || e.Jugadores[0].Avatar != "zorro" {
					t.Errorf("perfil del anfitrión = %+v", e.Jugadores[0])
				}
			} else {
				if host.Participacion != ParticipacionNinguna || host.EsJugadorParticipante() {
					t.Errorf("anfitrión director no debe participar: %+v", host)
				}
				if host.JugadorID != "" || len(e.Jugadores) != 0 {
					t.Errorf("anfitrión director no debe tener identidad de jugador: %+v", e.Jugadores)
				}
			}

			e, jugadorID := altaJugadorOK(t, e, "Carlos", "gato")
			var sesionJugador Sesion
			for _, s := range e.Sesiones {
				if s.ID == e.Sesiones[len(e.Sesiones)-1].ID {
					sesionJugador = s
				}
			}
			if sesionJugador.JugadorID != jugadorID || sesionJugador.Rol != RolJugador {
				t.Errorf("sesión de jugador incorrecta: %+v", sesionJugador)
			}
			if sesionJugador.Participacion != ParticipacionJugador || sesionJugador.EsAnfitrion() {
				t.Errorf("jugador debe participar pero no dirigir: %+v", sesionJugador)
			}

			e, observadorID := altaObservadorOK(t, e)
			observador, ok := e.BuscarSesion(observadorID)
			if !ok {
				t.Fatal("no se encontró el observador")
			}
			if observador.Rol != RolObservador || observador.Participacion != ParticipacionNinguna {
				t.Errorf("observador incorrecto: %+v", observador)
			}
			if observador.EsAnfitrion() || observador.EsJugadorParticipante() || observador.JugadorID != "" {
				t.Errorf("el observador no debe dirigir ni participar: %+v", observador)
			}

			anfitriones := 0
			for _, s := range e.Sesiones {
				if s.EsAnfitrion() {
					anfitriones++
				}
			}
			if anfitriones != 1 {
				t.Errorf("hay %d sesiones anfitrionas, debe haber exactamente una", anfitriones)
			}
		})
	}
}

func TestConfiguracionSalaValida(t *testing.T) {
	casos := []struct {
		nombre      string
		config      Configuracion
		esperaError bool
	}{
		{
			nombre: "jugador con temporizador por defecto ilimitado",
			config: Configuracion{
				Modalidad: ModalidadAnfitrionJugador,
				Anfitrion: &Perfil{Nombre: "Héctor", Avatar: "zorro"},
			},
		},
		{
			nombre: "director sin perfil",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(30),
			},
		},
		{
			nombre: "temporizadores admitidos",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionJugador,
				TemporizadorS: intPtr(15),
				Anfitrion:     &Perfil{Nombre: "Héctor", Avatar: "zorro"},
			},
		},
		{
			nombre: "temporizador 45",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(45),
			},
		},
		{
			nombre: "temporizador 60",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(60),
			},
		},
		{
			nombre: "modalidad inválida",
			config: Configuracion{
				Modalidad: Modalidad("otra"),
				Anfitrion: &Perfil{Nombre: "Héctor", Avatar: "zorro"},
			},
			esperaError: true,
		},
		{
			nombre:      "jugador sin perfil",
			config:      Configuracion{Modalidad: ModalidadAnfitrionJugador},
			esperaError: true,
		},
		{
			nombre: "director con perfil",
			config: Configuracion{
				Modalidad: ModalidadAnfitrionDirector,
				Anfitrion: &Perfil{Nombre: "Héctor", Avatar: "zorro"},
			},
			esperaError: true,
		},
		{
			nombre: "nombre de anfitrión inválido",
			config: Configuracion{
				Modalidad: ModalidadAnfitrionJugador,
				Anfitrion: &Perfil{Nombre: "   ", Avatar: "zorro"},
			},
			esperaError: true,
		},
		{
			nombre: "avatar de anfitrión inválido",
			config: Configuracion{
				Modalidad: ModalidadAnfitrionJugador,
				Anfitrion: &Perfil{Nombre: "Héctor", Avatar: "Zorro"},
			},
			esperaError: true,
		},
		{
			nombre: "temporizador 0",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(0),
			},
			esperaError: true,
		},
		{
			nombre: "temporizador 14",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(14),
			},
			esperaError: true,
		},
		{
			nombre: "temporizador 31",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(31),
			},
			esperaError: true,
		},
		{
			nombre: "temporizador 61",
			config: Configuracion{
				Modalidad:     ModalidadAnfitrionDirector,
				TemporizadorS: intPtr(61),
			},
			esperaError: true,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			e, err := NuevaSala(caso.config)
			if caso.esperaError {
				if err == nil || err.Codigo != CodigoEntradaInvalida {
					t.Fatalf("error = %+v, esperaba %s", err, CodigoEntradaInvalida)
				}
				if !reflect.DeepEqual(e, Estado{}) {
					t.Errorf("una configuración inválida no debe crear sala: %+v", e)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %+v", err)
			}
			if e.Fase != FaseLobby || e.Revision != 1 {
				t.Errorf("estado inicial = fase %s revisión %d, esperaba lobby/1", e.Fase, e.Revision)
			}
		})
	}
}

func TestLimitesJugadores2_3_20_21(t *testing.T) {
	for _, modalidad := range []Modalidad{ModalidadAnfitrionJugador, ModalidadAnfitrionDirector} {
		t.Run(string(modalidad), func(t *testing.T) {
			preguntas := []string{"¿Pregunta uno?", "¿Pregunta dos?"}

			// Con 2 jugadores no se puede iniciar; 2 observadores no cambian el mínimo.
			e := crearSala(t, modalidad, preguntas)
			e = completarJugadores(t, e, 2)
			e, obs1 := altaObservadorOK(t, e)
			e, obs2 := altaObservadorOK(t, e)
			if len(e.Jugadores) != 2 {
				t.Fatalf("jugadores = %d, esperaba 2", len(e.Jugadores))
			}
			antes := e
			tr := e.Aplicar(Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID})
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoMinimoJugadores {
				t.Fatalf("con 2 jugadores esperaba minimo_jugadores, obtuve %+v", tr)
			}
			if !reflect.DeepEqual(tr.Estado, antes) {
				t.Error("el rechazo por mínimo alteró el estado")
			}

			// Con 3 jugadores se puede iniciar y los observadores quedan fuera.
			e = completarJugadores(t, e, 3)
			tr = e.Aplicar(Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID})
			if !tr.Aceptada {
				t.Fatalf("con 3 jugadores debía iniciar: %+v", tr.Error)
			}
			if tr.Estado.Fase != FaseTurnoAbierto || tr.Estado.Ronda == nil {
				t.Fatalf("no se abrió ronda: fase %s", tr.Estado.Fase)
			}
			if len(tr.Estado.Ronda.Votantes) != 3 || len(tr.Estado.Ronda.Candidatos) != 3 {
				t.Errorf("votantes/candidatos = %d/%d, esperaba 3/3",
					len(tr.Estado.Ronda.Votantes), len(tr.Estado.Ronda.Candidatos))
			}
			for _, id := range append(append([]string{}, tr.Estado.Ronda.Votantes...), tr.Estado.Ronda.Candidatos...) {
				if id == obs1 || id == obs2 {
					t.Errorf("un observador (%s) entró en la papeleta", id)
				}
			}

			// 20 jugadores es el máximo y se puede iniciar; el 21 se rechaza.
			e20 := crearSala(t, modalidad, preguntas)
			e20 = completarJugadores(t, e20, MaxJugadores)
			e20, _ = altaObservadorOK(t, e20)
			e20, _ = altaObservadorOK(t, e20)
			if len(e20.Jugadores) != MaxJugadores {
				t.Fatalf("jugadores = %d, esperaba %d", len(e20.Jugadores), MaxJugadores)
			}
			antes = e20
			tr = e20.AltaJugador(SolicitudAltaJugador{Nombre: "Sobrante", Avatar: "gato"})
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoSalaLlena {
				t.Fatalf("el jugador 21 debía rechazarse con sala_llena: %+v", tr)
			}
			if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision {
				t.Error("el rechazo por sala llena alteró el estado")
			}

			tr = e20.Aplicar(Comando{Nombre: ComandoIniciarPartida, SesionID: e20.AnfitrionSesionID})
			if !tr.Aceptada {
				t.Fatalf("con 20 jugadores debía iniciar: %+v", tr.Error)
			}
			if len(tr.Estado.Ronda.Votantes) != MaxJugadores || len(tr.Estado.Ronda.Candidatos) != MaxJugadores {
				t.Errorf("ronda con 20 jugadores tiene %d votantes y %d candidatos",
					len(tr.Estado.Ronda.Votantes), len(tr.Estado.Ronda.Candidatos))
			}
		})
	}
}

func TestAltaNormalizaNombresYValidaAvatar(t *testing.T) {
	casos := []struct {
		nombre       string
		avatar       string
		esperaCodigo CodigoError
		esperado     string
	}{
		{nombre: "Carlos", avatar: "gato", esperado: "Carlos"},
		{nombre: "  María   del   Pilar  ", avatar: "lechuza", esperado: "María del Pilar"},
		{nombre: "123456789012345678901234", avatar: "a", esperado: "123456789012345678901234"},
		{nombre: "A", avatar: "a_b-9", esperado: "A"},
		{nombre: "Ana", avatar: strings.Repeat("a", 32), esperado: "Ana"},
		{nombre: "", avatar: "gato", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "   ", avatar: "gato", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Mal\nNombre", avatar: "gato", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Mal\tNombre", avatar: "gato", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Mal\x00Nombre", avatar: "gato", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "1234567890123456789012345", avatar: "gato", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Carlos", avatar: "", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Carlos", avatar: "Zorro", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Carlos", avatar: "zo rro", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Carlos", avatar: "zorro!", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Carlos", avatar: "ñ", esperaCodigo: CodigoEntradaInvalida},
		{nombre: "Carlos", avatar: strings.Repeat("a", 33), esperaCodigo: CodigoEntradaInvalida},
	}

	for _, caso := range casos {
		nombrePrueba := fmt.Sprintf("%q/%q", caso.nombre, caso.avatar)
		t.Run(nombrePrueba, func(t *testing.T) {
			e := crearSala(t, ModalidadAnfitrionDirector, []string{"¿Pregunta válida?"})
			antes := e
			tr := e.AltaJugador(SolicitudAltaJugador{Nombre: caso.nombre, Avatar: caso.avatar})
			if caso.esperaCodigo != "" {
				if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != caso.esperaCodigo {
					t.Fatalf("resultado = %+v, esperaba código %s", tr, caso.esperaCodigo)
				}
				if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision {
					t.Error("un alta inválida no puede alterar el estado")
				}
				return
			}
			if !tr.Aceptada {
				t.Fatalf("alta válida rechazada: %+v", tr.Error)
			}
			guardado := tr.Estado.Jugadores[len(tr.Estado.Jugadores)-1]
			if guardado.Nombre != caso.esperado {
				t.Errorf("nombre normalizado = %q, esperaba %q", guardado.Nombre, caso.esperado)
			}
			if guardado.Avatar != caso.avatar || guardado.Aciertos != 0 || !guardado.Conectado {
				t.Errorf("jugador guardado incorrecto: %+v", guardado)
			}
		})
	}

	t.Run("duplicados normalizados e insensibles a mayúsculas", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, []string{"¿Pregunta válida?"})
		e, _ = altaJugadorOK(t, e, "  Ana   López ", "gato")
		duplicados := []string{"ana lópez", "  ANA   LÓPEZ  ", "Ana López", "héctor", "  HÉCTOR "}
		for _, nombre := range duplicados {
			antes := e
			tr := e.AltaJugador(SolicitudAltaJugador{Nombre: nombre, Avatar: "gato"})
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoNombreDuplicado {
				t.Errorf("nombre %q: resultado = %+v, esperaba nombre_duplicado", nombre, tr)
			}
			if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision {
				t.Errorf("el rechazo de %q alteró el estado", nombre)
			}
		}
	})
}

func TestDosObservadoresExcluidosDeCupoPapeletaYFinal(t *testing.T) {
	for _, modalidad := range []Modalidad{ModalidadAnfitrionJugador, ModalidadAnfitrionDirector} {
		t.Run(string(modalidad), func(t *testing.T) {
			e := crearSala(t, modalidad, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
			e = completarJugadores(t, e, MinJugadores)
			var observadores []string
			for i := 0; i < 2; i++ {
				var id string
				e, id = altaObservadorOK(t, e)
				observadores = append(observadores, id)
			}
			if observadores[0] == observadores[1] {
				t.Fatalf("los dos observadores comparten ID: %s", observadores[0])
			}
			if len(e.Jugadores) != MinJugadores {
				t.Fatalf("los observadores ocuparon plaza: jugadores = %d", len(e.Jugadores))
			}
			for _, id := range observadores {
				s, ok := e.BuscarSesion(id)
				if !ok || s.JugadorID != "" || s.Participacion != ParticipacionNinguna {
					t.Errorf("observador %s incorrecto: %+v", id, s)
				}
			}

			e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
			if len(e.Ronda.Votantes) != MinJugadores || len(e.Ronda.Candidatos) != MinJugadores {
				t.Fatalf("ronda con observadores = %d votantes / %d candidatos",
					len(e.Ronda.Votantes), len(e.Ronda.Candidatos))
			}
			for _, id := range observadores {
				if e.Ronda.IncluyeVotante(id) || e.Ronda.IncluyeCandidato(id) {
					t.Errorf("observador %s incluido en ronda", id)
				}
			}

			// Un tercer observador entra durante la ronda sin alterar la ronda congelada.
			e, tercero := altaObservadorOK(t, e)
			if e.Ronda.IncluyeVotante(tercero) || e.Ronda.IncluyeCandidato(tercero) {
				t.Errorf("observador tardío %s incluido en ronda", tercero)
			}
			e = aplicarOK(t, e, ComandoCerrarRonda, e.AnfitrionSesionID, e.Ronda.ID).Estado
			if e.Resultado == nil || len(e.Resultado.Podio) != 0 {
				t.Fatalf("cierre sin votos debe dejar podio vacío: %+v", e.Resultado)
			}
			e = aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "").Estado
			if len(e.Clasificacion) != MinJugadores {
				t.Fatalf("clasificación = %d, esperaba %d jugadores", len(e.Clasificacion), MinJugadores)
			}
			for _, entrada := range e.Clasificacion {
				for _, obs := range observadores {
					if entrada.JugadorID == obs {
						t.Errorf("observador %s entró en la clasificación final", obs)
					}
				}
			}
		})
	}
}

func TestAltaObservadorEnFasesActivasYRechazoFinal(t *testing.T) {
	fases := []Fase{FaseLobby, FaseTurnoAbierto, FaseResultado, FaseEsperaPregunta, FaseFinalizado}
	for _, modalidad := range []Modalidad{ModalidadAnfitrionJugador, ModalidadAnfitrionDirector} {
		for _, fase := range fases {
			t.Run(fmt.Sprintf("%s/%s", modalidad, fase), func(t *testing.T) {
				e := prepararFase(t, modalidad, fase)
				antesSesiones := len(e.Sesiones)
				antesRevision := e.Revision
				tr := e.AltaObservador()
				if fase == FaseFinalizado {
					if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
						t.Fatalf("en finalizado esperaba partida_finalizada: %+v", tr)
					}
					if !reflect.DeepEqual(tr.Estado, e) {
						t.Error("el rechazo de observador alteró el estado final")
					}
					return
				}
				if !tr.Aceptada {
					t.Fatalf("observador rechazado en %s: %+v", fase, tr.Error)
				}
				if len(tr.Estado.Sesiones) != antesSesiones+1 {
					t.Errorf("sesiones = %d, esperaba %d", len(tr.Estado.Sesiones), antesSesiones+1)
				}
				if tr.Estado.Revision != antesRevision+1 {
					t.Errorf("revisión = %d, esperaba %d", tr.Estado.Revision, antesRevision+1)
				}
				nueva := tr.Estado.Sesiones[len(tr.Estado.Sesiones)-1]
				if nueva.Rol != RolObservador || nueva.Participacion != ParticipacionNinguna || nueva.JugadorID != "" {
					t.Errorf("sesión observadora incorrecta: %+v", nueva)
				}
			})
		}
	}
}

func TestAltaTardiaCongelaRondaYEsperaSiguiente(t *testing.T) {
	preguntas := []string{"¿Pregunta uno?", "¿Pregunta dos?", "¿Pregunta tres?"}
	e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
	e = completarJugadores(t, e, MinJugadores)
	e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
	rondaUnoID := e.Ronda.ID
	congelados := append([]string(nil), e.Ronda.Candidatos...)

	e, tardioID := altaJugadorOK(t, e, "Tarde", "oso")
	tardio, ok := e.BuscarJugador(tardioID)
	if !ok {
		t.Fatal("no se encontró al jugador tardío")
	}
	if tardio.Aciertos != 0 || !tardio.Conectado {
		t.Errorf("alta tardía debe empezar a cero y conectada: %+v", tardio)
	}
	if e.Ronda == nil || e.Ronda.ID != rondaUnoID {
		t.Fatalf("la ronda activa cambió con el alta tardía: %+v", e.Ronda)
	}
	if e.Ronda.IncluyeVotante(tardioID) || e.Ronda.IncluyeCandidato(tardioID) {
		t.Errorf("el alta tardía entró en la ronda congelada %s", rondaUnoID)
	}
	if !reflect.DeepEqual(e.Ronda.Candidatos, congelados) {
		t.Errorf("candidatos congelados cambiaron: %v -> %v", congelados, e.Ronda.Candidatos)
	}

	// En la siguiente ronda ya es elegible: congela los conectados actuales.
	e = aplicarOK(t, e, ComandoSaltarPregunta, e.AnfitrionSesionID, rondaUnoID).Estado
	if e.Fase != FaseTurnoAbierto || e.Ronda.ID == rondaUnoID {
		t.Fatalf("no se abrió una ronda nueva tras saltar: %+v", e.Ronda)
	}
	if !e.Ronda.IncluyeVotante(tardioID) || !e.Ronda.IncluyeCandidato(tardioID) {
		t.Error("el alta tardía debía ser elegible en la ronda siguiente")
	}
	if len(e.Ronda.Candidatos) != MinJugadores+1 || len(e.Ronda.Votantes) != MinJugadores+1 {
		t.Errorf("ronda siguiente = %d votantes / %d candidatos, esperaba %d",
			len(e.Ronda.Votantes), len(e.Ronda.Candidatos), MinJugadores+1)
	}

	// Alta tardía durante resultado: tampoco puntúa retroactivamente y entra en la próxima ronda.
	e = aplicarOK(t, e, ComandoCerrarRonda, e.AnfitrionSesionID, e.Ronda.ID).Estado
	if e.Fase != FaseResultado {
		t.Fatalf("fase = %s, esperaba resultado", e.Fase)
	}
	e, tardioResultadoID := altaJugadorOK(t, e, "Muy Tarde", "lechuza")
	tardioResultado, _ := e.BuscarJugador(tardioResultadoID)
	if tardioResultado.Aciertos != 0 {
		t.Errorf("alta tardía en resultado debe empezar a cero: %+v", tardioResultado)
	}
	e = aplicarOK(t, e, ComandoSiguiente, e.AnfitrionSesionID, "").Estado
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil {
		t.Fatalf("siguiente debía abrir ronda: fase %s", e.Fase)
	}
	if !e.Ronda.IncluyeVotante(tardioResultadoID) || !e.Ronda.IncluyeCandidato(tardioResultadoID) {
		t.Errorf("el alta tardía de resultado %s no es elegible en la ronda siguiente", tardioResultadoID)
	}

	e = aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "").Estado
	if e.Fase != FaseFinalizado {
		t.Fatalf("fase = %s, esperaba finalizado", e.Fase)
	}
	if len(e.Clasificacion) != MinJugadores+2 {
		t.Fatalf("clasificación = %d, esperaba %d", len(e.Clasificacion), MinJugadores+2)
	}
	vistos := map[string]bool{}
	for _, entrada := range e.Clasificacion {
		vistos[entrada.JugadorID] = true
		if entrada.Aciertos != 0 {
			t.Errorf("ninguna alta tardía debe tener puntos retroactivos: %+v", entrada)
		}
	}
	if !vistos[tardioID] || !vistos[tardioResultadoID] {
		t.Errorf("faltan altas tardías en la clasificación final: %v", e.Clasificacion)
	}
}

func TestBajaEntreRondasMinimoEsperarOFinalizar(t *testing.T) {
	preguntas := []string{"¿Pregunta uno?", "¿Pregunta dos?"}

	t.Run("baja durante ronda respeta congelados", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		invitado := sesionPorRol(t, e, RolJugador)
		tr := e.DesconectarSesion(invitado.ID)
		if !tr.Aceptada {
			t.Fatalf("baja rechazada: %+v", tr.Error)
		}
		e = tr.Estado
		jugador, ok := e.BuscarJugador(invitado.JugadorID)
		if !ok || jugador.Conectado {
			t.Errorf("el jugador desconectado debe conservar identidad y quedar no conectado: %+v", jugador)
		}
		if !e.Ronda.IncluyeVotante(jugador.ID) || !e.Ronda.IncluyeCandidato(jugador.ID) {
			t.Error("una baja no puede alterar la lista congelada de la ronda abierta")
		}
		if e.CantidadJugadoresActivos() != MinJugadores-1 {
			t.Errorf("activos = %d, esperaba %d", e.CantidadJugadoresActivos(), MinJugadores-1)
		}
	})

	t.Run("esperar y finalizar con menos de tres", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		invitado := sesionPorRol(t, e, RolJugador)
		e = e.DesconectarSesion(invitado.ID).Estado

		tr := e.Aplicar(Comando{
			Nombre:   ComandoSaltarPregunta,
			SesionID: e.AnfitrionSesionID,
			RondaID:  e.Ronda.ID,
		})
		if !tr.Aceptada {
			t.Fatalf("saltar con 2 activos debía pasar a espera: %+v", tr.Error)
		}
		e = tr.Estado
		if e.Fase != FaseEsperaPregunta || e.Ronda != nil || e.Resultado != nil {
			t.Fatalf("estado tras saltar bajo mínimo = fase %s ronda %v resultado %v", e.Fase, e.Ronda, e.Resultado)
		}
		if preguntasPendientes(e) != 1 {
			t.Errorf("la pregunta pendiente debe conservarse en espera: %d", preguntasPendientes(e))
		}

		antes := e
		tr = e.Aplicar(Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
		if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoMinimoJugadores {
			t.Fatalf("siguiente bajo mínimo debía devolver minimo_jugadores: %+v", tr)
		}
		if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision {
			t.Error("el rechazo por mínimo no puede alterar el estado de espera")
		}

		e = aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "").Estado
		if e.Fase != FaseFinalizado || len(e.Clasificacion) != MinJugadores {
			t.Fatalf("finalizar en espera = fase %s clasificación %d", e.Fase, len(e.Clasificacion))
		}
		encontrado := false
		for _, entrada := range e.Clasificacion {
			if entrada.JugadorID == invitado.JugadorID {
				encontrado = true
			}
		}
		if !encontrado {
			t.Error("el jugador dado de baja debe figurar en la clasificación final")
		}
	})

	t.Run("esperar a que entre un jugador y continuar", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		invitado := sesionPorRol(t, e, RolJugador)
		e = e.DesconectarSesion(invitado.ID).Estado
		e = aplicarOK(t, e, ComandoSaltarPregunta, e.AnfitrionSesionID, e.Ronda.ID).Estado
		if e.Fase != FaseEsperaPregunta {
			t.Fatalf("fase = %s, esperaba espera_pregunta", e.Fase)
		}

		e, nuevoID := altaJugadorOK(t, e, "Nueva", "tortuga")
		tr := e.Aplicar(Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
		if !tr.Aceptada {
			t.Fatalf("con 3 activos debía abrir ronda: %+v", tr.Error)
		}
		e = tr.Estado
		if e.Fase != FaseTurnoAbierto || e.Ronda == nil {
			t.Fatalf("fase = %s, esperaba turno abierto", e.Fase)
		}
		if e.Ronda.IncluyeVotante(invitado.JugadorID) || e.Ronda.IncluyeCandidato(invitado.JugadorID) {
			t.Error("el jugador desconectado no debe entrar en la nueva ronda")
		}
		if !e.Ronda.IncluyeVotante(nuevoID) || !e.Ronda.IncluyeCandidato(nuevoID) {
			t.Error("el jugador nuevo debe entrar en la nueva ronda")
		}
		if len(e.Ronda.Candidatos) != MinJugadores || len(e.Ronda.Votantes) != MinJugadores {
			t.Errorf("nueva ronda = %d votantes / %d candidatos, esperaba %d",
				len(e.Ronda.Votantes), len(e.Ronda.Candidatos), MinJugadores)
		}
	})

	t.Run("resultado con menos de tres puede esperar o finalizar", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		e = aplicarOK(t, e, ComandoCerrarRonda, e.AnfitrionSesionID, e.Ronda.ID).Estado
		invitado := sesionPorRol(t, e, RolJugador)
		e = e.DesconectarSesion(invitado.ID).Estado

		antes := e
		tr := e.Aplicar(Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
		if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoMinimoJugadores {
			t.Fatalf("siguiente en resultado con 2 activos debía ser minimo_jugadores: %+v", tr)
		}
		if !reflect.DeepEqual(tr.Estado, antes) {
			t.Error("el rechazo en resultado alteró el estado")
		}

		// Se puede esperar hasta que entre alguien y continuar.
		e, _ = altaJugadorOK(t, e, "Refuerzo", "gato")
		tr = e.Aplicar(Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID})
		if !tr.Aceptada {
			t.Fatalf("con 3 activos debía avanzar: %+v", tr.Error)
		}
		if tr.Estado.Fase != FaseTurnoAbierto || tr.Estado.Resultado != nil {
			t.Errorf("avance desde resultado incorrecto: fase %s resultado %v", tr.Estado.Fase, tr.Estado.Resultado)
		}

		// Alternativamente, se puede finalizar sin abrir otra ronda.
		otra := antes
		tr = otra.Aplicar(Comando{Nombre: ComandoFinalizar, SesionID: otra.AnfitrionSesionID})
		if !tr.Aceptada || tr.Estado.Fase != FaseFinalizado {
			t.Fatalf("finalizar en resultado con 2 activos debía aceptarse: %+v", tr.Error)
		}
		if len(tr.Estado.Clasificacion) != MinJugadores {
			t.Errorf("clasificación = %d, esperaba %d", len(tr.Estado.Clasificacion), MinJugadores)
		}
	})
}

func TestTransicionesAnfitrionRevisionEIDs(t *testing.T) {
	preguntas := []string{"¿Pregunta uno?", "¿Pregunta dos?", "¿Pregunta tres?"}
	e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
	sesionHost := e.AnfitrionSesionID
	jugadorHost := e.Sesiones[0].JugadorID
	e = completarJugadores(t, e, MinJugadores)
	idsAntes := make([]string, len(e.Jugadores))
	for i, j := range e.Jugadores {
		idsAntes[i] = j.ID
	}

	comprobarRevision := func(t *testing.T, tr Transicion, anterior int) {
		t.Helper()
		if !tr.Aceptada {
			t.Fatalf("transición rechazada: %+v", tr.Error)
		}
		if tr.Estado.Revision != anterior+1 {
			t.Errorf("revisión = %d, esperaba %d", tr.Estado.Revision, anterior+1)
		}
		if len(tr.Eventos) == 0 {
			t.Error("la transición aceptada no emitió eventos")
		}
		for _, ev := range tr.Eventos {
			if ev.Revision != tr.Estado.Revision {
				t.Errorf("evento %s con revisión %d, esperaba %d", ev.Tipo, ev.Revision, tr.Estado.Revision)
			}
		}
	}

	// Iniciar: abre ronda 1 con congelados actuales.
	anterior := e.Revision
	tr := aplicarOK(t, e, ComandoIniciarPartida, sesionHost, "")
	comprobarRevision(t, tr, anterior)
	e = tr.Estado
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.Numero != 1 || e.Ronda.ID != "r-1" {
		t.Fatalf("ronda inicial incorrecta: %+v fase %s", e.Ronda, e.Fase)
	}
	if e.Ronda.Pregunta != preguntas[0] || len(e.Ronda.Votantes) != MinJugadores || len(e.Ronda.Candidatos) != MinJugadores {
		t.Errorf("ronda inicial mal formada: %+v", e.Ronda)
	}
	if len(tr.Eventos) != 2 || tr.Eventos[0].Tipo != EventoPartidaIniciada || tr.Eventos[1].Tipo != EventoRondaAbierta {
		t.Errorf("eventos de inicio inesperados: %+v", tr.Eventos)
	}
	ronda1 := e.Ronda.ID

	// Saltar: descarta la ronda 1 y abre la 2 en la misma transición.
	anterior = e.Revision
	tr = aplicarOK(t, e, ComandoSaltarPregunta, sesionHost, ronda1)
	comprobarRevision(t, tr, anterior)
	e = tr.Estado
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.Numero != 2 || e.Ronda.ID == ronda1 || e.Ronda.ID != "r-2" {
		t.Fatalf("ronda tras saltar incorrecta: %+v fase %s", e.Ronda, e.Fase)
	}
	if e.Ronda.Pregunta != preguntas[1] {
		t.Errorf("pregunta de ronda 2 = %q, esperaba %q", e.Ronda.Pregunta, preguntas[1])
	}
	if len(tr.Eventos) != 2 || tr.Eventos[0].Tipo != EventoRondaSaltada || tr.Eventos[0].RondaID != ronda1 ||
		tr.Eventos[1].Tipo != EventoRondaAbierta || tr.Eventos[1].RondaID != e.Ronda.ID {
		t.Errorf("eventos de salto inesperados: %+v", tr.Eventos)
	}
	ronda2 := e.Ronda.ID

	// Cerrar ronda ilimitada pasa a resultado sin podio (aún sin votos).
	anterior = e.Revision
	tr = aplicarOK(t, e, ComandoCerrarRonda, sesionHost, ronda2)
	comprobarRevision(t, tr, anterior)
	e = tr.Estado
	if e.Fase != FaseResultado || e.Ronda != nil || e.Resultado == nil {
		t.Fatalf("estado tras cerrar incorrecto: fase %s ronda %v resultado %v", e.Fase, e.Ronda, e.Resultado)
	}
	if e.Resultado.Pregunta != preguntas[1] || e.Resultado.Podio == nil || len(e.Resultado.Podio) != 0 {
		t.Errorf("resultado vacío incorrecto: %+v", e.Resultado)
	}

	// Siguiente abre la ronda 3 consumiendo la última pregunta.
	anterior = e.Revision
	tr = aplicarOK(t, e, ComandoSiguiente, sesionHost, "")
	comprobarRevision(t, tr, anterior)
	e = tr.Estado
	if e.Fase != FaseTurnoAbierto || e.Ronda == nil || e.Ronda.Numero != 3 || e.Ronda.ID != "r-3" ||
		e.Ronda.ID == ronda1 || e.Ronda.ID == ronda2 || e.Ronda.Pregunta != preguntas[2] || e.Resultado != nil {
		t.Fatalf("ronda 3 incorrecta: %+v fase %s resultado %v", e.Ronda, e.Fase, e.Resultado)
	}

	// Cerrar la última y avanzar sin cola pasa a espera de pregunta.
	e = aplicarOK(t, e, ComandoCerrarRonda, sesionHost, e.Ronda.ID).Estado
	anterior = e.Revision
	tr = aplicarOK(t, e, ComandoSiguiente, sesionHost, "")
	comprobarRevision(t, tr, anterior)
	e = tr.Estado
	if e.Fase != FaseEsperaPregunta || e.Ronda != nil || e.Resultado != nil || preguntasPendientes(e) != 0 {
		t.Fatalf("espera de pregunta incorrecta: fase %s ronda %v resultado %v cola %d",
			e.Fase, e.Ronda, e.Resultado, preguntasPendientes(e))
	}

	// Finalizar desde espera deja la clasificación con todos los jugadores.
	anterior = e.Revision
	tr = aplicarOK(t, e, ComandoFinalizar, sesionHost, "")
	comprobarRevision(t, tr, anterior)
	e = tr.Estado
	if e.Fase != FaseFinalizado || len(e.Clasificacion) != MinJugadores {
		t.Fatalf("final incorrecto: fase %s clasificación %d", e.Fase, len(e.Clasificacion))
	}
	for i, j := range e.Jugadores {
		if j.ID != idsAntes[i] {
			t.Errorf("ID de jugador cambió: %s -> %s", idsAntes[i], j.ID)
		}
	}
	if _, ok := e.BuscarJugador(jugadorHost); !ok {
		t.Error("el ID del anfitrión jugador no es estable")
	}
}

func TestFinalizarDescartaRondaAbiertaYColaYConservaPuntosCerrados(t *testing.T) {
	preguntas := []string{"¿Pregunta uno?", "¿Pregunta dos?"}

	t.Run("finalizar desde turno abierto descarta ronda y cola", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		rondaID := e.Ronda.ID
		antes := e.Revision

		tr := aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "")
		if tr.Estado.Revision != antes+1 {
			t.Errorf("revisión = %d, esperaba %d", tr.Estado.Revision, antes+1)
		}
		e = tr.Estado
		if e.Fase != FaseFinalizado || e.Ronda != nil || e.Resultado != nil || preguntasPendientes(e) != 0 {
			t.Fatalf("final desde turno incorrecto: fase %s ronda %v resultado %v cola %d",
				e.Fase, e.Ronda, e.Resultado, preguntasPendientes(e))
		}
		if len(e.Clasificacion) != MinJugadores {
			t.Errorf("clasificación = %d, esperaba %d", len(e.Clasificacion), MinJugadores)
		}
		for _, entrada := range e.Clasificacion {
			if entrada.Aciertos != 0 {
				t.Errorf("la ronda descartada no debe repartir puntos: %+v", entrada)
			}
		}
		if len(tr.Eventos) != 1 || tr.Eventos[0].RondaID != "" {
			t.Errorf("el evento de final no debe conservar la ronda descartada %s: %+v", rondaID, tr.Eventos)
		}
	})

	t.Run("finalizar desde resultado conserva puntos cerrados", func(t *testing.T) {
		e := crearSala(t, ModalidadAnfitrionJugador, preguntas)
		e = completarJugadores(t, e, MinJugadores)
		e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
		e = aplicarOK(t, e, ComandoCerrarRonda, e.AnfitrionSesionID, e.Ronda.ID).Estado
		e.Jugadores[0].Aciertos = 2
		e.Jugadores[1].Aciertos = 1
		e.Jugadores[2].Aciertos = 1

		tr := aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "")
		if tr.Estado.Fase != FaseFinalizado || tr.Estado.Resultado != nil || tr.Estado.Ronda != nil {
			t.Fatalf("final desde resultado incorrecto: fase %s resultado %v ronda %v",
				tr.Estado.Fase, tr.Estado.Resultado, tr.Estado.Ronda)
		}
		if preguntasPendientes(tr.Estado) != 0 {
			t.Error("finalizar debe descartar la cola pendiente")
		}
		posiciones := make([]int, len(tr.Estado.Clasificacion))
		aciertos := make([]int, len(tr.Estado.Clasificacion))
		for i, entrada := range tr.Estado.Clasificacion {
			posiciones[i] = entrada.Posicion
			aciertos[i] = entrada.Aciertos
		}
		if !reflect.DeepEqual(aciertos, []int{2, 1, 1}) {
			t.Errorf("aciertos finales = %v, esperaba [2 1 1]", aciertos)
		}
		if !reflect.DeepEqual(posiciones, []int{1, 2, 2}) {
			t.Errorf("posiciones = %v, esperaba [1 2 2]", posiciones)
		}
	})
}

func TestClasificacionFinalOrdenEmpatesYExclusiones(t *testing.T) {
	e := crearSala(t, ModalidadAnfitrionDirector, []string{"¿Pregunta única?"})
	e = completarJugadores(t, e, 5)
	e, observadorID := altaObservadorOK(t, e)
	e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
	e.Jugadores[0].Aciertos = 1
	e.Jugadores[1].Aciertos = 1
	e.Jugadores[2].Aciertos = 1
	e.Jugadores[3].Aciertos = 0
	e.Jugadores[4].Aciertos = 0
	// Una baja conserva su lugar y sus aciertos en la clasificación final.
	sesionCuarta := e.Jugadores[3].SesionID
	e = e.DesconectarSesion(sesionCuarta).Estado

	tr := aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "")
	e = tr.Estado
	if len(e.Clasificacion) != 5 {
		t.Fatalf("clasificación = %d, esperaba 5 jugadores", len(e.Clasificacion))
	}
	esperadas := []struct {
		posicion int
		aciertos int
		nombre   string
	}{
		{1, 1, "Invitado 01"},
		{1, 1, "Invitado 02"},
		{1, 1, "Invitado 03"},
		{4, 0, "Invitado 04"},
		{4, 0, "Invitado 05"},
	}
	for i, esperada := range esperadas {
		got := e.Clasificacion[i]
		if got.Posicion != esperada.posicion || got.Aciertos != esperada.aciertos || got.Nombre != esperada.nombre {
			t.Errorf("clasificación[%d] = %+v, esperaba %+v", i, got, esperada)
		}
		if got.JugadorID == "" || got.Avatar == "" {
			t.Errorf("clasificación[%d] sin identidad/avatar: %+v", i, got)
		}
		if got.JugadorID == observadorID || got.JugadorID == e.AnfitrionSesionID {
			t.Errorf("observador o director apareció en la clasificación: %+v", got)
		}
	}
}

func TestFinalEsTerminal(t *testing.T) {
	e := prepararFase(t, ModalidadAnfitrionJugador, FaseFinalizado)
	sesionHost := e.AnfitrionSesionID
	antes := e
	comandos := []NombreComando{
		ComandoIniciarPartida,
		ComandoSaltarPregunta,
		ComandoCerrarRonda,
		ComandoSiguiente,
		ComandoFinalizar,
	}
	for _, nombre := range comandos {
		t.Run(string(nombre), func(t *testing.T) {
			tr := e.Aplicar(Comando{Nombre: nombre, SesionID: sesionHost, RondaID: "r-1"})
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
				t.Fatalf("comando %s tras finalizar = %+v, esperaba partida_finalizada", nombre, tr)
			}
			if !reflect.DeepEqual(tr.Estado, antes) || tr.Estado.Revision != antes.Revision {
				t.Error("un comando tras finalizar alteró el estado terminal")
			}
		})
	}

	tr := e.AltaJugador(SolicitudAltaJugador{Nombre: "Tardío", Avatar: "gato"})
	if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
		t.Errorf("alta de jugador en final = %+v", tr)
	}
	if !reflect.DeepEqual(tr.Estado, antes) {
		t.Error("un alta en final alteró el estado")
	}
	tr = e.AltaObservador()
	if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
		t.Errorf("alta de observador en final = %+v", tr)
	}
	if !reflect.DeepEqual(tr.Estado, antes) {
		t.Error("un observador en final alteró el estado")
	}
	sesionJugador := sesionPorRol(t, e, RolJugador)
	tr = e.DesconectarSesion(sesionJugador.ID)
	if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != CodigoPartidaFinalizada {
		t.Errorf("desconexión en final = %+v", tr)
	}
	if !reflect.DeepEqual(tr.Estado, antes) {
		t.Error("una desconexión en final alteró el estado")
	}
}

func TestComandosInvalidosNoAlteranEstado(t *testing.T) {
	casos := []struct {
		nombre   string
		preparar func(t *testing.T) Estado
		comando  func(Estado) Comando
		esperado CodigoError
	}{
		{
			nombre: "comando desconocido",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseLobby)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: NombreComando("desconocido"), SesionID: e.AnfitrionSesionID}
			},
			esperado: CodigoFormatoInvalido,
		},
		{
			nombre: "sesión inexistente",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseLobby)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoIniciarPartida, SesionID: "s-inexistente"}
			},
			esperado: CodigoPermisoDenegado,
		},
		{
			nombre: "iniciar con ronda_id no nulo",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseLobby)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID, RondaID: "r-1"}
			},
			esperado: CodigoRondaInvalida,
		},
		{
			nombre: "iniciar sin preguntas",
			preparar: func(t *testing.T) Estado {
				e := crearSala(t, ModalidadAnfitrionJugador, nil)
				return completarJugadores(t, e, MinJugadores)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoIniciarPartida, SesionID: e.AnfitrionSesionID}
			},
			esperado: CodigoSinPreguntaPendiente,
		},
		{
			nombre: "saltar sin ronda_id",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseTurnoAbierto)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoSaltarPregunta, SesionID: e.AnfitrionSesionID}
			},
			esperado: CodigoRondaInvalida,
		},
		{
			nombre: "saltar con ronda_id vieja",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseTurnoAbierto)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoSaltarPregunta, SesionID: e.AnfitrionSesionID, RondaID: "r-99"}
			},
			esperado: CodigoRondaInvalida,
		},
		{
			nombre: "cerrar ronda temporizada",
			preparar: func(t *testing.T) Estado {
				cfg := Configuracion{
					PIN:           "K7M2QX",
					Modalidad:     ModalidadAnfitrionJugador,
					TemporizadorS: intPtr(30),
					Anfitrion:     &Perfil{Nombre: "Héctor", Avatar: "zorro"},
					Preguntas:     []string{"¿Pregunta válida?"},
				}
				e, err := NuevaSala(cfg)
				if err != nil {
					t.Fatalf("NuevaSala: %v", err)
				}
				e = completarJugadores(t, e, MinJugadores)
				return aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoCerrarRonda, SesionID: e.AnfitrionSesionID, RondaID: e.Ronda.ID}
			},
			esperado: CodigoFaseInvalida,
		},
		{
			nombre: "cerrar con ronda_id vieja",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseTurnoAbierto)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoCerrarRonda, SesionID: e.AnfitrionSesionID, RondaID: "r-99"}
			},
			esperado: CodigoRondaInvalida,
		},
		{
			nombre: "siguiente con ronda_id no nulo",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseResultado)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID, RondaID: "r-1"}
			},
			esperado: CodigoRondaInvalida,
		},
		{
			nombre: "finalizar con ronda_id no nulo",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseResultado)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoFinalizar, SesionID: e.AnfitrionSesionID, RondaID: "r-1"}
			},
			esperado: CodigoRondaInvalida,
		},
		{
			nombre: "siguiente en espera sin preguntas",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseEsperaPregunta)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoSiguiente, SesionID: e.AnfitrionSesionID}
			},
			esperado: CodigoSinPreguntaPendiente,
		},
		{
			nombre: "finalizar en lobby",
			preparar: func(t *testing.T) Estado {
				return prepararFase(t, ModalidadAnfitrionJugador, FaseLobby)
			},
			comando: func(e Estado) Comando {
				return Comando{Nombre: ComandoFinalizar, SesionID: e.AnfitrionSesionID}
			},
			esperado: CodigoFaseInvalida,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			e := caso.preparar(t)
			antes := e
			tr := e.Aplicar(caso.comando(e))
			if tr.Aceptada || tr.Error == nil || tr.Error.Codigo != caso.esperado {
				t.Fatalf("resultado = %+v, esperaba %s", tr, caso.esperado)
			}
			if tr.Estado.Revision != antes.Revision {
				t.Errorf("la revisión cambió de %d a %d", antes.Revision, tr.Estado.Revision)
			}
			if !reflect.DeepEqual(tr.Estado, antes) {
				t.Error("un comando inválido alteró el estado")
			}
			if len(tr.Eventos) != 0 {
				t.Errorf("un comando inválido emitió eventos: %+v", tr.Eventos)
			}
			if tr.Error.Reintentable != erroresReintentables[caso.esperado] {
				t.Errorf("reintentable = %v, esperaba %v", tr.Error.Reintentable, erroresReintentables[caso.esperado])
			}
		})
	}
}

func TestEstadosPreviosNoSeModifican(t *testing.T) {
	e0 := crearSala(t, ModalidadAnfitrionJugador, []string{"¿Pregunta única?"})
	e1, _ := altaJugadorOK(t, e0, "Carlos", "gato")
	if len(e0.Jugadores) != 1 || e0.Revision != 1 || len(e0.Sesiones) != 1 {
		t.Errorf("el alta modificó el estado previo: %+v", e0)
	}
	e2, _ := altaJugadorOK(t, e1, "María", "lechuza")
	e3 := aplicarOK(t, e2, ComandoIniciarPartida, e2.AnfitrionSesionID, "").Estado
	if len(e1.Jugadores) != 2 || e1.Fase != FaseLobby {
		t.Errorf("el alta posterior modificó el estado previo: %+v", e1)
	}
	if e2.Fase != FaseLobby || e2.Ronda != nil || e3.Fase != FaseTurnoAbierto {
		t.Errorf("los estados previos comparten ronda o fase: e2=%+v e3=%+v", e2, e3)
	}
	if len(e3.Jugadores) != 3 {
		t.Errorf("jugadores inesperados: %d", len(e3.Jugadores))
	}
	tr := e3.DesconectarSesion(e3.Jugadores[1].SesionID)
	if !tr.Aceptada {
		t.Fatalf("baja rechazada: %+v", tr.Error)
	}
	if !e3.Jugadores[1].Conectado {
		t.Error("la baja modificó el estado anterior")
	}
}

func TestReconectarSesionConservaIdentidadYRevision(t *testing.T) {
	e := crearSala(t, ModalidadAnfitrionJugador, []string{"¿Pregunta uno?", "¿Pregunta dos?"})
	e = completarJugadores(t, e, MinJugadores)
	invitado := sesionPorRol(t, e, RolJugador)
	antes := e
	baja := e.DesconectarSesion(invitado.ID)
	if !baja.Aceptada || baja.Estado.Revision != antes.Revision+1 {
		t.Fatalf("baja inesperada: %+v", baja)
	}
	e = baja.Estado
	if e.CantidadJugadoresActivos() != MinJugadores-1 {
		t.Fatalf("activos tras baja = %d", e.CantidadJugadoresActivos())
	}

	sinCambio := e.ReconectarSesion(e.AnfitrionSesionID)
	if !sinCambio.Ignorada || sinCambio.Aceptada || sinCambio.Estado.Revision != e.Revision {
		t.Fatalf("reconectar una sesión ya activa no debe cambiar estado: %+v", sinCambio)
	}

	re := e.ReconectarSesion(invitado.ID)
	if !re.Aceptada || re.Estado.Revision != e.Revision+1 || len(re.Eventos) != 1 || re.Eventos[0].Tipo != EventoSesionReconectada {
		t.Fatalf("reconexión inesperada: %+v", re)
	}
	e = re.Estado
	if e.CantidadJugadoresActivos() != MinJugadores {
		t.Fatalf("activos tras reconectar = %d", e.CantidadJugadoresActivos())
	}
	if len(e.Jugadores) != MinJugadores {
		t.Fatalf("la reconexión duplicó jugadores: %d", len(e.Jugadores))
	}
	jugador, ok := e.BuscarJugador(invitado.JugadorID)
	if !ok || !jugador.Conectado || jugador.Nombre != "Invitado 02" {
		t.Fatalf("el jugador reconectado debe conservar identidad y quedar activo: %+v", jugador)
	}

	e = aplicarOK(t, e, ComandoIniciarPartida, e.AnfitrionSesionID, "").Estado
	e = aplicarOK(t, e, ComandoFinalizar, e.AnfitrionSesionID, "").Estado
	final := e.ReconectarSesion(invitado.ID)
	if !final.Ignorada || final.Estado.Revision != e.Revision {
		t.Fatalf("en finalizado la reconexión no debe alterar la revisión: %+v", final)
	}
}
