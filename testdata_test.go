package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

type archivoPartidas struct {
	Version     int              `json:"version"`
	Descripcion string           `json:"descripcion"`
	Partidas    []partidaEjemplo `json:"partidas"`
}

type partidaEjemplo struct {
	ID          string            `json:"id"`
	Descripcion string            `json:"descripcion"`
	Pregunta    string            `json:"pregunta"`
	Jugadores   []string          `json:"jugadores"`
	Votos       []votoEjemplo     `json:"votos"`
	Esperado    resultadoEsperado `json:"esperado"`
}

type votoEjemplo struct {
	Votante   string `json:"votante"`
	Candidato string `json:"candidato"`
}

type resultadoEsperado struct {
	TotalVotos   int            `json:"total_votos"`
	Abstenciones []string       `json:"abstenciones"`
	Podio        []podioEjemplo `json:"podio"`
	Puntos       []int          `json:"puntos"`
}

type podioEjemplo struct {
	Nombre     string `json:"nombre"`
	Votos      int    `json:"votos"`
	Porcentaje int    `json:"porcentaje"`
}

func cargarPartidasEjemplo(t *testing.T) archivoPartidas {
	t.Helper()

	data, err := os.ReadFile("testdata/partidas.json")
	if err != nil {
		t.Fatalf("leer testdata/partidas.json: %v", err)
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var archivo archivoPartidas
	if err := dec.Decode(&archivo); err != nil {
		t.Fatalf("decodificar testdata/partidas.json: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("testdata/partidas.json debe contener un único valor JSON; sobra contenido (error: %v)", err)
	}
	return archivo
}

func TestPartidasJSONValidoYCoherente(t *testing.T) {
	archivo := cargarPartidasEjemplo(t)

	if archivo.Version != 1 {
		t.Fatalf("version de testdata/partidas.json = %d, esperaba 1", archivo.Version)
	}
	if strings.TrimSpace(archivo.Descripcion) == "" {
		t.Fatal("descripcion general vacía")
	}
	if len(archivo.Partidas) == 0 {
		t.Fatal("testdata/partidas.json no contiene partidas")
	}

	ids := make(map[string]bool, len(archivo.Partidas))
	for _, p := range archivo.Partidas {
		if strings.TrimSpace(p.ID) == "" {
			t.Fatal("partida con id vacío")
		}
		if ids[p.ID] {
			t.Fatalf("id de partida duplicado: %s", p.ID)
		}
		ids[p.ID] = true
	}
	for _, requerido := range []string{
		"ejemplo_base", "empate_primero", "empate_al_corte", "abstencion",
		"cero_votos", "unanimidad", "un_voto_por_candidato",
	} {
		if !ids[requerido] {
			t.Errorf("falta el ejemplo requerido %q", requerido)
		}
	}

	for _, p := range archivo.Partidas {
		t.Run(p.ID, func(t *testing.T) {
			validarPartidaEjemplo(t, p)
		})
	}
}

func validarPartidaEjemplo(t *testing.T, p partidaEjemplo) {
	t.Helper()

	if strings.TrimSpace(p.Descripcion) == "" {
		t.Error("descripcion vacía")
	}
	if strings.TrimSpace(p.Pregunta) == "" {
		t.Error("pregunta vacía")
	}
	if len(p.Jugadores) < 3 || len(p.Jugadores) > 20 {
		t.Errorf("jugadores = %d, debe estar entre 3 y 20", len(p.Jugadores))
	}

	indice := make(map[string]int, len(p.Jugadores))
	for i, nombre := range p.Jugadores {
		if strings.TrimSpace(nombre) == "" {
			t.Fatalf("jugador %d con nombre vacío", i)
		}
		if _, duplicado := indice[nombre]; duplicado {
			t.Fatalf("jugador duplicado: %q", nombre)
		}
		indice[nombre] = i
	}

	votoPorVotante := make(map[string]string, len(p.Votos))
	for _, voto := range p.Votos {
		if _, ok := indice[voto.Votante]; !ok {
			t.Errorf("votante desconocido: %q", voto.Votante)
		}
		if _, ok := indice[voto.Candidato]; !ok {
			t.Errorf("candidato desconocido: %q", voto.Candidato)
		}
		if _, yaVoto := votoPorVotante[voto.Votante]; yaVoto {
			t.Errorf("voto duplicado para %q", voto.Votante)
		}
		votoPorVotante[voto.Votante] = voto.Candidato
	}
	if p.Esperado.TotalVotos != len(p.Votos) {
		t.Errorf("total_votos = %d, pero hay %d votos", p.Esperado.TotalVotos, len(p.Votos))
	}

	abstenciones := make([]string, 0, len(p.Jugadores))
	for _, nombre := range p.Jugadores {
		if _, voto := votoPorVotante[nombre]; !voto {
			abstenciones = append(abstenciones, nombre)
		}
	}
	if !slices.Equal(p.Esperado.Abstenciones, abstenciones) {
		t.Errorf("abstenciones = %v, esperaba %v", p.Esperado.Abstenciones, abstenciones)
	}
	if len(p.Esperado.Puntos) != len(p.Jugadores) {
		t.Fatalf("puntos tiene %d entradas, esperaba %d (una por jugador)", len(p.Esperado.Puntos), len(p.Jugadores))
	}

	puntos := make([]int, len(p.Jugadores))
	podio := make([]podioEjemplo, 0, 3)
	if len(p.Votos) == 0 {
		for i, valor := range p.Esperado.Puntos {
			if valor != 0 {
				t.Errorf("puntos[%d] = %d sin votos, esperaba 0", i, valor)
			}
		}
	} else {
		conteo := make(map[string]int)
		maximo := 0
		for _, voto := range p.Votos {
			conteo[voto.Candidato]++
			if conteo[voto.Candidato] > maximo {
				maximo = conteo[voto.Candidato]
			}
		}
		ganadores := make(map[string]bool)
		for candidato, votos := range conteo {
			if votos == maximo {
				ganadores[candidato] = true
			}
		}
		for votante, candidato := range votoPorVotante {
			if ganadores[candidato] {
				puntos[indice[votante]] = 1
			}
		}

		candidatos := make([]string, 0, len(conteo))
		for candidato := range conteo {
			candidatos = append(candidatos, candidato)
		}
		sort.Slice(candidatos, func(i, j int) bool {
			if conteo[candidatos[i]] != conteo[candidatos[j]] {
				return conteo[candidatos[i]] > conteo[candidatos[j]]
			}
			return indice[candidatos[i]] < indice[candidatos[j]]
		})
		if len(candidatos) > 3 {
			candidatos = candidatos[:3]
		}
		total := len(p.Votos)
		for _, candidato := range candidatos {
			votos := conteo[candidato]
			podio = append(podio, podioEjemplo{
				Nombre:     candidato,
				Votos:      votos,
				Porcentaje: int(math.Round(float64(votos) * 100 / float64(total))),
			})
		}
	}

	if !slices.Equal(p.Esperado.Puntos, puntos) {
		t.Errorf("puntos = %v, esperaba %v", p.Esperado.Puntos, puntos)
	}
	if !reflect.DeepEqual(p.Esperado.Podio, podio) {
		t.Errorf("podio = %+v, esperaba %+v", p.Esperado.Podio, podio)
	}
}

func TestEjemplosRequeridos(t *testing.T) {
	archivo := cargarPartidasEjemplo(t)

	porID := make(map[string]partidaEjemplo, len(archivo.Partidas))
	for _, p := range archivo.Partidas {
		porID[p.ID] = p
	}

	type resumen struct {
		total        int
		podio        []podioEjemplo
		puntos       []int
		abstenciones []string
	}
	esperados := map[string]resumen{
		"ejemplo_base": {
			total: 5,
			podio: []podioEjemplo{
				{Nombre: "María", Votos: 3, Porcentaje: 60},
				{Nombre: "Héctor", Votos: 1, Porcentaje: 20},
				{Nombre: "Pablo", Votos: 1, Porcentaje: 20},
			},
			puntos: []int{1, 1, 0, 1, 0},
		},
		"empate_primero": {
			total: 5,
			podio: []podioEjemplo{
				{Nombre: "María", Votos: 2, Porcentaje: 40},
				{Nombre: "Pablo", Votos: 2, Porcentaje: 40},
				{Nombre: "Héctor", Votos: 1, Porcentaje: 20},
			},
			puntos: []int{1, 1, 1, 1, 0},
		},
		"empate_al_corte": {
			total: 12,
			podio: []podioEjemplo{
				{Nombre: "Ana", Votos: 4, Porcentaje: 33},
				{Nombre: "Bruno", Votos: 3, Porcentaje: 25},
				{Nombre: "Carla", Votos: 2, Porcentaje: 17},
			},
			puntos: []int{1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		"abstencion": {
			total: 3,
			podio: []podioEjemplo{
				{Nombre: "María", Votos: 2, Porcentaje: 67},
				{Nombre: "Pablo", Votos: 1, Porcentaje: 33},
			},
			abstenciones: []string{"Laura", "Carlos"},
			puntos:       []int{1, 0, 1, 0, 0},
		},
		"cero_votos": {
			total:        0,
			podio:        []podioEjemplo{},
			abstenciones: []string{"Héctor", "María", "Pablo", "Laura", "Carlos"},
			puntos:       []int{0, 0, 0, 0, 0},
		},
		"unanimidad": {
			total: 4,
			podio: []podioEjemplo{
				{Nombre: "Carla", Votos: 4, Porcentaje: 100},
			},
			puntos: []int{1, 1, 1, 1},
		},
		"un_voto_por_candidato": {
			total: 5,
			podio: []podioEjemplo{
				{Nombre: "Héctor", Votos: 1, Porcentaje: 20},
				{Nombre: "María", Votos: 1, Porcentaje: 20},
				{Nombre: "Pablo", Votos: 1, Porcentaje: 20},
			},
			puntos: []int{1, 1, 1, 1, 1},
		},
	}

	for id, esperado := range esperados {
		p, ok := porID[id]
		if !ok {
			t.Errorf("falta el ejemplo %q", id)
			continue
		}
		if p.Esperado.TotalVotos != esperado.total {
			t.Errorf("%s: total_votos = %d, esperaba %d", id, p.Esperado.TotalVotos, esperado.total)
		}
		if !slices.Equal(p.Esperado.Puntos, esperado.puntos) {
			t.Errorf("%s: puntos = %v, esperaba %v", id, p.Esperado.Puntos, esperado.puntos)
		}
		if !slices.Equal(p.Esperado.Abstenciones, esperado.abstenciones) {
			t.Errorf("%s: abstenciones = %v, esperaba %v", id, p.Esperado.Abstenciones, esperado.abstenciones)
		}
		if !reflect.DeepEqual(p.Esperado.Podio, esperado.podio) {
			t.Errorf("%s: podio = %+v, esperaba %+v", id, p.Esperado.Podio, esperado.podio)
		}
	}

	base := porID["ejemplo_base"]
	if !slices.Equal(base.Jugadores, []string{"Héctor", "María", "Pablo", "Laura", "Carlos"}) {
		t.Errorf("ejemplo_base: orden de jugadores = %v", base.Jugadores)
	}
}
