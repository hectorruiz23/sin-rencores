// Comando escenario comprueba el recorrido WebSocket real contra un servidor
// Sin Rencores ya arrancado (lo invoca make scenario con la URL base).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

const limiteFrame = 16 * 1024

func fallar(formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "escenario-ws: FALLO: "+formato+"\n", args...)
	os.Exit(1)
}

func exigir(condicion bool, formato string, args ...any) {
	if !condicion {
		fallar(formato, args...)
	}
}

type respuestaCredencial struct {
	Credencial string           `json:"credencial"`
	Snapshot   dominio.Snapshot `json:"snapshot"`
}

type clienteHTTP struct {
	base string
	http *http.Client
}

func (c *clienteHTTP) post(ruta string, cuerpo any, cabeceras map[string]string) (int, []byte) {
	var lector io.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			fallar("serializar cuerpo HTTP: %v", err)
		}
		lector = bytes.NewReader(datos)
	}
	req, err := http.NewRequest(http.MethodPost, c.base+ruta, lector)
	if err != nil {
		fallar("crear petición HTTP: %v", err)
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for clave, valor := range cabeceras {
		req.Header.Set(clave, valor)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		fallar("POST %s: %v", ruta, err)
	}
	defer resp.Body.Close()
	datos, err := io.ReadAll(resp.Body)
	if err != nil {
		fallar("leer respuesta HTTP: %v", err)
	}
	return resp.StatusCode, datos
}

func (c *clienteHTTP) crearSala(cuerpo map[string]any) respuestaCredencial {
	estado, datos := c.post("/api/salas", cuerpo, nil)
	exigir(estado == http.StatusCreated, "POST /api/salas devolvió %d: %s", estado, datos)
	return decodificarCredencial(datos)
}

func (c *clienteHTTP) altaJugador(pin, nombre, avatar string) respuestaCredencial {
	estado, datos := c.post("/api/salas/"+pin+"/jugadores", map[string]any{"nombre": nombre, "avatar": avatar}, nil)
	exigir(estado == http.StatusCreated, "alta de %s devolvió %d: %s", nombre, estado, datos)
	return decodificarCredencial(datos)
}

func (c *clienteHTTP) altaObservador(pin string) respuestaCredencial {
	estado, datos := c.post("/api/salas/"+pin+"/observadores", map[string]any{}, nil)
	exigir(estado == http.StatusCreated, "alta de observador devolvió %d: %s", estado, datos)
	return decodificarCredencial(datos)
}

func (c *clienteHTTP) reanudar(pin, credencial string) dominio.Snapshot {
	estado, datos := c.post("/api/salas/"+pin+"/reanudar", nil, map[string]string{
		"Authorization": "Bearer " + credencial,
	})
	exigir(estado == http.StatusOK, "reanudar devolvió %d: %s", estado, datos)
	var sobre struct {
		Snapshot dominio.Snapshot `json:"snapshot"`
	}
	if err := json.Unmarshal(datos, &sobre); err != nil {
		fallar("respuesta de reanudar inválida: %v", err)
	}
	return sobre.Snapshot
}

func decodificarCredencial(datos []byte) respuestaCredencial {
	var respuesta respuestaCredencial
	if err := json.Unmarshal(datos, &respuesta); err != nil {
		fallar("respuesta con credencial inválida: %v (%s)", err, datos)
	}
	exigir(strings.HasPrefix(respuesta.Credencial, "sr_"), "credencial inválida en respuesta")
	exigir(respuesta.Snapshot.Tipo == "snapshot", "respuesta sin snapshot")
	return respuesta
}

type eventoWS struct {
	datos []byte
	err   error
}

type clienteWS struct {
	nombre      string
	conn        *websocket.Conn
	eventos     chan eventoWS
	ultimoCrudo []byte
}

type sobreServidor struct {
	crudo        []byte
	tipo         string
	snapshot     *dominio.Snapshot
	confirmacion *confirmacionWS
	errorInfo    *errorWS
}

type confirmacionWS struct {
	Tipo     string  `json:"tipo"`
	ID       string  `json:"id"`
	Comando  string  `json:"comando"`
	RondaID  *string `json:"ronda_id"`
	Revision int     `json:"revision"`
}

type errorWS struct {
	Tipo         string  `json:"tipo"`
	ID           *string `json:"id"`
	Codigo       string  `json:"codigo"`
	Mensaje      string  `json:"mensaje"`
	Revision     *int    `json:"revision"`
	Reintentable bool    `json:"reintentable"`
}

func urlWS(base, pin string) string {
	return "ws" + strings.TrimPrefix(base, "http") + "/api/salas/" + pin + "/ws"
}

func dialWS(base, pin, origen string) (*websocket.Conn, *http.Response, error) {
	cabeceras := http.Header{}
	if origen != "" {
		cabeceras.Set("Origin", origen)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	return websocket.Dial(ctx, urlWS(base, pin), &websocket.DialOptions{HTTPHeader: cabeceras})
}

func conectarWS(base, pin, credencial, nombre string) *clienteWS {
	conn, resp, err := dialWS(base, pin, base)
	if err != nil {
		cuerpo := []byte(nil)
		if resp != nil {
			cuerpo, _ = io.ReadAll(resp.Body)
		}
		fallar("%s: dial WS falló: %v (%s)", nombre, err, cuerpo)
	}
	cliente := &clienteWS{
		nombre:  nombre,
		conn:    conn,
		eventos: make(chan eventoWS, 256),
	}
	go func() {
		for {
			_, datos, err := conn.Read(context.Background())
			if err != nil {
				cliente.eventos <- eventoWS{err: err}
				return
			}
			cliente.eventos <- eventoWS{datos: datos}
		}
	}()
	cliente.enviar(map[string]any{"tipo": "autenticar", "credencial": credencial})
	return cliente
}

func (c *clienteWS) enviar(valor any) {
	datos, err := json.Marshal(valor)
	if err != nil {
		fallar("%s: serializar frame: %v", c.nombre, err)
	}
	c.enviarCrudo(datos)
}

func (c *clienteWS) enviarCrudo(datos []byte) {
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := c.conn.Write(ctx, websocket.MessageText, datos); err != nil {
		fallar("%s: escribir frame: %v", c.nombre, err)
	}
}

func (c *clienteWS) recibir(timeout time.Duration) []byte {
	select {
	case ev := <-c.eventos:
		if ev.err != nil {
			fallar("%s: cierre inesperado del WS (%d): %v", c.nombre, websocket.CloseStatus(ev.err), ev.err)
		}
		return ev.datos
	case <-time.After(timeout):
		fallar("%s: timeout esperando mensaje WS", c.nombre)
		return nil
	}
}

func (c *clienteWS) esperarCierre(timeout time.Duration) websocket.StatusCode {
	select {
	case ev := <-c.eventos:
		if ev.err == nil {
			fallar("%s: se esperaba cierre y llegó mensaje: %s", c.nombre, ev.datos)
		}
		return websocket.CloseStatus(ev.err)
	case <-time.After(timeout):
		fallar("%s: timeout esperando cierre WS", c.nombre)
		return 0
	}
}

func (c *clienteWS) sinMensaje(espera time.Duration) {
	select {
	case ev := <-c.eventos:
		if ev.err != nil {
			fallar("%s: cierre inesperado del WS: %v", c.nombre, ev.err)
		}
		fallar("%s: mensaje inesperado del WS: %s", c.nombre, ev.datos)
	case <-time.After(espera):
	}
}

func clavesExactas(mapa map[string]json.RawMessage, claves ...string) bool {
	if len(mapa) != len(claves) {
		return false
	}
	for _, clave := range claves {
		if _, existe := mapa[clave]; !existe {
			return false
		}
	}
	return true
}

var clavesProhibidas = map[string]bool{
	"credencial":         true,
	"votos":              true,
	"total_votos":        true,
	"abstenciones":       true,
	"distribucion":       true,
	"autor":              true,
	"autores":            true,
	"propuesto_por":      true,
	"pendientes":         true,
	"siguiente_pregunta": true,
	"puntos":             true,
	"secretos":           true,
	"token":              true,
	"ego":                true,
	"dano":               true,
	"daño":               true,
	"delta":              true,
	"deltas":             true,
}

func revisarClavesProhibidas(valor any, donde string) {
	switch v := valor.(type) {
	case map[string]any:
		for clave, hijo := range v {
			if clavesProhibidas[clave] {
				fallar("%s contiene la clave prohibida %q", donde, clave)
			}
			revisarClavesProhibidas(hijo, donde+"."+clave)
		}
	case []any:
		for i, hijo := range v {
			revisarClavesProhibidas(hijo, fmt.Sprintf("%s[%d]", donde, i))
		}
	}
}

func decodificarMensaje(c *clienteWS, datos []byte) sobreServidor {
	if bytes.Contains(datos, []byte("sr_")) || bytes.Contains(datos, []byte(`"credencial":`)) || bytes.Contains(datos, []byte("Bearer ")) {
		fallar("%s: mensaje con secreto: %s", c.nombre, datos)
	}
	var objeto map[string]json.RawMessage
	if err := json.Unmarshal(datos, &objeto); err != nil {
		fallar("%s: mensaje WS no es JSON: %v (%s)", c.nombre, err, datos)
	}
	var generico any
	if err := json.Unmarshal(datos, &generico); err != nil {
		fallar("%s: JSON inválido: %v", c.nombre, err)
	}
	revisarClavesProhibidas(generico, c.nombre)

	var tipo string
	if err := json.Unmarshal(objeto["tipo"], &tipo); err != nil {
		fallar("%s: mensaje sin tipo: %s", c.nombre, datos)
	}
	sobre := sobreServidor{crudo: datos, tipo: tipo}
	switch tipo {
	case "snapshot":
		if !clavesExactas(objeto, "tipo", "revision", "hora_servidor", "fase", "sala", "plazo", "progreso", "pausa", "lobby", "ronda", "resultado", "clasificacion", "tu") {
			fallar("%s: snapshot con campos inesperados: %s", c.nombre, datos)
		}
		var snap dominio.Snapshot
		if err := json.Unmarshal(datos, &snap); err != nil {
			fallar("%s: snapshot inválido: %v", c.nombre, err)
		}
		if snap.Tu.Voto == nil {
			exigir(!bytes.Contains(datos, []byte(`"candidato_id"`)), "%s: snapshot sin voto propio contiene candidato_id: %s", c.nombre, datos)
		} else {
			exigir(bytes.Count(datos, []byte(`"candidato_id"`)) == 1, "%s: snapshot con voto propio expone más de un candidato_id: %s", c.nombre, datos)
		}
		if snap.Fase != dominio.FaseFinalizado {
			exigir(snap.Clasificacion == nil, "%s: clasificación antes de finalizar: %s", c.nombre, datos)
			exigir(!bytes.Contains(datos, []byte(`"aciertos"`)), "%s: aciertos antes de finalizar: %s", c.nombre, datos)
			exigir(!bytes.Contains(datos, []byte(`"posicion"`)), "%s: posiciones antes de finalizar: %s", c.nombre, datos)
		}
		if snap.Fase != dominio.FaseResultado {
			exigir(!bytes.Contains(datos, []byte(`"reaccion"`)) &&
				!bytes.Contains(datos, []byte(`"palazo"`)) &&
				!bytes.Contains(datos, []byte(`"curacion"`)),
				"%s: reacción anticipada fuera del podio: %s", c.nombre, datos)
		}
		if snap.Fase == dominio.FaseResultado {
			exigir(snap.Resultado != nil && snap.Ronda == nil && snap.Plazo == nil && snap.Lobby == nil, "%s: resultado con campos de otra fase: %s", c.nombre, datos)
			exigir(snap.Tu.Voto == nil, "%s: voto visible en resultado: %s", c.nombre, datos)
			revisarResultado(objeto["resultado"], c.nombre)
		}
		if snap.Fase == dominio.FaseFinalizado {
			exigir(snap.Clasificacion != nil && snap.Resultado == nil && snap.Ronda == nil && snap.Plazo == nil && snap.Lobby == nil, "%s: finalizado con campos inesperados: %s", c.nombre, datos)
			revisarClasificacionFinal(objeto["clasificacion"], c.nombre)
		}
		sobre.snapshot = &snap
	case "confirmacion":
		if !clavesExactas(objeto, "tipo", "id", "comando", "ronda_id", "revision") {
			fallar("%s: confirmación con campos inesperados: %s", c.nombre, datos)
		}
		var conf confirmacionWS
		if err := json.Unmarshal(datos, &conf); err != nil {
			fallar("%s: confirmación inválida: %v", c.nombre, err)
		}
		exigir(conf.ID != "" && conf.Comando != "" && conf.Revision >= 1, "%s: confirmación incompleta: %s", c.nombre, datos)
		sobre.confirmacion = &conf
	case "error":
		if !clavesExactas(objeto, "tipo", "id", "codigo", "mensaje", "revision", "reintentable") {
			fallar("%s: error con campos inesperados: %s", c.nombre, datos)
		}
		var fallo errorWS
		if err := json.Unmarshal(datos, &fallo); err != nil {
			fallar("%s: error inválido: %v", c.nombre, err)
		}
		exigir(fallo.Codigo != "" && strings.TrimSpace(fallo.Mensaje) != "", "%s: error incompleto: %s", c.nombre, datos)
		sobre.errorInfo = &fallo
	default:
		fallar("%s: tipo de mensaje desconocido %q", c.nombre, tipo)
	}
	return sobre
}

func revisarResultado(raw json.RawMessage, donde string) {
	exigir(raw != nil && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")), "%s: resultado nulo en fase resultado", donde)
	var resultado map[string]json.RawMessage
	if err := json.Unmarshal(raw, &resultado); err != nil {
		fallar("%s: resultado inválido: %v", donde, err)
	}
	if !clavesExactas(resultado, "ronda_id", "pregunta", "podio") {
		fallar("%s: resultado debe contener solo ronda_id, pregunta y podio: %s", donde, raw)
	}
	var rondaID string
	if err := json.Unmarshal(resultado["ronda_id"], &rondaID); err != nil || rondaID == "" {
		fallar("%s: resultado sin ronda_id válido: %s", donde, raw)
	}
	var podio []map[string]json.RawMessage
	if err := json.Unmarshal(resultado["podio"], &podio); err != nil {
		fallar("%s: podio inválido: %v", donde, err)
	}
	exigir(len(podio) <= 3, "%s: podio con %d entradas", donde, len(podio))
	for i, entrada := range podio {
		if !clavesExactas(entrada, "nombre", "avatar", "porcentaje", "aspecto", "reaccion") {
			fallar("%s: entrada de podio %d con campos inesperados", donde, i)
		}
		var aspecto, reaccion string
		if err := json.Unmarshal(entrada["aspecto"], &aspecto); err != nil {
			fallar("%s: aspecto inválido en podio %d: %v", donde, i, err)
		}
		if err := json.Unmarshal(entrada["reaccion"], &reaccion); err != nil {
			fallar("%s: reaccion inválida en podio %d: %v", donde, i, err)
		}
		switch aspecto {
		case "feliz", "tirita", "ojo_morado", "vendas", "alma":
		default:
			fallar("%s: aspecto desconocido en podio %d: %q", donde, i, aspecto)
		}
		switch reaccion {
		case "palazo", "curacion", "ninguna":
		default:
			fallar("%s: reaccion desconocida en podio %d: %q", donde, i, reaccion)
		}
	}
}

func revisarClasificacionFinal(raw json.RawMessage, donde string) {
	exigir(raw != nil && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")), "%s: clasificación nula en finalizado", donde)
	var filas []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &filas); err != nil {
		fallar("%s: clasificación inválida: %v", donde, err)
	}
	for i, fila := range filas {
		if !clavesExactas(fila, "posicion", "nombre", "avatar", "aspecto", "aciertos") {
			fallar("%s: fila %d de clasificación con campos inesperados", donde, i)
		}
	}
}

func (c *clienteWS) recibirMensaje(timeout time.Duration) sobreServidor {
	datos := c.recibir(timeout)
	c.ultimoCrudo = datos
	return decodificarMensaje(c, datos)
}

func (c *clienteWS) recibirSnapshot(revision int) *dominio.Snapshot {
	sobre := c.recibirMensaje(3 * time.Second)
	if sobre.tipo != "snapshot" || sobre.snapshot == nil {
		fallar("%s: se esperaba snapshot revisión %d y llegó %s", c.nombre, revision, sobre.crudo)
	}
	if sobre.snapshot.Revision != revision {
		fallar("%s: revisión %d, esperaba %d: %s", c.nombre, sobre.snapshot.Revision, revision, sobre.crudo)
	}
	return sobre.snapshot
}

func (c *clienteWS) recibirConfirmacion(id, comando string, revision int) *confirmacionWS {
	sobre := c.recibirMensaje(3 * time.Second)
	if sobre.tipo != "confirmacion" || sobre.confirmacion == nil {
		fallar("%s: se esperaba confirmación %q y llegó %s", c.nombre, id, sobre.crudo)
	}
	if sobre.confirmacion.ID != id || sobre.confirmacion.Comando != comando || sobre.confirmacion.Revision != revision {
		fallar("%s: confirmación inesperada %+v (esperaba id=%s comando=%s revision=%d)", c.nombre, sobre.confirmacion, id, comando, revision)
	}
	return sobre.confirmacion
}

func (c *clienteWS) recibirError(codigo string) *errorWS {
	sobre := c.recibirMensaje(3 * time.Second)
	if sobre.tipo != "error" || sobre.errorInfo == nil {
		fallar("%s: se esperaba error %q y llegó %s", c.nombre, codigo, sobre.crudo)
	}
	if sobre.errorInfo.Codigo != codigo {
		fallar("%s: código de error %q, esperaba %q: %s", c.nombre, sobre.errorInfo.Codigo, codigo, sobre.crudo)
	}
	return sobre.errorInfo
}

func idCandidato(candidatos []dominio.JugadorSnapshot, nombre string) string {
	for _, candidato := range candidatos {
		if candidato.Nombre == nombre {
			return candidato.ID
		}
	}
	fallar("no se encontró al candidato %q", nombre)
	return ""
}

func candidatoPresente(ronda *dominio.RondaSnapshot, id string) bool {
	if ronda == nil {
		return false
	}
	for _, candidato := range ronda.Candidatos {
		if candidato.ID == id {
			return true
		}
	}
	return false
}

func abandonarWS(c *clienteWS) {
	_ = c.conn.CloseNow()
}

func clienteWSDesdeConexion(conn *websocket.Conn, nombre string) *clienteWS {
	cliente := &clienteWS{nombre: nombre, conn: conn, eventos: make(chan eventoWS, 256)}
	go func() {
		for {
			_, datos, err := conn.Read(context.Background())
			if err != nil {
				cliente.eventos <- eventoWS{err: err}
				return
			}
			cliente.eventos <- eventoWS{datos: datos}
		}
	}()
	return cliente
}

func probarCredencialInvalidaWS(base, pin, credencial, nombre string) {
	conn, _, err := dialWS(base, pin, base)
	exigir(err == nil, "%s: dial WS falló: %v", nombre, err)
	cliente := clienteWSDesdeConexion(conn, nombre)
	cliente.enviar(map[string]any{"tipo": "autenticar", "credencial": credencial})
	fallo := cliente.recibirError("credencial_invalida")
	exigir(fallo.ID == nil && fallo.Revision == nil && !fallo.Reintentable,
		"%s: error de credencial inválida inesperado: %+v", nombre, fallo)
	exigir(cliente.esperarCierre(2*time.Second) == 4401,
		"%s: la credencial inválida no cerró con 4401", nombre)
}

func clasificacionIgual(a, b []dominio.ClasificacionSnapshot) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func comando(id, nombre string, rondaID any, version int, datos map[string]any) map[string]any {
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

func comprobarOrigenAjeno(base, pin string) {
	req, err := http.NewRequest(http.MethodGet, base+"/api/salas/"+pin+"/ws", nil)
	if err != nil {
		fallar("crear petición de origen ajeno: %v", err)
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	req.Header.Set("Origin", "http://origen-ajeno.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fallar("petición con origen ajeno: %v", err)
	}
	cuerpo, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	exigir(resp.StatusCode == http.StatusForbidden, "origen ajeno devolvió %d, esperaba 403", resp.StatusCode)
	exigir(len(cuerpo) == 0, "origen ajeno devolvió cuerpo %q, esperaba vacío", cuerpo)
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "humo" {
		ejecutarHumo(strings.TrimRight(os.Args[2], "/"))
		return
	}
	if len(os.Args) != 2 {
		fallar("uso: escenario <url_base> | escenario humo <url_base>")
	}
	base := strings.TrimRight(os.Args[1], "/")
	httpc := &clienteHTTP{base: base, http: &http.Client{Timeout: 10 * time.Second}}

	// Sala A: anfitrión jugador, tres invitados y observador; ronda ilimitada.
	hostA := httpc.crearSala(map[string]any{
		"modalidad":      "anfitrion_jugador",
		"temporizador_s": nil,
		"perfil":         map[string]any{"nombre": "Héctor", "avatar": "zorro"},
	})
	pinA := hostA.Snapshot.Sala.Pin
	carlosA := httpc.altaJugador(pinA, "Carlos", "gato")
	mariaA := httpc.altaJugador(pinA, "María", "lechuza")
	pabloA := httpc.altaJugador(pinA, "Pablo", "oso")
	obsA := httpc.altaObservador(pinA)

	// Sala B: anfitrión director con tres jugadores, para aislar dos salas WS.
	hostB := httpc.crearSala(map[string]any{
		"modalidad": "anfitrion_director",
		"perfil":    nil,
	})
	pinB := hostB.Snapshot.Sala.Pin
	httpc.altaJugador(pinB, "Ana", "zorro")
	httpc.altaJugador(pinB, "Luis", "oso")
	httpc.altaJugador(pinB, "Sofía", "gato")

	comprobarOrigenAjeno(base, pinA)

	wsHostA := conectarWS(base, pinA, hostA.Credencial, "A anfitrión")
	wsCarlosA := conectarWS(base, pinA, carlosA.Credencial, "A Carlos")
	wsMariaA := conectarWS(base, pinA, mariaA.Credencial, "A María")
	wsPabloA := conectarWS(base, pinA, pabloA.Credencial, "A Pablo")
	wsObsA := conectarWS(base, pinA, obsA.Credencial, "A observador")
	wsHostB := conectarWS(base, pinB, hostB.Credencial, "B director")

	inicialA := wsHostA.recibirSnapshot(5)
	exigir(inicialA.Fase == dominio.FaseLobby && inicialA.Tu.Rol == dominio.RolAnfitrionJugador && len(inicialA.Lobby.Jugadores) == 4,
		"snapshot inicial inesperado de A: %+v", inicialA)
	exigir(inicialA.Sala.Pin == pinA && inicialA.Sala.URLPublica == "/j/"+pinA, "PIN o URL pública inesperados")
	for _, caso := range []struct {
		cliente *clienteWS
		rol     dominio.Rol
		nombre  string
	}{
		{wsCarlosA, dominio.RolJugador, "Carlos"},
		{wsMariaA, dominio.RolJugador, "María"},
		{wsPabloA, dominio.RolJugador, "Pablo"},
		{wsObsA, dominio.RolObservador, ""},
	} {
		snap := caso.cliente.recibirSnapshot(5)
		exigir(snap.Tu.Rol == caso.rol, "%s: rol inesperado %s", caso.cliente.nombre, snap.Tu.Rol)
		if caso.rol == dominio.RolJugador {
			exigir(snap.Tu.Jugador != nil && snap.Tu.Jugador.Nombre == caso.nombre, "%s: jugador propio inesperado", caso.cliente.nombre)
			exigir(snap.Tu.Controles == nil, "%s: un jugador no debe tener controles", caso.cliente.nombre)
		} else {
			exigir(snap.Tu.Jugador == nil && snap.Tu.Controles == nil && !snap.Tu.PuedeVotar && !snap.Tu.PuedeAportar,
				"el observador no debe tener identidad ni acciones")
		}
	}
	inicialB := wsHostB.recibirSnapshot(4)
	exigir(inicialB.Sala.Pin == pinB && inicialB.Tu.Rol == dominio.RolAnfitrionDirector && len(inicialB.Lobby.Jugadores) == 3,
		"snapshot inicial inesperado de B: %+v", inicialB)
	exigir(!bytes.Contains(wsHostB.ultimoCrudo, []byte(pinA)), "la sala B contiene datos de la sala A")

	// Credencial de A no sirve en B: error privado y cierre 4401.
	cruzado, _, err := dialWS(base, pinB, base)
	exigir(err == nil, "dial cruzado falló: %v", err)
	clienteCruzado := &clienteWS{nombre: "credencial de A en B", conn: cruzado, eventos: make(chan eventoWS, 8)}
	go func() {
		for {
			_, datos, err := clienteCruzado.conn.Read(context.Background())
			if err != nil {
				clienteCruzado.eventos <- eventoWS{err: err}
				return
			}
			clienteCruzado.eventos <- eventoWS{datos: datos}
		}
	}()
	clienteCruzado.enviar(map[string]any{"tipo": "autenticar", "credencial": hostA.Credencial})
	clienteCruzado.recibirError("credencial_invalida")
	exigir(clienteCruzado.esperarCierre(2*time.Second) == 4401, "la credencial cruzada no cerró con 4401")

	// La sala B avanza por WS sin afectar a la sala A.
	wsHostB.enviar(comando("b-iniciar", "iniciar_partida", nil, 4, nil))
	wsHostB.recibirConfirmacion("b-iniciar", "iniciar_partida", 5)
	snapB := wsHostB.recibirSnapshot(5)
	exigir(snapB.Sala.Pin == pinB && snapB.Fase == dominio.FaseTurnoAbierto && snapB.Ronda != nil,
		"la sala B no abrió su ronda: %+v", snapB)
	wsHostA.sinMensaje(60 * time.Millisecond)
	wsObsA.sinMensaje(20 * time.Millisecond)
	exigir(httpc.reanudar(pinA, hostA.Credencial).Revision == 5, "la sala A cambió por actividad de la sala B")

	// Inicio de la sala A (revisión 6).
	wsHostA.enviar(comando("a-iniciar", "iniciar_partida", nil, 5, nil))
	wsHostA.recibirConfirmacion("a-iniciar", "iniciar_partida", 6)
	ronda1 := wsHostA.recibirSnapshot(6)
	exigir(ronda1.Fase == dominio.FaseTurnoAbierto && ronda1.Ronda != nil && ronda1.Ronda.ID == "r-1", "ronda 1 de A inesperada")
	exigir(len(ronda1.Ronda.Candidatos) == 4, "candidatos de A inesperados: %d", len(ronda1.Ronda.Candidatos))
	exigir(ronda1.Progreso != nil && *ronda1.Progreso == (dominio.ProgresoSnapshot{Emitidos: 0, Total: 4}),
		"progreso inicial de A inesperado: %+v", ronda1.Progreso)
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(6)
		exigir(snap.Ronda != nil && snap.Ronda.ID == "r-1" && snap.Tu.Voto == nil, "%s: apertura sin voto propio esperada", c.nombre)
		exigir(snap.Progreso != nil && *snap.Progreso == (dominio.ProgresoSnapshot{Emitidos: 0, Total: 4}),
			"%s: progreso inicial no coincide con el agregado", c.nombre)
	}
	candidatos := ronda1.Ronda.Candidatos

	// Control intentado desde observador y jugador: rechazo privado sin cambio.
	wsObsA.enviar(comando("obs-pausa", "pausar", "r-1", 6, nil))
	falloObs := wsObsA.recibirError("permiso_denegado")
	exigir(falloObs.ID != nil && *falloObs.ID == "obs-pausa" && falloObs.Revision != nil && *falloObs.Revision == 6,
		"error de control del observador inesperado: %+v", falloObs)
	wsCarlosA.enviar(comando("carlos-cerrar", "cerrar_ronda", "r-1", 6, nil))
	falloJugador := wsCarlosA.recibirError("permiso_denegado")
	exigir(falloJugador.ID != nil && *falloJugador.ID == "carlos-cerrar" && falloJugador.Revision != nil && *falloJugador.Revision == 6,
		"error de control del jugador inesperado: %+v", falloJugador)
	conRol := comando("obs-rol", "iniciar_partida", nil, 6, nil)
	conRol["rol"] = "anfitrion_jugador"
	wsObsA.enviar(conRol)
	falloRol := wsObsA.recibirError("formato_invalido")
	exigir(falloRol.ID == nil && falloRol.Revision != nil && *falloRol.Revision == 6,
		"el rol en el payload no debe confiarse: %+v", falloRol)
	exigir(httpc.reanudar(pinA, hostA.Credencial).Revision == 6, "los intentos de control alteraron la sala")

	// Voto de Carlos (revisión 7) y cambio de voto (revisión 8).
	wsCarlosA.enviar(comando("voto-carlos", "votar", "r-1", 6, map[string]any{"candidato_id": candidatos[2].ID}))
	wsCarlosA.recibirConfirmacion("voto-carlos", "votar", 7)
	snapVoto := wsCarlosA.recibirSnapshot(7)
	exigir(snapVoto.Tu.Voto != nil && snapVoto.Tu.Voto.CandidatoID == candidatos[2].ID, "Carlos no ve su voto propio")
	exigir(snapVoto.Progreso != nil && *snapVoto.Progreso == (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}),
		"progreso tras el voto de Carlos inesperado: %+v", snapVoto.Progreso)
	for _, c := range []*clienteWS{wsHostA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(7)
		exigir(snap.Tu.Voto == nil, "%s recibió el voto de Carlos", c.nombre)
		exigir(snap.Progreso != nil && *snap.Progreso == (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}),
			"%s: progreso agregado inesperado: %+v", c.nombre, snap.Progreso)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("voto-carlos")), "%s recibió la confirmación ajena", c.nombre)
	}

	wsCarlosA.enviar(comando("cambio-carlos", "cambiar_voto", "r-1", 7, map[string]any{"candidato_id": candidatos[0].ID}))
	wsCarlosA.recibirConfirmacion("cambio-carlos", "cambiar_voto", 8)
	snapCambio := wsCarlosA.recibirSnapshot(8)
	exigir(snapCambio.Tu.Voto != nil && snapCambio.Tu.Voto.CandidatoID == candidatos[0].ID, "Carlos no ve su voto cambiado")
	exigir(snapCambio.Progreso != nil && *snapCambio.Progreso == (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}),
		"el cambio de voto no debe duplicar el progreso: %+v", snapCambio.Progreso)
	for _, c := range []*clienteWS{wsHostA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(8)
		exigir(snap.Tu.Voto == nil, "%s recibió el voto cambiado de Carlos", c.nombre)
		exigir(snap.Progreso != nil && *snap.Progreso == (dominio.ProgresoSnapshot{Emitidos: 1, Total: 4}),
			"%s: el progreso tras el cambio inesperado: %+v", c.nombre, snap.Progreso)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte(`"candidato_id"`)), "%s recibió un mapa de votos", c.nombre)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("cambio-carlos")), "%s recibió la confirmación ajena", c.nombre)
	}

	// Resto de votos (revisiones 9, 10 y 11): María vota a Héctor, Pablo vota
	// a María y Héctor vota a Carlos; Pablo queda fuera del podio.
	wsMariaA.enviar(comando("maria-voto", "votar", "r-1", 8, map[string]any{"candidato_id": candidatos[0].ID}))
	wsMariaA.recibirConfirmacion("maria-voto", "votar", 9)
	wsMariaA.recibirSnapshot(9)
	for _, c := range []*clienteWS{wsHostA, wsCarlosA, wsPabloA, wsObsA} {
		c.recibirSnapshot(9)
	}
	wsPabloA.enviar(comando("pablo-voto", "votar", "r-1", 9, map[string]any{"candidato_id": candidatos[2].ID}))
	wsPabloA.recibirConfirmacion("pablo-voto", "votar", 10)
	wsPabloA.recibirSnapshot(10)
	for _, c := range []*clienteWS{wsHostA, wsCarlosA, wsMariaA, wsObsA} {
		c.recibirSnapshot(10)
	}
	wsHostA.enviar(comando("host-voto", "votar", "r-1", 10, map[string]any{"candidato_id": candidatos[1].ID}))
	wsHostA.recibirConfirmacion("host-voto", "votar", 11)
	// El último voto publica el resultado en la misma revisión.
	resultado := wsHostA.recibirSnapshot(11)
	exigir(resultado.Fase == dominio.FaseResultado && resultado.Resultado != nil, "A no cerró en resultado")
	exigir(resultado.Progreso == nil, "el resultado no debe exponer progreso de votación")
	podio := resultado.Resultado.Podio
	exigir(len(podio) == 3, "podio con %d entradas, esperaba 3", len(podio))
	exigir(podio[0].Nombre == "Héctor" && podio[0].Porcentaje == 50 &&
		podio[1].Nombre == "Carlos" && podio[1].Porcentaje == 25 &&
		podio[2].Nombre == "María" && podio[2].Porcentaje == 25, "podio inesperado: %+v", podio)
	// Con el 50 % de apoyo solo una pulla cambia el aspecto inicial del líder.
	aspectoHector := dominio.AspectoFeliz
	if podio[0].Reaccion == dominio.ReaccionPalazo {
		aspectoHector = dominio.AspectoTirita
	}
	exigir(podio[0].Aspecto == aspectoHector, "aspecto inesperado del líder: %+v", podio[0])
	exigir(podio[1].Reaccion == dominio.ReaccionNinguna && podio[2].Reaccion == dominio.ReaccionNinguna, "reacción fuera del liderazgo")
	for _, c := range []*clienteWS{wsHostA, wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		var snap *dominio.Snapshot
		if c == wsHostA {
			snap = resultado
		} else {
			snap = c.recibirSnapshot(11)
		}
		exigir(snap.Fase == dominio.FaseResultado && snap.Resultado != nil && len(snap.Resultado.Podio) == 3,
			"%s no recibió el resultado", c.nombre)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("host-voto")), "%s recibió la confirmación del último voto en el snapshot", c.nombre)
		// El propio Pablo aparece en su tu.jugador, así que el bloque resultado
		// se inspecciona por separado para excluir participantes fuera del podio.
		var mapa map[string]json.RawMessage
		if err := json.Unmarshal(c.ultimoCrudo, &mapa); err != nil {
			fallar("resultado de %s no es JSON: %v", c.nombre, err)
		}
		exigir(!bytes.Contains(mapa["resultado"], []byte("Pablo")), "%s: el resultado incluye a Pablo, fuera del podio", c.nombre)
	}

	// Avance a la ronda 2 (revisión 12) y finalización en ronda abierta (13).
	wsHostA.enviar(comando("a-siguiente", "siguiente", nil, 11, nil))
	wsHostA.recibirConfirmacion("a-siguiente", "siguiente", 12)
	siguiente := wsHostA.recibirSnapshot(12)
	exigir(siguiente.Fase == dominio.FaseTurnoAbierto && siguiente.Ronda != nil && siguiente.Ronda.Numero == 2 && siguiente.Ronda.ID != "r-1",
		"la sala A no avanzó a la ronda 2")
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(12)
		exigir(snap.Fase == dominio.FaseTurnoAbierto && snap.Ronda != nil && snap.Ronda.Numero == 2, "%s no recibió la ronda 2", c.nombre)
	}
	wsHostA.enviar(comando("a-final", "finalizar", nil, 12, nil))
	wsHostA.recibirConfirmacion("a-final", "finalizar", 13)
	finalHost := wsHostA.recibirSnapshot(13)
	exigir(finalHost.Fase == dominio.FaseFinalizado && len(finalHost.Clasificacion) == 4, "final de A inesperado: %+v", finalHost)
	esperadaA := []dominio.ClasificacionSnapshot{
		{Posicion: 1, Nombre: "Carlos", Avatar: "gato", Aspecto: dominio.AspectoFeliz, Aciertos: 1},
		{Posicion: 1, Nombre: "María", Avatar: "lechuza", Aspecto: dominio.AspectoFeliz, Aciertos: 1},
		{Posicion: 3, Nombre: "Héctor", Avatar: "zorro", Aspecto: aspectoHector, Aciertos: 0},
		{Posicion: 3, Nombre: "Pablo", Avatar: "oso", Aspecto: dominio.AspectoFeliz, Aciertos: 0},
	}
	exigir(clasificacionIgual(finalHost.Clasificacion, esperadaA),
		"clasificación final inesperada: %+v", finalHost.Clasificacion)
	exigir(finalHost.Tu.Controles != nil && *finalHost.Tu.Controles == (dominio.ControlesSnapshot{}),
		"controles encendidos en finalizado: %+v", finalHost.Tu.Controles)
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(13)
		exigir(snap.Fase == dominio.FaseFinalizado && len(snap.Clasificacion) == 4, "%s no recibió la clasificación final", c.nombre)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("a-final")), "%s recibió la confirmación ajena de finalizar", c.nombre)
		esperada, _ := json.Marshal(finalHost.Clasificacion)
		recibida, _ := json.Marshal(snap.Clasificacion)
		exigir(bytes.Equal(esperada, recibida), "%s: clasificación final distinta por rol", c.nombre)
	}

	// Tras finalizar no se admiten comandos de juego: rechazo privado y estado
	// intacto en la revisión 13.
	wsHostA.enviar(comando("a-final-rechazo", "finalizar", nil, 13, nil))
	rechazoHost := wsHostA.recibirError("partida_finalizada")
	exigir(rechazoHost.ID != nil && *rechazoHost.ID == "a-final-rechazo" &&
		rechazoHost.Revision != nil && *rechazoHost.Revision == 13 && !rechazoHost.Reintentable,
		"rechazo de finalizar tras finalizar inesperado: %+v", rechazoHost)
	wsCarlosA.enviar(comando("carlos-voto-final", "votar", "r-2", 13, map[string]any{"candidato_id": candidatos[1].ID}))
	rechazoVoto := wsCarlosA.recibirError("partida_finalizada")
	exigir(rechazoVoto.ID != nil && *rechazoVoto.ID == "carlos-voto-final" &&
		rechazoVoto.Revision != nil && *rechazoVoto.Revision == 13 && !rechazoVoto.Reintentable,
		"rechazo de voto tras finalizar inesperado: %+v", rechazoVoto)
	exigir(httpc.reanudar(pinA, hostA.Credencial).Revision == 13,
		"un comando tras finalizar alteró la sala")

	// Sin mensajes sobrantes antes de la prueba final.
	for _, c := range []*clienteWS{wsHostA, wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		c.sinMensaje(20 * time.Millisecond)
	}

	// Frame sobredimensionado tras autenticar: cierre 1009 y estado intacto.
	enorme := append([]byte(`{"tipo":"comando","id":"grande","nombre":"finalizar","ronda_id":null,"version":13,"datos":{"texto":"`),
		bytes.Repeat([]byte("x"), limiteFrame)...)
	enorme = append(enorme, []byte(`"}}`)...)
	wsObsA.enviarCrudo(enorme)
	exigir(wsObsA.esperarCierre(3*time.Second) == 1009, "el frame sobredimensionado no cerró con 1009")
	wsHostA.sinMensaje(40 * time.Millisecond)
	exigir(httpc.reanudar(pinA, hostA.Credencial).Revision == 13, "el frame sobredimensionado alteró la sala")

	// Sala R (ilimitada): recarga tras votar, idempotencia sin doble voto,
	// reemplazo de socket con cierre tardío, baja elegible en el turno actual
	// y ausente en el siguiente, alta nueva a cero, reconexión en resultado.
	hostR := httpc.crearSala(map[string]any{
		"modalidad":      "anfitrion_jugador",
		"temporizador_s": nil,
		"perfil":         map[string]any{"nombre": "Rosa", "avatar": "zorro"},
		"preguntas":      map[string]any{"fuente": "propias", "propias": "¿Pregunta uno?\n¿Pregunta dos?"},
	})
	pinR := hostR.Snapshot.Sala.Pin
	gustavoR := httpc.altaJugador(pinR, "Gustavo", "gato")
	hugoR := httpc.altaJugador(pinR, "Hugo", "oso")
	ireneR := httpc.altaJugador(pinR, "Irene", "lechuza")
	obsR := httpc.altaObservador(pinR)

	wsHostR := conectarWS(base, pinR, hostR.Credencial, "R anfitrión")
	wsGustavoR := conectarWS(base, pinR, gustavoR.Credencial, "R Gustavo")
	wsHugoR := conectarWS(base, pinR, hugoR.Credencial, "R Hugo")
	wsIreneR := conectarWS(base, pinR, ireneR.Credencial, "R Irene")
	wsObsR := conectarWS(base, pinR, obsR.Credencial, "R observador")
	revR := 5
	inicialR := wsHostR.recibirSnapshot(revR)
	exigir(inicialR.Fase == dominio.FaseLobby && len(inicialR.Lobby.Jugadores) == 4,
		"R: lobby inicial inesperado: %+v", inicialR)
	for _, c := range []*clienteWS{wsGustavoR, wsHugoR, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}

	wsHostR.enviar(comando("r-iniciar", "iniciar_partida", nil, revR, nil))
	wsHostR.recibirConfirmacion("r-iniciar", "iniciar_partida", revR+1)
	rondaR := wsHostR.recibirSnapshot(revR + 1)
	revR++
	exigir(rondaR.Fase == dominio.FaseTurnoAbierto && rondaR.Ronda != nil && len(rondaR.Ronda.Candidatos) == 4,
		"R: ronda 1 inesperada: %+v", rondaR)
	for _, c := range []*clienteWS{wsGustavoR, wsHugoR, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}
	rosaID := idCandidato(rondaR.Ronda.Candidatos, "Rosa")
	gustavoID := idCandidato(rondaR.Ronda.Candidatos, "Gustavo")
	hugoID := idCandidato(rondaR.Ronda.Candidatos, "Hugo")

	// Gustavo vota y después se corta la conexión (recarga del móvil).
	versionVotoGustavo := revR
	wsGustavoR.enviar(comando("r-gustavo-voto", "votar", "r-1", revR, map[string]any{"candidato_id": rosaID}))
	wsGustavoR.recibirConfirmacion("r-gustavo-voto", "votar", revR+1)
	snapVotoR := wsGustavoR.recibirSnapshot(revR + 1)
	revR++
	exigir(snapVotoR.Tu.Voto != nil && snapVotoR.Tu.Voto.CandidatoID == rosaID, "R: Gustavo no ve su voto")
	for _, c := range []*clienteWS{wsHostR, wsHugoR, wsIreneR, wsObsR} {
		snap := c.recibirSnapshot(revR)
		exigir(snap.Tu.Voto == nil && !bytes.Contains(c.ultimoCrudo, []byte(`"candidato_id"`)),
			"%s: recibió el voto ajeno de Gustavo", c.nombre)
	}

	abandonarWS(wsGustavoR)
	for _, c := range []*clienteWS{wsHostR, wsHugoR, wsIreneR, wsObsR} {
		snap := c.recibirSnapshot(revR + 1)
		exigir(snap.Fase == dominio.FaseTurnoAbierto && snap.Ronda != nil && snap.Ronda.ID == "r-1",
			"R: la caída de un jugador no debe pausar la ronda: %s", c.nombre)
	}
	revR++

	// Recarga vía HTTP con la misma credencial: misma identidad, mismo voto,
	// ninguna credencial nueva y ninguna alta duplicada.
	snapRecargaR := httpc.reanudar(pinR, gustavoR.Credencial)
	exigir(snapRecargaR.Revision == revR+1, "R: revisión tras recarga = %d, esperaba %d", snapRecargaR.Revision, revR+1)
	revR++
	exigir(snapRecargaR.Fase == dominio.FaseTurnoAbierto &&
		snapRecargaR.Tu.Jugador != nil && snapRecargaR.Tu.Jugador.ID == gustavoID &&
		snapRecargaR.Tu.Voto != nil && snapRecargaR.Tu.Voto.CandidatoID == rosaID &&
		snapRecargaR.Tu.PuedeVotar, "R: la recarga no conservó identidad/voto/elegibilidad: %+v", snapRecargaR.Tu)
	for _, c := range []*clienteWS{wsHostR, wsHugoR, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}
	wsGustavoR2 := conectarWS(base, pinR, gustavoR.Credencial, "R Gustavo recargado")
	snapGustavoR2 := wsGustavoR2.recibirSnapshot(revR)
	exigir(snapGustavoR2.Tu.Jugador != nil && snapGustavoR2.Tu.Jugador.ID == gustavoID &&
		snapGustavoR2.Tu.Voto != nil && snapGustavoR2.Tu.Voto.CandidatoID == rosaID,
		"R: la nueva conexión de Gustavo no conservó su vista")

	// Reintento idempotente del mismo comando tras la recarga y voto duplicado
	// con id nuevo: no hay doble voto ni revisión nueva.
	wsGustavoR2.enviar(comando("r-gustavo-voto", "votar", "r-1", versionVotoGustavo, map[string]any{"candidato_id": rosaID}))
	wsGustavoR2.recibirConfirmacion("r-gustavo-voto", "votar", versionVotoGustavo+1)
	wsGustavoR2.enviar(comando("r-gustavo-duplicado", "votar", "r-1", revR, map[string]any{"candidato_id": rosaID}))
	falloDuplicado := wsGustavoR2.recibirError("ya_voto")
	exigir(falloDuplicado.Revision != nil && *falloDuplicado.Revision == revR,
		"R: el voto duplicado no debería cambiar la revisión: %+v", falloDuplicado)
	wsHostR.sinMensaje(80 * time.Millisecond)

	// Reemplazo de la conexión del anfitrión: el socket viejo cierra con 4409 y
	// su cierre tardío no expulsa a la nueva ni pausa la sala.
	wsHostR2 := conectarWS(base, pinR, hostR.Credencial, "R anfitrión reemplazo")
	exigir(wsHostR.esperarCierre(2*time.Second) == 4409, "R: el socket viejo del host no cerró con 4409")
	snapHostR2 := wsHostR2.recibirSnapshot(revR)
	exigir(snapHostR2.Tu.Rol == dominio.RolAnfitrionJugador && snapHostR2.Fase == dominio.FaseTurnoAbierto,
		"R: la conexión nueva del host no recibió la vista vigente")
	time.Sleep(100 * time.Millisecond)
	wsObsR.sinMensaje(120 * time.Millisecond)
	wsHostR2.enviar(comando("r-aporte", "aportar_pregunta", nil, revR, map[string]any{"texto": "¿Pregunta aportada?"}))
	wsHostR2.recibirConfirmacion("r-aporte", "aportar_pregunta", revR+1)
	exigir(wsHostR2.recibirSnapshot(revR+1).Fase == dominio.FaseTurnoAbierto, "R: el host nuevo no pudo actuar")
	revR++
	for _, c := range []*clienteWS{wsGustavoR2, wsHugoR, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}

	// Una baja sigue en los candidatos congelados del turno actual; al
	// reconectar puede votar y, si vuelve a caer, queda fuera del siguiente.
	abandonarWS(wsHugoR)
	snapHugoCaido := wsHostR2.recibirSnapshot(revR + 1)
	exigir(snapHugoCaido.Fase == dominio.FaseTurnoAbierto && candidatoPresente(snapHugoCaido.Ronda, hugoID),
		"R: la baja de Hugo debe seguir elegible en el turno actual")
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR + 1)
	}
	revR++
	wsHugoR2 := conectarWS(base, pinR, hugoR.Credencial, "R Hugo vuelve")
	snapHugoVuelve := wsHugoR2.recibirSnapshot(revR + 1)
	exigir(snapHugoVuelve.Tu.Jugador != nil && snapHugoVuelve.Tu.Jugador.ID == hugoID &&
		snapHugoVuelve.Tu.PuedeVotar && candidatoPresente(snapHugoVuelve.Ronda, hugoID),
		"R: Hugo reconectado en el turno actual debe seguir siendo elegible")
	revR++
	for _, c := range []*clienteWS{wsHostR2, wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}
	wsHugoR2.enviar(comando("r-hugo-voto", "votar", "r-1", revR, map[string]any{"candidato_id": rosaID}))
	wsHugoR2.recibirConfirmacion("r-hugo-voto", "votar", revR+1)
	exigir(wsHugoR2.recibirSnapshot(revR+1).Tu.Voto.CandidatoID == rosaID, "R: Hugo no ve su voto")
	revR++
	for _, c := range []*clienteWS{wsHostR2, wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}
	abandonarWS(wsHugoR2)
	snapHugoAusente := wsHostR2.recibirSnapshot(revR + 1)
	exigir(snapHugoAusente.Fase == dominio.FaseTurnoAbierto && candidatoPresente(snapHugoAusente.Ronda, hugoID),
		"R: Hugo ausente sigue en la ronda que ya estaba abierta")
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR + 1)
	}
	revR++

	// Cierre manual: el voto de Hugo, ausente, cuenta; el podio no se duplica.
	wsHostR2.enviar(comando("r-cierre", "cerrar_ronda", "r-1", revR, nil))
	wsHostR2.recibirConfirmacion("r-cierre", "cerrar_ronda", revR+1)
	resultadoR := wsHostR2.recibirSnapshot(revR + 1)
	revR++
	exigir(resultadoR.Fase == dominio.FaseResultado && resultadoR.Resultado != nil &&
		len(resultadoR.Resultado.Podio) == 1 && resultadoR.Resultado.Podio[0].Nombre == "Rosa" &&
		resultadoR.Resultado.Podio[0].Porcentaje == 100 && resultadoR.Tu.Voto == nil,
		"R: resultado inesperado: %+v", resultadoR.Resultado)
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR, wsObsR} {
		snap := c.recibirSnapshot(revR)
		exigir(snap.Fase == dominio.FaseResultado && snap.Tu.Voto == nil &&
			snap.Resultado != nil && len(snap.Resultado.Podio) == 1 &&
			snap.Resultado.Podio[0].Nombre == "Rosa", "R: resultado recibido por %s inesperado", c.nombre)
	}

	// Reconexión durante el resultado: caer el host no pausa; al volver
	// conserva el podio y los controles manuales sin recalcular nada.
	abandonarWS(wsHostR2)
	snapResultadoSinHost := wsObsR.recibirSnapshot(revR + 1)
	exigir(snapResultadoSinHost.Fase == dominio.FaseResultado && snapResultadoSinHost.Resultado != nil &&
		len(snapResultadoSinHost.Resultado.Podio) == 1 && snapResultadoSinHost.Resultado.Podio[0].Nombre == "Rosa",
		"R: caer el host en resultado no debe pausar ni alterar el podio")
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR} {
		c.recibirSnapshot(revR + 1)
	}
	revR++
	wsHostR3 := conectarWS(base, pinR, hostR.Credencial, "R anfitrión en resultado")
	snapHostResultado := wsHostR3.recibirSnapshot(revR + 1)
	exigir(snapHostResultado.Fase == dominio.FaseResultado && snapHostResultado.Resultado != nil &&
		len(snapHostResultado.Resultado.Podio) == 1 && snapHostResultado.Resultado.Podio[0].Nombre == "Rosa" &&
		snapHostResultado.Tu.Voto == nil && snapHostResultado.Tu.Jugador != nil &&
		snapHostResultado.Tu.Jugador.ID == rosaID && snapHostResultado.Tu.Controles != nil &&
		snapHostResultado.Tu.Controles.Siguiente && snapHostResultado.Tu.Controles.Finalizar,
		"R: reconexión del host en resultado inesperada: %+v", snapHostResultado)
	revR++
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}

	// Entrada nueva durante el resultado: empieza a cero, sin voto ni puntos
	// retroactivos, y entra en la siguiente ronda.
	nuevoR := httpc.altaJugador(pinR, "Nuevo", "buho")
	exigir(nuevoR.Snapshot.Revision == revR+1 && nuevoR.Snapshot.Fase == dominio.FaseResultado &&
		nuevoR.Snapshot.Tu.Jugador != nil && nuevoR.Snapshot.Tu.Jugador.Nombre == "Nuevo" &&
		nuevoR.Snapshot.Tu.Voto == nil && !nuevoR.Snapshot.Tu.PuedeVotar &&
		nuevoR.Snapshot.Tu.PuedeAportar && nuevoR.Snapshot.Lobby == nil,
		"R: alta nueva en resultado inesperada: %+v", nuevoR.Snapshot)
	revR++
	nuevoID := nuevoR.Snapshot.Tu.Jugador.ID
	for _, c := range []*clienteWS{wsHostR3, wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}

	// Avance manual a la ronda 2: Hugo ausente queda excluido y Nuevo entra.
	wsHostR3.enviar(comando("r-siguiente", "siguiente", nil, revR, nil))
	wsHostR3.recibirConfirmacion("r-siguiente", "siguiente", revR+1)
	rondaR2 := wsHostR3.recibirSnapshot(revR + 1)
	revR++
	exigir(rondaR2.Fase == dominio.FaseTurnoAbierto && rondaR2.Ronda != nil &&
		rondaR2.Ronda.Numero == 2 && rondaR2.Ronda.ID != "r-1" &&
		len(rondaR2.Ronda.Candidatos) == 4, "R: ronda 2 inesperada: %+v", rondaR2.Ronda)
	exigir(!candidatoPresente(rondaR2.Ronda, hugoID), "R: Hugo ausente no debe entrar en la ronda siguiente")
	exigir(candidatoPresente(rondaR2.Ronda, nuevoID), "R: Nuevo debe entrar en la ronda siguiente")
	vistosR := map[string]bool{}
	for _, candidato := range rondaR2.Ronda.Candidatos {
		exigir(!vistosR[candidato.ID], "R: candidato duplicado %s en la ronda siguiente", candidato.ID)
		vistosR[candidato.ID] = true
	}
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR, wsObsR} {
		c.recibirSnapshot(revR)
	}

	// Finalizar conserva puntos una sola vez y la clasificación sin duplicados.
	wsHostR3.enviar(comando("r-final", "finalizar", nil, revR, nil))
	wsHostR3.recibirConfirmacion("r-final", "finalizar", revR+1)
	finalR := wsHostR3.recibirSnapshot(revR + 1)
	revR++
	exigir(finalR.Fase == dominio.FaseFinalizado && len(finalR.Clasificacion) == 5,
		"R: clasificación final inesperada: %+v", finalR.Clasificacion)
	vecesR := map[string]int{}
	for _, fila := range finalR.Clasificacion {
		vecesR[fila.Nombre]++
		if fila.Nombre == "Gustavo" || fila.Nombre == "Hugo" {
			exigir(fila.Aciertos == 1, "R: %s debería conservar 1 punto: %+v", fila.Nombre, fila)
		}
		if fila.Nombre == "Nuevo" || fila.Nombre == "Rosa" || fila.Nombre == "Irene" {
			exigir(fila.Aciertos == 0, "R: %s no debe tener puntos retroactivos: %+v", fila.Nombre, fila)
		}
	}
	for nombre, veces := range vecesR {
		exigir(veces == 1, "R: %s aparece %d veces en la clasificación", nombre, veces)
	}
	exigir(len(vecesR) == 5, "R: faltan jugadores en la clasificación: %v", vecesR)
	for _, c := range []*clienteWS{wsGustavoR2, wsIreneR, wsObsR} {
		snap := c.recibirSnapshot(revR)
		exigir(snap.Fase == dominio.FaseFinalizado && clasificacionIgual(snap.Clasificacion, finalR.Clasificacion),
			"%s: clasificación final distinta", c.nombre)
	}

	// Sala T temporizada (15 s): si cae el host durante la votación se pausa
	// automáticamente y la reconexión exige reanudación manual sin regalar tiempo.
	hostT := httpc.crearSala(map[string]any{
		"modalidad":      "anfitrion_jugador",
		"temporizador_s": 15,
		"perfil":         map[string]any{"nombre": "Tania", "avatar": "zorro"},
		"preguntas":      map[string]any{"fuente": "propias", "propias": "¿Pregunta temporizada?"},
	})
	pinT := hostT.Snapshot.Sala.Pin
	ugo := httpc.altaJugador(pinT, "Ugo", "gato")
	httpc.altaJugador(pinT, "Vera", "oso")
	obsT := httpc.altaObservador(pinT)
	wsHostT := conectarWS(base, pinT, hostT.Credencial, "T anfitrión")
	wsUgoT := conectarWS(base, pinT, ugo.Credencial, "T Ugo")
	wsObsT := conectarWS(base, pinT, obsT.Credencial, "T observador")
	revT := 4
	inicialT := wsHostT.recibirSnapshot(revT)
	exigir(inicialT.Fase == dominio.FaseLobby && len(inicialT.Lobby.Jugadores) == 3,
		"T: lobby inicial inesperado: %+v", inicialT)
	wsUgoT.recibirSnapshot(revT)
	wsObsT.recibirSnapshot(revT)

	wsHostT.enviar(comando("t-iniciar", "iniciar_partida", nil, revT, nil))
	wsHostT.recibirConfirmacion("t-iniciar", "iniciar_partida", revT+1)
	rondaT := wsHostT.recibirSnapshot(revT + 1)
	revT++
	exigir(rondaT.Fase == dominio.FaseTurnoAbierto && rondaT.Ronda != nil &&
		rondaT.Plazo != nil && rondaT.Plazo.Tipo == "temporizado" &&
		rondaT.Plazo.VenceEn != nil && rondaT.Plazo.RestanteMS != nil,
		"T: ronda temporizada inesperada: %+v", rondaT)
	wsUgoT.recibirSnapshot(revT)
	wsObsT.recibirSnapshot(revT)
	taniaID := idCandidato(rondaT.Ronda.Candidatos, "Tania")
	ugoID := idCandidato(rondaT.Ronda.Candidatos, "Ugo")

	wsHostT.enviar(comando("t-voto-host", "votar", "r-1", revT, map[string]any{"candidato_id": ugoID}))
	wsHostT.recibirConfirmacion("t-voto-host", "votar", revT+1)
	exigir(wsHostT.recibirSnapshot(revT+1).Tu.Voto.CandidatoID == ugoID, "T: el host no ve su voto")
	revT++
	wsUgoT.recibirSnapshot(revT)
	wsObsT.recibirSnapshot(revT)

	// Deja correr parte del plazo real y corta la conexión del anfitrión.
	time.Sleep(700 * time.Millisecond)
	abandonarWS(wsHostT)
	pausaT := wsUgoT.recibirSnapshot(revT + 1)
	revT++
	exigir(pausaT.Fase == dominio.FasePausa && pausaT.Pausa.Activa &&
		pausaT.Plazo != nil && pausaT.Plazo.Tipo == "temporizado" &&
		pausaT.Plazo.VenceEn == nil && pausaT.Plazo.RestanteMS != nil &&
		!pausaT.Tu.PuedeVotar, "T: pausa automática inesperada: %+v %+v", pausaT, pausaT.Plazo)
	frozenT := *pausaT.Plazo.RestanteMS
	exigir(frozenT > 0 && frozenT < 14950, "T: restante congelado inesperado: %d", frozenT)
	snapObsPausaT := wsObsT.recibirSnapshot(revT)
	exigir(snapObsPausaT.Fase == dominio.FasePausa && snapObsPausaT.Tu.Rol == dominio.RolObservador &&
		snapObsPausaT.Tu.Controles == nil && !snapObsPausaT.Tu.PuedeVotar &&
		snapObsPausaT.Tu.Jugador == nil, "T: snapshot de observador en pausa inesperado")

	wsUgoT.enviar(comando("t-voto-pausa", "votar", "r-1", revT, map[string]any{"candidato_id": taniaID}))
	falloPausaT := wsUgoT.recibirError("turno_en_pausa")
	exigir(falloPausaT.Revision != nil && *falloPausaT.Revision == revT,
		"T: votar en pausa no debe cambiar la revisión")
	wsObsT.enviar(comando("t-obs-reanudar", "reanudar", "r-1", revT, nil))
	falloObsT := wsObsT.recibirError("permiso_denegado")
	exigir(falloObsT.Revision != nil && *falloObsT.Revision == revT,
		"T: el observador no puede reanudar ni cambiar la revisión")

	time.Sleep(150 * time.Millisecond)
	wsHostT2 := conectarWS(base, pinT, hostT.Credencial, "T anfitrión reconectado")
	hostPausaT := wsHostT2.recibirSnapshot(revT + 1)
	revT++
	exigir(hostPausaT.Fase == dominio.FasePausa && hostPausaT.Pausa.Activa &&
		hostPausaT.Plazo != nil && hostPausaT.Plazo.VenceEn == nil &&
		hostPausaT.Plazo.RestanteMS != nil && *hostPausaT.Plazo.RestanteMS == frozenT,
		"T: el host reconectado no ve el restante congelado %d: %+v", frozenT, hostPausaT.Plazo)
	exigir(hostPausaT.Tu.Voto != nil && hostPausaT.Tu.Voto.CandidatoID == ugoID &&
		hostPausaT.Tu.Jugador != nil && hostPausaT.Tu.Jugador.Nombre == "Tania" &&
		hostPausaT.Tu.Controles != nil && hostPausaT.Tu.Controles.Reanudar &&
		!hostPausaT.Tu.Controles.Pausar && !hostPausaT.Tu.PuedeVotar,
		"T: reconexión del host en pausa inesperada: %+v", hostPausaT.Tu)
	wsUgoT.recibirSnapshot(revT)
	wsObsT.recibirSnapshot(revT)
	wsHostT2.sinMensaje(150 * time.Millisecond)

	wsHostT2.enviar(comando("t-reanudar", "reanudar", "r-1", revT, nil))
	wsHostT2.recibirConfirmacion("t-reanudar", "reanudar", revT+1)
	reanudadaT := wsHostT2.recibirSnapshot(revT + 1)
	revT++
	exigir(reanudadaT.Fase == dominio.FaseTurnoAbierto && reanudadaT.Plazo != nil &&
		reanudadaT.Plazo.VenceEn != nil && reanudadaT.Plazo.RestanteMS != nil,
		"T: reanudación manual inesperada: %+v", reanudadaT)
	resumedT := *reanudadaT.Plazo.RestanteMS
	exigir(resumedT > 0 && resumedT <= frozenT && frozenT-resumedT < 1000 && resumedT < 14950,
		"T: restante tras reanudar = %d, congelado = %d (no debe reiniciarse a 15 s)", resumedT, frozenT)
	exigir(reanudadaT.Tu.Voto != nil && reanudadaT.Tu.Voto.CandidatoID == ugoID,
		"T: la reanudación manual perdió el voto del host")
	wsUgoT.recibirSnapshot(revT)
	wsObsT.recibirSnapshot(revT)

	// Credencial caducada/desconocida: 401 y 4401 sin filtrar el token ni
	// alterar la sala; la sala T sigue operativa después del rechazo.
	tokenCaducado := "sr_" + strings.Repeat("Z", 43)
	estadoHTTP, datosHTTP := httpc.post("/api/salas/"+pinT+"/reanudar", nil,
		map[string]string{"Authorization": "Bearer " + tokenCaducado})
	exigir(estadoHTTP == http.StatusUnauthorized,
		"la credencial caducada devolvió %d, esperaba 401: %s", estadoHTTP, datosHTTP)
	exigir(bytes.Contains(datosHTTP, []byte(`"codigo":"credencial_invalida"`)),
		"la credencial caducada no devolvió credencial_invalida: %s", datosHTTP)
	exigir(!bytes.Contains(datosHTTP, []byte(tokenCaducado)) && !bytes.Contains(datosHTTP, []byte("sr_")),
		"el error de credencial caducada filtró el token: %s", datosHTTP)
	estadoHTTP, datosHTTP = httpc.post("/api/salas/"+pinT+"/reanudar", nil, nil)
	exigir(estadoHTTP == http.StatusUnauthorized &&
		bytes.Contains(datosHTTP, []byte(`"codigo":"credencial_invalida"`)),
		"la reanudación sin credencial no devolvió 401 credencial_invalida: %d %s", estadoHTTP, datosHTTP)
	probarCredencialInvalidaWS(base, pinT, tokenCaducado, "T credencial caducada")
	snapTrasInvalidT := httpc.reanudar(pinT, hostT.Credencial)
	exigir(snapTrasInvalidT.Revision == revT && snapTrasInvalidT.Fase == dominio.FaseTurnoAbierto &&
		snapTrasInvalidT.Tu.Voto != nil && snapTrasInvalidT.Tu.Voto.CandidatoID == ugoID,
		"T: la credencial caducada alteró la sala o su voto: %+v", snapTrasInvalidT)

	// La sala B sigue operativa y ajena a todas las reconexiones de R y T.
	snapBPrevio := httpc.reanudar(pinB, hostB.Credencial)
	exigir(snapBPrevio.Revision == 5 && snapBPrevio.Fase == dominio.FaseTurnoAbierto &&
		snapBPrevio.Sala.Pin == pinB,
		"la sala B cambió durante las pruebas de reconexión: %+v", snapBPrevio)
	wsHostB.enviar(comando("b-pausa", "pausar", "r-1", 5, nil))
	wsHostB.recibirConfirmacion("b-pausa", "pausar", 6)
	snapBPausa := wsHostB.recibirSnapshot(6)
	exigir(snapBPausa.Fase == dominio.FasePausa && snapBPausa.Tu.Rol == dominio.RolAnfitrionDirector &&
		snapBPausa.Tu.Controles != nil && snapBPausa.Tu.Controles.Reanudar &&
		snapBPausa.Sala.Pin == pinB, "la sala B no respondió a su pausa")
	wsHostB.enviar(comando("b-reanudar", "reanudar", "r-1", 6, nil))
	wsHostB.recibirConfirmacion("b-reanudar", "reanudar", 7)
	snapBReanudada := wsHostB.recibirSnapshot(7)
	exigir(snapBReanudada.Fase == dominio.FaseTurnoAbierto && snapBReanudada.Ronda != nil &&
		snapBReanudada.Ronda.ID == "r-1", "la sala B no se reanudó tras las pruebas ajenas")

	fmt.Println("escenario-ws OK: dos salas reales, voto y cambio, confirmación privada, control denegado a observador y jugador, cierre y avance, mensajes JSON agregados sin secretos, origen ajeno 403 y frame gigante 1009; reconexión HTTP/WS tras votar sin doble voto ni duplicados, cierre tardío de socket viejo 4409, caída del host con pausa automática y reanudación manual con restante congelado, reconexión en resultado, credencial caducada 401/4401 y sala B operativa")
}
