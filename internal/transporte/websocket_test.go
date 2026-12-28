package transporte

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

type eventoClienteWS struct {
	datos []byte
	err   error
}

type clienteWSPrueba struct {
	t           *testing.T
	conn        *websocket.Conn
	eventos     chan eventoClienteWS
	ultimoCrudo []byte
}

func dialWSPrueba(t *testing.T, srv *httptest.Server, pin, origen string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/salas/" + pin + "/ws"
	cabeceras := http.Header{}
	if origen != "" {
		cabeceras.Set("Origin", origen)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	return websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: cabeceras})
}

func nuevoClienteWSPrueba(t *testing.T, conn *websocket.Conn) *clienteWSPrueba {
	t.Helper()
	cliente := &clienteWSPrueba{
		t:       t,
		conn:    conn,
		eventos: make(chan eventoClienteWS, 128),
	}
	go func() {
		for {
			_, datos, err := conn.Read(context.Background())
			if err != nil {
				cliente.eventos <- eventoClienteWS{err: err}
				return
			}
			cliente.eventos <- eventoClienteWS{datos: datos}
		}
	}()
	t.Cleanup(func() { _ = conn.CloseNow() })
	return cliente
}

func conectarWSPrueba(t *testing.T, srv *httptest.Server, pin, credencial string) *clienteWSPrueba {
	t.Helper()
	conn, _, err := dialWSPrueba(t, srv, pin, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	cliente := nuevoClienteWSPrueba(t, conn)
	cliente.enviar(t, map[string]any{"tipo": "autenticar", "credencial": credencial})
	return cliente
}

func (c *clienteWSPrueba) enviar(t *testing.T, valor any) {
	t.Helper()
	datos, err := json.Marshal(valor)
	if err != nil {
		t.Fatalf("marshal comando: %v", err)
	}
	c.enviarCrudo(t, datos)
}

func (c *clienteWSPrueba) enviarCrudo(t *testing.T, datos []byte) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	if err := c.conn.Write(ctx, websocket.MessageText, datos); err != nil {
		t.Fatalf("write WS: %v", err)
	}
}

func (c *clienteWSPrueba) recibir(t *testing.T, timeout time.Duration) []byte {
	t.Helper()
	select {
	case ev := <-c.eventos:
		if ev.err != nil {
			t.Fatalf("cierre inesperado del WS: %v (código %d)", ev.err, websocket.CloseStatus(ev.err))
		}
		return ev.datos
	case <-time.After(timeout):
		t.Fatalf("timeout esperando mensaje del WS")
		return nil
	}
}

func (c *clienteWSPrueba) esperarCierre(t *testing.T, timeout time.Duration) websocket.StatusCode {
	t.Helper()
	select {
	case ev := <-c.eventos:
		if ev.err == nil {
			t.Fatalf("se esperaba cierre, llegó mensaje: %s", ev.datos)
		}
		return websocket.CloseStatus(ev.err)
	case <-time.After(timeout):
		t.Fatalf("timeout esperando cierre del WS")
		return 0
	}
}

func (c *clienteWSPrueba) sinMensaje(t *testing.T, espera time.Duration) {
	t.Helper()
	select {
	case ev := <-c.eventos:
		if ev.err != nil {
			t.Fatalf("cierre inesperado del WS: %v", ev.err)
		}
		t.Fatalf("mensaje inesperado del WS: %s", ev.datos)
	case <-time.After(espera):
	}
}

type sobreServidorWS struct {
	crudo        []byte
	tipo         string
	confirmacion *confirmacionWSPrueba
	snapshot     *dominio.Snapshot
	fallo        *errorWSPrueba
}

type confirmacionWSPrueba struct {
	Tipo     string  `json:"tipo"`
	ID       string  `json:"id"`
	Comando  string  `json:"comando"`
	RondaID  *string `json:"ronda_id"`
	Revision int     `json:"revision"`
}

type errorWSPrueba struct {
	Tipo         string  `json:"tipo"`
	ID           *string `json:"id"`
	Codigo       string  `json:"codigo"`
	Mensaje      string  `json:"mensaje"`
	Revision     *int    `json:"revision"`
	Reintentable bool    `json:"reintentable"`
}

func decodificarMensajeWS(t *testing.T, datos []byte) sobreServidorWS {
	t.Helper()
	if bytes.Contains(datos, []byte("sr_")) || bytes.Contains(datos, []byte(`"credencial":`)) {
		t.Fatalf("un mensaje del servidor no debe contener secretos: %s", datos)
	}
	var objeto map[string]json.RawMessage
	if err := json.Unmarshal(datos, &objeto); err != nil {
		t.Fatalf("mensaje WS no es JSON: %v (%s)", err, datos)
	}
	var tipo string
	if err := json.Unmarshal(objeto["tipo"], &tipo); err != nil {
		t.Fatalf("mensaje sin tipo: %s", datos)
	}
	sobre := sobreServidorWS{crudo: datos, tipo: tipo}
	switch tipo {
	case "snapshot":
		var snap dominio.Snapshot
		if err := json.Unmarshal(datos, &snap); err != nil {
			t.Fatalf("snapshot inválido: %v", err)
		}
		for _, prohibido := range []string{"votos", "total_votos", "abstenciones", "distribucion", "autor", "autores", "propuesto_por", "pendientes", "siguiente_pregunta"} {
			if _, existe := objeto[prohibido]; existe {
				t.Fatalf("snapshot contiene campo prohibido %q: %s", prohibido, datos)
			}
		}
		if snap.Revision < 1 || snap.Tipo != "snapshot" {
			t.Fatalf("snapshot incompleto: %s", datos)
		}
		if snap.Fase != dominio.FaseFinalizado {
			if _, existe := objeto["aciertos"]; existe {
				t.Fatalf("snapshot prematuro contiene aciertos: %s", datos)
			}
			if _, existe := objeto["puntos"]; existe {
				t.Fatalf("snapshot prematuro contiene puntos: %s", datos)
			}
			if bytes.Contains(datos, []byte(`"posicion"`)) {
				t.Fatalf("snapshot prematuro contiene posiciones: %s", datos)
			}
		}
		sobre.snapshot = &snap
	case "confirmacion":
		validarClavesExactasPrueba(t, datos, "confirmación WS", "tipo", "id", "comando", "ronda_id", "revision")
		var conf confirmacionWSPrueba
		if err := json.Unmarshal(datos, &conf); err != nil {
			t.Fatalf("confirmación inválida: %v", err)
		}
		sobre.confirmacion = &conf
	case "error":
		validarClavesExactasPrueba(t, datos, "error WS", "tipo", "id", "codigo", "mensaje", "revision", "reintentable")
		var fallo errorWSPrueba
		if err := json.Unmarshal(datos, &fallo); err != nil {
			t.Fatalf("error inválido: %v", err)
		}
		if fallo.Codigo == "" || strings.TrimSpace(fallo.Mensaje) == "" {
			t.Fatalf("error incompleto: %s", datos)
		}
		sobre.fallo = &fallo
	default:
		t.Fatalf("tipo de mensaje del servidor desconocido: %q", tipo)
	}
	return sobre
}

func (c *clienteWSPrueba) recibirMensaje(t *testing.T, timeout time.Duration) sobreServidorWS {
	t.Helper()
	datos := c.recibir(t, timeout)
	c.ultimoCrudo = datos
	return decodificarMensajeWS(t, datos)
}

func (c *clienteWSPrueba) recibirSnapshot(t *testing.T, revision int) *dominio.Snapshot {
	t.Helper()
	sobre := c.recibirMensaje(t, 2*time.Second)
	if sobre.tipo != "snapshot" || sobre.snapshot == nil {
		t.Fatalf("se esperaba snapshot revisión %d, llegó %s", revision, sobre.crudo)
	}
	if sobre.snapshot.Revision != revision {
		t.Fatalf("revisión = %d, esperaba %d: %s", sobre.snapshot.Revision, revision, sobre.crudo)
	}
	return sobre.snapshot
}

func (c *clienteWSPrueba) recibirConfirmacion(t *testing.T, id string, revision int) *confirmacionWSPrueba {
	t.Helper()
	sobre := c.recibirMensaje(t, 2*time.Second)
	if sobre.tipo != "confirmacion" || sobre.confirmacion == nil {
		t.Fatalf("se esperaba confirmación %q, llegó %s", id, sobre.crudo)
	}
	if sobre.confirmacion.ID != id || sobre.confirmacion.Revision != revision {
		t.Fatalf("confirmación = %+v, esperaba id=%q revision=%d", sobre.confirmacion, id, revision)
	}
	return sobre.confirmacion
}

func (c *clienteWSPrueba) recibirError(t *testing.T, codigo string) *errorWSPrueba {
	t.Helper()
	sobre := c.recibirMensaje(t, 2*time.Second)
	if sobre.tipo != "error" || sobre.fallo == nil {
		t.Fatalf("se esperaba error %q, llegó %s", codigo, sobre.crudo)
	}
	if sobre.fallo.Codigo != codigo {
		t.Fatalf("código de error = %q, esperaba %q: %s", sobre.fallo.Codigo, codigo, sobre.crudo)
	}
	return sobre.fallo
}

func comandoWS(id, nombre string, rondaID any, version int, datos map[string]any) map[string]any {
	if datos == nil {
		datos = map[string]any{}
	}
	return map[string]any{
		"tipo":     "comando",
		"id":       id,
		"nombre":   nombre,
		"ronda_id": rondaID,
		"version":  version,
		"datos":    datos,
	}
}

func TestOrigenWebSocketDetrasDeTunelTLS(t *testing.T) {
	casos := []struct {
		nombre  string
		origen  string
		proto   string
		permite bool
	}{
		{nombre: "http directo", origen: "http://salon.example", permite: true},
		{nombre: "https con túnel", origen: "https://salon.example", proto: "https", permite: true},
		{nombre: "https con túnel en mayúsculas", origen: "https://salon.example", proto: "HTTPS", permite: true},
		{nombre: "https con cadena de proxies", origen: "https://salon.example", proto: "https, http", permite: true},
		{nombre: "https sin túnel", origen: "https://salon.example", permite: false},
		{nombre: "http con túnel https", origen: "http://salon.example", proto: "https", permite: false},
		{nombre: "host ajeno con túnel", origen: "https://ajeno.example", proto: "https", permite: false},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://salon.example/api/salas/ABC123/ws", nil)
			req.Host = "salon.example"
			req.Header.Set("Origin", caso.origen)
			if caso.proto != "" {
				req.Header.Set("X-Forwarded-Proto", caso.proto)
			}
			if got := origenPermitidoWebSocket(req); got != caso.permite {
				t.Fatalf("origenPermitidoWebSocket = %v, esperaba %v", got, caso.permite)
			}
		})
	}
}

func TestWebSocketOrigenAutenticacionYRechazos(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{TiempoAutenticacion: 120 * time.Millisecond})
	srv := httptest.NewServer(e.handler)
	defer srv.Close()

	host, snapA := crearSalaJugadorPrueba(t, e)
	pinA := snapA.Sala.Pin
	_, snapB := crearSalaPrueba(t, e, `{"modalidad":"anfitrion_director"}`)
	pinB := snapB.Sala.Pin

	// Origen ajeno rechazado con 403 y cuerpo vacío antes de abrir.
	urlHTTP := srv.URL + "/api/salas/" + pinA + "/ws"
	req, err := http.NewRequest(http.MethodGet, urlHTTP, nil)
	if err != nil {
		t.Fatalf("crear petición: %v", err)
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	req.Header.Set("Origin", "http://ajeno.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET ws con origen ajeno: %v", err)
	}
	cuerpo, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("origen ajeno = %d, esperaba 403", resp.StatusCode)
	}
	if len(cuerpo) != 0 {
		t.Fatalf("origen ajeno debe tener cuerpo vacío, llegó %q", cuerpo)
	}

	// Sin autenticación en el plazo: cierre 4408.
	conn, _, err := dialWSPrueba(t, srv, pinA, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	cliente := nuevoClienteWSPrueba(t, conn)
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 4408 {
		t.Fatalf("cierre por falta de autenticación = %d, esperaba 4408", codigo)
	}

	// Credencial desconocida con formato válido: error y cierre 4401.
	conn, _, err = dialWSPrueba(t, srv, pinA, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	cliente = nuevoClienteWSPrueba(t, conn)
	cliente.enviar(t, map[string]any{"tipo": "autenticar", "credencial": "sr_" + strings.Repeat("Z", 43)})
	fallo := cliente.recibirError(t, "credencial_invalida")
	if fallo.ID != nil || fallo.Revision != nil || fallo.Reintentable {
		t.Fatalf("error de credencial desconocida = %+v", fallo)
	}
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 4401 {
		t.Fatalf("cierre por credencial desconocida = %d, esperaba 4401", codigo)
	}

	// Credencial de otra sala: 4401.
	cliente = conectarWSPrueba(t, srv, pinB, host.Credencial)
	cliente.recibirError(t, "credencial_invalida")
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 4401 {
		t.Fatalf("cierre por credencial ajena = %d, esperaba 4401", codigo)
	}

	// Frame distinto de autenticar antes de autenticar: no_autenticado y 4401.
	conn, _, err = dialWSPrueba(t, srv, pinA, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	cliente = nuevoClienteWSPrueba(t, conn)
	cliente.enviar(t, comandoWS("cmd-1", "iniciar_partida", nil, 0, nil))
	cliente.recibirError(t, "no_autenticado")
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 4401 {
		t.Fatalf("cierre por frame antes de autenticar = %d, esperaba 4401", codigo)
	}

	// JSON mal formado en el primer frame: formato_invalido y cierre 4401.
	conn, _, err = dialWSPrueba(t, srv, pinA, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	cliente = nuevoClienteWSPrueba(t, conn)
	cliente.enviarCrudo(t, []byte(`{"tipo":"autenticar"`))
	cliente.recibirError(t, "formato_invalido")
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 4401 {
		t.Fatalf("cierre por autenticación mal formada = %d, esperaba 4401", codigo)
	}

	// Sala inexistente: error sala_no_encontrada y cierre 4404.
	pinInexistente := "ZZZZZZ"
	for {
		if _, existe := e.registro.Obtener(pinInexistente); !existe {
			break
		}
		pinInexistente = "YYYYYY"
	}
	cliente = conectarWSPrueba(t, srv, pinInexistente, host.Credencial)
	cliente.recibirError(t, "sala_no_encontrada")
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 4404 {
		t.Fatalf("cierre por sala inexistente = %d, esperaba 4404", codigo)
	}

	// Frame sobredimensionado antes de autenticar: cierre 1009.
	conn, _, err = dialWSPrueba(t, srv, pinA, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	cliente = nuevoClienteWSPrueba(t, conn)
	grande := append([]byte(`{"tipo":"autenticar","credencial":"`), bytes.Repeat([]byte("A"), limiteMensajeWebSocket)...)
	grande = append(grande, []byte(`"}`)...)
	cliente.enviarCrudo(t, grande)
	if codigo := cliente.esperarCierre(t, 2*time.Second); codigo != 1009 {
		t.Fatalf("cierre por mensaje sobredimensionado = %d, esperaba 1009", codigo)
	}

	logs := e.logs.String()
	for _, secreto := range []string{host.Credencial, pinA, pinB, "Bearer", "sr_"} {
		if secreto != "" && strings.Contains(logs, secreto) {
			t.Fatalf("los logs del WS no deben contener %q: %s", secreto, logs)
		}
	}
	if !strings.Contains(logs, "operacion=websocket") {
		t.Fatalf("faltan metadatos de websocket en los logs: %s", logs)
	}
}

func TestWebSocketComandosIdempotenciaPrivacidadYReemplazo(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{TiempoAutenticacion: time.Second})
	srv := httptest.NewServer(e.handler)
	defer srv.Close()

	host, snapHost := crearSalaPrueba(t, e,
		`{"modalidad":"anfitrion_jugador","temporizador_s":null,"perfil":{"nombre":"Héctor","avatar":"zorro"}}`)
	pin := snapHost.Sala.Pin
	carlos, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Carlos","avatar":"gato"}`)
	maria, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"María","avatar":"lechuza"}`)
	pablo, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Pablo","avatar":"oso"}`)
	observador, _ := unirObservadorPrueba(t, e, pin)

	wsHost := conectarWSPrueba(t, srv, pin, host.Credencial)
	wsCarlos := conectarWSPrueba(t, srv, pin, carlos.Credencial)
	wsMaria := conectarWSPrueba(t, srv, pin, maria.Credencial)
	wsPablo := conectarWSPrueba(t, srv, pin, pablo.Credencial)
	wsObs := conectarWSPrueba(t, srv, pin, observador.Credencial)

	inicialHost := wsHost.recibirSnapshot(t, 5)
	if inicialHost.Fase != dominio.FaseLobby || inicialHost.Tu.Rol != dominio.RolAnfitrionJugador || len(inicialHost.Lobby.Jugadores) != 4 {
		t.Fatalf("snapshot inicial del anfitrión inesperado: %+v", inicialHost)
	}
	if snap := wsCarlos.recibirSnapshot(t, 5); snap.Tu.Rol != dominio.RolJugador || snap.Tu.Jugador == nil || snap.Tu.Jugador.Nombre != "Carlos" {
		t.Fatalf("snapshot inicial de Carlos inesperado: %+v", snap.Tu)
	}
	if snap := wsMaria.recibirSnapshot(t, 5); snap.Tu.Rol != dominio.RolJugador || snap.Tu.Jugador == nil || snap.Tu.Jugador.Nombre != "María" {
		t.Fatalf("snapshot inicial de María inesperado: %+v", snap.Tu)
	}
	if snap := wsPablo.recibirSnapshot(t, 5); snap.Tu.Rol != dominio.RolJugador || snap.Tu.Jugador == nil || snap.Tu.Jugador.Nombre != "Pablo" {
		t.Fatalf("snapshot inicial de Pablo inesperado: %+v", snap.Tu)
	}
	if snap := wsObs.recibirSnapshot(t, 5); snap.Tu.Rol != dominio.RolObservador || snap.Tu.Jugador != nil || snap.Tu.Controles != nil || snap.Tu.PuedeAportar {
		t.Fatalf("snapshot inicial del observador inesperado: %+v", snap.Tu)
	}

	// Inicio de partida por el anfitrión (revisión 6).
	wsHost.enviar(t, comandoWS("iniciar-1", "iniciar_partida", nil, 5, nil))
	wsHost.recibirConfirmacion(t, "iniciar-1", 6)
	ronda1 := wsHost.recibirSnapshot(t, 6)
	if ronda1.Fase != dominio.FaseTurnoAbierto || ronda1.Ronda == nil || ronda1.Ronda.ID != "r-1" || len(ronda1.Ronda.Candidatos) != 4 {
		t.Fatalf("ronda 1 inesperada: %+v", ronda1)
	}
	for cliente, nombre := range map[*clienteWSPrueba]string{
		wsCarlos: "Carlos", wsMaria: "María", wsPablo: "Pablo", wsObs: "observador",
	} {
		snap := cliente.recibirSnapshot(t, 6)
		if snap.Fase != dominio.FaseTurnoAbierto || snap.Ronda == nil || snap.Ronda.ID != "r-1" {
			t.Fatalf("%s no recibió la ronda 1: %+v", nombre, snap)
		}
		if snap.Tu.Voto != nil {
			t.Fatalf("%s no debe ver votos al abrir la ronda", nombre)
		}
	}
	candidatos := ronda1.Ronda.Candidatos
	if len(candidatos) != 4 {
		t.Fatalf("candidatos = %+v", candidatos)
	}

	// Jugador y observador intentan controlar: permiso_denegado sin cambios.
	wsObs.enviar(t, comandoWS("obs-pausa", "pausar", "r-1", 6, nil))
	if fallo := wsObs.recibirError(t, "permiso_denegado"); fallo.ID == nil || *fallo.ID != "obs-pausa" || fallo.Revision == nil || *fallo.Revision != 6 || fallo.Reintentable {
		t.Fatalf("error de observador inesperado: %+v", fallo)
	}
	wsCarlos.enviar(t, comandoWS("carlos-pausa", "pausar", "r-1", 6, nil))
	if fallo := wsCarlos.recibirError(t, "permiso_denegado"); fallo.ID == nil || *fallo.ID != "carlos-pausa" || fallo.Revision == nil || *fallo.Revision != 6 {
		t.Fatalf("error de jugador inesperado: %+v", fallo)
	}
	// Intento de inyectar un rol en el payload: campo desconocido -> formato_invalido.
	conRol := comandoWS("obs-rol", "iniciar_partida", nil, 6, nil)
	conRol["rol"] = "anfitrion_jugador"
	wsObs.enviar(t, conRol)
	if fallo := wsObs.recibirError(t, "formato_invalido"); fallo.ID != nil || fallo.Revision == nil || *fallo.Revision != 6 {
		t.Fatalf("error de campo desconocido inesperado: %+v", fallo)
	}
	wsObs.enviar(t, comandoWS("obs-votar", "votar", "r-1", 6, map[string]any{"candidato_id": candidatos[0].ID}))
	wsObs.recibirError(t, "permiso_denegado")
	if estado, err := e.registro.Obtener(pin); err {
		actual, _ := estado.Estado()
		if actual.Revision != 6 {
			t.Fatalf("los comandos rechazados alteraron la revisión: %d", actual.Revision)
		}
	}

	// Voto de Carlos (revisión 7): confirmación privada y snapshot propio.
	wsCarlos.enviar(t, comandoWS("voto-1", "votar", "r-1", 6, map[string]any{"candidato_id": candidatos[2].ID}))
	conf := wsCarlos.recibirConfirmacion(t, "voto-1", 7)
	if conf.Comando != "votar" || conf.RondaID == nil || *conf.RondaID != "r-1" {
		t.Fatalf("confirmación de voto inesperada: %+v", conf)
	}
	snapVoto := wsCarlos.recibirSnapshot(t, 7)
	if snapVoto.Tu.Voto == nil || snapVoto.Tu.Voto.RondaID != "r-1" || snapVoto.Tu.Voto.CandidatoID != candidatos[2].ID {
		t.Fatalf("el votante debe ver su voto propio: %+v", snapVoto.Tu.Voto)
	}
	if snapVoto.Progreso == nil || *snapVoto.Progreso != (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}) {
		t.Fatalf("progreso agregado del votante inesperado: %+v", snapVoto.Progreso)
	}
	for cliente, nombre := range map[*clienteWSPrueba]string{wsHost: "Héctor", wsMaria: "María", wsPablo: "Pablo", wsObs: "observador"} {
		snap := cliente.recibirSnapshot(t, 7)
		if snap.Tu.Voto != nil {
			t.Fatalf("%s no debe recibir el voto de Carlos: %+v", nombre, snap.Tu.Voto)
		}
		if snap.Progreso == nil || *snap.Progreso != (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}) {
			t.Fatalf("%s debe recibir solo el progreso agregado: %+v", nombre, snap.Progreso)
		}
		if bytes.Contains(cliente.ultimoCrudo, []byte(`"candidato_id"`)) {
			t.Fatalf("%s recibió un candidato_id de voto ajeno", nombre)
		}
	}

	// Cambio de voto al anfitrión (revisión 8).
	wsCarlos.enviar(t, comandoWS("cambio-1", "cambiar_voto", "r-1", 7, map[string]any{"candidato_id": candidatos[0].ID}))
	wsCarlos.recibirConfirmacion(t, "cambio-1", 8)
	snapCambio := wsCarlos.recibirSnapshot(t, 8)
	if snapCambio.Tu.Voto == nil || snapCambio.Tu.Voto.CandidatoID != candidatos[0].ID {
		t.Fatalf("el voto cambiado no se refleja: %+v", snapCambio.Tu.Voto)
	}
	if snapCambio.Progreso == nil || *snapCambio.Progreso != (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}) {
		t.Fatalf("el cambio de voto no debe duplicar el progreso: %+v", snapCambio.Progreso)
	}
	for cliente := range map[*clienteWSPrueba]bool{wsHost: true, wsMaria: true, wsPablo: true, wsObs: true} {
		snap := cliente.recibirSnapshot(t, 8)
		if snap.Tu.Voto != nil {
			t.Fatalf("otro cliente recibió el voto cambiado: %+v", snap.Tu.Voto)
		}
		if snap.Progreso == nil || *snap.Progreso != (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}) {
			t.Fatalf("progreso agregado tras el cambio inesperado: %+v", snap.Progreso)
		}
	}

	// No-op de cambiar_voto al mismo candidato: confirmación sin snapshot nuevo.
	wsCarlos.enviar(t, comandoWS("cambio-noop", "cambiar_voto", "r-1", 8, map[string]any{"candidato_id": candidatos[0].ID}))
	wsCarlos.recibirConfirmacion(t, "cambio-noop", 8)
	wsCarlos.sinMensaje(t, 80*time.Millisecond)
	wsObs.sinMensaje(t, 20*time.Millisecond)

	// Reintento idempotente del primer voto: misma confirmación, sin reaplicar.
	wsCarlos.enviar(t, comandoWS("voto-1", "votar", "r-1", 6, map[string]any{"candidato_id": candidatos[2].ID}))
	replay := wsCarlos.recibirConfirmacion(t, "voto-1", 7)
	if replay.Comando != "votar" {
		t.Fatalf("replay inesperado: %+v", replay)
	}
	wsCarlos.sinMensaje(t, 80*time.Millisecond)
	if snap := reanudarPrueba(t, e, pin, carlos.Credencial); snap.Revision != 8 || snap.Tu.Voto == nil || snap.Tu.Voto.CandidatoID != candidatos[0].ID {
		t.Fatalf("el reintento idempotente duplicó o cambió el voto: revision=%d voto=%+v", snap.Revision, snap.Tu.Voto)
	}

	// Reutilizar el id con otro contenido: id_reutilizado.
	wsCarlos.enviar(t, comandoWS("voto-1", "votar", "r-1", 8, map[string]any{"candidato_id": candidatos[3].ID}))
	if fallo := wsCarlos.recibirError(t, "id_reutilizado"); fallo.ID == nil || *fallo.ID != "voto-1" || fallo.Revision == nil || *fallo.Revision != 8 {
		t.Fatalf("error de id reutilizado inesperado: %+v", fallo)
	}

	// Versión futura y negativa: version_invalida con id y revisión actual.
	wsCarlos.enviar(t, comandoWS("ver-futura", "cambiar_voto", "r-1", 99, map[string]any{"candidato_id": candidatos[2].ID}))
	if fallo := wsCarlos.recibirError(t, "version_invalida"); fallo.ID == nil || *fallo.ID != "ver-futura" || fallo.Revision == nil || *fallo.Revision != 8 {
		t.Fatalf("error de versión futura inesperado: %+v", fallo)
	}
	wsCarlos.enviar(t, comandoWS("ver-negativa", "cambiar_voto", "r-1", -1, map[string]any{"candidato_id": candidatos[2].ID}))
	if fallo := wsCarlos.recibirError(t, "version_invalida"); fallo.ID == nil || *fallo.ID != "ver-negativa" {
		t.Fatalf("error de versión negativa inesperado: %+v", fallo)
	}

	// JSON mal formado tras autenticar no cierra la conexión y no altera estado.
	wsCarlos.enviarCrudo(t, []byte(`{"tipo":"comando"`))
	if fallo := wsCarlos.recibirError(t, "formato_invalido"); fallo.ID != nil || fallo.Revision == nil || *fallo.Revision != 8 {
		t.Fatalf("error de JSON mal formado inesperado: %+v", fallo)
	}

	// Versión vieja (menor que la revisión) no rechaza: se aplica y el snapshot
	// lleva la revisión vigente (revisión 9).
	wsCarlos.enviar(t, comandoWS("cambio-stale", "cambiar_voto", "r-1", 1, map[string]any{"candidato_id": candidatos[2].ID}))
	wsCarlos.recibirConfirmacion(t, "cambio-stale", 9)
	if snap := wsCarlos.recibirSnapshot(t, 9); snap.Tu.Voto == nil || snap.Tu.Voto.CandidatoID != candidatos[2].ID {
		t.Fatalf("versión vieja no aplicó el cambio: %+v", snap.Tu.Voto)
	}
	for cliente := range map[*clienteWSPrueba]bool{wsHost: true, wsMaria: true, wsPablo: true, wsObs: true} {
		cliente.recibirSnapshot(t, 9)
	}

	// Votos finales para el podio: Carlos -> Héctor (10), María -> Héctor (11),
	// Pablo -> María (12), Héctor -> Carlos (13). Cuatro candidatos y solo tres
	// en el podio: Pablo queda fuera.
	wsCarlos.enviar(t, comandoWS("carlos-final", "cambiar_voto", "r-1", 9, map[string]any{"candidato_id": candidatos[0].ID}))
	wsCarlos.recibirConfirmacion(t, "carlos-final", 10)
	wsCarlos.recibirSnapshot(t, 10)
	for _, c := range []*clienteWSPrueba{wsHost, wsMaria, wsPablo, wsObs} {
		c.recibirSnapshot(t, 10)
	}
	wsMaria.enviar(t, comandoWS("maria-voto", "votar", "r-1", 10, map[string]any{"candidato_id": candidatos[0].ID}))
	wsMaria.recibirConfirmacion(t, "maria-voto", 11)
	wsMaria.recibirSnapshot(t, 11)
	for _, c := range []*clienteWSPrueba{wsHost, wsCarlos, wsPablo, wsObs} {
		c.recibirSnapshot(t, 11)
	}
	wsPablo.enviar(t, comandoWS("pablo-voto", "votar", "r-1", 11, map[string]any{"candidato_id": candidatos[2].ID}))
	wsPablo.recibirConfirmacion(t, "pablo-voto", 12)
	wsPablo.recibirSnapshot(t, 12)
	for _, c := range []*clienteWSPrueba{wsHost, wsCarlos, wsMaria, wsObs} {
		c.recibirSnapshot(t, 12)
	}
	wsHost.enviar(t, comandoWS("host-voto", "votar", "r-1", 12, map[string]any{"candidato_id": candidatos[1].ID}))
	wsHost.recibirConfirmacion(t, "host-voto", 13)
	wsHost.recibirSnapshot(t, 13)
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsPablo, wsObs} {
		c.recibirSnapshot(t, 13)
	}

	// Cierre manual (revisión 14): resultado solo agregado, sin votos ni ranking.
	wsHost.enviar(t, comandoWS("cierre-1", "cerrar_ronda", "r-1", 13, nil))
	wsHost.recibirConfirmacion(t, "cierre-1", 14)
	resultadoHost := wsHost.recibirSnapshot(t, 14)
	if resultadoHost.Fase != dominio.FaseResultado || resultadoHost.Resultado == nil || resultadoHost.Ronda != nil || resultadoHost.Plazo != nil || resultadoHost.Tu.Voto != nil {
		t.Fatalf("snapshot de resultado inesperado: %+v", resultadoHost)
	}
	podio := resultadoHost.Resultado.Podio
	if len(podio) == 0 || len(podio) > 3 {
		t.Fatalf("podio fuera de rango: %+v", podio)
	}
	if len(podio) != 3 || podio[0].Nombre != "Héctor" || podio[0].Porcentaje != 50 ||
		podio[1].Nombre != "Carlos" || podio[1].Porcentaje != 25 ||
		podio[2].Nombre != "María" || podio[2].Porcentaje != 25 {
		t.Fatalf("podio inesperado: %+v", podio)
	}
	if bytes.Contains(wsHost.ultimoCrudo, []byte("Pablo")) {
		t.Fatalf("el resultado incluye a un participante fuera del podio")
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsPablo, wsObs} {
		snap := c.recibirSnapshot(t, 14)
		if snap.Fase != dominio.FaseResultado || snap.Resultado == nil || len(snap.Resultado.Podio) != 3 || snap.Tu.Voto != nil {
			t.Fatalf("resultado recibido por otro rol inesperado: %+v", snap)
		}
	}

	// Avance a la ronda 2 (revisión 15) y finalización durante la ronda (16).
	wsHost.enviar(t, comandoWS("siguiente-1", "siguiente", nil, 14, nil))
	wsHost.recibirConfirmacion(t, "siguiente-1", 15)
	siguienteHost := wsHost.recibirSnapshot(t, 15)
	if siguienteHost.Fase != dominio.FaseTurnoAbierto || siguienteHost.Ronda == nil || siguienteHost.Ronda.ID == "r-1" || siguienteHost.Ronda.Numero != 2 {
		t.Fatalf("avance de ronda inesperado: %+v", siguienteHost)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsPablo, wsObs} {
		snap := c.recibirSnapshot(t, 15)
		if snap.Fase != dominio.FaseTurnoAbierto || snap.Ronda == nil || snap.Ronda.Numero != 2 {
			t.Fatalf("avance de ronda no recibido: %+v", snap)
		}
	}

	wsHost.enviar(t, comandoWS("fin-1", "finalizar", nil, 15, nil))
	wsHost.recibirConfirmacion(t, "fin-1", 16)
	finalHost := wsHost.recibirSnapshot(t, 16)
	if finalHost.Fase != dominio.FaseFinalizado || finalHost.Clasificacion == nil || len(finalHost.Clasificacion) != 4 || finalHost.Resultado != nil || finalHost.Ronda != nil {
		t.Fatalf("snapshot final inesperado: %+v", finalHost)
	}
	if finalHost.Clasificacion[0].Nombre != "Carlos" || finalHost.Clasificacion[0].Posicion != 1 || finalHost.Clasificacion[0].Aciertos != 1 {
		t.Fatalf("clasificación final inesperada: %+v", finalHost.Clasificacion)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsPablo, wsObs} {
		snap := c.recibirSnapshot(t, 16)
		if snap.Fase != dominio.FaseFinalizado || snap.Clasificacion == nil || len(snap.Clasificacion) != 4 {
			t.Fatalf("clasificación final no recibida: %+v", snap)
		}
		if !jsonIgual(snap.Clasificacion, finalHost.Clasificacion) {
			t.Fatalf("la clasificación final difiere por rol: %+v vs %+v", snap.Clasificacion, finalHost.Clasificacion)
		}
	}

	// Reemplazo de conexión: la anterior se cierra con 4409 y la nueva recibe
	// el snapshot actual; el socket viejo no puede seguir actuando.
	nuevoCarlos := conectarWSPrueba(t, srv, pin, carlos.Credencial)
	if codigo := wsCarlos.esperarCierre(t, 2*time.Second); codigo != 4409 {
		t.Fatalf("cierre de conexión reemplazada = %d, esperaba 4409", codigo)
	}
	if snap := nuevoCarlos.recibirSnapshot(t, 16); snap.Fase != dominio.FaseFinalizado {
		t.Fatalf("la conexión nueva no recibió el snapshot actual: %+v", snap)
	}
	if _, err := e.registro.Obtener(pin); !err {
		t.Fatalf("la sala debía seguir viva")
	}

	// Frame sobredimensionado tras autenticar: cierre 1009 y estado intacto.
	connGrande, _, err := dialWSPrueba(t, srv, pin, srv.URL)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	clienteGrande := nuevoClienteWSPrueba(t, connGrande)
	clienteGrande.enviar(t, map[string]any{"tipo": "autenticar", "credencial": host.Credencial})
	// Reemplaza la conexión del anfitrión; consumimos su cierre 4409.
	if codigo := wsHost.esperarCierre(t, 2*time.Second); codigo != 4409 {
		t.Fatalf("cierre del anfitrión reemplazado = %d, esperaba 4409", codigo)
	}
	clienteGrande.recibirSnapshot(t, 16)
	enorme := append([]byte(`{"tipo":"comando","id":"grande","nombre":"finalizar","ronda_id":null,"version":16,"datos":{"texto":"`),
		bytes.Repeat([]byte("x"), limiteMensajeWebSocket)...)
	enorme = append(enorme, []byte(`"}}`)...)
	clienteGrande.enviarCrudo(t, enorme)
	if codigo := clienteGrande.esperarCierre(t, 2*time.Second); codigo != 1009 {
		t.Fatalf("cierre por frame sobredimensionado = %d, esperaba 1009", codigo)
	}
	if snap := reanudarPrueba(t, e, pin, carlos.Credencial); snap.Revision != 16 || snap.Fase != dominio.FaseFinalizado {
		t.Fatalf("el frame sobredimensionado alteró el estado: %+v", snap)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsPablo, wsObs, nuevoCarlos} {
		c.sinMensaje(t, 20*time.Millisecond)
	}
}

func TestWebSocketCaidaHostPausaReconexionYReemplazo(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{TiempoAutenticacion: time.Second})
	srv := httptest.NewServer(e.handler)
	defer srv.Close()

	host, snapHost := crearSalaPrueba(t, e,
		`{"modalidad":"anfitrion_jugador","temporizador_s":30,"perfil":{"nombre":"Héctor","avatar":"zorro"}}`)
	pin := snapHost.Sala.Pin
	carlos, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Carlos","avatar":"gato"}`)
	maria, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"María","avatar":"lechuza"}`)
	observador, _ := unirObservadorPrueba(t, e, pin)

	wsHost := conectarWSPrueba(t, srv, pin, host.Credencial)
	wsCarlos := conectarWSPrueba(t, srv, pin, carlos.Credencial)
	wsMaria := conectarWSPrueba(t, srv, pin, maria.Credencial)
	wsObs := conectarWSPrueba(t, srv, pin, observador.Credencial)
	wsHost.recibirSnapshot(t, 4)
	wsCarlos.recibirSnapshot(t, 4)
	wsMaria.recibirSnapshot(t, 4)
	wsObs.recibirSnapshot(t, 4)

	// Inicio de dron temporizada (revisión 5) y voto del anfitrión (6).
	wsHost.enviar(t, comandoWS("iniciar", "iniciar_partida", nil, 4, nil))
	wsHost.recibirConfirmacion(t, "iniciar", 5)
	ronda := wsHost.recibirSnapshot(t, 5)
	if ronda.Fase != dominio.FaseTurnoAbierto || ronda.Ronda == nil {
		t.Fatalf("ronda inesperada: %+v", ronda)
	}
	rondaID := ronda.Ronda.ID
	candidato := ronda.Ronda.Candidatos[1].ID
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsObs} {
		c.recibirSnapshot(t, 5)
	}
	wsHost.enviar(t, comandoWS("voto-host", "votar", rondaID, 5, map[string]any{"candidato_id": candidato}))
	wsHost.recibirConfirmacion(t, "voto-host", 6)
	wsHost.recibirSnapshot(t, 6)
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsObs} {
		c.recibirSnapshot(t, 6)
	}

	// Avanza el reloj inyectado y cae la conexión del anfitrión: pausa
	// automática con el restante congelado (revisión 7).
	e.reloj.avanzar(5 * time.Second)
	if err := wsHost.conn.CloseNow(); err != nil {
		t.Fatalf("cerrar WS del host: %v", err)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsObs} {
		snap := c.recibirSnapshot(t, 7)
		if snap.Fase != dominio.FasePausa || !snap.Pausa.Activa || snap.Plazo == nil ||
			snap.Plazo.VenceEn != nil || snap.Plazo.RestanteMS == nil || *snap.Plazo.RestanteMS != 25000 {
			t.Fatalf("pausa automática inesperada para %s: %+v plazo=%+v", c.t.Name(), snap, snap.Plazo)
		}
		if snap.Tu.Rol != dominio.RolObservador || snap.Tu.Controles != nil {
			if snap.Tu.PuedeVotar {
				t.Fatalf("un jugador no debe poder votar en pausa: %+v", snap.Tu)
			}
		}
	}
	// La reconexión del anfitrión devuelve la pausa con el mismo restante y su
	// voto previo; no reanuda sola (revisión 8).
	wsHostNuevo := conectarWSPrueba(t, srv, pin, host.Credencial)
	snapReconectado := wsHostNuevo.recibirSnapshot(t, 8)
	if snapReconectado.Fase != dominio.FasePausa || snapReconectado.Plazo == nil ||
		snapReconectado.Plazo.RestanteMS == nil || *snapReconectado.Plazo.RestanteMS != 25000 ||
		snapReconectado.Tu.Voto == nil || snapReconectado.Tu.Voto.CandidatoID != candidato ||
		snapReconectado.Tu.Controles == nil || !snapReconectado.Tu.Controles.Reanudar {
		t.Fatalf("reconexión del host inesperada: %+v tu=%+v", snapReconectado, snapReconectado.Tu)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsObs} {
		c.recibirSnapshot(t, 8)
	}

	// Reanudación manual: el restante sigue siendo 25 s y no se reinicia a 30.
	wsHostNuevo.enviar(t, comandoWS("reanudar", "reanudar", rondaID, 8, nil))
	wsHostNuevo.recibirConfirmacion(t, "reanudar", 9)
	snapReanudado := wsHostNuevo.recibirSnapshot(t, 9)
	if snapReanudado.Fase != dominio.FaseTurnoAbierto || snapReanudado.Plazo == nil ||
		snapReanudado.Plazo.VenceEn == nil || snapReanudado.Plazo.RestanteMS == nil ||
		*snapReanudado.Plazo.RestanteMS != 25000 {
		t.Fatalf("reanudación manual inesperada: %+v plazo=%+v", snapReanudado, snapReanudado.Plazo)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsObs} {
		c.recibirSnapshot(t, 9)
	}

	// Sustitución de conexión: el socket viejo se cierra con 4409 y su cierre
	// tardío no expulsa a la nueva ni pausa la sala.
	wsHostReemplazo := conectarWSPrueba(t, srv, pin, host.Credencial)
	if codigo := wsHostNuevo.esperarCierre(t, 2*time.Second); codigo != 4409 {
		t.Fatalf("cierre del host reemplazado = %d, esperaba 4409", codigo)
	}
	if snap := wsHostReemplazo.recibirSnapshot(t, 9); snap.Fase != dominio.FaseTurnoAbierto || snap.Tu.Rol != dominio.RolAnfitrionJugador {
		t.Fatalf("la conexión nueva del host no recibió la vista actual: %+v", snap)
	}
	time.Sleep(60 * time.Millisecond)
	wsHostReemplazo.enviar(t, comandoWS("pausa-manual", "pausar", rondaID, 9, nil))
	wsHostReemplazo.recibirConfirmacion(t, "pausa-manual", 10)
	snapPausa := wsHostReemplazo.recibirSnapshot(t, 10)
	if snapPausa.Fase != dominio.FasePausa || snapPausa.Tu.Rol != dominio.RolAnfitrionJugador {
		t.Fatalf("el cierre tardío del socket viejo afectó a la conexión nueva: %+v", snapPausa)
	}
	for _, c := range []*clienteWSPrueba{wsCarlos, wsMaria, wsObs} {
		c.recibirSnapshot(t, 10)
	}

	// Un observador no puede convertirse en anfitrión inyectando un rol.
	conn, _, err := dialWSPrueba(t, srv, pin, srv.URL)
	if err != nil {
		t.Fatalf("dial WS del observador: %v", err)
	}
	clienteObs := nuevoClienteWSPrueba(t, conn)
	clienteObs.enviar(t, map[string]any{
		"tipo":       "autenticar",
		"credencial": observador.Credencial,
		"rol":        "anfitrion_jugador",
	})
	clienteObs.recibirError(t, "formato_invalido")
	if codigo := clienteObs.esperarCierre(t, 2*time.Second); codigo != 4401 {
		t.Fatalf("cierre por rol inyectado = %d, esperaba 4401", codigo)
	}
	_ = host
}

func TestWebSocketBajasYReconexionEnLobbyAfectanInicio(t *testing.T) {
	e := nuevoEntornoPrueba(t, Opciones{TiempoAutenticacion: time.Second})
	srv := httptest.NewServer(e.handler)
	defer srv.Close()

	host, hostSnap := crearSalaPrueba(t, e,
		`{"modalidad":"anfitrion_jugador","perfil":{"nombre":"Héctor","avatar":"zorro"}}`)
	pin := hostSnap.Sala.Pin
	ana, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Ana","avatar":"gato"}`)
	bruno, _ := unirJugadorPrueba(t, e, pin, `{"nombre":"Bruno","avatar":"buho"}`)
	obs1, _ := unirObservadorPrueba(t, e, pin)
	obs2, _ := unirObservadorPrueba(t, e, pin)

	wsHost := conectarWSPrueba(t, srv, pin, host.Credencial)
	wsAna := conectarWSPrueba(t, srv, pin, ana.Credencial)
	wsBruno := conectarWSPrueba(t, srv, pin, bruno.Credencial)
	wsObs1 := conectarWSPrueba(t, srv, pin, obs1.Credencial)
	wsObs2 := conectarWSPrueba(t, srv, pin, obs2.Credencial)

	// Tres jugadores (anfitrión incluido) y dos observadores: el mínimo se
	// cumple y los observadores no ocupan plaza.
	inicial := wsHost.recibirSnapshot(t, 5)
	if inicial.Tu.Controles == nil || !inicial.Tu.Controles.Iniciar {
		t.Fatalf("con 3 jugadores activos el anfitrión debe poder iniciar: %+v", inicial.Tu.Controles)
	}
	if len(inicial.Lobby.Jugadores) != 3 {
		t.Fatalf("jugadores en lobby = %d, esperaba 3", len(inicial.Lobby.Jugadores))
	}
	for _, c := range []*clienteWSPrueba{wsAna, wsBruno, wsObs1, wsObs2} {
		c.recibirSnapshot(t, 5)
	}

	// Baja en vivo de un jugador: todos reciben la revisión nueva y el
	// anfitrión pierde el control de inicio sin perder la identidad del
	// jugador en el lobby.
	if err := wsBruno.conn.Close(websocket.StatusNormalClosure, "baja"); err != nil {
		t.Fatalf("cerrar conexión de Bruno: %v", err)
	}
	bajaHost := wsHost.recibirSnapshot(t, 6)
	if bajaHost.Tu.Controles == nil || bajaHost.Tu.Controles.Iniciar {
		t.Fatalf("con 2 jugadores activos no debe ofrecerse iniciar: %+v", bajaHost.Tu.Controles)
	}
	if len(bajaHost.Lobby.Jugadores) != 3 {
		t.Fatalf("la baja no borra la identidad del jugador: %+v", bajaHost.Lobby.Jugadores)
	}
	for _, c := range []*clienteWSPrueba{wsAna, wsObs1, wsObs2} {
		snap := c.recibirSnapshot(t, 6)
		if snap.Tu.Rol == dominio.RolObservador && snap.Tu.Controles != nil {
			t.Fatalf("un observador recibió controles tras la baja")
		}
	}

	// Reconexión con la misma credencial: no duplica identidad ni jugador y
	// vuelve a habilitar el inicio.
	wsBruno2 := conectarWSPrueba(t, srv, pin, bruno.Credencial)
	reconectadoHost := wsHost.recibirSnapshot(t, 7)
	if reconectadoHost.Tu.Controles == nil || !reconectadoHost.Tu.Controles.Iniciar {
		t.Fatalf("con 3 jugadores activos tras reconectar debe poder iniciarse: %+v", reconectadoHost.Tu.Controles)
	}
	if len(reconectadoHost.Lobby.Jugadores) != 3 {
		t.Fatalf("la reconexión duplicó jugadores: %+v", reconectadoHost.Lobby.Jugadores)
	}
	for _, c := range []*clienteWSPrueba{wsAna, wsObs1, wsObs2} {
		c.recibirSnapshot(t, 7)
	}
	reconectado := wsBruno2.recibirSnapshot(t, 7)
	if reconectado.Tu.Rol != dominio.RolJugador || reconectado.Tu.Jugador == nil || reconectado.Tu.Jugador.Nombre != "Bruno" {
		t.Fatalf("snapshot de Bruno reconectado inesperado: %+v", reconectado.Tu)
	}

	// La baja de un observador no altera el mínimo de jugadores del anfitrión.
	if err := wsObs2.conn.Close(websocket.StatusNormalClosure, "baja observador"); err != nil {
		t.Fatalf("cerrar conexión del segundo observador: %v", err)
	}
	sinObservador := wsHost.recibirSnapshot(t, 8)
	if len(sinObservador.Lobby.Jugadores) != 3 || sinObservador.Tu.Controles == nil || !sinObservador.Tu.Controles.Iniciar {
		t.Fatalf("la baja de un observador no debe afectar al lobby ni al inicio: %+v", sinObservador)
	}
}
