package salas

import (
	"crypto/rand"
	"errors"
	"fmt"
)

const (
	longitudPIN = 6
	alfabetoPIN = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var (
	// ErrPINInvalido indica que el generador inyectado devolvió un PIN que no
	// cumple el formato público de seis caracteres [A-Z0-9].
	ErrPINInvalido = errors.New("salas: el generador devolvió un PIN con formato inválido")
	// ErrPINNoDisponible indica que se agotaron los reintentos por colisión.
	ErrPINNoDisponible = errors.New("salas: no se encontró un PIN libre tras varios intentos")
)

// GeneradorPIN produce identificadores públicos de sala. Las pruebas pueden
// inyectar una secuencia fija para forzar colisiones.
type GeneradorPIN interface {
	GenerarPIN() (string, error)
}

// FuncionPIN adapta una función a GeneradorPIN.
type FuncionPIN func() (string, error)

// GenerarPIN llama a la función subyacente.
func (f FuncionPIN) GenerarPIN() (string, error) {
	return f()
}

type generadorPINAleatorio struct{}

func (generadorPINAleatorio) GenerarPIN() (string, error) {
	pin := make([]byte, 0, longitudPIN)
	buffer := make([]byte, 64)
	for len(pin) < longitudPIN {
		if _, err := rand.Read(buffer); err != nil {
			return "", fmt.Errorf("salas: no se pudo generar el PIN: %w", err)
		}
		for _, valor := range buffer {
			// 252 es el mayor múltiplo de 36 que cabe en un byte: descartar el
			// resto evita sesgo de módulo.
			if int(valor) >= len(alfabetoPIN)*7 {
				continue
			}
			pin = append(pin, alfabetoPIN[int(valor)%len(alfabetoPIN)])
			if len(pin) == longitudPIN {
				break
			}
		}
	}
	return string(pin), nil
}

func pinValido(pin string) bool {
	if len(pin) != longitudPIN {
		return false
	}
	for i := 0; i < len(pin); i++ {
		c := pin[i]
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}
