package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// urlSalud traduce la dirección de escucha a la URL local de /healthz. Las
// direcciones comodín se comprueban por loopback para que el healthcheck del
// contenedor funcione sin curl ni wget.
func urlSalud(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("dirección de escucha inválida %q: %w", addr, err)
	}
	if port == "" {
		return "", fmt.Errorf("dirección de escucha %q sin puerto", addr)
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz", nil
}

func comprobarSalud(addr string) error {
	target, err := urlSalud(addr)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(target)
	if err != nil {
		return fmt.Errorf("GET %s: %w", target, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s devolvió %d", target, resp.StatusCode)
	}
	var estado struct {
		Status string `json:"status"`
	}
	dec := json.NewDecoder(io.LimitReader(resp.Body, 1024))
	if err := dec.Decode(&estado); err != nil {
		return fmt.Errorf("respuesta de salud inválida: %w", err)
	}
	if estado.Status != "ok" {
		return fmt.Errorf("respuesta de salud inesperada: %q", estado.Status)
	}
	return nil
}
