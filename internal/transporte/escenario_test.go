//go:build escenario

package transporte

import (
	"strings"
	"testing"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

func TestEscenarioPreguntasDemoAsignacionDeTono(t *testing.T) {
	if len(preguntasEscenario) != 3 {
		t.Fatalf("preguntas de escenario = %d, esperaba 3", len(preguntasEscenario))
	}
	tonos := []dominio.Tono{dominio.TonoPulla, dominio.TonoCarino, dominio.TonoNeutra}
	textos := make([]string, 0, len(preguntasEscenario))
	for i, pregunta := range preguntasEscenario {
		if pregunta.Tono != tonos[i] {
			t.Errorf("tono[%d] = %q, esperaba %q", i, pregunta.Tono, tonos[i])
		}
		textos = append(textos, pregunta.Texto)
	}

	base := dominio.Configuracion{
		Modalidad: dominio.ModalidadAnfitrionJugador,
		Anfitrion: &dominio.Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:    dominio.FuentePropias,
	}
	demo := base
	demo.PreguntasPropias = strings.Join(textos, "\n")
	aplicada := aplicarPreguntasEscenario(demo)
	if len(aplicada.PreguntasConTono) != len(preguntasEscenario) {
		t.Fatalf("PreguntasConTono = %d, esperaba %d", len(aplicada.PreguntasConTono), len(preguntasEscenario))
	}
	if aplicada.PreguntasPropias != "" || len(aplicada.Preguntas) != 0 {
		t.Fatalf("la lista propia demo no se sustituyó: %+v", aplicada)
	}
	for i, pregunta := range aplicada.PreguntasConTono {
		if pregunta != preguntasEscenario[i] {
			t.Errorf("pregunta aplicada[%d] = %+v, esperaba %+v", i, pregunta, preguntasEscenario[i])
		}
	}

	otra := base
	otra.PreguntasPropias = "¿Quién organiza el plan del viernes?\n" + textos[1]
	sinCambios := aplicarPreguntasEscenario(otra)
	if len(sinCambios.PreguntasConTono) != 0 || sinCambios.PreguntasPropias != otra.PreguntasPropias {
		t.Fatalf("una lista ajena al fixture no debe recibir tonos: %+v", sinCambios)
	}
}
