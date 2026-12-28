package salas

import (
	"errors"
	"runtime"
	"sync"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

var (
	// ErrRegistroCerrado indica que ya no se admiten salas nuevas.
	ErrRegistroCerrado = errors.New("salas: el registro está cerrado")
	// ErrColaSaturada indica que la cola acotada de la sala no acepta más
	// peticiones en este instante; el llamante puede reintentar.
	ErrColaSaturada = errors.New("salas: la cola de la sala está llena")
	// ErrSalaNoEncontrada cubre salas expiradas, eliminadas o inexistentes.
	ErrSalaNoEncontrada = &dominio.ErrorDominio{
		Codigo:       dominio.CodigoSalaNoEncontrada,
		Mensaje:      "La sala no existe o ha expirado.",
		Reintentable: false,
	}
	// ErrSesionDesconocida indica que la sesión no pertenece a la sala.
	ErrSesionDesconocida = &dominio.ErrorDominio{
		Codigo:       dominio.CodigoNoAutenticado,
		Mensaje:      "La sesión no está autenticada.",
		Reintentable: false,
	}
)

// MotivoCierre explica por qué se cerró una suscripción. El transporte lo
// traduce a su código de cierre correspondiente; esta capa no conoce WS.
type MotivoCierre string

const (
	// CierreSaturacion: la conexión lenta llenó su cola de salida.
	CierreSaturacion MotivoCierre = "saturacion"
	// CierreReemplazada: otra conexión de la misma sesión la sustituyó.
	CierreReemplazada MotivoCierre = "reemplazada"
	// CierreCliente: el adaptador cerró la suscripción al desconectar.
	CierreCliente MotivoCierre = "cliente"
	// CierreSalaCerrada: la sala expiró o se cerró el registro.
	CierreSalaCerrada MotivoCierre = "sala_cerrada"
)

// Aviso es una revisión publicada de la sala. El adaptador de conexión debe
// proyectar el estado para el rol de su sesión antes de serializar; el estado
// publicado es de solo lectura y nunca incluye secretos ni votos en su forma
// serializable.
type Aviso struct {
	Revision int
	Estado   dominio.Estado
	Eventos  []dominio.Evento
}

// Suscripcion es la cola de salida acotada de una conexión de una sesión. Si el
// consumidor no la vacía, la sala la cierra con CierreSaturacion sin bloquearse.
type Suscripcion struct {
	sala     *Sala
	id       uint64
	sesionID string
	cola     chan Aviso
	C        <-chan Aviso
	fin      chan struct{}

	mu      sync.Mutex
	cerrada bool
	motivo  MotivoCierre
}

func nuevaSuscripcion(sala *Sala, id uint64, sesionID string, capacidad int) *Suscripcion {
	cola := make(chan Aviso, capacidad)
	return &Suscripcion{
		sala:     sala,
		id:       id,
		sesionID: sesionID,
		cola:     cola,
		C:        cola,
		fin:      make(chan struct{}),
	}
}

// Fin se cierra cuando la suscripción deja de estar activa, sea por
// reemplazo, saturación, cierre de la sala o desuscripción del cliente.
func (s *Suscripcion) Fin() <-chan struct{} {
	return s.fin
}

// Motivo devuelve el motivo de cierre cuando la suscripción ya está cerrada.
func (s *Suscripcion) Motivo() MotivoCierre {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.motivo
}

// Cerrar pide a la sala que elimine la suscripción y cierre su canal. No
// bloquea si la sala ya no existe.
func (s *Suscripcion) Cerrar() {
	if s == nil || s.sala == nil {
		return
	}
	_ = s.sala.encolar(evento{tipo: eventoDesuscribir, suscripcionID: s.id})
}

func (s *Suscripcion) intentarEnviar(aviso Aviso) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cerrada {
		return false
	}
	select {
	case s.cola <- aviso:
		return true
	default:
		return false
	}
}

func (s *Suscripcion) cerrar(motivo MotivoCierre) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cerrada {
		return
	}
	s.cerrada = true
	s.motivo = motivo
	close(s.fin)
	close(s.cola)
}

// Sala es el manejador de una sala en memoria. Su estado de dominio se confina
// a una única goroutine consumidora; los métodos públicos envían eventos a su
// cola FIFO acotada y esperan la respuesta serializada.
type Sala struct {
	registro     *Registro
	pin          string
	partida      *dominio.Partida
	reloj        Reloj
	inactividad  time.Duration
	colaConexion int

	eventos chan evento
	lista   chan struct{}
	done    chan struct{}

	mu        sync.Mutex
	cerrada   bool
	terminada bool
	revision  int

	inactividadCancelar func()
	inactividadGen      uint64
	inactividadLimite   time.Time

	plazoCancelar func()
	plazoGen      uint64
	plazoActivo   bool
	plazoRonda    string
	plazoVence    time.Time

	suscripciones        map[uint64]*Suscripcion
	porSesion            map[string]*Suscripcion
	siguienteSuscripcion uint64
	idempotencia         map[string]*ventanaIdempotencia
}

type tipoEvento int

const (
	eventoAplicar tipoEvento = iota
	eventoAltaJugador
	eventoAltaObservador
	eventoDesconectar
	eventoEstado
	eventoReanudar
	eventoPing
	eventoSuscribir
	eventoDesuscribir
	eventoInactividad
	eventoPlazo
	eventoCerrar
)

type evento struct {
	tipo          tipoEvento
	comando       dominio.Comando
	solicitud     *SolicitudComando
	alta          dominio.SolicitudAltaJugador
	sesionID      string
	generacion    uint64
	rondaID       string
	suscripcionID uint64
	resp          chan respuesta
}

type respuesta struct {
	transicion  dominio.Transicion
	resultado   ResultadoComando
	estado      dominio.Estado
	suscripcion *Suscripcion
	vivo        bool
	err         error
}

func nuevaSala(registro *Registro, pin string, partida *dominio.Partida, reloj Reloj, inactividad time.Duration, colaEventos, colaConexion int) *Sala {
	return &Sala{
		registro:      registro,
		pin:           pin,
		partida:       partida,
		reloj:         reloj,
		inactividad:   inactividad,
		colaConexion:  colaConexion,
		eventos:       make(chan evento, colaEventos),
		lista:         make(chan struct{}),
		done:          make(chan struct{}),
		revision:      partida.Estado().Revision,
		suscripciones: make(map[uint64]*Suscripcion),
		porSesion:     make(map[string]*Suscripcion),
		idempotencia:  make(map[string]*ventanaIdempotencia),
	}
}

// PIN devuelve el PIN público de la sala.
func (s *Sala) PIN() string {
	return s.pin
}

// Aplicar envía un comando autenticado a la cola de la sala. La hora se toma
// siempre del reloj inyectado, nunca del cliente. Devuelve el error de
// infraestructura si la sala ya no existe; los rechazos de dominio van en la
// Transicion.
func (s *Sala) Aplicar(c dominio.Comando) (dominio.Transicion, error) {
	resp, err := s.pedir(evento{tipo: eventoAplicar, comando: c})
	if err != nil {
		return dominio.Transicion{}, err
	}
	return resp.transicion, nil
}

// AltaJugador añade un jugador invitado de forma serializada.
func (s *Sala) AltaJugador(solicitud dominio.SolicitudAltaJugador) (dominio.Transicion, error) {
	resp, err := s.pedir(evento{tipo: eventoAltaJugador, alta: solicitud})
	if err != nil {
		return dominio.Transicion{}, err
	}
	return resp.transicion, nil
}

// AltaObservador añade una sesión observadora de forma serializada.
func (s *Sala) AltaObservador() (dominio.Transicion, error) {
	resp, err := s.pedir(evento{tipo: eventoAltaObservador})
	if err != nil {
		return dominio.Transicion{}, err
	}
	return resp.transicion, nil
}

// DesconectarSesion marca una sesión como desconectada de forma serializada.
func (s *Sala) DesconectarSesion(sesionID string) (dominio.Transicion, error) {
	resp, err := s.pedir(evento{tipo: eventoDesconectar, sesionID: sesionID})
	if err != nil {
		return dominio.Transicion{}, err
	}
	return resp.transicion, nil
}

// Estado devuelve una instantánea clonada del estado actual. Consultar el
// estado no reinicia la inactividad.
func (s *Sala) Estado() (dominio.Estado, error) {
	resp, err := s.pedir(evento{tipo: eventoEstado})
	if err != nil {
		return dominio.Estado{}, err
	}
	return resp.estado, nil
}

// ReanudarSesion valida que la sesión existe, reinicia la inactividad como
// acción válida de reconexión y devuelve la instantánea actual.
func (s *Sala) ReanudarSesion(sesionID string) (dominio.Estado, error) {
	resp, err := s.pedir(evento{tipo: eventoReanudar, sesionID: sesionID})
	if err != nil {
		return dominio.Estado{}, err
	}
	return resp.estado, nil
}

// Ping comprueba que la sala sigue viva sin reiniciar su inactividad.
func (s *Sala) Ping() bool {
	resp, err := s.pedir(evento{tipo: eventoPing})
	return err == nil && resp.vivo
}

// Suscribir autentica una conexión de una sesión existente: reinicia la
// inactividad, sustituye cualquier suscripción anterior de la misma sesión y
// entrega como primer aviso la instantánea actual. Los avisos posteriores se
// entregan en orden de revisión por la cola acotada de la suscripción.
func (s *Sala) Suscribir(sesionID string) (*Suscripcion, error) {
	resp, err := s.pedir(evento{tipo: eventoSuscribir, sesionID: sesionID})
	if err != nil {
		return nil, err
	}
	return resp.suscripcion, nil
}

func (s *Sala) pedir(ev evento) (respuesta, error) {
	resp := make(chan respuesta, 1)
	ev.resp = resp
	if err := s.encolar(ev); err != nil {
		return respuesta{}, err
	}
	r := <-resp
	if r.err != nil {
		return r, r.err
	}
	return r, nil
}

func (s *Sala) encolar(ev evento) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cerrada {
		return ErrSalaNoEncontrada
	}
	select {
	case s.eventos <- ev:
		return nil
	default:
		return ErrColaSaturada
	}
}

func (s *Sala) encolarInterno(ev evento) {
	for {
		err := s.encolar(ev)
		if err == nil || err != ErrColaSaturada {
			return
		}
		select {
		case <-s.done:
			return
		default:
			runtime.Gosched()
		}
	}
}

func (s *Sala) detener() {
	s.encolarInterno(evento{tipo: eventoCerrar})
}

func (s *Sala) ejecutar() {
	s.reiniciarInactividad(s.reloj.Ahora())
	close(s.lista)
	for {
		ev := <-s.eventos
		s.procesar(ev)
		if s.terminada {
			s.finalizarCierre()
			return
		}
	}
}

func (s *Sala) procesar(ev evento) {
	ahora := s.reloj.Ahora()
	if !ahora.Before(s.inactividadLimite) {
		s.iniciarCierre()
		if ev.resp != nil {
			ev.resp <- respuesta{err: ErrSalaNoEncontrada}
		}
		s.terminada = true
		return
	}
	if ev.tipo != eventoAplicar && ev.tipo != eventoPlazo {
		s.aplicarPlazoVencido(ahora)
	}

	switch ev.tipo {
	case eventoAplicar:
		if ev.solicitud != nil {
			resultado, tr := s.aplicarConMeta(*ev.solicitud, ahora)
			ev.resp <- respuesta{transicion: tr, resultado: resultado}
			return
		}
		tr := s.partida.AplicarEn(ahora, ev.comando)
		s.trasTransicion(tr, ahora, true)
		ev.resp <- respuesta{transicion: tr}

	case eventoAltaJugador:
		tr := s.partida.AltaJugador(ev.alta)
		s.trasTransicion(tr, ahora, true)
		ev.resp <- respuesta{transicion: tr}

	case eventoAltaObservador:
		tr := s.partida.AltaObservador()
		s.trasTransicion(tr, ahora, true)
		ev.resp <- respuesta{transicion: tr}

	case eventoDesconectar:
		tr := s.partida.DesconectarSesion(ev.sesionID)
		s.trasTransicion(tr, ahora, true)
		ev.resp <- respuesta{transicion: tr}

	case eventoEstado:
		ev.resp <- respuesta{estado: s.partida.Estado()}

	case eventoReanudar:
		estado := s.partida.Estado()
		if _, existe := estado.BuscarSesion(ev.sesionID); !existe {
			ev.resp <- respuesta{err: ErrSesionDesconocida}
			return
		}
		s.reiniciarInactividad(ahora)
		ev.resp <- respuesta{estado: estado}

	case eventoPing:
		ev.resp <- respuesta{vivo: true}

	case eventoSuscribir:
		estado := s.partida.Estado()
		if _, existe := estado.BuscarSesion(ev.sesionID); !existe {
			ev.resp <- respuesta{err: ErrSesionDesconocida}
			return
		}
		// Una conexión válida devuelve la sesión a activa. Si ya lo estaba no
		// cambia la revisión, y si estaba desconectada se notifica a los demás
		// suscriptores antes de entregar la instantánea inicial a esta conexión.
		tr := s.partida.ReconectarSesion(ev.sesionID)
		s.trasTransicion(tr, ahora, false)
		estado = s.partida.Estado()
		if anterior := s.porSesion[ev.sesionID]; anterior != nil {
			anterior.cerrar(CierreReemplazada)
			delete(s.suscripciones, anterior.id)
		}
		s.siguienteSuscripcion++
		suscripcion := nuevaSuscripcion(s, s.siguienteSuscripcion, ev.sesionID, s.colaConexion)
		suscripcion.cola <- Aviso{Revision: s.revision, Estado: estado}
		s.suscripciones[suscripcion.id] = suscripcion
		s.porSesion[ev.sesionID] = suscripcion
		s.reiniciarInactividad(ahora)
		ev.resp <- respuesta{suscripcion: suscripcion}

	case eventoDesuscribir:
		if suscripcion, existe := s.suscripciones[ev.suscripcionID]; existe {
			sesionID := suscripcion.sesionID
			suscripcion.cerrar(CierreCliente)
			delete(s.suscripciones, ev.suscripcionID)
			if s.porSesion[sesionID] == suscripcion {
				delete(s.porSesion, sesionID)
				// Sin conexión vigente la sesión es una baja en vivo: conserva
				// identidad, votos y aciertos, pero deja de contar como activa.
				tr := s.partida.DesconectarSesion(sesionID)
				s.trasTransicion(tr, ahora, true)
			}
		}

	case eventoInactividad:
		if ev.generacion != s.inactividadGen {
			return
		}
		// El aviso llegó antes de tiempo: se reprograma el resto.
		s.cancelarInactividad()
		s.programarInactividad(s.inactividadLimite.Sub(ahora))

	case eventoPlazo:
		if !s.plazoActivo || ev.generacion != s.plazoGen || ev.rondaID != s.plazoRonda {
			return
		}
		s.aplicarPlazoVencido(ahora)

	case eventoCerrar:
		s.iniciarCierre()
		s.terminada = true
	}
}

func (s *Sala) aplicarPlazoVencido(ahora time.Time) {
	if !s.plazoActivo || s.plazoVence.After(ahora) {
		return
	}
	tr := s.partida.CumplirPlazo(s.plazoRonda, ahora)
	s.trasTransicion(tr, ahora, false)
	if tr.Ignorada {
		s.cancelarPlazo()
		s.sincronizarPlazo(ahora, s.partida.Estado())
	}
}

func (s *Sala) trasTransicion(tr dominio.Transicion, ahora time.Time, reiniciarInactividad bool) {
	if tr.Estado.Revision != s.revision {
		s.revision = tr.Estado.Revision
		eventos := append([]dominio.Evento(nil), tr.Eventos...)
		s.difundir(Aviso{Revision: s.revision, Estado: tr.Estado, Eventos: eventos})
		s.sincronizarPlazo(ahora, tr.Estado)
	}
	if reiniciarInactividad && tr.Aceptada {
		s.reiniciarInactividad(ahora)
	}
}

func (s *Sala) difundir(aviso Aviso) {
	for id, suscripcion := range s.suscripciones {
		if suscripcion.intentarEnviar(aviso) {
			continue
		}
		suscripcion.cerrar(CierreSaturacion)
		delete(s.suscripciones, id)
		if s.porSesion[suscripcion.sesionID] == suscripcion {
			delete(s.porSesion, suscripcion.sesionID)
		}
	}
}

func (s *Sala) reiniciarInactividad(ahora time.Time) {
	s.cancelarInactividad()
	s.inactividadLimite = ahora.Add(s.inactividad)
	s.programarInactividad(s.inactividad)
}

func (s *Sala) programarInactividad(d time.Duration) {
	s.inactividadGen++
	gen := s.inactividadGen
	s.inactividadCancelar = s.programar(d, eventoInactividad, gen, "")
}

func (s *Sala) cancelarInactividad() {
	if s.inactividadCancelar != nil {
		s.inactividadCancelar()
		s.inactividadCancelar = nil
	}
	s.inactividadGen++
}

func (s *Sala) sincronizarPlazo(ahora time.Time, estado dominio.Estado) {
	activo := estado.Fase == dominio.FaseTurnoAbierto &&
		estado.TemporizadorS != nil &&
		estado.Ronda != nil &&
		!estado.VenceEn.IsZero()
	if !activo {
		s.cancelarPlazo()
		return
	}
	if s.plazoActivo && s.plazoRonda == estado.Ronda.ID && s.plazoVence.Equal(estado.VenceEn) && s.plazoCancelar != nil {
		return
	}
	s.cancelarPlazo()
	s.plazoActivo = true
	s.plazoRonda = estado.Ronda.ID
	s.plazoVence = estado.VenceEn
	s.plazoGen++
	gen := s.plazoGen
	s.plazoCancelar = s.programar(estado.VenceEn.Sub(ahora), eventoPlazo, gen, estado.Ronda.ID)
}

func (s *Sala) cancelarPlazo() {
	if s.plazoCancelar != nil {
		s.plazoCancelar()
		s.plazoCancelar = nil
	}
	s.plazoActivo = false
	s.plazoRonda = ""
	s.plazoVence = time.Time{}
	s.plazoGen++
}

func (s *Sala) programar(d time.Duration, tipo tipoEvento, generacion uint64, rondaID string) func() {
	if d < 0 {
		d = 0
	}
	canal, cancelarReloj := s.reloj.Despues(d)
	parar := make(chan struct{})
	var una sync.Once
	cancelar := func() {
		una.Do(func() {
			cancelarReloj()
			close(parar)
		})
	}
	go func() {
		select {
		case <-canal:
			s.encolarInterno(evento{tipo: tipo, generacion: generacion, rondaID: rondaID})
		case <-parar:
		case <-s.done:
		}
	}()
	return cancelar
}

func (s *Sala) iniciarCierre() {
	s.mu.Lock()
	s.cerrada = true
	s.mu.Unlock()

	s.cancelarInactividad()
	s.cancelarPlazo()
	for _, suscripcion := range s.suscripciones {
		suscripcion.cerrar(CierreSalaCerrada)
	}
	s.suscripciones = nil
	s.porSesion = nil
	s.registro.quitar(s.pin, s)
}

func (s *Sala) finalizarCierre() {
	close(s.done)
	for {
		select {
		case ev := <-s.eventos:
			if ev.resp != nil {
				ev.resp <- respuesta{err: ErrSalaNoEncontrada}
			}
		default:
			return
		}
	}
}
