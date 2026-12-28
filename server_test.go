package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

const testIndex = `<!doctype html>
<html lang="es">
  <head><title>Sin Rencores</title></head>
  <body><div id="root"></div><script type="module" src="/assets/app.js"></script></body>
</html>`

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	dist := fstest.MapFS{
		"index.html":     {Data: []byte(testIndex)},
		"assets/app.js":  {Data: []byte("console.log('sin rencores')")},
		"assets/app.css": {Data: []byte("body{margin:0}")},
	}
	handler, err := newHandler(dist)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	return handler
}

func doRequest(t *testing.T, handler http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	handler := newTestHandler(t)

	rec := doRequest(t, handler, http.MethodGet, "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d, esperaba 200", rec.Code)
	}
	if got := rec.Body.String(); got != "{\"status\":\"ok\"}\n" {
		t.Fatalf("GET /healthz body = %q", got)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q, esperaba application/json", got)
	}

	rec = doRequest(t, handler, http.MethodPost, "/healthz")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz = %d, esperaba 405", rec.Code)
	}
}

func TestRootServesHTML(t *testing.T) {
	handler := newTestHandler(t)
	rec := doRequest(t, handler, http.MethodGet, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, esperaba 200", rec.Code)
	}
	if rec.Body.String() != testIndex {
		t.Fatalf("GET / no devolvió index.html")
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("Content-Type = %q, esperaba text/html", got)
	}
}

func TestDeepRouteServesSPA(t *testing.T) {
	handler := newTestHandler(t)
	rec := doRequest(t, handler, http.MethodGet, "/sala/ABC123/ronda/2")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET ruta profunda = %d, esperaba 200", rec.Code)
	}
	if rec.Body.String() != testIndex {
		t.Fatalf("la ruta profunda no devolvió index.html")
	}
}

func TestRutaPublicaPinSirveSPA(t *testing.T) {
	handler := newTestHandler(t)
	for _, target := range []string{"/j/K7M2QX", "/j/abc123"} {
		rec := doRequest(t, handler, http.MethodGet, target)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, esperaba 200", target, rec.Code)
		}
		if rec.Body.String() != testIndex {
			t.Fatalf("GET %s no devolvió index.html", target)
		}
		if strings.Contains(rec.Body.String(), "sr_") {
			t.Fatalf("GET %s no debe contener credenciales", target)
		}
	}
}

func TestStaticAssetIsServed(t *testing.T) {
	handler := newTestHandler(t)
	rec := doRequest(t, handler, http.MethodGet, "/assets/app.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js = %d, esperaba 200", rec.Code)
	}
	if got := rec.Body.String(); got != "console.log('sin rencores')" {
		t.Fatalf("body del recurso = %q", got)
	}
	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "javascript") {
		t.Fatalf("Content-Type = %q, esperaba javascript", got)
	}
}

func TestAPINotCapturedBySPA(t *testing.T) {
	handler := newTestHandler(t)
	for _, target := range []string{"/api", "/api/", "/api/salas", "/api/salas/ABC", "/api/salas/K7M2QX/jugadores"} {
		rec := doRequest(t, handler, http.MethodGet, target)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, esperaba 404", target, rec.Code)
		}
		if strings.Contains(rec.Body.String(), `id="root"`) {
			t.Fatalf("GET %s devolvió index.html", target)
		}
	}
}

func TestEmbeddedBuildIsServed(t *testing.T) {
	dist, err := fs.Sub(webDist, "web/dist")
	if err != nil {
		t.Fatalf("fs.Sub web/dist: %v", err)
	}
	handler, err := newHandler(dist)
	if err != nil {
		t.Fatalf("newHandler con el build incrustado: %v", err)
	}

	rec := doRequest(t, handler, http.MethodGet, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, esperaba 200", rec.Code)
	}
	html := rec.Body.String()
	if !strings.Contains(html, `id="root"`) {
		t.Fatalf("index.html incrustado no contiene el punto de montaje de la SPA")
	}

	assetPattern := regexp.MustCompile(`/assets/[^"']+\.js`)
	asset := assetPattern.FindString(html)
	if asset == "" {
		t.Fatalf("index.html incrustado no referencia ningún recurso JS en /assets/")
	}
	assetRec := doRequest(t, handler, http.MethodGet, asset)
	if assetRec.Code != http.StatusOK || assetRec.Body.Len() == 0 {
		t.Fatalf("GET %s = %d (body %d bytes), esperaba 200 con contenido", asset, assetRec.Code, assetRec.Body.Len())
	}
}
