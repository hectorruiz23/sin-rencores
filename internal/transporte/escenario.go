//go:build escenario

package transporte

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

// escenarioPreguntasJSON es la partida de demostración reproducible del
// entorno de pruebas. El fichero no se incrusta en el binario de producción.
//
//go:embed escenario_preguntas.json
var escenarioPreguntasJSON []byte

type archivoPreguntasEscenario struct {
	Version     int                        `json:"version"`
	Descripcion string                     `json:"descripcion"`
	Preguntas   []preguntaEscenarioArchivo `json:"preguntas"`
}

type preguntaEscenarioArchivo struct {
	Texto string       `json:"texto"`
	Tono  dominio.Tono `json:"tono"`
}

var preguntasEscenario = cargarPreguntasEscenario()

func cargarPreguntasEscenario() []dominio.PreguntaConTono {
	dec := json.NewDecoder(bytes.NewReader(escenarioPreguntasJSON))
	dec.DisallowUnknownFields()
	var archivo archivoPreguntasEscenario
	if err := dec.Decode(&archivo); err != nil {
		panic(fmt.Sprintf("transporte: fixture de escenario inválido: %v", err))
	}
	if archivo.Version != 1 {
		panic(fmt.Sprintf("transporte: versión de fixture de escenario no soportada: %d", archivo.Version))
	}
	if strings.TrimSpace(archivo.Descripcion) == "" {
		panic("transporte: fixture de escenario sin descripción")
	}
	if len(archivo.Preguntas) == 0 {
		panic("transporte: fixture de escenario sin preguntas")
	}
	preguntas := make([]dominio.PreguntaConTono, 0, len(archivo.Preguntas))
	for i, pregunta := range archivo.Preguntas {
		texto := strings.TrimSpace(pregunta.Texto)
		if texto == "" || len([]rune(texto)) < dominio.MinPregunta || len([]rune(texto)) > dominio.MaxPregunta {
			panic(fmt.Sprintf("transporte: pregunta %d del fixture de escenario inválida", i))
		}
		switch pregunta.Tono {
		case dominio.TonoNeutra, dominio.TonoPulla, dominio.TonoCarino:
		default:
			panic(fmt.Sprintf("transporte: tono %q inválido en fixture de escenario", pregunta.Tono))
		}
		preguntas = append(preguntas, dominio.PreguntaConTono{Texto: texto, Tono: pregunta.Tono})
	}
	return preguntas
}

// aplicarPreguntasEscenario reconoce la lista propia de la partida de
// demostración (texto exacto de las preguntas de ejemplo) y le asigna los
// tonos prefijados del fixture. Solo se compila con -tags escenario; el resto
// de listas y los aportes de jugadores conservan el comportamiento neutro.
func aplicarPreguntasEscenario(cfg dominio.Configuracion) dominio.Configuracion {
	if cfg.Fuente != dominio.FuentePropias || strings.TrimSpace(cfg.PreguntasPropias) == "" {
		return cfg
	}
	lineas := lineasNoVacias(cfg.PreguntasPropias)
	if len(lineas) != len(preguntasEscenario) {
		return cfg
	}
	for i, linea := range lineas {
		if linea != preguntasEscenario[i].Texto {
			return cfg
		}
	}
	cfg.PreguntasPropias = ""
	cfg.Preguntas = nil
	cfg.PreguntasConTono = append([]dominio.PreguntaConTono(nil), preguntasEscenario...)
	return cfg
}

func lineasNoVacias(texto string) []string {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	texto = strings.ReplaceAll(texto, "\r", "\n")
	var lineas []string
	for _, linea := range strings.Split(texto, "\n") {
		recortada := strings.TrimSpace(linea)
		if recortada != "" {
			lineas = append(lineas, recortada)
		}
	}
	return lineas
}
