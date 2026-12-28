package transporte

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

func TestCrearSalaHostJugadorYDirector(t *testing.T) {
	t.Run("jugador con perfil normalizado", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		resp, snap := crearSalaPrueba(t, e,
			`{"modalidad":"anfitrion_jugador","perfil":{"nombre":"  Héctor  ","avatar":"zorro"}}`)

		verificarCredencialPrueba(t, resp.Credencial, snap.Sala.Pin)
		if !patronPINPrueba.MatchString(snap.Sala.Pin) {
			t.Fatalf("PIN inválido: %q", snap.Sala.Pin)
		}
		if snap.Sala.URLPublica != "/j/"+snap.Sala.Pin || strings.Contains(snap.Sala.URLPublica, "sr_") {
			t.Fatalf("url_publica inválida: %q", snap.Sala.URLPublica)
		}
		if snap.Sala.Modalidad != dominio.ModalidadAnfitrionJugador {
			t.Fatalf("modalidad = %q", snap.Sala.Modalidad)
		}
		if snap.Sala.TemporizadorS == nil || *snap.Sala.TemporizadorS != 30 {
			t.Fatalf("temporizador_s por defecto = %v, esperaba 30", snap.Sala.TemporizadorS)
		}
		if snap.Revision != 1 || snap.Fase != dominio.FaseLobby {
			t.Fatalf("revision=%d fase=%s, esperaba 1 lobby", snap.Revision, snap.Fase)
		}
		if snap.HoraServidor != "2026-11-18T18:00:00.000Z" {
			t.Fatalf("hora_servidor = %q", snap.HoraServidor)
		}
		if snap.Plazo != nil || snap.Ronda != nil || snap.Resultado != nil || snap.Clasificacion != nil {
			t.Fatalf("campos de fase inesperados en lobby")
		}
		if snap.Pausa.Activa || snap.Pausa.Desde != nil {
			t.Fatalf("pausa inesperada: %+v", snap.Pausa)
		}
		if snap.Lobby == nil || len(snap.Lobby.Jugadores) != 1 {
			t.Fatalf("lobby = %+v", snap.Lobby)
		}
		anfitrion := snap.Lobby.Jugadores[0]
		if anfitrion.Nombre != "Héctor" || anfitrion.Avatar != "zorro" || !anfitrion.Anfitrion || anfitrion.ID == "" {
			t.Fatalf("jugador anfitrión inesperado: %+v", anfitrion)
		}
		if snap.Tu.Rol != dominio.RolAnfitrionJugador || snap.Tu.Jugador == nil ||
			snap.Tu.Jugador.Nombre != "Héctor" || snap.Tu.Jugador.Avatar != "zorro" ||
			snap.Tu.Jugador.ID != anfitrion.ID {
			t.Fatalf("tu del anfitrión jugador inesperado: %+v", snap.Tu)
		}
		if snap.Tu.PuedeVotar || !snap.Tu.PuedeAportar || snap.Tu.Voto != nil {
			t.Fatalf("tu inesperado en lobby: %+v", snap.Tu)
		}
		if snap.Tu.Controles == nil || *snap.Tu.Controles != (dominio.ControlesSnapshot{}) {
			t.Fatalf("controles en lobby con 1 jugador = %+v", snap.Tu.Controles)
		}
		if e.registro.Cantidad() != 1 {
			t.Fatalf("Cantidad = %d, esperaba 1", e.registro.Cantidad())
		}
		noContieneCredencialPrueba(t, []byte(snap.Sala.URLPublica), "url_publica", resp.Credencial)
	})

	t.Run("director sin perfil", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		_, snap := crearSalaPrueba(t, e,
			`{"modalidad":"anfitrion_director","temporizador_s":null,"perfil":null}`)
		if snap.Sala.Modalidad != dominio.ModalidadAnfitrionDirector {
			t.Fatalf("modalidad = %q", snap.Sala.Modalidad)
		}
		if snap.Sala.TemporizadorS != nil {
			t.Fatalf("temporizador_s = %v, esperaba null", *snap.Sala.TemporizadorS)
		}
		if snap.Lobby == nil || len(snap.Lobby.Jugadores) != 0 {
			t.Fatalf("lobby del director = %+v", snap.Lobby)
		}
		datos, _ := json.Marshal(snap)
		if !bytes.Contains(datos, []byte(`"jugadores":[]`)) {
			t.Fatalf("lobby vacío debe serializarse como lista: %s", datos)
		}
		if snap.Tu.Rol != dominio.RolAnfitrionDirector || snap.Tu.Jugador != nil || snap.Tu.Voto != nil {
			t.Fatalf("tu del director inesperado: %+v", snap.Tu)
		}
		if !snap.Tu.PuedeAportar || snap.Tu.PuedeVotar || snap.Tu.Controles == nil ||
			*snap.Tu.Controles != (dominio.ControlesSnapshot{}) {
			t.Fatalf("tu/controles del director en lobby: %+v", snap.Tu)
		}

		_, snapSinPerfil := crearSalaPrueba(t, e, `{"modalidad":"anfitrion_director"}`)
		if snapSinPerfil.Sala.TemporizadorS == nil || *snapSinPerfil.Sala.TemporizadorS != 30 {
			t.Fatalf("director sin temporizador debe usar 30 s: %+v", snapSinPerfil.Sala)
		}
	})

	t.Run("configuraciones de preguntas y unicidad", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		cuerpos := []string{
			`{"modalidad":"anfitrion_director","preguntas":{"fuente":"catalogo"}}`,
			`{"modalidad":"anfitrion_director","temporizador_s":15,"preguntas":{"fuente":"propias","propias":"  ¿Quién paga?  \n\n ¿Quién llega tarde? "}}`,
			`{"modalidad":"anfitrion_director","temporizador_s":45,"preguntas":{"fuente":"mezcla","propias":"¿Quién paga?"}}`,
			`{"modalidad":"anfitrion_director","temporizador_s":60}`,
		}
		pines := make(map[string]bool, len(cuerpos))
		credenciales := make(map[string]bool, len(cuerpos))
		for _, cuerpo := range cuerpos {
			resp, snap := crearSalaPrueba(t, e, cuerpo)
			if pines[snap.Sala.Pin] {
				t.Fatalf("PIN repetido: %q", snap.Sala.Pin)
			}
			if credenciales[resp.Credencial] {
				t.Fatalf("credencial repetida: %q", resp.Credencial)
			}
			pines[snap.Sala.Pin] = true
			credenciales[resp.Credencial] = true
		}
		if e.registro.Cantidad() != len(cuerpos) {
			t.Fatalf("Cantidad = %d, esperaba %d", e.registro.Cantidad(), len(cuerpos))
		}
	})
}

func TestAltaJugadorYRoles(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	host, hostSnap := crearSalaJugadorPrueba(t, e)
	pin := hostSnap.Sala.Pin

	carlos, carlosSnap := unirJugadorPrueba(t, e, pin,
		`{"nombre":"  Carlos   Pérez ","avatar":"gato"}`)
	if carlos.Credencial == host.Credencial {
		t.Fatal("la credencial del invitado debe ser distinta de la del anfitrión")
	}
	verificarCredencialPrueba(t, carlos.Credencial, pin)
	if carlosSnap.Revision != 2 || carlosSnap.Fase != dominio.FaseLobby {
		t.Fatalf("revision=%d fase=%s, esperaba 2 lobby", carlosSnap.Revision, carlosSnap.Fase)
	}
	if carlosSnap.Lobby == nil || len(carlosSnap.Lobby.Jugadores) != 2 {
		t.Fatalf("lobby inesperado: %+v", carlosSnap.Lobby)
	}
	if carlosSnap.Lobby.Jugadores[0].Nombre != "Héctor" || !carlosSnap.Lobby.Jugadores[0].Anfitrion ||
		carlosSnap.Lobby.Jugadores[1].Nombre != "Carlos Pérez" ||
		carlosSnap.Lobby.Jugadores[1].Avatar != "gato" ||
		carlosSnap.Lobby.Jugadores[1].Anfitrion {
		t.Fatalf("orden o normalización del lobby incorrectos: %+v", carlosSnap.Lobby.Jugadores)
	}
	if carlosSnap.Tu.Rol != dominio.RolJugador || carlosSnap.Tu.Jugador == nil ||
		carlosSnap.Tu.Jugador.Nombre != "Carlos Pérez" || carlosSnap.Tu.Jugador.ID == "" {
		t.Fatalf("tu del jugador inesperado: %+v", carlosSnap.Tu)
	}
	if carlosSnap.Tu.PuedeVotar || !carlosSnap.Tu.PuedeAportar ||
		carlosSnap.Tu.Voto != nil || carlosSnap.Tu.Controles != nil {
		t.Fatalf("tu del jugador en lobby inesperado: %+v", carlosSnap.Tu)
	}

	// Nombres duplicados normalizados sin distinguir mayúsculas ni espacios.
	for _, cuerpo := range []string{
		`{"nombre":"  CARLOS   PÉREZ  ","avatar":"oso"}`,
		`{"nombre":"héctor","avatar":"buho"}`,
	} {
		rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores", cuerpo, nil)
		esperarErrorPrueba(t, rec, http.StatusConflict, "nombre_duplicado")
		noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de duplicado", host.Credencial, carlos.Credencial)
	}

	ana, anaSnap := unirJugadorPrueba(t, e, pin, `{"nombre":" Ana   María ","avatar":"buho"}`)
	if anaSnap.Tu.Jugador == nil || anaSnap.Tu.Jugador.Nombre != "Ana María" {
		t.Fatalf("nombre normalizado inesperado: %+v", anaSnap.Tu.Jugador)
	}
	if anaSnap.Revision != 3 || len(anaSnap.Lobby.Jugadores) != 3 {
		t.Fatalf("revision/lobby tras alta = %d/%d", anaSnap.Revision, len(anaSnap.Lobby.Jugadores))
	}

	for _, cuerpo := range []string{
		`{"nombre":"","avatar":"gato"}`,
		`{"nombre":"   ","avatar":"gato"}`,
		`{"nombre":"` + strings.Repeat("a", 25) + `","avatar":"gato"}`,
		`{"nombre":"A\u0000B","avatar":"gato"}`,
		`{"nombre":"A","avatar":"Gato"}`,
		`{"nombre":"A","avatar":"gato!"}`,
	} {
		rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores", cuerpo, nil)
		esperarErrorPrueba(t, rec, http.StatusBadRequest, "entrada_invalida")
		noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de entrada", host.Credencial, carlos.Credencial, ana.Credencial)
	}

	hostResumen := reanudarPrueba(t, e, pin, host.Credencial)
	if hostResumen.Revision != 3 || len(hostResumen.Lobby.Jugadores) != 3 {
		t.Fatalf("los rechazos no deben cambiar el estado: revision=%d lobby=%d",
			hostResumen.Revision, len(hostResumen.Lobby.Jugadores))
	}

	// Observadores: sesión aparte, sin identidad, plaza ni controles.
	observador1, obs1 := unirObservadorPrueba(t, e, pin)
	if observador1.Credencial == host.Credencial || observador1.Credencial == ana.Credencial {
		t.Fatal("la credencial de observador debe ser distinta de las de jugadores")
	}
	verificarCredencialPrueba(t, observador1.Credencial, pin)
	if obs1.Revision != 4 || obs1.Fase != dominio.FaseLobby {
		t.Fatalf("revision=%d fase=%s tras observador", obs1.Revision, obs1.Fase)
	}
	if obs1.Lobby == nil || len(obs1.Lobby.Jugadores) != 3 {
		t.Fatalf("el observador no ocupa plaza ni aparece en lobby: %+v", obs1.Lobby)
	}
	if obs1.Tu.Rol != dominio.RolObservador || obs1.Tu.Jugador != nil ||
		obs1.Tu.Voto != nil || obs1.Tu.Controles != nil ||
		obs1.Tu.PuedeVotar || obs1.Tu.PuedeAportar {
		t.Fatalf("tu del observador inesperado: %+v", obs1.Tu)
	}

	observador2, obs2 := unirObservadorPrueba(t, e, pin)
	if observador2.Credencial == observador1.Credencial {
		t.Fatal("dos observadores deben tener credenciales distintas")
	}
	if obs2.Revision != 5 || obs2.Tu.Rol != dominio.RolObservador {
		t.Fatalf("segundo observador inesperado: revision=%d rol=%s", obs2.Revision, obs2.Tu.Rol)
	}
	if len(obs2.Lobby.Jugadores) != 3 {
		t.Fatalf("los observadores no deben ocupar plazas: %d jugadores", len(obs2.Lobby.Jugadores))
	}

	for _, cuerpo := range []string{
		`{"nombre":"TV","avatar":"gato"}`,
		`{"identidad":"anfitrion"}`,
		``,
		`null`,
		`[]`,
	} {
		rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/observadores", cuerpo, nil)
		esperarErrorPrueba(t, rec, http.StatusBadRequest, "formato_invalido")
		noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de observador",
			host.Credencial, carlos.Credencial, ana.Credencial, observador1.Credencial, observador2.Credencial)
	}

	final := reanudarPrueba(t, e, pin, host.Credencial)
	if final.Revision != 5 || len(final.Lobby.Jugadores) != 3 {
		t.Fatalf("estado alterado tras observadores inválidos: revision=%d jugadores=%d",
			final.Revision, len(final.Lobby.Jugadores))
	}

	sala, existe := e.registro.Obtener(pin)
	if !existe {
		t.Fatal("la sala debería seguir viva")
	}
	estado, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado: %v", err)
	}
	if len(estado.Sesiones) != 5 {
		t.Fatalf("sesiones = %d, esperaba 5 (3 jugadores y 2 observadores)", len(estado.Sesiones))
	}
	for _, sesion := range estado.Sesiones {
		if sesion.Rol == dominio.RolObservador && (sesion.JugadorID != "" || sesion.Participacion != dominio.ParticipacionNinguna) {
			t.Fatalf("el observador no debe tener identidad de jugador: %+v", sesion)
		}
	}
}

func TestSalaLlenaYCapacidad(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	host, hostSnap := crearSalaJugadorPrueba(t, e)
	pin := hostSnap.Sala.Pin

	for i := 1; i <= 19; i++ {
		_, snap := unirJugadorPrueba(t, e, pin, fmt.Sprintf(`{"nombre":"Jugador %02d","avatar":"gato"}`, i))
		if i == 19 && (snap.Revision != 20 || len(snap.Lobby.Jugadores) != 20) {
			t.Fatalf("sala llena inesperada: revision=%d jugadores=%d", snap.Revision, len(snap.Lobby.Jugadores))
		}
	}

	rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores",
		`{"nombre":"Sobrante","avatar":"oso"}`, nil)
	esperarErrorPrueba(t, rec, http.StatusConflict, "sala_llena")
	noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de sala llena", host.Credencial)

	observador, obsSnap := unirObservadorPrueba(t, e, pin)
	if obsSnap.Revision != 21 || len(obsSnap.Lobby.Jugadores) != 20 {
		t.Fatalf("observador con sala llena: revision=%d jugadores=%d",
			obsSnap.Revision, len(obsSnap.Lobby.Jugadores))
	}
	if obsSnap.Tu.Rol != dominio.RolObservador || obsSnap.Tu.Jugador != nil || obsSnap.Tu.Controles != nil {
		t.Fatalf("tu del observador en sala llena: %+v", obsSnap.Tu)
	}

	hostFinal := reanudarPrueba(t, e, pin, host.Credencial)
	if hostFinal.Revision != 21 || len(hostFinal.Lobby.Jugadores) != 20 {
		t.Fatalf("estado tras rechazo de sala llena incorrecto: revision=%d jugadores=%d",
			hostFinal.Revision, len(hostFinal.Lobby.Jugadores))
	}
	if observador.Credencial == "" {
		t.Fatal("falta credencial de observador")
	}
}

func TestPINInvalidoYMetodos(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	casos := []struct {
		metodo string
		ruta   string
		cuerpo string
	}{
		{http.MethodPost, "/api/salas/ABC/jugadores", `{"nombre":"A","avatar":"gato"}`},
		{http.MethodPost, "/api/salas/K7M2Q/jugadores", `{"nombre":"A","avatar":"gato"}`},
		{http.MethodPost, "/api/salas/k7m2qx/jugadores", `{"nombre":"A","avatar":"gato"}`},
		{http.MethodPost, "/api/salas/K7M2Q!/jugadores", `{"nombre":"A","avatar":"gato"}`},
		{http.MethodPost, "/api/salas/ZZZZZZ/jugadores", `{"nombre":"A","avatar":"gato"}`},
		{http.MethodPost, "/api/salas/ZZZZZZ/observadores", `{}`},
		{http.MethodPost, "/api/salas/k7m2qx/observadores", `{}`},
		{http.MethodPost, "/api/salas/ZZZZZZ/reanudar", ``},
	}
	for _, caso := range casos {
		rec := e.peticion(caso.metodo, caso.ruta, caso.cuerpo, nil)
		esperarErrorPrueba(t, rec, http.StatusNotFound, "sala_no_encontrada")
	}
	if e.registro.Cantidad() != 0 {
		t.Fatalf("se crearon salas con PIN inválido: %d", e.registro.Cantidad())
	}

	for _, caso := range []struct {
		metodo string
		ruta   string
	}{
		{http.MethodGet, "/api"},
		{http.MethodGet, "/api/"},
		{http.MethodGet, "/api/salas"},
		{http.MethodGet, "/api/salas/ABC123/jugadores"},
		{http.MethodGet, "/api/salas/ABC123/observadores"},
		{http.MethodGet, "/api/salas/ABC123/reanudar"},
		{http.MethodPost, "/api/otra"},
		{http.MethodPost, "/api/salas/ABC123/otra"},
	} {
		rec := e.peticion(caso.metodo, caso.ruta, "", nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s = %d, esperaba 404", caso.metodo, caso.ruta, rec.Code)
		}
		if strings.Contains(rec.Body.String(), `id="root"`) {
			t.Fatalf("%s %s devolvió la SPA", caso.metodo, caso.ruta)
		}
	}
	if !strings.Contains(e.logs.String(), "codigo=sala_no_encontrada") {
		t.Fatalf("los rechazos de PIN deberían quedar como metadatos en el log: %s", e.logs.String())
	}
}

func TestReanudarCredencialesYSeguridad(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	hostA, snapA := crearSalaJugadorPrueba(t, e)
	pinA := snapA.Sala.Pin
	carlos, _ := unirJugadorPrueba(t, e, pinA, `{"nombre":"Carlos","avatar":"gato"}`)
	observador, _ := unirObservadorPrueba(t, e, pinA)
	hostB, snapB := crearSalaPrueba(t, e,
		`{"modalidad":"anfitrion_director","perfil":null}`)
	pinB := snapB.Sala.Pin

	// Reanudación de cada rol en su propia sala.
	hostSnap := reanudarPrueba(t, e, pinA, hostA.Credencial)
	if hostSnap.Revision != 3 || hostSnap.Tu.Rol != dominio.RolAnfitrionJugador ||
		hostSnap.Tu.Jugador == nil || hostSnap.Tu.Controles == nil ||
		hostSnap.Tu.Controles.Iniciar || len(hostSnap.Lobby.Jugadores) != 2 {
		t.Fatalf("reanudar host inesperado: revision=%d tu=%+v lobby=%+v",
			hostSnap.Revision, hostSnap.Tu, hostSnap.Lobby)
	}
	carlosSnap := reanudarPrueba(t, e, pinA, carlos.Credencial)
	if carlosSnap.Tu.Rol != dominio.RolJugador || carlosSnap.Tu.Jugador == nil ||
		carlosSnap.Tu.Jugador.Nombre != "Carlos" || carlosSnap.Tu.Controles != nil ||
		!carlosSnap.Tu.PuedeAportar || carlosSnap.Tu.PuedeVotar {
		t.Fatalf("reanudar jugador inesperado: %+v", carlosSnap.Tu)
	}
	obsSnap := reanudarPrueba(t, e, pinA, observador.Credencial)
	if obsSnap.Tu.Rol != dominio.RolObservador || obsSnap.Tu.Jugador != nil ||
		obsSnap.Tu.Voto != nil || obsSnap.Tu.Controles != nil ||
		obsSnap.Tu.PuedeVotar || obsSnap.Tu.PuedeAportar {
		t.Fatalf("reanudar observador inesperado: %+v", obsSnap.Tu)
	}
	hostBSnap := reanudarPrueba(t, e, pinB, hostB.Credencial)
	if hostBSnap.Tu.Rol != dominio.RolAnfitrionDirector || hostBSnap.Tu.Jugador != nil ||
		hostBSnap.Tu.Controles == nil || hostBSnap.Tu.PuedeVotar || !hostBSnap.Tu.PuedeAportar {
		t.Fatalf("reanudar director inesperado: %+v", hostBSnap.Tu)
	}

	// Credenciales válidas presentadas en otra sala: 401 sin revelar nada.
	for _, caso := range []struct {
		pin        string
		credencial string
	}{
		{pinB, hostA.Credencial},
		{pinB, carlos.Credencial},
		{pinB, observador.Credencial},
		{pinA, hostB.Credencial},
	} {
		rec := e.peticion(http.MethodPost, "/api/salas/"+caso.pin+"/reanudar", "", map[string]string{
			"Authorization": "Bearer " + caso.credencial,
		})
		esperarErrorPrueba(t, rec, http.StatusUnauthorized, "credencial_invalida")
		noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de otra sala",
			hostA.Credencial, carlos.Credencial, observador.Credencial, hostB.Credencial)
	}

	// Credencial ausente, mal formada, desconocida o duplicada en cabeceras.
	tokenDesconocido := "sr_" + strings.Repeat("A", 43)
	sinCabecera := map[string][]string{
		"ausente":     nil,
		"basica":      {"Basic dXNlcjpwYXNz"},
		"sin-token":   {"Bearer "},
		"corto":       {"Bearer sr_corto"},
		"desconocida": {"Bearer " + tokenDesconocido},
	}
	for nombre, valores := range sinCabecera {
		var cabeceras map[string]string
		if len(valores) > 0 {
			cabeceras = map[string]string{"Authorization": valores[0]}
		}
		rec := e.peticion(http.MethodPost, "/api/salas/"+pinA+"/reanudar", "", cabeceras)
		esperarErrorPrueba(t, rec, http.StatusUnauthorized, "credencial_invalida")
		noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de credencial "+nombre,
			hostA.Credencial, tokenDesconocido)
	}
	recDuplicada := e.peticionConCabecerasMultiples(http.MethodPost, "/api/salas/"+pinA+"/reanudar", "", [][2]string{
		{"Authorization", "Bearer " + hostA.Credencial},
		{"Authorization", "Bearer " + hostA.Credencial},
	})
	esperarErrorPrueba(t, recDuplicada, http.StatusUnauthorized, "credencial_invalida")

	// La credencial en URL o cuerpo no se acepta; con cabecera válida el cuerpo
	// no vacío se rechaza como formato inválido.
	recQuery := e.peticion(http.MethodPost,
		"/api/salas/"+pinA+"/reanudar?credencial="+url.QueryEscape(hostA.Credencial), "", nil)
	esperarErrorPrueba(t, recQuery, http.StatusUnauthorized, "credencial_invalida")
	noContieneCredencialPrueba(t, recQuery.Body.Bytes(), "error de credencial en URL", hostA.Credencial)
	recCuerpo := e.peticion(http.MethodPost, "/api/salas/"+pinA+"/reanudar",
		`{"credencial":"`+hostA.Credencial+`"}`, nil)
	esperarErrorPrueba(t, recCuerpo, http.StatusUnauthorized, "credencial_invalida")
	noContieneCredencialPrueba(t, recCuerpo.Body.Bytes(), "error de credencial en cuerpo", hostA.Credencial)
	recCabeceraYCuerpo := e.peticion(http.MethodPost, "/api/salas/"+pinA+"/reanudar",
		`{"extra":true}`, map[string]string{"Authorization": "Bearer " + hostA.Credencial})
	esperarErrorPrueba(t, recCabeceraYCuerpo, http.StatusBadRequest, "formato_invalido")
	noContieneCredencialPrueba(t, recCabeceraYCuerpo.Body.Bytes(), "error de cuerpo en reanudar", hostA.Credencial)

	// El estado de la otra sala no cambió.
	if snap := reanudarPrueba(t, e, pinB, hostB.Credencial); snap.Revision != 1 {
		t.Fatalf("la sala B cambió de revisión tras intentos ajenos: %d", snap.Revision)
	}

	credenciales := []string{hostA.Credencial, carlos.Credencial, observador.Credencial, hostB.Credencial}
	unicas := make(map[string]bool, len(credenciales))
	for _, credencial := range credenciales {
		if unicas[credencial] {
			t.Fatal("credenciales repetidas entre sesiones")
		}
		unicas[credencial] = true
	}
	noContieneCredencialPrueba(t, e.logs.Bytes(), "logs", credenciales...)
	noContieneCredencialPrueba(t, e.logs.Bytes(), "logs", tokenDesconocido)
	logs := e.logs.String()
	if !strings.Contains(logs, "operacion=crear_sala") || !strings.Contains(logs, "operacion=reanudar") ||
		!strings.Contains(logs, "codigo=credencial_invalida") {
		t.Fatalf("faltan metadatos esperados en los logs: %s", logs)
	}
}

func TestResumeFinalizadoYAltaRechazada(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	host, hostSnap := crearSalaJugadorPrueba(t, e)
	pin := hostSnap.Sala.Pin
	maria, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"María","avatar":"gata"}`)
	pablo, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Pablo","avatar":"oso"}`)
	observador, _ := unirObservadorPrueba(t, e, pin)

	sala, existe := e.registro.Obtener(pin)
	if !existe {
		t.Fatal("la sala no existe")
	}
	estadoActual, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado: %v", err)
	}
	hostSesionID := estadoActual.AnfitrionSesionID
	if tr, err := sala.Aplicar(dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: hostSesionID}); err != nil || !tr.Aceptada {
		t.Fatalf("iniciar partida: tr=%+v err=%v", tr, err)
	}
	if tr, err := sala.Aplicar(dominio.Comando{Nombre: dominio.ComandoFinalizar, SesionID: hostSesionID}); err != nil || !tr.Aceptada {
		t.Fatalf("finalizar: tr=%+v err=%v", tr, err)
	}

	hostFinal := reanudarPrueba(t, e, pin, host.Credencial)
	if hostFinal.Fase != dominio.FaseFinalizado || hostFinal.Tu.PuedeAportar || hostFinal.Tu.PuedeVotar {
		t.Fatalf("snapshot final del anfitrión inesperado: fase=%s tu=%+v", hostFinal.Fase, hostFinal.Tu)
	}
	if hostFinal.Tu.Controles == nil || *hostFinal.Tu.Controles != (dominio.ControlesSnapshot{}) {
		t.Fatalf("controles finales del anfitrión: %+v", hostFinal.Tu.Controles)
	}
	if hostFinal.Clasificacion == nil || len(hostFinal.Clasificacion) != 3 {
		t.Fatalf("clasificación final inesperada: %+v", hostFinal.Clasificacion)
	}
	mariaFinal := reanudarPrueba(t, e, pin, maria.Credencial)
	if mariaFinal.Tu.Rol != dominio.RolJugador || mariaFinal.Tu.Jugador == nil ||
		mariaFinal.Tu.Controles != nil || mariaFinal.Tu.PuedeAportar {
		t.Fatalf("tu de jugador en finalizado inesperado: %+v", mariaFinal.Tu)
	}
	obsFinal := reanudarPrueba(t, e, pin, observador.Credencial)
	if obsFinal.Tu.Rol != dominio.RolObservador || obsFinal.Tu.Jugador != nil ||
		obsFinal.Tu.Controles != nil || obsFinal.Tu.PuedeAportar {
		t.Fatalf("tu de observador en finalizado inesperado: %+v", obsFinal.Tu)
	}
	if !jsonIgual(hostFinal.Clasificacion, mariaFinal.Clasificacion) ||
		!jsonIgual(hostFinal.Clasificacion, obsFinal.Clasificacion) {
		t.Fatal("la clasificación final debe ser idéntica para todos los roles")
	}
	revisionFinal := hostFinal.Revision

	recAlta := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores",
		`{"nombre":"Tardío","avatar":"buho"}`, nil)
	esperarErrorPrueba(t, recAlta, http.StatusConflict, "partida_finalizada")
	noContieneCredencialPrueba(t, recAlta.Body.Bytes(), "error de partida finalizada",
		host.Credencial, maria.Credencial, pablo.Credencial, observador.Credencial)
	recObs := e.peticion(http.MethodPost, "/api/salas/"+pin+"/observadores", `{}`, nil)
	esperarErrorPrueba(t, recObs, http.StatusConflict, "partida_finalizada")

	if snap := reanudarPrueba(t, e, pin, host.Credencial); snap.Revision != revisionFinal {
		t.Fatalf("el alta en finalizado no debe cambiar la revisión: %d != %d", snap.Revision, revisionFinal)
	}
}

func TestAltaTardiaNoVotaEnTurnoAbierto(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	host, hostSnap := crearSalaPrueba(t, e,
		`{"modalidad":"anfitrion_jugador","temporizador_s":null,"perfil":{"nombre":"Héctor","avatar":"zorro"}}`)
	pin := hostSnap.Sala.Pin
	maria, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"María","avatar":"gata"}`)
	pablo, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Pablo","avatar":"oso"}`)

	sala, existe := e.registro.Obtener(pin)
	if !existe {
		t.Fatal("la sala no existe")
	}
	estado, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado: %v", err)
	}
	inicio := salaAplicarPrueba(t, sala, dominio.Comando{
		Nombre: dominio.ComandoIniciarPartida, SesionID: estado.AnfitrionSesionID,
	})
	estado = inicio.Estado
	if estado.Fase != dominio.FaseTurnoAbierto || estado.Ronda == nil || len(estado.Ronda.Candidatos) != 3 {
		t.Fatalf("turno abierto inesperado: fase=%s ronda=%+v", estado.Fase, estado.Ronda)
	}
	rondaID := estado.Ronda.ID

	tardio, tardioSnap := unirJugadorPrueba(t, e, pin, `{"nombre":"Tardío","avatar":"buho"}`)
	if tardioSnap.Fase != dominio.FaseTurnoAbierto || tardioSnap.Ronda == nil || tardioSnap.Ronda.ID != rondaID {
		t.Fatalf("snapshot de alta tardía sin ronda activa: fase=%s ronda=%+v", tardioSnap.Fase, tardioSnap.Ronda)
	}
	if tardioSnap.Tu.Rol != dominio.RolJugador || tardioSnap.Tu.Jugador == nil ||
		tardioSnap.Tu.Jugador.Nombre != "Tardío" || tardioSnap.Tu.PuedeVotar ||
		tardioSnap.Tu.Voto != nil || !tardioSnap.Tu.PuedeAportar || tardioSnap.Tu.Controles != nil {
		t.Fatalf("tu de alta tardía incorrecto: %+v", tardioSnap.Tu)
	}
	if tardioSnap.Plazo == nil || tardioSnap.Plazo.Tipo != "ilimitado" ||
		tardioSnap.Plazo.VenceEn != nil || tardioSnap.Plazo.RestanteMS != nil {
		t.Fatalf("plazo de ronda ilimitada incorrecto: %+v", tardioSnap.Plazo)
	}
	if len(tardioSnap.Ronda.Candidatos) != 3 {
		t.Fatalf("candidatos de la ronda = %d, esperaba 3", len(tardioSnap.Ronda.Candidatos))
	}
	for _, candidato := range tardioSnap.Ronda.Candidatos {
		if candidato.Nombre == "Tardío" || candidato.ID == tardioSnap.Tu.Jugador.ID {
			t.Fatalf("el alta tardía no debe entrar en candidatos: %+v", tardioSnap.Ronda.Candidatos)
		}
	}

	estado, err = sala.Estado()
	if err != nil {
		t.Fatalf("Estado tras alta tardía: %v", err)
	}
	sesionTardia := estado.Sesiones[len(estado.Sesiones)-1]
	if sesionTardia.Rol != dominio.RolJugador || sesionTardia.JugadorID == "" {
		t.Fatalf("sesión de alta tardía inesperada: %+v", sesionTardia)
	}
	revisionAntes := estado.Revision
	votoTardio, err := sala.Aplicar(dominio.Comando{
		Nombre:      dominio.ComandoVotar,
		SesionID:    sesionTardia.ID,
		RondaID:     rondaID,
		CandidatoID: estado.Ronda.Candidatos[0],
	})
	if err != nil {
		t.Fatalf("voto tardío: %v", err)
	}
	if votoTardio.Aceptada || votoTardio.Error == nil || votoTardio.Error.Codigo != dominio.CodigoJugadorNoElegible {
		t.Fatalf("el alta tardía no debe poder votar en la ronda abierta: %+v", votoTardio)
	}
	estadoDespues, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado tras voto tardío: %v", err)
	}
	if estadoDespues.Revision != revisionAntes {
		t.Fatalf("el rechazo no debe incrementar la revisión: %d != %d", estadoDespues.Revision, revisionAntes)
	}

	// La siguiente ronda sí la admite como candidata y votante.
	salaAplicarPrueba(t, sala, dominio.Comando{
		Nombre: dominio.ComandoCerrarRonda, SesionID: estado.AnfitrionSesionID, RondaID: rondaID,
	})
	estadoResultado, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado tras cerrar ronda: %v", err)
	}
	salaAplicarPrueba(t, sala, dominio.Comando{
		Nombre: dominio.ComandoSiguiente, SesionID: estadoResultado.AnfitrionSesionID,
	})
	reanudado := reanudarPrueba(t, e, pin, tardio.Credencial)
	if reanudado.Fase != dominio.FaseTurnoAbierto || reanudado.Ronda == nil ||
		!reanudado.Tu.PuedeVotar || reanudado.Tu.Voto != nil {
		t.Fatalf("alta tardía en la siguiente ronda incorrecta: %+v", reanudado.Tu)
	}
	encontrada := false
	for _, candidato := range reanudado.Ronda.Candidatos {
		if candidato.Nombre == "Tardío" {
			encontrada = true
		}
	}
	if !encontrada || len(reanudado.Ronda.Candidatos) != 4 {
		t.Fatalf("la siguiente ronda debe incluir al alta tardía: %+v", reanudado.Ronda.Candidatos)
	}
	estadoSiguiente, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado siguiente ronda: %v", err)
	}
	votoOK, err := sala.Aplicar(dominio.Comando{
		Nombre:      dominio.ComandoVotar,
		SesionID:    sesionTardia.ID,
		RondaID:     estadoSiguiente.Ronda.ID,
		CandidatoID: estadoSiguiente.Ronda.Candidatos[0],
	})
	if err != nil || !votoOK.Aceptada {
		t.Fatalf("el alta tardía debería votar en la siguiente ronda: tr=%+v err=%v", votoOK, err)
	}

	_ = host
	_ = maria
	_ = pablo
}

func salaAplicarPrueba(t *testing.T, sala interface {
	Aplicar(dominio.Comando) (dominio.Transicion, error)
}, comando dominio.Comando,
) dominio.Transicion {
	t.Helper()
	transicion, err := sala.Aplicar(comando)
	if err != nil {
		t.Fatalf("Aplicar(%s): %v", comando.Nombre, err)
	}
	if !transicion.Aceptada || transicion.Error != nil {
		t.Fatalf("Aplicar(%s) rechazado: %+v", comando.Nombre, transicion.Error)
	}
	return transicion
}

func TestEntradasMalformadasYExcesivas(t *testing.T) {
	t.Run("creación", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		casos := []struct {
			nombre string
			cuerpo string
			codigo string
		}{
			{"json roto", `{`, "formato_invalido"},
			{"vacío", ``, "formato_invalido"},
			{"array", `[]`, "formato_invalido"},
			{"null", `null`, "formato_invalido"},
			{"string", `"x"`, "formato_invalido"},
			{"campo desconocido", `{"modalidad":"anfitrion_director","extra":1}`, "formato_invalido"},
			{"etiqueta de aspecto del cliente", `{"modalidad":"anfitrion_director","aspecto":"feliz"}`, "formato_invalido"},
			{"etiqueta de reacción del cliente", `{"modalidad":"anfitrion_director","reaccion":"palazo"}`, "formato_invalido"},
			{"tono de pregunta del cliente", `{"modalidad":"anfitrion_director","tono":"pulla"}`, "formato_invalido"},
			{"modalidad tipo", `{"modalidad":1}`, "formato_invalido"},
			{"modalidad ausente", `{}`, "formato_invalido"},
			{"modalidad inválida", `{"modalidad":"otra"}`, "entrada_invalida"},
			{"director con perfil", `{"modalidad":"anfitrion_director","perfil":{"nombre":"A","avatar":"zorro"}}`, "entrada_invalida"},
			{"jugador sin perfil", `{"modalidad":"anfitrion_jugador"}`, "formato_invalido"},
			{"jugador perfil null", `{"modalidad":"anfitrion_jugador","perfil":null}`, "entrada_invalida"},
			{"perfil tipo", `{"modalidad":"anfitrion_jugador","perfil":"x"}`, "formato_invalido"},
			{"perfil sin nombre", `{"modalidad":"anfitrion_jugador","perfil":{"avatar":"zorro"}}`, "formato_invalido"},
			{"perfil campo desconocido", `{"modalidad":"anfitrion_jugador","perfil":{"nombre":"A","avatar":"zorro","x":1}}`, "formato_invalido"},
			{"avatar inválido", `{"modalidad":"anfitrion_jugador","perfil":{"nombre":"A","avatar":"Zorro!"}}`, "entrada_invalida"},
			{"nombre vacío", `{"modalidad":"anfitrion_jugador","perfil":{"nombre":"  ","avatar":"zorro"}}`, "entrada_invalida"},
			{"temporizador tipo", `{"modalidad":"anfitrion_director","temporizador_s":"30"}`, "formato_invalido"},
			{"temporizador decimal", `{"modalidad":"anfitrion_director","temporizador_s":30.5}`, "formato_invalido"},
			{"temporizador fuera de rango", `{"modalidad":"anfitrion_director","temporizador_s":20}`, "entrada_invalida"},
			{"temporizador negativo", `{"modalidad":"anfitrion_director","temporizador_s":-1}`, "entrada_invalida"},
			{"preguntas null", `{"modalidad":"anfitrion_director","preguntas":null}`, "formato_invalido"},
			{"preguntas array", `{"modalidad":"anfitrion_director","preguntas":[]}`, "formato_invalido"},
			{"preguntas campo desconocido", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"catalogo","x":1}}`, "formato_invalido"},
			{"preguntas sin fuente", `{"modalidad":"anfitrion_director","preguntas":{}}`, "formato_invalido"},
			{"preguntas fuente inválida", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"otra"}}`, "entrada_invalida"},
			{"catálogo con propias", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"catalogo","propias":"Hola?"}}`, "entrada_invalida"},
			{"propias sin texto", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"propias"}}`, "entrada_invalida"},
			{"propias vacío", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"propias","propias":"   \n  "}}`, "entrada_invalida"},
			{"propias tipo", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"propias","propias":1}}`, "formato_invalido"},
			{"propias demasiado corta", `{"modalidad":"anfitrion_director","preguntas":{"fuente":"propias","propias":"ab"}}`, "entrada_invalida"},
		}
		for _, caso := range casos {
			rec := e.peticion(http.MethodPost, "/api/salas", caso.cuerpo, nil)
			esperarErrorPrueba(t, rec, http.StatusBadRequest, caso.codigo)
			if bytes.Contains(rec.Body.Bytes(), []byte("sr_")) {
				t.Fatalf("%s: el error no debe contener secretos: %s", caso.nombre, rec.Body.String())
			}
		}
		if e.registro.Cantidad() != 0 {
			t.Fatalf("las entradas inválidas no deben crear salas: %d", e.registro.Cantidad())
		}
		if bytes.Contains(e.logs.Bytes(), []byte("sr_")) {
			t.Fatalf("los logs no deben contener credenciales: %s", e.logs.String())
		}

		// Límite de 16 KiB: por encima se rechaza, en el límite exacto se admite.
		recGrande := e.peticion(http.MethodPost, "/api/salas", cuerpoConTamanoPrueba(16*1024+1), nil)
		esperarErrorPrueba(t, recGrande, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande")
		if e.registro.Cantidad() != 0 {
			t.Fatalf("el cuerpo excesivo no debe crear sala")
		}
		recLimite := e.peticion(http.MethodPost, "/api/salas", cuerpoConTamanoPrueba(16*1024), nil)
		if recLimite.Code != http.StatusCreated {
			t.Fatalf("el cuerpo en el límite exacto = %d, esperaba 201; cuerpo: %s",
				recLimite.Code, recLimite.Body.String())
		}
	})

	t.Run("jugadores", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		host, snap := crearSalaJugadorPrueba(t, e)
		pin := snap.Sala.Pin
		casosFormato := []string{
			``,
			`{`,
			`[]`,
			`null`,
			`{"nombre":"A"}`,
			`{"avatar":"gato"}`,
			`{"nombre":1,"avatar":"gato"}`,
			`{"nombre":"A","avatar":1}`,
			`{"nombre":"A","avatar":"gato","extra":1}`,
			`{"nombre":"A","avatar":"gato","aspecto":"tirita"}`,
			`{"nombre":"A","avatar":"gato","reaccion":"curacion"}`,
			`{"nombre":null,"avatar":"gato"}`,
		}
		for _, cuerpo := range casosFormato {
			rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores", cuerpo, nil)
			esperarErrorPrueba(t, rec, http.StatusBadRequest, "formato_invalido")
			noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de formato de alta", host.Credencial)
		}
		casosValor := []string{
			`{"nombre":"","avatar":"gato"}`,
			`{"nombre":"   ","avatar":"gato"}`,
			`{"nombre":"` + strings.Repeat("a", 25) + `","avatar":"gato"}`,
			`{"nombre":"A\u0000B","avatar":"gato"}`,
			`{"nombre":"A","avatar":"Gato"}`,
			`{"nombre":"A","avatar":""}`,
			`{"nombre":"A","avatar":"a b"}`,
		}
		for _, cuerpo := range casosValor {
			rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores", cuerpo, nil)
			esperarErrorPrueba(t, rec, http.StatusBadRequest, "entrada_invalida")
			noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de valor de alta", host.Credencial)
		}
		recGrande := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores",
			`{"nombre":"`+strings.Repeat("a", 17*1024)+`","avatar":"gato"}`, nil)
		esperarErrorPrueba(t, recGrande, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande")
		noContieneCredencialPrueba(t, recGrande.Body.Bytes(), "error de alta excesiva", host.Credencial)

		if estado := reanudarPrueba(t, e, pin, host.Credencial); estado.Revision != 1 || len(estado.Lobby.Jugadores) != 1 {
			t.Fatalf("las altas inválidas alteraron la sala: revision=%d jugadores=%d",
				estado.Revision, len(estado.Lobby.Jugadores))
		}
	})

	t.Run("observadores", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		host, snap := crearSalaJugadorPrueba(t, e)
		pin := snap.Sala.Pin
		for _, cuerpo := range []string{``, `{`, `[]`, `null`, `{"x":1}`, `{"nombre":"TV"}`} {
			rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/observadores", cuerpo, nil)
			esperarErrorPrueba(t, rec, http.StatusBadRequest, "formato_invalido")
			noContieneCredencialPrueba(t, rec.Body.Bytes(), "error de observador", host.Credencial)
		}
		recGrande := e.peticion(http.MethodPost, "/api/salas/"+pin+"/observadores",
			`{"x":"`+strings.Repeat("a", 17*1024)+`"}`, nil)
		esperarErrorPrueba(t, recGrande, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande")
		if estado := reanudarPrueba(t, e, pin, host.Credencial); estado.Revision != 1 {
			t.Fatalf("los observadores inválidos alteraron la revisión: %d", estado.Revision)
		}
	})

	t.Run("reanudar", func(t *testing.T) {
		e := nuevoEntornoPrueba(t, Opciones{})
		host, snap := crearSalaJugadorPrueba(t, e)
		pin := snap.Sala.Pin
		recGrande := e.peticion(http.MethodPost, "/api/salas/"+pin+"/reanudar",
			`{"x":"`+strings.Repeat("a", 17*1024)+`"}`, map[string]string{
				"Authorization": "Bearer " + host.Credencial,
			})
		esperarErrorPrueba(t, recGrande, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande")
		noContieneCredencialPrueba(t, recGrande.Body.Bytes(), "error de reanudar excesivo", host.Credencial)
		if estado := reanudarPrueba(t, e, pin, host.Credencial); estado.Revision != 1 {
			t.Fatalf("la petición excesiva alteró la sala: %d", estado.Revision)
		}
	})
}

func TestLimiteDeFrecuencia(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{Logger: log.New(io.Discard, "", 0)})
	cuerpo := `{"nombre":"A","avatar":"gato"}`
	for i := 0; i < 120; i++ {
		rec := e.peticion(http.MethodPost, "/api/salas/ZZZZZZ/jugadores", cuerpo, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("petición %d = %d, esperaba 404", i+1, rec.Code)
		}
	}
	rec := e.peticion(http.MethodPost, "/api/salas/ZZZZZZ/jugadores", cuerpo, nil)
	errRate := esperarErrorPrueba(t, rec, http.StatusTooManyRequests, "demasiadas_peticiones")
	if !errRate.Reintentable {
		t.Fatalf("demasiadas_peticiones debe ser reintentable")
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatalf("la respuesta 429 debe incluir Retry-After")
	}

	// Otra IP conserva su propio cupo.
	otraIP := e.peticionDesde("198.51.100.7:4321", http.MethodPost, "/api/salas/ZZZZZZ/jugadores", cuerpo, nil)
	if otraIP.Code != http.StatusNotFound {
		t.Fatalf("otra IP = %d, esperaba 404", otraIP.Code)
	}

	// Con el reloj avanzado se recarga el cupo sin esperas reales.
	e.reloj.avanzar(time.Second)
	recuperada := e.peticion(http.MethodPost, "/api/salas/ZZZZZZ/jugadores", cuerpo, nil)
	if recuperada.Code != http.StatusNotFound {
		t.Fatalf("petición tras recargar cupo = %d, esperaba 404", recuperada.Code)
	}
}

func TestURLPublicaErroresYLogsSinCredenciales(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{})
	hostA, snapA := crearSalaJugadorPrueba(t, e)
	pinA := snapA.Sala.Pin
	carlos, snapCarlos := unirJugadorPrueba(t, e, pinA, `{"nombre":"Carlos","avatar":"gato"}`)
	observador, snapObs := unirObservadorPrueba(t, e, pinA)
	hostB, snapB := crearSalaPrueba(t, e,
		`{"modalidad":"anfitrion_director","perfil":null}`)
	pinB := snapB.Sala.Pin

	urls := []string{snapA.Sala.URLPublica, snapCarlos.Sala.URLPublica, snapObs.Sala.URLPublica, snapB.Sala.URLPublica}
	for _, u := range urls {
		if !strings.HasPrefix(u, "/j/") || strings.Contains(u, "sr_") {
			t.Fatalf("URL pública inválida: %q", u)
		}
	}

	credenciales := []string{hostA.Credencial, carlos.Credencial, observador.Credencial, hostB.Credencial}
	var errores [][]byte

	recDuplicado := e.peticion(http.MethodPost, "/api/salas/"+pinA+"/jugadores",
		`{"nombre":"carlos","avatar":"oso"}`, nil)
	esperarErrorPrueba(t, recDuplicado, http.StatusConflict, "nombre_duplicado")
	errores = append(errores, recDuplicado.Body.Bytes())

	recAjena := e.peticion(http.MethodPost, "/api/salas/"+pinB+"/reanudar", "", map[string]string{
		"Authorization": "Bearer " + hostA.Credencial,
	})
	esperarErrorPrueba(t, recAjena, http.StatusUnauthorized, "credencial_invalida")
	errores = append(errores, recAjena.Body.Bytes())

	recMala := e.peticion(http.MethodPost, "/api/salas/"+pinA+"/reanudar", "",
		map[string]string{"Authorization": "Bearer sr_" + strings.Repeat("Z", 43)})
	esperarErrorPrueba(t, recMala, http.StatusUnauthorized, "credencial_invalida")
	errores = append(errores, recMala.Body.Bytes())

	recGrande := e.peticion(http.MethodPost, "/api/salas/"+pinA+"/jugadores",
		`{"nombre":"`+strings.Repeat("x", 17*1024)+`","avatar":"gato"}`, nil)
	esperarErrorPrueba(t, recGrande, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande")
	errores = append(errores, recGrande.Body.Bytes())

	for _, cuerpo := range errores {
		noContieneCredencialPrueba(t, cuerpo, "error", credenciales...)
		if bytes.Contains(cuerpo, []byte("sr_")) {
			t.Fatalf("un error no debe llevar credenciales: %s", cuerpo)
		}
	}
	noContieneCredencialPrueba(t, e.logs.Bytes(), "logs", credenciales...)
	if bytes.Contains(e.logs.Bytes(), []byte("Bearer")) {
		t.Fatalf("los logs no deben contener cabeceras de autorización: %s", e.logs.String())
	}
	if bytes.Contains(e.logs.Bytes(), []byte(pinA)) || bytes.Contains(e.logs.Bytes(), []byte(pinB)) {
		t.Fatalf("los logs no deben incluir el PIN completo: %s", e.logs.String())
	}
	logs := e.logs.String()
	for _, esperado := range []string{
		"operacion=crear_sala",
		"operacion=alta_jugador",
		"operacion=alta_observador",
		"codigo=nombre_duplicado",
		"codigo=credencial_invalida",
		"codigo=cuerpo_demasiado_grande",
	} {
		if !strings.Contains(logs, esperado) {
			t.Fatalf("faltan metadatos %q en los logs: %s", esperado, logs)
		}
	}
}

func jsonIgual(a, b any) bool {
	da, errA := json.Marshal(a)
	db, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	return bytes.Equal(da, db)
}
