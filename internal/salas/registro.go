package salas

import (
	"sync"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

const (
	// InactividadPorDefecto es el tiempo sin actividad de juego tras el cual se
	// elimina una sala y dejan de valer su PIN, enlaces y credenciales.
	InactividadPorDefecto = 30 * time.Minute
	// ColaEventosPorDefecto es la capacidad acotada de la cola interna de una
	// sala. Las peticiones que no caben no bloquean al llamante.
	ColaEventosPorDefecto = 512
	// ColaConexionPorDefecto es la capacidad acotada de salida de cada
	// suscripción. Si se llena, esa suscripción se cierra sin frenar la sala.
	ColaConexionPorDefecto = 32
	maxIntentosPIN         = 64
)

// Opciones configura el registro de salas en memoria. Los valores cero usan
// los valores por defecto documentados en las constantes.
type Opciones struct {
	Reloj        Reloj
	GeneradorPIN GeneradorPIN
	Inactividad  time.Duration
	ColaEventos  int
	ColaConexion int
}

// Registro mantiene las salas vivas en memoria. Solo protege con un mutex la
// creación, búsqueda y eliminación de salas; cada sala confina su estado a su
// propia goroutine consumidora. No hay almacenamiento persistente.
type Registro struct {
	reloj        Reloj
	generadorPIN GeneradorPIN
	inactividad  time.Duration
	colaEventos  int
	colaConexion int

	mu      sync.Mutex
	salas   map[string]*Sala
	cerrado bool
}

// Nuevo crea un registro vacío con las opciones indicadas.
func Nuevo(opciones Opciones) *Registro {
	if opciones.Reloj == nil {
		opciones.Reloj = RelojSistema{}
	}
	if opciones.GeneradorPIN == nil {
		opciones.GeneradorPIN = generadorPINAleatorio{}
	}
	if opciones.Inactividad <= 0 {
		opciones.Inactividad = InactividadPorDefecto
	}
	if opciones.ColaEventos <= 0 {
		opciones.ColaEventos = ColaEventosPorDefecto
	}
	if opciones.ColaConexion <= 0 {
		opciones.ColaConexion = ColaConexionPorDefecto
	}
	return &Registro{
		reloj:        opciones.Reloj,
		generadorPIN: opciones.GeneradorPIN,
		inactividad:  opciones.Inactividad,
		colaEventos:  opciones.ColaEventos,
		colaConexion: opciones.ColaConexion,
		salas:        make(map[string]*Sala),
	}
}

// Crear valida la configuración de dominio, genera un PIN público aleatorio
// reintentando si ya está ocupado por otra sala viva y arranca la goroutine de
// la sala. El PIN de cfg se ignora: siempre lo asigna el registro.
func (r *Registro) Crear(cfg dominio.Configuracion) (*Sala, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cerrado {
		return nil, ErrRegistroCerrado
	}

	var partida *dominio.Partida
	for intentos := 0; intentos < maxIntentosPIN; intentos++ {
		pin, err := r.generadorPIN.GenerarPIN()
		if err != nil {
			return nil, err
		}
		if !pinValido(pin) {
			return nil, ErrPINInvalido
		}
		if _, ocupado := r.salas[pin]; ocupado {
			continue
		}
		cfgConPIN := cfg
		cfgConPIN.PIN = pin
		nueva, dominioErr := dominio.NuevaPartida(cfgConPIN)
		if dominioErr != nil {
			return nil, dominioErr
		}
		partida = nueva
		sala := nuevaSala(r, pin, partida, r.reloj, r.inactividad, r.colaEventos, r.colaConexion)
		r.salas[pin] = sala
		go sala.ejecutar()
		<-sala.lista
		return sala, nil
	}
	return nil, ErrPINNoDisponible
}

// Obtener devuelve la sala viva con ese PIN, si existe.
func (r *Registro) Obtener(pin string) (*Sala, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sala, existe := r.salas[pin]
	return sala, existe
}

// Cantidad devuelve el número de salas vivas.
func (r *Registro) Cantidad() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.salas)
}

// Ahora devuelve la hora del reloj inyectado en el registro. El transporte la
// usa para fechar los snapshots con la misma autoridad temporal que la sala.
func (r *Registro) Ahora() time.Time {
	return r.reloj.Ahora()
}

// Cerrar elimina todas las salas vivas, cancela sus temporizadores y cierra
// sus suscripciones. Es idempotente y espera a que terminen sus goroutines.
func (r *Registro) Cerrar() {
	r.mu.Lock()
	if r.cerrado {
		r.mu.Unlock()
		return
	}
	r.cerrado = true
	salas := make([]*Sala, 0, len(r.salas))
	for _, sala := range r.salas {
		salas = append(salas, sala)
	}
	r.mu.Unlock()

	for _, sala := range salas {
		sala.detener()
	}
	for _, sala := range salas {
		<-sala.done
	}
}

func (r *Registro) quitar(pin string, sala *Sala) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if actual, existe := r.salas[pin]; existe && actual == sala {
		delete(r.salas, pin)
	}
}
