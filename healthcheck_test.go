package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestURLSalud(t *testing.T) {
	casos := []struct {
		addr   string
		quiero string
		falla  bool
	}{
		{addr: ":8080", quiero: "http://127.0.0.1:8080/healthz"},
		{addr: "0.0.0.0:9000", quiero: "http://127.0.0.1:9000/healthz"},
		{addr: "[::]:8080", quiero: "http://127.0.0.1:8080/healthz"},
		{addr: "127.0.0.1:8081", quiero: "http://127.0.0.1:8081/healthz"},
		{addr: "[::1]:8082", quiero: "http://[::1]:8082/healthz"},
		{addr: "localhost:8083", quiero: "http://localhost:8083/healthz"},
		{addr: "8080", falla: true},
		{addr: "127.0.0.1:", falla: true},
	}
	for _, caso := range casos {
		got, err := urlSalud(caso.addr)
		if caso.falla {
			if err == nil {
				t.Errorf("urlSalud(%q) = %q, esperaba error", caso.addr, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("urlSalud(%q): %v", caso.addr, err)
			continue
		}
		if got != caso.quiero {
			t.Errorf("urlSalud(%q) = %q, esperaba %q", caso.addr, got, caso.quiero)
		}
	}
}

func TestComprobarSalud(t *testing.T) {
	handler := http.NewServeMux()
	handler.HandleFunc("/healthz", handleHealthz)
	ok := httptest.NewServer(handler)
	defer ok.Close()
	if err := comprobarSalud(ok.Listener.Addr().String()); err != nil {
		t.Fatalf("comprobarSalud con /healthz válido: %v", err)
	}

	malo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer malo.Close()
	if err := comprobarSalud(malo.Listener.Addr().String()); err == nil {
		t.Fatal("comprobarSalud aceptó un 503")
	}

	documento := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>no es salud</html>"))
	}))
	defer documento.Close()
	if err := comprobarSalud(documento.Listener.Addr().String()); err == nil {
		t.Fatal("comprobarSalud aceptó una respuesta que no es JSON de salud")
	}
}
