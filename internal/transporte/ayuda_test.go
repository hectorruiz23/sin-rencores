package transporte

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
	"github.com/hectorruiz23/sin-rencores/internal/salas"
)

var (
	patronCredencialPrueba = regexp.MustCompile(`^sr_[A-Za-z0-9_-]{43,}$`)
	patronPINPrueba        = regexp.MustCompile(`^[A-Z0-9]{6}$`)
)

type relojPrueba struct {
	mu    sync.Mutex
	ahora time.Time
}

func (r *relojPrueba) Ahora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ahora
}

func (r *relojPrueba) Despues(d time.Duration) (<-chan time.Time, func()) {
	return make(chan time.Time), func() {}
}

func (r *relojPrueba) avanzar(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ahora = r.ahora.Add(d)
}

type bufferSeguro struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *bufferSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *bufferSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *bufferSeguro) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]byte(nil), b.buf.Bytes()...)
}

type entornoPrueba struct {
	t        *testing.T
	handler  *Handler
	registro *salas.Registro
	reloj    *relojPrueba
	logs     *bufferSeguro
}

func nuevoEntornoPrueba(t *testing.T, opciones Opciones) *entornoPrueba {
	t.Helper()
	reloj := &relojPrueba{ahora: time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)}
	registro := salas.Nuevo(salas.Opciones{Reloj: reloj})
	t.Cleanup(registro.Cerrar)
	logs := &bufferSeguro{}
	if opciones.Logger == nil {
		opciones.Logger = log.New(logs, "", 0)
	}
	handler := Nuevo(registro, opciones)
	return &entornoPrueba{t: t, handler: handler, registro: registro, reloj: reloj, logs: logs}
}

func (e *entornoPrueba) peticion(metodo, ruta, cuerpo string, cabeceras map[string]string) *httptest.ResponseRecorder {
	return e.peticionDesde("192.0.2.1:1234", metodo, ruta, cuerpo, cabeceras)
}

func (e *entornoPrueba) peticionDesde(remote, metodo, ruta, cuerpo string, cabeceras map[string]string) *httptest.ResponseRecorder {
	var lector io.Reader = http.NoBody
	if cuerpo != "" {
		lector = strings.NewReader(cuerpo)
	}
	req := httptest.NewRequest(metodo, ruta, lector)
	req.RemoteAddr = remote
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for clave, valor := range cabeceras {
		req.Header.Set(clave, valor)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func (e *entornoPrueba) peticionConCabecerasMultiples(metodo, ruta, cuerpo string, cabeceras [][2]string) *httptest.ResponseRecorder {
	var lector io.Reader = http.NoBody
	if cuerpo != "" {
		lector = strings.NewReader(cuerpo)
	}
	req := httptest.NewRequest(metodo, ruta, lector)
	req.RemoteAddr = "192.0.2.1:1234"
	for _, par := range cabeceras {
		req.Header.Add(par[0], par[1])
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func decodificarEstrictoPrueba(t *testing.T, datos []byte, destino any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		t.Fatalf("decodificar %s: %v", datos, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("contenido extra tras el JSON: %v", err)
	}
}

func verificarCabecerasJSONPrueba(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, esperaba application/json; charset=utf-8", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, esperaba no-store", got)
	}
}

func validarClavesExactasPrueba(t *testing.T, datos []byte, contexto string, esperadas ...string) map[string]json.RawMessage {
	t.Helper()
	var objeto map[string]json.RawMessage
	if err := json.Unmarshal(datos, &objeto); err != nil {
		t.Fatalf("%s: JSON inválido: %v", contexto, err)
	}
	if len(objeto) != len(esperadas) {
		t.Fatalf("%s: %d campos, esperaba %d (%v)", contexto, len(objeto), len(esperadas), esperadas)
	}
	for _, clave := range esperadas {
		if _, ok := objeto[clave]; !ok {
			t.Fatalf("%s: falta el campo %q", contexto, clave)
		}
	}
	return objeto
}

func verificarCredencialPrueba(t *testing.T, credencial, pin string) {
	t.Helper()
	if !patronCredencialPrueba.MatchString(credencial) {
		t.Fatalf("credencial con formato inválido: %q", credencial)
	}
	if pin != "" && strings.Contains(credencial, pin) {
		t.Fatalf("la credencial no debe derivarse del PIN: %q", credencial)
	}
	carga, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(credencial, prefijoCredencial))
	if err != nil || len(carga) < 32 {
		t.Fatalf("la credencial debe llevar al menos 32 bytes aleatorios en base64url: %q (%v)", credencial, err)
	}
}

func verificarSnapshotPrueba(t *testing.T, snapshotRaw json.RawMessage, credencial string) {
	t.Helper()
	validarClavesExactasPrueba(t, snapshotRaw, "snapshot",
		"tipo", "revision", "hora_servidor", "fase", "sala", "plazo", "progreso", "pausa",
		"lobby", "ronda", "resultado", "clasificacion", "tu")
	var snapshot dominio.Snapshot
	decodificarEstrictoPrueba(t, snapshotRaw, &snapshot)
	if snapshot.Tipo != "snapshot" {
		t.Fatalf("tipo de snapshot = %q", snapshot.Tipo)
	}
	if snapshot.Sala.URLPublica != "/j/"+snapshot.Sala.Pin {
		t.Fatalf("url_publica = %q", snapshot.Sala.URLPublica)
	}
	if credencial != "" && bytes.Contains(snapshotRaw, []byte(credencial)) {
		t.Fatal("el snapshot no debe contener la credencial")
	}
	if bytes.Contains(snapshotRaw, []byte("sr_")) {
		t.Fatal("el snapshot no debe contener secretos con prefijo sr_")
	}
}

func decodificarCredencialPrueba(t *testing.T, rec *httptest.ResponseRecorder) (respuestaCredencial, dominio.Snapshot) {
	t.Helper()
	if rec.Code != http.StatusCreated {
		t.Fatalf("estado = %d, esperaba 201; cuerpo: %s", rec.Code, rec.Body.String())
	}
	verificarCabecerasJSONPrueba(t, rec)
	objeto := validarClavesExactasPrueba(t, rec.Body.Bytes(), "respuesta con credencial", "credencial", "snapshot")
	var resp respuestaCredencial
	decodificarEstrictoPrueba(t, rec.Body.Bytes(), &resp)
	verificarCredencialPrueba(t, resp.Credencial, resp.Snapshot.Sala.Pin)
	verificarSnapshotPrueba(t, objeto["snapshot"], resp.Credencial)
	if bytes.Count(rec.Body.Bytes(), []byte(resp.Credencial)) != 1 {
		t.Fatalf("la credencial debe aparecer solo en el campo credencial de la respuesta")
	}
	return resp, resp.Snapshot
}

func crearSalaPrueba(t *testing.T, e *entornoPrueba, cuerpo string) (respuestaCredencial, dominio.Snapshot) {
	t.Helper()
	rec := e.peticion(http.MethodPost, "/api/salas", cuerpo, nil)
	return decodificarCredencialPrueba(t, rec)
}

func crearSalaJugadorPrueba(t *testing.T, e *entornoPrueba) (respuestaCredencial, dominio.Snapshot) {
	t.Helper()
	return crearSalaPrueba(t, e, `{"modalidad":"anfitrion_jugador","perfil":{"nombre":"Héctor","avatar":"zorro"}}`)
}

func unirJugadorPrueba(t *testing.T, e *entornoPrueba, pin, cuerpo string) (respuestaCredencial, dominio.Snapshot) {
	t.Helper()
	rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/jugadores", cuerpo, nil)
	return decodificarCredencialPrueba(t, rec)
}

func unirObservadorPrueba(t *testing.T, e *entornoPrueba, pin string) (respuestaCredencial, dominio.Snapshot) {
	t.Helper()
	rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/observadores", "{}", nil)
	return decodificarCredencialPrueba(t, rec)
}

func reanudarPrueba(t *testing.T, e *entornoPrueba, pin, credencial string) dominio.Snapshot {
	t.Helper()
	rec := e.peticion(http.MethodPost, "/api/salas/"+pin+"/reanudar", "", map[string]string{
		"Authorization": "Bearer " + credencial,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("reanudar = %d, esperaba 200; cuerpo: %s", rec.Code, rec.Body.String())
	}
	verificarCabecerasJSONPrueba(t, rec)
	objeto := validarClavesExactasPrueba(t, rec.Body.Bytes(), "respuesta de reanudar", "snapshot")
	var resp respuestaReanudar
	decodificarEstrictoPrueba(t, rec.Body.Bytes(), &resp)
	verificarSnapshotPrueba(t, objeto["snapshot"], credencial)
	return resp.Snapshot
}

func esperarErrorPrueba(t *testing.T, rec *httptest.ResponseRecorder, estado int, codigo string) errorJSON {
	t.Helper()
	if rec.Code != estado {
		t.Fatalf("estado = %d, esperaba %d (%s); cuerpo: %s", rec.Code, estado, codigo, rec.Body.String())
	}
	verificarCabecerasJSONPrueba(t, rec)
	objeto := validarClavesExactasPrueba(t, rec.Body.Bytes(), "respuesta de error", "error")
	var sobre struct {
		Error errorJSON `json:"error"`
	}
	decodificarEstrictoPrueba(t, rec.Body.Bytes(), &sobre)
	if sobre.Error.Codigo != codigo {
		t.Fatalf("codigo = %q, esperaba %q; cuerpo: %s", sobre.Error.Codigo, codigo, rec.Body.String())
	}
	if strings.TrimSpace(sobre.Error.Mensaje) == "" {
		t.Fatalf("el error %q no trae mensaje", codigo)
	}
	_ = objeto
	return sobre.Error
}

func noContieneCredencialPrueba(t *testing.T, datos []byte, contexto string, credenciales ...string) {
	t.Helper()
	for _, credencial := range credenciales {
		if credencial != "" && bytes.Contains(datos, []byte(credencial)) {
			t.Fatalf("%s contiene la credencial %q", contexto, credencial)
		}
	}
	if bytes.Contains(datos, []byte("Bearer ")) {
		t.Fatalf("%s contiene una cabecera Bearer", contexto)
	}
}

func cuerpoConTamanoPrueba(total int) string {
	base := `{"modalidad":"anfitrion_director","perfil":null}`
	if total <= len(base) {
		return base
	}
	return base + strings.Repeat(" ", total-len(base))
}
