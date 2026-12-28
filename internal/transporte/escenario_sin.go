//go:build !escenario

package transporte

import "github.com/hectorruiz23/sin-rencores/internal/dominio"

// aplicarPreguntasEscenario es un no-op en el binario de producción: las
// preguntas de ejemplo con tono prefijado solo existen en el binario de
// pruebas/escenario y no hay ninguna ruta ni campo de cliente que las active.
func aplicarPreguntasEscenario(cfg dominio.Configuracion) dominio.Configuracion {
	return cfg
}
