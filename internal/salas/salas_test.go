package salas

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/hectorruiz23/sin-rencores/internal/dominio"
)

type temporizadorFalso struct {
	cuando    time.Time
	secuencia uint64
	ch        chan time.Time
	cancelado bool
	disparado bool
}

// relojFalso es un reloj controlable: no usa sleeps reales y solo dispara los
// temporizadores cuando la prueba llama a Avanzar.
type relojFalso struct {
	mu             sync.Mutex
	ahora          time.Time
	secuencia      uint64
	temporizadores []*temporizadorFalso
}

func nuevoRelojFalso() *relojFalso {
	return &relojFalso{ahora: time.Date(2026, 11, 18, 18, 0, 0, 0, time.UTC)}
}

func (r *relojFalso) Ahora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ahora
}

func (r *relojFalso) Despues(d time.Duration) (<-chan time.Time, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d < 0 {
		d = 0
	}
	ch := make(chan time.Time, 1)
	t := &temporizadorFalso{
		cuando:    r.ahora.Add(d),
		secuencia: r.secuencia,
		ch:        ch,
	}
	r.secuencia++
	if d == 0 {
		ch <- r.ahora
		t.disparado = true
	} else {
		r.temporizadores = append(r.temporizadores, t)
	}
	cancelar := func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		t.cancelado = true
	}
	return ch, cancelar
}

func (r *relojFalso) Avanzar(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ahora = r.ahora.Add(d)
	ahora := r.ahora
	restantes := r.temporizadores[:0]
	var disparar []*temporizadorFalso
	for _, t := range r.temporizadores {
		if t.cancelado || t.disparado {
			continue
		}
		if !t.cuando.After(ahora) {
			t.disparado = true
			disparar = append(disparar, t)
			continue
		}
		restantes = append(restantes, t)
	}
	r.temporizadores = restantes
	for _, t := range disparar {
		t.ch <- ahora
	}
}

func (r *relojFalso) temporizadoresActivos() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	activos := 0
	for _, t := range r.temporizadores {
		if !t.cancelado && !t.disparado {
			activos++
		}
	}
	return activos
}

func enteroPtr(v int) *int {
	return &v
}

func configSalaPrueba(segundos *int) dominio.Configuracion {
	return dominio.Configuracion{
		Modalidad:        dominio.ModalidadAnfitrionJugador,
		TemporizadorS:    segundos,
		Anfitrion:        &dominio.Perfil{Nombre: "Héctor", Avatar: "zorro"},
		Fuente:           dominio.FuentePropias,
		PreguntasPropias: "¿Quién organiza el plan?\n¿Quién llega tarde?\n¿Quién paga la cuenta?",
	}
}

func crearSalaPrueba(t *testing.T, registro *Registro, cfg dominio.Configuracion) *Sala {
	t.Helper()
	sala, err := registro.Crear(cfg)
	if err != nil {
		t.Fatalf("Crear: %v", err)
	}
	return sala
}

func estadoPrueba(t *testing.T, sala *Sala) dominio.Estado {
	t.Helper()
	estado, err := sala.Estado()
	if err != nil {
		t.Fatalf("Estado: %v", err)
	}
	return estado
}

func altaPrueba(t *testing.T, sala *Sala, nombre, avatar string) dominio.Transicion {
	t.Helper()
	tr, err := sala.AltaJugador(dominio.SolicitudAltaJugador{Nombre: nombre, Avatar: avatar})
	if err != nil {
		t.Fatalf("AltaJugador(%q): %v", nombre, err)
	}
	if !tr.Aceptada || tr.Error != nil {
		t.Fatalf("AltaJugador(%q) rechazada: %+v", nombre, tr.Error)
	}
	return tr
}

func aplicarPrueba(t *testing.T, sala *Sala, c dominio.Comando) dominio.Transicion {
	t.Helper()
	tr, err := sala.Aplicar(c)
	if err != nil {
		t.Fatalf("Aplicar(%s): %v", c.Nombre, err)
	}
	if !tr.Aceptada || tr.Error != nil {
		t.Fatalf("Aplicar(%s) rechazado: %+v", c.Nombre, tr.Error)
	}
	return tr
}

func miembroPrueba(t *testing.T, sala *Sala, nombre string) (sesionID, jugadorID string) {
	t.Helper()
	estado := estadoPrueba(t, sala)
	for _, jugador := range estado.Jugadores {
		if jugador.Nombre != nombre {
			continue
		}
		return jugador.SesionID, jugador.ID
	}
	t.Fatalf("no existe el jugador %q en la sala", nombre)
	return "", ""
}

func codigoErrorPrueba(t *testing.T, err error) dominio.CodigoError {
	t.Helper()
	var dominioErr *dominio.ErrorDominio
	if !errors.As(err, &dominioErr) {
		t.Fatalf("error %v no es *dominio.ErrorDominio", err)
	}
	return dominioErr.Codigo
}

type resultadoCrear struct {
	sala *Sala
	err  error
}

func TestDosSalasSimultaneasAisladas(t *testing.T) {
	reloj := nuevoRelojFalso()
	registro := Nuevo(Opciones{Reloj: reloj})
	defer registro.Cerrar()

	configuraciones := []dominio.Configuracion{
		configSalaPrueba(enteroPtr(30)),
		configSalaPrueba(nil),
	}
	resultados := make([]resultadoCrear, len(configuraciones))
	inicio := make(chan struct{})
	var wg sync.WaitGroup
	for i, cfg := range configuraciones {
		i, cfg := i, cfg
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-inicio
			sala, err := registro.Crear(cfg)
			resultados[i] = resultadoCrear{sala: sala, err: err}
		}()
	}
	close(inicio)
	esperarWGPrueba(t, &wg)
	salas := make([]*Sala, 0, len(resultados))
	for _, resultado := range resultados {
		if resultado.err != nil {
			t.Fatalf("Crear concurrente: %v", resultado.err)
		}
		salas = append(salas, resultado.sala)
	}
	if len(salas) != 2 || salas[0].PIN() == salas[1].PIN() {
		t.Fatalf("salas creadas = %d, PINs = %q y %q", len(salas), pinDe(salas, 0), pinDe(salas, 1))
	}
	if registro.Cantidad() != 2 {
		t.Fatalf("Cantidad = %d, esperaba 2", registro.Cantidad())
	}
	for _, sala := range salas {
		if obtenida, ok := registro.Obtener(sala.PIN()); !ok || obtenida != sala {
			t.Fatalf("Obtener(%s) no devolvió la sala creada", sala.PIN())
		}
	}

	salaA, salaB := salas[0], salas[1]
	// Ambas salas usan los mismos IDs internos y nombres, pero deben aislarse.
	altaPrueba(t, salaA, "María", "gata")
	altaPrueba(t, salaA, "Pablo", "mapache")
	altaPrueba(t, salaB, "Laura", "coneja")
	altaPrueba(t, salaB, "Carlos", "perro")

	hostA, _ := miembroPrueba(t, salaA, "Héctor")
	hostB, _ := miembroPrueba(t, salaB, "Héctor")
	aplicarPrueba(t, salaA, dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: hostA})
	aplicarPrueba(t, salaB, dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: hostB})

	estadoA := estadoPrueba(t, salaA)
	estadoB := estadoPrueba(t, salaB)
	if estadoA.Fase != dominio.FaseTurnoAbierto || estadoB.Fase != dominio.FaseTurnoAbierto {
		t.Fatalf("fases = %s y %s, esperaba turno_abierto", estadoA.Fase, estadoB.Fase)
	}
	if estadoA.TemporizadorS == nil || *estadoA.TemporizadorS != 30 || estadoB.TemporizadorS != nil {
		t.Fatalf("temporizadores = A:%v B:%v", estadoA.TemporizadorS, estadoB.TemporizadorS)
	}
	if nombresJugadoresPrueba(estadoA) != "Héctor,María,Pablo" {
		t.Fatalf("jugadores de A = %s", nombresJugadoresPrueba(estadoA))
	}
	if nombresJugadoresPrueba(estadoB) != "Héctor,Laura,Carlos" {
		t.Fatalf("jugadores de B = %s", nombresJugadoresPrueba(estadoB))
	}
	if estadoA.Ronda == nil || estadoB.Ronda == nil || estadoA.Ronda.ID != estadoB.Ronda.ID {
		t.Fatalf("rondas = A:%+v B:%+v", estadoA.Ronda, estadoB.Ronda)
	}
	if len(estadoA.Ronda.Candidatos) != 3 || len(estadoB.Ronda.Candidatos) != 3 {
		t.Fatalf("candidatos = A:%v B:%v", estadoA.Ronda.Candidatos, estadoB.Ronda.Candidatos)
	}

	_, mariaID := miembroPrueba(t, salaA, "María")
	_, lauraID := miembroPrueba(t, salaB, "Laura")
	aplicarPrueba(t, salaA, dominio.Comando{
		Nombre: dominio.ComandoVotar, SesionID: hostA, RondaID: estadoA.Ronda.ID, CandidatoID: mariaID,
	})
	aplicarPrueba(t, salaB, dominio.Comando{
		Nombre: dominio.ComandoVotar, SesionID: hostB, RondaID: estadoB.Ronda.ID, CandidatoID: lauraID,
	})
	estadoA = estadoPrueba(t, salaA)
	estadoB = estadoPrueba(t, salaB)
	if estadoA.Revision != 5 || estadoB.Revision != 5 {
		t.Fatalf("revisiones = A:%d B:%d, esperaba 5", estadoA.Revision, estadoB.Revision)
	}
	if !estadoA.Ronda.IncluyeVotante(mariaID) {
		t.Fatal("A perdió a sus jugadores tras operar en B")
	}
	if !estadoB.Ronda.IncluyeVotante(lauraID) {
		t.Fatal("B perdió a sus jugadores tras operar en A")
	}
	if nombresJugadoresPrueba(estadoA) != "Héctor,María,Pablo" ||
		nombresJugadoresPrueba(estadoB) != "Héctor,Laura,Carlos" {
		t.Fatalf("los jugadores se mezclaron entre salas: A=%s B=%s",
			nombresJugadoresPrueba(estadoA), nombresJugadoresPrueba(estadoB))
	}
}

func pinDe(salas []*Sala, i int) string {
	if i >= len(salas) || salas[i] == nil {
		return ""
	}
	return salas[i].PIN()
}

func nombresJugadoresPrueba(estado dominio.Estado) string {
	nombres := ""
	for i, jugador := range estado.Jugadores {
		if i > 0 {
			nombres += ","
		}
		nombres += jugador.Nombre
	}
	return nombres
}

func esperarWGPrueba(t *testing.T, wg *sync.WaitGroup) {
	t.Helper()
	terminado := make(chan struct{})
	go func() {
		wg.Wait()
		close(terminado)
	}()
	select {
	case <-terminado:
	case <-time.After(2 * time.Second):
		t.Fatal("operación bloqueada")
	}
}

func TestColisionPINReintenta(t *testing.T) {
	reloj := nuevoRelojFalso()
	var mu sync.Mutex
	secuencia := []string{"AAAAAA", "AAAAAA", "BBBBBB"}
	llamadas := 0
	generador := FuncionPIN(func() (string, error) {
		mu.Lock()
		defer mu.Unlock()
		pin := secuencia[llamadas]
		llamadas++
		return pin, nil
	})
	registro := Nuevo(Opciones{Reloj: reloj, GeneradorPIN: generador})
	defer registro.Cerrar()

	primera := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	if primera.PIN() != "AAAAAA" {
		t.Fatalf("PIN de la primera sala = %q, esperaba AAAAAA", primera.PIN())
	}
	segunda := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	if segunda.PIN() != "BBBBBB" {
		t.Fatalf("PIN de la segunda sala = %q, esperaba BBBBBB tras la colisión", segunda.PIN())
	}
	mu.Lock()
	usos := llamadas
	mu.Unlock()
	if usos != 3 {
		t.Fatalf("llamadas al generador = %d, esperaba 3 (una colisión y reintento)", usos)
	}
	if registro.Cantidad() != 2 {
		t.Fatalf("Cantidad = %d, esperaba 2", registro.Cantidad())
	}
	if obtenida, ok := registro.Obtener("AAAAAA"); !ok || obtenida != primera {
		t.Fatal("la sala con el PIN original se perdió tras la colisión")
	}
	if obtenida, ok := registro.Obtener("BBBBBB"); !ok || obtenida != segunda {
		t.Fatal("no se encontró la sala creada tras el reintento de PIN")
	}
	if estadoPrueba(t, primera).PIN != "AAAAAA" || estadoPrueba(t, segunda).PIN != "BBBBBB" {
		t.Fatal("los PIN de dominio no coinciden con los del registro")
	}
}

func TestExpiracionConRelojFalsoYRechazoTrasBorrar(t *testing.T) {
	reloj := nuevoRelojFalso()
	registro := Nuevo(Opciones{Reloj: reloj})
	defer registro.Cerrar()
	sala := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	host, _ := miembroPrueba(t, sala, "Héctor")
	suscripcion, err := sala.Suscribir(host)
	if err != nil {
		t.Fatalf("Suscribir: %v", err)
	}
	if reloj.temporizadoresActivos() != 1 {
		t.Fatalf("temporizadores activos = %d, esperaba 1 de inactividad", reloj.temporizadoresActivos())
	}

	reloj.Avanzar(29*time.Minute + 59*time.Second)
	if !sala.Ping() {
		t.Fatal("la sala expiró antes de los 30 minutos")
	}
	reloj.Avanzar(time.Second)
	if sala.Ping() {
		t.Fatal("la sala seguía viva a los 30 minutos de inactividad")
	}

	if _, ok := registro.Obtener(sala.PIN()); ok || registro.Cantidad() != 0 {
		t.Fatalf("la sala seguía en el registro: Cantidad=%d", registro.Cantidad())
	}
	if _, err := sala.Estado(); codigoErrorPrueba(t, err) != dominio.CodigoSalaNoEncontrada {
		t.Fatalf("Estado tras expirar devolvió %v", err)
	}
	if tr, err := sala.AltaJugador(dominio.SolicitudAltaJugador{Nombre: "María", Avatar: "gata"}); err == nil || tr.Aceptada || codigoErrorPrueba(t, err) != dominio.CodigoSalaNoEncontrada {
		t.Fatalf("AltaJugador tras expirar devolvió tr=%+v err=%v", tr, err)
	}
	if tr, err := sala.Aplicar(dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: host}); err == nil || tr.Aceptada || codigoErrorPrueba(t, err) != dominio.CodigoSalaNoEncontrada {
		t.Fatalf("Aplicar tras expirar devolvió tr=%+v err=%v", tr, err)
	}
	if _, err := sala.ReanudarSesion(host); codigoErrorPrueba(t, err) != dominio.CodigoSalaNoEncontrada {
		t.Fatalf("ReanudarSesion tras expirar devolvió %v", err)
	}
	if _, err := sala.Suscribir(host); codigoErrorPrueba(t, err) != dominio.CodigoSalaNoEncontrada {
		t.Fatalf("Suscribir tras expirar devolvió %v", err)
	}
	for range suscripcion.C {
	}
	if motivo := suscripcion.Motivo(); motivo != CierreSalaCerrada {
		t.Fatalf("motivo de cierre de la suscripción = %q, esperaba %q", motivo, CierreSalaCerrada)
	}
	if activos := reloj.temporizadoresActivos(); activos != 0 {
		t.Fatalf("quedaron %d temporizadores activos tras expirar", activos)
	}
}

func TestActividadReiniciaInactividadYPingsNoCuentan(t *testing.T) {
	reloj := nuevoRelojFalso()
	registro := Nuevo(Opciones{Reloj: reloj})
	defer registro.Cerrar()
	sala := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))

	reloj.Avanzar(20 * time.Minute)
	if !sala.Ping() {
		t.Fatal("la sala expiró a los 20 minutos")
	}
	_ = estadoPrueba(t, sala)
	reloj.Avanzar(9 * time.Minute) // 29 min: el ping y el snapshot no reiniciaron nada
	altaPrueba(t, sala, "María", "gata")
	reloj.Avanzar(29 * time.Minute) // 29 min desde el alta válida
	if !sala.Ping() {
		t.Fatal("la actividad no reinició la inactividad")
	}
	// Un rechazo y un ping no cuentan como actividad.
	tr, err := sala.AltaJugador(dominio.SolicitudAltaJugador{Nombre: "María", Avatar: "gata"})
	if err != nil || tr.Aceptada || tr.Error == nil || tr.Error.Codigo != dominio.CodigoNombreDuplicado {
		t.Fatalf("alta duplicada devolvió tr=%+v err=%v", tr, err)
	}
	if !sala.Ping() {
		t.Fatal("la sala expiró antes del plazo tras el alta válida")
	}
	reloj.Avanzar(time.Minute) // 30 min exactos desde el alta válida
	if sala.Ping() {
		t.Fatal("el ping o el rechazo reiniciaron la inactividad")
	}

	// Una reconexión válida también reinicia la inactividad.
	sala2 := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	host2, _ := miembroPrueba(t, sala2, "Héctor")
	reloj.Avanzar(25 * time.Minute)
	if _, err := sala2.ReanudarSesion(host2); err != nil {
		t.Fatalf("ReanudarSesion: %v", err)
	}
	reloj.Avanzar(29 * time.Minute)
	if !sala2.Ping() {
		t.Fatal("ReanudarSesion no reinició la inactividad")
	}
	reloj.Avanzar(time.Minute)
	if sala2.Ping() {
		t.Fatal("la sala2 debía expirar a los 30 minutos de la reanudación")
	}
}

func TestRechazoTrasBorrarNoAfectaAOtraSala(t *testing.T) {
	reloj := nuevoRelojFalso()
	registro := Nuevo(Opciones{Reloj: reloj})
	defer registro.Cerrar()
	salaA := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	salaB := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	hostB, _ := miembroPrueba(t, salaB, "Héctor")

	reloj.Avanzar(20 * time.Minute)
	if _, err := salaB.ReanudarSesion(hostB); err != nil {
		t.Fatalf("ReanudarSesion en B: %v", err)
	}
	reloj.Avanzar(10 * time.Minute) // A cumple 30 min; B solo 10 desde su actividad
	if salaA.Ping() {
		t.Fatal("la sala A debía expirar")
	}
	if _, ok := registro.Obtener(salaA.PIN()); ok {
		t.Fatal("la sala A expirada seguía en el registro")
	}
	if tr, err := salaA.Aplicar(dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: "s-1"}); err == nil || tr.Aceptada || codigoErrorPrueba(t, err) != dominio.CodigoSalaNoEncontrada {
		t.Fatalf("la sala borrada debía rechazar con sala_no_encontrada: tr=%+v err=%v", tr, err)
	}
	if !salaB.Ping() {
		t.Fatal("la sala B se perdió al borrar la A")
	}
	if _, ok := registro.Obtener(salaB.PIN()); !ok || registro.Cantidad() != 1 {
		t.Fatalf("estado del registro tras borrar A: Cantidad=%d", registro.Cantidad())
	}
	altaPrueba(t, salaB, "María", "gata")
	if estadoPrueba(t, salaB).Revision != 2 {
		t.Fatalf("la sala B no pudo seguir operando tras borrar la A")
	}
}

func TestSuscriptorLentoNoBloqueaLaSala(t *testing.T) {
	reloj := nuevoRelojFalso()
	registro := Nuevo(Opciones{Reloj: reloj, ColaConexion: 1})
	defer registro.Cerrar()
	sala := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	host, _ := miembroPrueba(t, sala, "Héctor")
	suscripcion, err := sala.Suscribir(host)
	if err != nil {
		t.Fatalf("Suscribir: %v", err)
	}
	// No vaciamos la cola: el aviso inicial ya la llena (capacidad 1).
	terminado := make(chan struct{})
	go func() {
		// Esta alta debe completarse aunque el suscriptor lento no lea.
		if tr, err := sala.AltaJugador(dominio.SolicitudAltaJugador{Nombre: "María", Avatar: "gata"}); err != nil || !tr.Aceptada {
			t.Errorf("AltaJugador con suscriptor lento: tr=%+v err=%v", tr, err)
		}
		close(terminado)
	}()
	select {
	case <-terminado:
	case <-time.After(2 * time.Second):
		t.Fatal("la sala se bloqueó por un suscriptor lento")
	}
	for range suscripcion.C {
	}
	if motivo := suscripcion.Motivo(); motivo != CierreSaturacion {
		t.Fatalf("motivo de cierre = %q, esperaba %q", motivo, CierreSaturacion)
	}
	// La sala sigue operativa para el resto de clientes.
	tr, err := sala.AltaJugador(dominio.SolicitudAltaJugador{Nombre: "Pablo", Avatar: "mapache"})
	if err != nil || !tr.Aceptada || tr.Error != nil {
		t.Fatalf("la sala no siguió operando tras saturar una suscripción: tr=%+v err=%v", tr, err)
	}
	if estadoPrueba(t, sala).Revision != 3 {
		t.Fatal("la revisión de la sala no avanzó con el segundo alta")
	}
}

type resultadoAplicar struct {
	transicion dominio.Transicion
	err        error
}

func aplicarEnGoroutine(sala *Sala, c dominio.Comando) <-chan resultadoAplicar {
	ch := make(chan resultadoAplicar, 1)
	go func() {
		tr, err := sala.Aplicar(c)
		ch <- resultadoAplicar{transicion: tr, err: err}
	}()
	return ch
}

func esperarResultadoAplicar(t *testing.T, ch <-chan resultadoAplicar) resultadoAplicar {
	t.Helper()
	select {
	case resultado := <-ch:
		return resultado
	case <-time.After(2 * time.Second):
		t.Fatal("operación bloqueada en la sala")
		return resultadoAplicar{}
	}
}

func contarEventosPrueba(suscripcion *Suscripcion, tipo string) (int, []int) {
	total := 0
	var revisiones []int
	for {
		select {
		case aviso, ok := <-suscripcion.C:
			if !ok {
				return total, revisiones
			}
			for _, evento := range aviso.Eventos {
				if evento.Tipo == tipo {
					total++
					revisiones = append(revisiones, evento.Revision)
				}
			}
		default:
			return total, revisiones
		}
	}
}

func TestUltimoVotoYCierreConcurrentes(t *testing.T) {
	t.Run("ultimo voto y plazo vencido", func(t *testing.T) {
		for iteracion := 0; iteracion < 20; iteracion++ {
			func() {
				reloj := nuevoRelojFalso()
				registro := Nuevo(Opciones{Reloj: reloj})
				defer registro.Cerrar()
				sala := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(15)))
				altaPrueba(t, sala, "María", "gata")
				altaPrueba(t, sala, "Pablo", "mapache")
				host, _ := miembroPrueba(t, sala, "Héctor")
				mariaSesion, mariaID := miembroPrueba(t, sala, "María")
				pabloSesion, _ := miembroPrueba(t, sala, "Pablo")
				aplicarPrueba(t, sala, dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: host})
				rondaID := estadoPrueba(t, sala).Ronda.ID
				aplicarPrueba(t, sala, dominio.Comando{
					Nombre: dominio.ComandoVotar, SesionID: host, RondaID: rondaID, CandidatoID: mariaID,
				})
				aplicarPrueba(t, sala, dominio.Comando{
					Nombre: dominio.ComandoVotar, SesionID: mariaSesion, RondaID: rondaID, CandidatoID: mariaID,
				})
				suscripcion, err := sala.Suscribir(host)
				if err != nil {
					t.Fatalf("Suscribir: %v", err)
				}

				inicio := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-inicio
					reloj.Avanzar(15 * time.Second)
				}()
				votoPablo := aplicarEnGoroutine(sala, dominio.Comando{
					Nombre: dominio.ComandoVotar, SesionID: pabloSesion, RondaID: rondaID, CandidatoID: mariaID,
				})
				close(inicio)
				esperarWGPrueba(t, &wg)
				resultadoVoto := esperarResultadoAplicar(t, votoPablo)
				if resultadoVoto.err != nil {
					t.Fatalf("Aplicar(votar): %v", resultadoVoto.err)
				}
				if resultadoVoto.transicion.Aceptada {
					if resultadoVoto.transicion.Error != nil {
						t.Fatalf("voto aceptado con error: %+v", resultadoVoto.transicion.Error)
					}
				} else if resultadoVoto.transicion.Error == nil ||
					(resultadoVoto.transicion.Error.Codigo != dominio.CodigoPlazoCumplido &&
						resultadoVoto.transicion.Error.Codigo != dominio.CodigoFaseInvalida) {
					t.Fatalf("voto tardío con rechazo inesperado: %+v", resultadoVoto.transicion.Error)
				}
				estado := estadoPrueba(t, sala)
				if estado.Fase != dominio.FaseResultado || estado.Resultado == nil {
					t.Fatalf("estado tras voto y plazo = fase %s resultado %+v", estado.Fase, estado.Resultado)
				}
				if len(estado.Resultado.Podio) != 1 || estado.Resultado.Podio[0].Porcentaje != 100 || estado.Resultado.Podio[0].Nombre != "María" {
					t.Fatalf("podio inesperado: %+v", estado.Resultado.Podio)
				}
				aciertos := 0
				for _, jugador := range estado.Jugadores {
					if jugador.Aciertos > 1 {
						t.Fatalf("doble puntuación para %s: %d", jugador.Nombre, jugador.Aciertos)
					}
					aciertos += jugador.Aciertos
				}
				esperados := 2
				if resultadoVoto.transicion.Aceptada {
					esperados = 3
				}
				if aciertos != esperados {
					t.Fatalf("aciertos = %d, esperaba %d", aciertos, esperados)
				}
				cierres, revisiones := contarEventosPrueba(suscripcion, dominio.EventoRondaCerrada)
				if cierres != 1 {
					t.Fatalf("eventos ronda_cerrada = %d (%v), esperaba exactamente 1", cierres, revisiones)
				}
			}()
		}
	})

	t.Run("ultimo voto y finalizar", func(t *testing.T) {
		for iteracion := 0; iteracion < 20; iteracion++ {
			func() {
				reloj := nuevoRelojFalso()
				registro := Nuevo(Opciones{Reloj: reloj})
				defer registro.Cerrar()
				sala := crearSalaPrueba(t, registro, configSalaPrueba(nil))
				altaPrueba(t, sala, "María", "gata")
				altaPrueba(t, sala, "Pablo", "mapache")
				host, _ := miembroPrueba(t, sala, "Héctor")
				mariaSesion, mariaID := miembroPrueba(t, sala, "María")
				pabloSesion, _ := miembroPrueba(t, sala, "Pablo")
				aplicarPrueba(t, sala, dominio.Comando{Nombre: dominio.ComandoIniciarPartida, SesionID: host})
				rondaID := estadoPrueba(t, sala).Ronda.ID
				aplicarPrueba(t, sala, dominio.Comando{
					Nombre: dominio.ComandoVotar, SesionID: host, RondaID: rondaID, CandidatoID: mariaID,
				})
				aplicarPrueba(t, sala, dominio.Comando{
					Nombre: dominio.ComandoVotar, SesionID: mariaSesion, RondaID: rondaID, CandidatoID: mariaID,
				})
				suscripcion, err := sala.Suscribir(host)
				if err != nil {
					t.Fatalf("Suscribir: %v", err)
				}

				votoPablo := aplicarEnGoroutine(sala, dominio.Comando{
					Nombre: dominio.ComandoVotar, SesionID: pabloSesion, RondaID: rondaID, CandidatoID: mariaID,
				})
				finalizar := aplicarEnGoroutine(sala, dominio.Comando{
					Nombre: dominio.ComandoFinalizar, SesionID: host,
				})
				resultadoVoto := esperarResultadoAplicar(t, votoPablo)
				resultadoFin := esperarResultadoAplicar(t, finalizar)
				if resultadoVoto.err != nil || resultadoFin.err != nil {
					t.Fatalf("errores de infraestructura: voto=%v fin=%v", resultadoVoto.err, resultadoFin.err)
				}
				if !resultadoFin.transicion.Aceptada || resultadoFin.transicion.Error != nil {
					t.Fatalf("finalizar rechazado: %+v", resultadoFin.transicion.Error)
				}
				if resultadoVoto.transicion.Aceptada {
					if resultadoVoto.transicion.Error != nil {
						t.Fatalf("voto aceptado con error: %+v", resultadoVoto.transicion.Error)
					}
				} else if resultadoVoto.transicion.Error == nil || resultadoVoto.transicion.Error.Codigo != dominio.CodigoPartidaFinalizada {
					t.Fatalf("voto rechazado con código inesperado: %+v", resultadoVoto.transicion.Error)
				}
				estado := estadoPrueba(t, sala)
				if estado.Fase != dominio.FaseFinalizado || estado.Resultado != nil {
					t.Fatalf("estado final = fase %s resultado %+v", estado.Fase, estado.Resultado)
				}
				if len(estado.Clasificacion) != 3 {
					t.Fatalf("clasificación = %+v, esperaba 3 jugadores", estado.Clasificacion)
				}
				puntos := 0
				if resultadoVoto.transicion.Aceptada {
					puntos = 1 // El último voto cerró la ronda antes de finalizar.
				}
				for _, entrada := range estado.Clasificacion {
					if entrada.Aciertos != puntos {
						t.Fatalf("%s tiene %d aciertos, se esperaban %d", entrada.Nombre, entrada.Aciertos, puntos)
					}
				}
				esperadaRevision := 7
				if resultadoVoto.transicion.Aceptada {
					esperadaRevision = 8
				}
				if estado.Revision != esperadaRevision {
					t.Fatalf("revisión final = %d, esperaba %d", estado.Revision, esperadaRevision)
				}
				finalizaciones, _ := contarEventosPrueba(suscripcion, dominio.EventoPartidaFinalizada)
				if finalizaciones != 1 {
					t.Fatalf("eventos partida_finalizada = %d, esperaba exactamente 1", finalizaciones)
				}
			}()
		}
	})
}

func TestRegistroCerrarCancelaRecursos(t *testing.T) {
	reloj := nuevoRelojFalso()
	registro := Nuevo(Opciones{Reloj: reloj})
	sala := crearSalaPrueba(t, registro, configSalaPrueba(enteroPtr(30)))
	host, _ := miembroPrueba(t, sala, "Héctor")
	suscripcion, err := sala.Suscribir(host)
	if err != nil {
		t.Fatalf("Suscribir: %v", err)
	}
	registro.Cerrar()
	registro.Cerrar()
	if registro.Cantidad() != 0 {
		t.Fatalf("Cantidad tras Cerrar = %d", registro.Cantidad())
	}
	if sala.Ping() {
		t.Fatal("la sala seguía viva tras cerrar el registro")
	}
	for range suscripcion.C {
	}
	if suscripcion.Motivo() != CierreSalaCerrada {
		t.Fatalf("motivo = %q", suscripcion.Motivo())
	}
	if activos := reloj.temporizadoresActivos(); activos != 0 {
		t.Fatalf("quedaron %d temporizadores activos tras cerrar", activos)
	}
	if _, err := registro.Crear(configSalaPrueba(enteroPtr(30))); !errors.Is(err, ErrRegistroCerrado) {
		t.Fatalf("Crear tras cerrar devolvió %v, esperaba ErrRegistroCerrado", err)
	}
}
