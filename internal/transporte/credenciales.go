package transporte

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"sync"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
	"github.com/hectorruiz23/sin-rencores/internal/salas"
)

const (
	prefijoCredencial         = "sr_"
	bytesAleatoriosCredencial = 32
	longitudMinimaCredencial  = 43 // base64url sin relleno de 32 bytes
	longitudMaximaCredencial  = 512
)

var errSinEntropia = errors.New("transporte: no se pudo generar la credencial")

// registroCredencial asocia una huella de credencial a una sala y a una única
// sesión. La credencial en claro nunca se guarda.
type registroCredencial struct {
	pin       string
	sesionID  string
	rol       dominio.Rol
	jugadorID string
	sala      *salas.Sala
}

type almacenCredenciales struct {
	mu      sync.RWMutex
	porHash map[[sha256.Size]byte]registroCredencial
}

func nuevoAlmacenCredenciales() *almacenCredenciales {
	return &almacenCredenciales{
		porHash: make(map[[sha256.Size]byte]registroCredencial),
	}
}

func generarCredencial() (string, [sha256.Size]byte, error) {
	aleatorio := make([]byte, bytesAleatoriosCredencial)
	if _, err := rand.Read(aleatorio); err != nil {
		return "", [sha256.Size]byte{}, errSinEntropia
	}
	credencial := prefijoCredencial + base64.RawURLEncoding.EncodeToString(aleatorio)
	return credencial, hashCredencial(credencial), nil
}

func hashCredencial(credencial string) [sha256.Size]byte {
	return sha256.Sum256([]byte(credencial))
}

func (a *almacenCredenciales) guardar(huella [sha256.Size]byte, registro registroCredencial) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.porHash[huella] = registro
}

func (a *almacenCredenciales) buscar(huella [sha256.Size]byte) (registroCredencial, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	registro, existe := a.porHash[huella]
	return registro, existe
}

func credencialConFormato(credencial string) bool {
	if !strings.HasPrefix(credencial, prefijoCredencial) {
		return false
	}
	resto := strings.TrimPrefix(credencial, prefijoCredencial)
	if len(resto) < longitudMinimaCredencial || len(resto) > longitudMaximaCredencial {
		return false
	}
	for i := 0; i < len(resto); i++ {
		c := resto[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}
