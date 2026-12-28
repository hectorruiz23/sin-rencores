package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/salas"
)

//go:embed all:web/dist
var webDist embed.FS

func main() {
	addr := flag.String("addr", envOrDefault("ADDR", ":8080"), "dirección de escucha (host:puerto)")
	salud := flag.Bool("healthcheck", false, "comprueba /healthz del servidor local y termina")
	flag.Parse()

	if *salud {
		if err := comprobarSalud(*addr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(*addr); err != nil {
		log.Fatal(err)
	}
}

func run(addr string) error {
	dist, err := fs.Sub(webDist, "web/dist")
	if err != nil {
		return fmt.Errorf("abrir web/dist incrustado: %w", err)
	}
	registro := salas.Nuevo(salas.Opciones{})
	defer registro.Cerrar()
	handler, err := nuevoHandler(dist, registro, log.Default())
	if err != nil {
		return err
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("escuchar en %s: %w", addr, err)
	}

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(ln)
	}()

	fmt.Printf("Listening on http://%s\n", ln.Addr().String())

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-signals:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return fmt.Errorf("apagar servidor: %w", err)
		}
		if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
