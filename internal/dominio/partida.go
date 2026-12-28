package dominio

import "time"

// Partida es la fachada de dominio para ejecutar una partida completa sin red.
// Encapsula el Estado de la sala y delega todas las reglas en las operaciones
// puras del dominio; no lee el reloj real ni conoce el transporte. Cada método
// actualiza la partida con la transición resultante y devuelve sus eventos y su
// error estables.
//
// Una Partida no es segura para uso concurrente: la capa de salas la confina a
// la cola de su sala.
type Partida struct {
	estado Estado
}

// NuevaPartida crea una partida en lobby con la configuración indicada.
func NuevaPartida(cfg Configuracion) (*Partida, *ErrorDominio) {
	estado, err := NuevaSala(cfg)
	if err != nil {
		return nil, err
	}
	return &Partida{estado: estado}, nil
}

// Estado devuelve el estado actual de la partida como instantánea. Las
// operaciones posteriores de la Partida no modifican el valor devuelto.
func (p *Partida) Estado() Estado {
	return p.estado.clonar()
}

// AplicarEn valida y aplica un comando con la hora del servidor ahora y
// actualiza la partida con la transición resultante. Si un voto tardío cierra
// una ronda vencida de forma atómica antes de rechazarse, la partida conserva
// ese cierre aunque el comando devuelva plazo_cumplido.
func (p *Partida) AplicarEn(ahora time.Time, c Comando) Transicion {
	tr := p.estado.AplicarEn(ahora, c)
	p.estado = tr.Estado
	return tr
}

// Aplicar aplica un comando usando Comando.Ahora como hora del servidor.
func (p *Partida) Aplicar(c Comando) Transicion {
	return p.AplicarEn(c.Ahora, c)
}

// AltaJugador valida y añade un jugador invitado a la partida.
func (p *Partida) AltaJugador(s SolicitudAltaJugador) Transicion {
	tr := p.estado.AltaJugador(s)
	p.estado = tr.Estado
	return tr
}

// AltaObservador añade una sesión observadora sin identidad ni plaza.
func (p *Partida) AltaObservador() Transicion {
	tr := p.estado.AltaObservador()
	p.estado = tr.Estado
	return tr
}

// DesconectarSesion marca una sesión como desconectada sin borrar la identidad
// del jugador ni sus aciertos.
func (p *Partida) DesconectarSesion(sesionID string) Transicion {
	tr := p.estado.DesconectarSesion(sesionID)
	p.estado = tr.Estado
	return tr
}

// DesconectarSesionEn aplica una baja con la hora del servidor y pausa
// automáticamente el turno abierto si cae el anfitrión.
func (p *Partida) DesconectarSesionEn(ahora time.Time, sesionID string) Transicion {
	tr := p.estado.DesconectarSesionEn(ahora, sesionID)
	p.estado = tr.Estado
	return tr
}

// ReconectarSesion restaura una sesión desconectada sin duplicar identidad,
// voto ni puntos.
func (p *Partida) ReconectarSesion(sesionID string) Transicion {
	tr := p.estado.ReconectarSesion(sesionID)
	p.estado = tr.Estado
	return tr
}

// CumplirPlazo procesa el aviso de plazo del reloj inyectado y actualiza la
// partida si la ronda coincide, sigue temporizada y ya venció.
func (p *Partida) CumplirPlazo(rondaID string, ahora time.Time) Transicion {
	tr := p.estado.CumplirPlazo(rondaID, ahora)
	p.estado = tr.Estado
	return tr
}
