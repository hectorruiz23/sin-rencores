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
		if !clavesExactas(objeto, "tipo", "revision", "hora_servidor", "fase", "sala", "plazo", "pausa", "lobby", "ronda", "resultado", "clasificacion", "tu") {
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
	if !clavesExactas(resultado, "pregunta", "podio") {
		fallar("%s: resultado debe contener solo pregunta y podio: %s", donde, raw)
	}
	var podio []map[string]json.RawMessage
	if err := json.Unmarshal(resultado["podio"], &podio); err != nil {
		fallar("%s: podio inválido: %v", donde, err)
	}
	exigir(len(podio) <= 3, "%s: podio con %d entradas", donde, len(podio))
	for i, entrada := range podio {
		if !clavesExactas(entrada, "nombre", "avatar", "porcentaje") {
			fallar("%s: entrada de podio %d con campos inesperados", donde, i)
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
		if !clavesExactas(fila, "posicion", "nombre", "avatar", "aciertos") {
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
	if len(os.Args) != 2 {
		fallar("uso: escenario <url_base>")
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
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(6)
		exigir(snap.Ronda != nil && snap.Ronda.ID == "r-1" && snap.Tu.Voto == nil, "%s: apertura sin voto propio esperada", c.nombre)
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
	for _, c := range []*clienteWS{wsHostA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(7)
		exigir(snap.Tu.Voto == nil, "%s recibió el voto de Carlos", c.nombre)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("voto-carlos")), "%s recibió la confirmación ajena", c.nombre)
	}

	wsCarlosA.enviar(comando("cambio-carlos", "cambiar_voto", "r-1", 7, map[string]any{"candidato_id": candidatos[0].ID}))
	wsCarlosA.recibirConfirmacion("cambio-carlos", "cambiar_voto", 8)
	snapCambio := wsCarlosA.recibirSnapshot(8)
	exigir(snapCambio.Tu.Voto != nil && snapCambio.Tu.Voto.CandidatoID == candidatos[0].ID, "Carlos no ve su voto cambiado")
	for _, c := range []*clienteWS{wsHostA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(8)
		exigir(snap.Tu.Voto == nil, "%s recibió el voto cambiado de Carlos", c.nombre)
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
	wsHostA.recibirSnapshot(11)
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		c.recibirSnapshot(11)
	}

	// Cierre (revisión 12): resultado agregado sin votos, autores ni ranking.
	wsHostA.enviar(comando("a-cierre", "cerrar_ronda", "r-1", 11, nil))
	wsHostA.recibirConfirmacion("a-cierre", "cerrar_ronda", 12)
	resultado := wsHostA.recibirSnapshot(12)
	exigir(resultado.Fase == dominio.FaseResultado && resultado.Resultado != nil, "A no cerró en resultado")
	podio := resultado.Resultado.Podio
	exigir(len(podio) == 3, "podio con %d entradas, esperaba 3", len(podio))
	exigir(podio[0].Nombre == "Héctor" && podio[0].Porcentaje == 50 &&
		podio[1].Nombre == "Carlos" && podio[1].Porcentaje == 25 &&
		podio[2].Nombre == "María" && podio[2].Porcentaje == 25, "podio inesperado: %+v", podio)
	for _, c := range []*clienteWS{wsHostA, wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		var snap *dominio.Snapshot
		if c == wsHostA {
			snap = resultado
		} else {
			snap = c.recibirSnapshot(12)
		}
		exigir(snap.Fase == dominio.FaseResultado && snap.Resultado != nil && len(snap.Resultado.Podio) == 3,
			"%s no recibió el resultado", c.nombre)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("a-cierre")), "%s recibió la confirmación ajena de cierre", c.nombre)
		// El propio Pablo aparece en su tu.jugador, así que el bloque resultado
		// se inspecciona por separado para excluir participantes fuera del podio.
		var mapa map[string]json.RawMessage
		if err := json.Unmarshal(c.ultimoCrudo, &mapa); err != nil {
			fallar("resultado de %s no es JSON: %v", c.nombre, err)
		}
		exigir(!bytes.Contains(mapa["resultado"], []byte("Pablo")), "%s: el resultado incluye a Pablo, fuera del podio", c.nombre)
	}

	// Avance a la ronda 2 (revisión 13) y finalización en ronda abierta (14).
	wsHostA.enviar(comando("a-siguiente", "siguiente", nil, 12, nil))
	wsHostA.recibirConfirmacion("a-siguiente", "siguiente", 13)
	siguiente := wsHostA.recibirSnapshot(13)
	exigir(siguiente.Fase == dominio.FaseTurnoAbierto && siguiente.Ronda != nil && siguiente.Ronda.Numero == 2 && siguiente.Ronda.ID != "r-1",
		"la sala A no avanzó a la ronda 2")
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(13)
		exigir(snap.Fase == dominio.FaseTurnoAbierto && snap.Ronda != nil && snap.Ronda.Numero == 2, "%s no recibió la ronda 2", c.nombre)
	}
	wsHostA.enviar(comando("a-final", "finalizar", nil, 13, nil))
	wsHostA.recibirConfirmacion("a-final", "finalizar", 14)
	finalHost := wsHostA.recibirSnapshot(14)
	exigir(finalHost.Fase == dominio.FaseFinalizado && len(finalHost.Clasificacion) == 4, "final de A inesperado: %+v", finalHost)
	exigir(finalHost.Clasificacion[0].Nombre == "Carlos" && finalHost.Clasificacion[0].Posicion == 1 && finalHost.Clasificacion[0].Aciertos == 1,
		"clasificación final inesperada: %+v", finalHost.Clasificacion)
	exigir(finalHost.Tu.Controles != nil && !finalHost.Tu.Controles.Siguiente && !finalHost.Tu.Controles.Finalizar, "controles encendidos en finalizado")
	for _, c := range []*clienteWS{wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		snap := c.recibirSnapshot(14)
		exigir(snap.Fase == dominio.FaseFinalizado && len(snap.Clasificacion) == 4, "%s no recibió la clasificación final", c.nombre)
		exigir(!bytes.Contains(c.ultimoCrudo, []byte("a-final")), "%s recibió la confirmación ajena de finalizar", c.nombre)
		esperada, _ := json.Marshal(finalHost.Clasificacion)
		recibida, _ := json.Marshal(snap.Clasificacion)
		exigir(bytes.Equal(esperada, recibida), "%s: clasificación final distinta por rol", c.nombre)
	}

	// Sin mensajes sobrantes antes de la prueba final.
	for _, c := range []*clienteWS{wsHostA, wsCarlosA, wsMariaA, wsPabloA, wsObsA} {
		c.sinMensaje(20 * time.Millisecond)
	}

	// Frame sobredimensionado tras autenticar: cierre 1009 y estado intacto.
	enorme := append([]byte(`{"tipo":"comando","id":"grande","nombre":"finalizar","ronda_id":null,"version":14,"datos":{"texto":"`),
		bytes.Repeat([]byte("x"), limiteFrame)...)
	enorme = append(enorme, []byte(`"}}`)...)
	wsObsA.enviarCrudo(enorme)
	exigir(wsObsA.esperarCierre(3*time.Second) == 1009, "el frame sobredimensionado no cerró con 1009")
	wsHostA.sinMensaje(40 * time.Millisecond)
	exigir(httpc.reanudar(pinA, hostA.Credencial).Revision == 14, "el frame sobredimensionado alteró la sala")

	fmt.Println("escenario-ws OK: dos salas reales, voto y cambio, confirmación privada, control denegado a observador y jugador, cierre y avance, mensajes JSON agregados sin secretos, origen ajeno 403 y frame gigante 1009")
}
