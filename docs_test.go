package main

import (
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

var (
	enlaceMarkdown = regexp.MustCompile(`\[[^\]]+\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	tituloMarkdown = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*\s*$`)
)

func TestDocumentacionEnlacesValidos(t *testing.T) {
	for _, ruta := range []string{
		"docs/PRODUCT.md",
		"docs/GAME_RULES.md",
		"docs/ARCHITECTURE.md",
		"docs/PROTOCOL.md",
		"docs/UX.md",
		"docs/DEPLOYMENT.md",
		"testdata/partidas.json",
		"testdata/protocol/alta.json",
		"testdata/protocol/voto.json",
		"testdata/protocol/cambio.json",
		"testdata/protocol/pausa.json",
		"testdata/protocol/error.json",
		"testdata/protocol/resultado.json",
		"testdata/protocol/final.json",
	} {
		info, err := os.Stat(ruta)
		if err != nil {
			t.Fatalf("falta %s: %v", ruta, err)
		}
		if info.IsDir() {
			t.Fatalf("%s es un directorio", ruta)
		}
	}

	agents, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatalf("leer AGENTS.md: %v", err)
	}
	for _, destino := range []string{
		"docs/PRODUCT.md",
		"docs/GAME_RULES.md",
		"docs/ARCHITECTURE.md",
		"docs/PROTOCOL.md",
		"docs/UX.md",
		"docs/DEPLOYMENT.md",
	} {
		if !strings.Contains(string(agents), "]("+destino+")") {
			t.Errorf("AGENTS.md no enlaza %s", destino)
		}
	}

	markdowns, err := archivosMarkdown(".")
	if err != nil {
		t.Fatalf("listar Markdown: %v", err)
	}
	if len(markdowns) < 7 {
		t.Fatalf("se esperaban al menos AGENTS.md, README.md y los seis documentos de docs/; encontrados %d", len(markdowns))
	}

	for _, ruta := range markdowns {
		contenido, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatalf("leer %s: %v", ruta, err)
		}
		enlaces := enlaceMarkdown.FindAllStringSubmatch(string(contenido), -1)
		for _, enlace := range enlaces {
			validarEnlaceMarkdown(t, ruta, enlace[1])
		}
	}
}

func archivosMarkdown(raiz string) ([]string, error) {
	var rutas []string
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "build", "node_modules", "dist", ".vite":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			rutas = append(rutas, ruta)
		}
		return nil
	})
	return rutas, err
}

func validarEnlaceMarkdown(t *testing.T, origen, destino string) {
	t.Helper()

	if strings.HasPrefix(destino, "http://") || strings.HasPrefix(destino, "https://") || strings.HasPrefix(destino, "mailto:") {
		return
	}

	rutaDestino, fragmento, _ := strings.Cut(destino, "#")
	if rutaDestino == "" {
		rutaDestino = origen
	} else {
		if decodificada, err := url.PathUnescape(rutaDestino); err == nil {
			rutaDestino = decodificada
		}
		if !filepath.IsAbs(rutaDestino) {
			rutaDestino = filepath.Join(filepath.Dir(origen), rutaDestino)
		}
		rutaDestino = filepath.Clean(rutaDestino)
		info, err := os.Stat(rutaDestino)
		if err != nil {
			t.Errorf("%s: enlace roto %q: %v", origen, destino, err)
			return
		}
		if info.IsDir() {
			t.Errorf("%s: enlace %q apunta a un directorio", origen, destino)
			return
		}
	}

	if fragmento == "" {
		return
	}
	if decodificado, err := url.PathUnescape(fragmento); err == nil {
		fragmento = decodificado
	}
	contenido, err := os.ReadFile(rutaDestino)
	if err != nil {
		t.Errorf("%s: no se puede leer el destino del ancla %q: %v", origen, destino, err)
		return
	}
	if !contieneAncla(string(contenido), fragmento) {
		t.Errorf("%s: enlace %q con ancla inexistente", origen, destino)
	}
}

func contieneAncla(contenido, ancla string) bool {
	enBloque := false
	for _, linea := range strings.Split(contenido, "\n") {
		recortada := strings.TrimSpace(linea)
		if strings.HasPrefix(recortada, "```") {
			enBloque = !enBloque
			continue
		}
		if enBloque {
			continue
		}
		coincidencia := tituloMarkdown.FindStringSubmatch(recortada)
		if len(coincidencia) == 0 {
			continue
		}
		if slugMarkdown(coincidencia[1]) == ancla {
			return true
		}
	}
	return false
}

func slugMarkdown(titulo string) string {
	titulo = strings.ToLower(strings.TrimSpace(titulo))
	var b strings.Builder
	for _, r := range titulo {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteRune('-')
		}
	}
	return b.String()
}
