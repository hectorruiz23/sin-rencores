package salas

import (
	"sync"
	"time"
)

// Reloj es la fuente de tiempo inyectable de la capa de salas. En producción
// se usa RelojSistema; las pruebas pueden inyectar un reloj controlable que no
// espera tiempo real.
type Reloj interface {
	Ahora() time.Time
	Despues(d time.Duration) (<-chan time.Time, func())
}

// RelojSistema implementa Reloj con el reloj real y temporizadores cancelables.
type RelojSistema struct{}

// Ahora devuelve la hora actual en UTC.
func (RelojSistema) Ahora() time.Time {
	return time.Now().UTC()
}

// Despues programa un aviso tras d y devuelve el canal y la función de
// cancelación, idempotente y segura de llamar aunque el aviso ya haya llegado.
func (RelojSistema) Despues(d time.Duration) (<-chan time.Time, func()) {
	if d < 0 {
		d = 0
	}
	temporizador := time.NewTimer(d)
	var una sync.Once
	cancelar := func() {
		una.Do(func() {
			if !temporizador.Stop() {
				select {
				case <-temporizador.C:
				default:
				}
			}
		})
	}
	return temporizador.C, cancelar
}
