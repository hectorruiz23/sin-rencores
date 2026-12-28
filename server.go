package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/hectorruiz23/sin-rencores/internal/salas"
	"github.com/hectorruiz23/sin-rencores/internal/transporte"
)

func newHandler(dist fs.FS) (http.Handler, error) {
	return nuevoHandler(dist, salas.Nuevo(salas.Opciones{}), log.Default())
}

func nuevoHandler(dist fs.FS, registro *salas.Registro, logger *log.Logger) (http.Handler, error) {
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return nil, fmt.Errorf("leer index.html incrustado: %w", err)
	}

	spa := &spaHandler{
		dist:   dist,
		static: http.FileServerFS(dist),
		index:  index,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealthz)
	api := transporte.Nuevo(registro, transporte.Opciones{Logger: logger})
	mux.Handle("/api", api)
	mux.Handle("/api/", api)
	mux.Handle("/", spa)
	return mux, nil
}

type spaHandler struct {
	dist   fs.FS
	static http.Handler
	index  []byte
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if isAPIPath(r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name != "" {
		if info, err := fs.Stat(h.dist, name); err == nil && !info.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			h.static.ServeHTTP(w, r)
			return
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Length", strconv.Itoa(len(h.index)))
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.index)
}

func isAPIPath(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/")
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	}
}
