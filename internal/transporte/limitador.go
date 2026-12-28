package transporte

import (
	"math"
	"net"
	"sync"
	"time"
)

const (
	limiteCuerpoPorDefecto      = 16 * 1024
	rafagaPeticionesPorDefecto  = 120
	recargaPeticionesPorDefecto = 10.0
)

type cubeta struct {
	tokens float64
	ultima time.Time
}

// limitador aplica una cubeta de fichas por cliente para acotar la frecuencia
// de peticiones. Usa el reloj del registro para que las pruebas sean
// deterministas y no bloqueen peticiones: una petición rechazada devuelve el
// tiempo de espera sugerido.
type limitador struct {
	mu             sync.Mutex
	cubetas        map[string]*cubeta
	capacidad      float64
	recarga        float64
	ahora          func() time.Time
	ultimaLimpieza time.Time
}

func nuevoLimitador(capacidad int, recarga float64, ahora func() time.Time) *limitador {
	if capacidad <= 0 {
		capacidad = rafagaPeticionesPorDefecto
	}
	if recarga <= 0 {
		recarga = recargaPeticionesPorDefecto
	}
	return &limitador{
		cubetas:   make(map[string]*cubeta),
		capacidad: float64(capacidad),
		recarga:   recarga,
		ahora:     ahora,
	}
}

func (l *limitador) permitir(clave string) (bool, time.Duration) {
	ahora := l.ahora()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.cubetas) > 256 && (l.ultimaLimpieza.IsZero() || ahora.Sub(l.ultimaLimpieza) >= time.Minute) {
		for k, c := range l.cubetas {
			if ahora.Sub(c.ultima) > 10*time.Minute {
				delete(l.cubetas, k)
			}
		}
		l.ultimaLimpieza = ahora
	}

	c, existe := l.cubetas[clave]
	if !existe {
		c = &cubeta{tokens: l.capacidad, ultima: ahora}
		l.cubetas[clave] = c
	} else if ahora.After(c.ultima) {
		c.tokens += ahora.Sub(c.ultima).Seconds() * l.recarga
		if c.tokens > l.capacidad {
			c.tokens = l.capacidad
		}
		c.ultima = ahora
	}

	if c.tokens >= 1 {
		c.tokens--
		return true, 0
	}
	esperaSegundos := (1 - c.tokens) / l.recarga
	espera := time.Duration(math.Ceil(esperaSegundos * float64(time.Second)))
	if espera < time.Nanosecond {
		espera = time.Nanosecond
	}
	return false, espera
}

func claveCliente(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil && host != "" {
		return host
	}
	if remoteAddr == "" {
		return "desconocido"
	}
	return remoteAddr
}
