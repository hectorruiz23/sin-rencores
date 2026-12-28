package salas

import (
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

const ventanaIdempotenciaMax = 256

// SolicitudComando envía un comando ya autenticado a la cola de la sala junto
// con los metadatos de transporte que no pertenecen al dominio: el id opaco del
// cliente, la huella de su contenido y la versión de snapshot del cliente.
// Suscripcion identifica la conexión emisora para rechazar comandos de un
// socket ya reemplazado.
type SolicitudComando struct {
	Comando     dominio.Comando
	ID          string
	Huella      [32]byte
	Version     int64
	RondaID     *string
	Suscripcion *Suscripcion
}

// ConfirmacionComando es la confirmación privada que recibe la sesión que
// envió un comando aceptado. RondaID es nil cuando el comando no tiene alcance
// de ronda.
type ConfirmacionComando struct {
	ID       string
	Comando  dominio.NombreComando
	RondaID  *string
	Revision int
}

// ResultadoComando resume el resultado de aplicar un comando con metadatos de
// transporte. Error y Confirmacion son excluyentes; Reemplazada indica que la
// conexión emisora fue sustituida por otra con la misma credencial y que no se
// aplicó nada. Replay indica que se devolvió la respuesta ya registrada para un
// id idempotente; SinCambio indica un no-op aceptado como cambiar_voto al
// mismo candidato.
type ResultadoComando struct {
	Confirmacion *ConfirmacionComando
	Error        *dominio.ErrorDominio
	Revision     int
	Replay       bool
	SinCambio    bool
	Reemplazada  bool
}

type entradaIdempotente struct {
	huella    [32]byte
	resultado ResultadoComando
}

type ventanaIdempotencia struct {
	orden    []string
	entradas map[string]entradaIdempotente
}

func nuevaVentanaIdempotencia() *ventanaIdempotencia {
	return &ventanaIdempotencia{entradas: make(map[string]entradaIdempotente)}
}

func (v *ventanaIdempotencia) guardar(id string, entrada entradaIdempotente) {
	if _, existe := v.entradas[id]; existe {
		return
	}
	if len(v.orden) >= ventanaIdempotenciaMax {
		viejo := v.orden[0]
		v.orden = v.orden[1:]
		delete(v.entradas, viejo)
	}
	v.orden = append(v.orden, id)
	v.entradas[id] = entrada
}

func (s *Sala) ventanaDe(sesionID string) *ventanaIdempotencia {
	ventana, existe := s.idempotencia[sesionID]
	if !existe {
		ventana = nuevaVentanaIdempotencia()
		s.idempotencia[sesionID] = ventana
	}
	return ventana
}

func copiarRondaID(rondaID *string) *string {
	if rondaID == nil {
		return nil
	}
	copia := *rondaID
	return &copia
}

func copiarErrorDominio(err *dominio.ErrorDominio) *dominio.ErrorDominio {
	if err == nil {
		return nil
	}
	copia := *err
	return &copia
}

// AplicarConMeta aplica un comando autenticado con idempotencia, comprobación
// de versión y control de conexión vigente dentro de la cola serializada de la
// sala. Devuelve los errores de infraestructura de la sala; los rechazos de
// protocolo van en ResultadoComando.
func (s *Sala) AplicarConMeta(solicitud SolicitudComando) (ResultadoComando, error) {
	resp, err := s.pedir(evento{tipo: eventoAplicar, solicitud: &solicitud})
	if err != nil {
		return ResultadoComando{}, err
	}
	return resp.resultado, nil
}

// aplicarConMeta se ejecuta solo dentro de la goroutine consumidora de la sala.
func (s *Sala) aplicarConMeta(solicitud SolicitudComando, ahora time.Time) (ResultadoComando, dominio.Transicion) {
	c := solicitud.Comando
	estadoActual := s.partida.Estado()

	if solicitud.Suscripcion != nil {
		actual := s.porSesion[c.SesionID]
		if actual == nil || actual != solicitud.Suscripcion {
			return ResultadoComando{Reemplazada: true, Revision: estadoActual.Revision},
				dominio.Transicion{Estado: estadoActual}
		}
	}

	var ventana *ventanaIdempotencia
	if solicitud.ID != "" {
		ventana = s.ventanaDe(c.SesionID)
		if entrada, existe := ventana.entradas[solicitud.ID]; existe {
			if entrada.huella != solicitud.Huella {
				return ResultadoComando{
						Error:    dominio.ErrorDeCodigo(dominio.CodigoIDReutilizado),
						Revision: estadoActual.Revision,
					},
					dominio.Transicion{Estado: estadoActual}
			}
			resultado := entrada.resultado
			resultado.Replay = true
			resultado.Confirmacion = copiarConfirmacion(resultado.Confirmacion)
			resultado.Error = copiarErrorDominio(resultado.Error)
			return resultado, dominio.Transicion{Estado: estadoActual}
		}
		if solicitud.Version < 0 || solicitud.Version > int64(estadoActual.Revision) {
			resultado := ResultadoComando{
				Error:    dominio.ErrorDeCodigo(dominio.CodigoVersionInvalida),
				Revision: estadoActual.Revision,
			}
			ventana.guardar(solicitud.ID, entradaIdempotente{huella: solicitud.Huella, resultado: resultado})
			return resultado, dominio.Transicion{Estado: estadoActual}
		}
	}

	tr := s.partida.AplicarEn(ahora, c)
	s.trasTransicion(tr, ahora, true)

	var resultado ResultadoComando
	if tr.Error != nil {
		resultado.Error = copiarErrorDominio(tr.Error)
		resultado.Revision = tr.Estado.Revision
	} else if tr.Aceptada {
		resultado.Confirmacion = &ConfirmacionComando{
			ID:       solicitud.ID,
			Comando:  c.Nombre,
			RondaID:  copiarRondaID(solicitud.RondaID),
			Revision: tr.Estado.Revision,
		}
		resultado.Revision = tr.Estado.Revision
		resultado.SinCambio = tr.SinCambio
	} else {
		resultado.Error = dominio.ErrorDeCodigo(dominio.CodigoFormatoInvalido)
		resultado.Revision = tr.Estado.Revision
	}

	if ventana != nil {
		ventana.guardar(solicitud.ID, entradaIdempotente{huella: solicitud.Huella, resultado: resultado})
	}
	return resultado, tr
}

func copiarConfirmacion(confirmacion *ConfirmacionComando) *ConfirmacionComando {
	if confirmacion == nil {
		return nil
	}
	copia := *confirmacion
	copia.RondaID = copiarRondaID(confirmacion.RondaID)
	return &copia
}
