package main

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

var patronRecursoHTML = regexp.MustCompile(`(?:src|href)="(/assets/[^"#?]+)"`)

func (c *clienteHTTP) obtener(ruta string) (int, http.Header, []byte) {
	req, err := http.NewRequest(http.MethodGet, c.base+ruta, nil)
	if err != nil {
		fallar("crear GET %s: %v", ruta, err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		fallar("GET %s: %v", ruta, err)
	}
	defer resp.Body.Close()
	var cuerpo bytes.Buffer
	if _, err := cuerpo.ReadFrom(resp.Body); err != nil {
		fallar("leer GET %s: %v", ruta, err)
	}
	return resp.StatusCode, resp.Header, cuerpo.Bytes()
}

func catalogoContiene(pregunta string) bool {
	for _, candidata := range dominio.Catalogo() {
		if candidata == pregunta {
			return true
		}
	}
	return false
}

// ejecutarHumo comprueba el binario real servido en base: salud, SPA con sus
// recursos en /j/{pin}, ruta profunda, catálogo embebido y actualización
// WebSocket observada por un observador. Reutiliza el cliente de prueba.
func ejecutarHumo(base string) {
	httpc := &clienteHTTP{base: base, http: &http.Client{Timeout: 10 * time.Second}}

	estado, cabeceras, cuerpo := httpc.obtener("/healthz")
	exigir(estado == http.StatusOK, "GET /healthz devolvió %d, esperaba 200", estado)
	exigir(strings.HasPrefix(cabeceras.Get("Content-Type"), "application/json"),
		"GET /healthz Content-Type = %q, esperaba application/json", cabeceras.Get("Content-Type"))
	exigir(strings.TrimSpace(string(cuerpo)) == `{"status":"ok"}`,
		"GET /healthz devolvió %q, esperaba {\"status\":\"ok\"}", cuerpo)

	host := httpc.crearSala(map[string]any{
		"modalidad":      "anfitrion_jugador",
		"temporizador_s": 30,
		"perfil":         map[string]any{"nombre": "Humo", "avatar": "zorro"},
		"preguntas":      map[string]any{"fuente": "catalogo"},
	})
	pin := host.Snapshot.Sala.Pin

	estado, _, raiz := httpc.obtener("/")
	exigir(estado == http.StatusOK && bytes.Contains(raiz, []byte(`id="root"`)),
		"GET / no sirvió la SPA: estado %d", estado)
	estado, _, htmlPublica := httpc.obtener("/j/" + pin)
	exigir(estado == http.StatusOK, "GET /j/%s devolvió %d, esperaba 200", pin, estado)
	exigir(bytes.Equal(raiz, htmlPublica), "GET /j/%s no sirvió el mismo HTML que /", pin)
	exigir(!bytes.Contains(htmlPublica, []byte("sr_")), "GET /j/%s contiene una credencial", pin)
	estado, _, htmlProfunda := httpc.obtener("/sala/" + pin + "/ronda/2")
	exigir(estado == http.StatusOK && bytes.Equal(raiz, htmlProfunda),
		"la ruta profunda devolvió %d o un HTML distinto de /", estado)

	recursos := patronRecursoHTML.FindAllSubmatch(htmlPublica, -1)
	exigir(len(recursos) > 0, "index.html de /j/%s no referencia recursos de /assets/", pin)
	vistos := make(map[string]bool, len(recursos))
	js, css := 0, 0
	for _, coincidencia := range recursos {
		recurso := string(coincidencia[1])
		if vistos[recurso] {
			continue
		}
		vistos[recurso] = true
		estado, cabeceras, cuerpo := httpc.obtener(recurso)
		exigir(estado == http.StatusOK, "GET %s devolvió %d, esperaba 200", recurso, estado)
		exigir(len(cuerpo) > 0, "GET %s devolvió un cuerpo vacío", recurso)
		tipo := cabeceras.Get("Content-Type")
		switch {
		case strings.HasSuffix(recurso, ".js"):
			js++
			exigir(strings.Contains(tipo, "javascript"),
				"GET %s no se sirvió como JavaScript: %q", recurso, tipo)
		case strings.HasSuffix(recurso, ".css"):
			css++
			exigir(strings.Contains(tipo, "text/css"),
				"GET %s no se sirvió como CSS: %q", recurso, tipo)
		}
	}
	exigir(js > 0, "index.html de /j/%s no referencia ningún JavaScript", pin)
	exigir(css > 0, "index.html de /j/%s no referencia ningún CSS", pin)

	catalogo := dominio.Catalogo()
	exigir(len(catalogo) >= 12, "el catálogo embebido tiene %d preguntas, esperaba al menos 12", len(catalogo))

	httpc.altaJugador(pin, "Ana", "gata")
	httpc.altaJugador(pin, "Luis", "oso")
	observador := httpc.altaObservador(pin)

	wsHost := conectarWS(base, pin, host.Credencial, "humo anfitrión")
	wsObs := conectarWS(base, pin, observador.Credencial, "humo observador")

	snapHost := wsHost.recibirSnapshot(4)
	snapObs := wsObs.recibirSnapshot(4)
	exigir(snapHost.Fase == dominio.FaseLobby && snapHost.Tu.Rol == dominio.RolAnfitrionJugador &&
		snapHost.Lobby != nil && len(snapHost.Lobby.Jugadores) == 3,
		"snapshot inicial del anfitrión inesperado: %+v", snapHost)
	exigir(snapObs.Fase == dominio.FaseLobby && snapObs.Tu.Rol == dominio.RolObservador &&
		snapObs.Tu.Jugador == nil && snapObs.Tu.Controles == nil &&
		!snapObs.Tu.PuedeVotar && !snapObs.Tu.PuedeAportar,
		"el observador no tiene la vista pasiva esperada: %+v", snapObs.Tu)

	wsHost.enviar(comando("humo-iniciar", "iniciar_partida", nil, 4, nil))
	wsHost.recibirConfirmacion("humo-iniciar", "iniciar_partida", 5)
	rondaHost := wsHost.recibirSnapshot(5)
	rondaObs := wsObs.recibirSnapshot(5)
	exigir(rondaHost.Fase == dominio.FaseTurnoAbierto && rondaHost.Ronda != nil,
		"el anfitrión no abrió la ronda: %+v", rondaHost.Fase)
	exigir(rondaObs.Revision == 5 && rondaObs.Fase == dominio.FaseTurnoAbierto &&
		rondaObs.Ronda != nil && rondaObs.Ronda.ID == rondaHost.Ronda.ID &&
		rondaObs.Ronda.Pregunta == rondaHost.Ronda.Pregunta,
		"el observador no recibió la actualización WS de la ronda: %+v", rondaObs)
	exigir(len(rondaObs.Ronda.Candidatos) == 3,
		"la ronda abierta tiene %d candidatos, esperaba 3", len(rondaObs.Ronda.Candidatos))
	exigir(catalogoContiene(rondaObs.Ronda.Pregunta),
		"la pregunta %q no pertenece al catálogo embebido", rondaObs.Ronda.Pregunta)

	abandonarWS(wsHost)
	abandonarWS(wsObs)
	fmt.Printf("humo OK: pin=%s revision=%d catalogo=%d recursos=%d\n",
		pin, rondaObs.Revision, len(catalogo), len(vistos))
}
