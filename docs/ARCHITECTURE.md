# Arquitectura — Sin Rencores

Este documento fija la arquitectura de referencia de Sin Rencores antes de implementar el transporte y la lógica de juego. El alcance y los valores iniciales están en [PRODUCT.md](PRODUCT.md), las reglas y roles en [GAME_RULES.md](GAME_RULES.md) y el contrato de mensajes y endpoints en [PROTOCOL.md](PROTOCOL.md). Los ejemplos compartidos de protocolo viven en [testdata/protocol/alta.json](../testdata/protocol/alta.json) y el resto de casos del directorio `testdata/protocol/`.

La regla de diseño es una sola: **el servidor es la única autoridad**. Los clientes solo presentan información y envían comandos; los plazos, permisos, votos, puntuaciones y proyecciones se calculan en Go. La lógica de dominio no conoce HTTP, WebSockets, archivos ni el reloj real.

## Capas y dependencias

La estructura prevista separa el dominio del transporte y permite probar el juego sin red ni esperas reales:

| Capa | Responsabilidad | Puede depender de | No puede depender de |
| --- | --- | --- | --- |
| Dominio (`internal/dominio` o paquete equivalente) | Estado de la sala, reglas, validación de comandos, transiciones, puntuación, cola de preguntas y proyecciones por rol | Solo biblioteca estándar pura (`time` para tipos, `errors`, `sort`, etc.) | `net`, `net/http`, WebSocket, `os`, `log`, reloj real, ficheros, bases de datos |
| Salas y ciclo de vida (`internal/salas`) | Registro de salas en memoria, cola de eventos por sala, reloj inyectable, plazos, inactividad y suscripción de conexiones | Dominio y el reloj inyectado | Frameworks HTTP o WebSocket, formato de transporte |
| Transporte (`internal/transporte` o adaptadores HTTP/WS) | Endpoints de creación, alta, reanudación y WS; autenticación de credenciales; serialización JSON; entrega de snapshots ya proyectados | Dominio, salas y `net/http`/WebSocket | Reglas de juego, cálculo de votos o puntuaciones, proyecciones propias |
| Interfaz (`web/`) | SPA React + TypeScript: presentar snapshots, enviar comandos y mostrar errores en español | El contrato de [PROTOCOL.md](PROTOCOL.md) y el diseño de [UX.md](UX.md) | Reglas de juego, permisos, cálculo de plazos o puntuaciones |

Dependencias siempre hacia dentro: el dominio no importa capas exteriores. Los adaptadores traducen peticiones HTTP o frames WebSocket a comandos de dominio y traducen eventos/snapshots de vuelta a JSON. Ningún campo privado se filtra por la capa de transporte porque **no existe en el mensaje que el dominio entrega al transporte**.

El dominio puro ya está implementado en `internal/dominio`: modela participantes, roles, fases, transiciones del anfitrión, catálogo embebido de preguntas, cola FIFO prioritaria de aportes, votación modificable, plazos con reloj del servidor, pausa, puntuación de aciertos, podio porcentual y clasificación final, expone la fachada `Partida` para ejecutar una partida completa sin red y proyecta snapshots por rol en `proyeccion.go`. La capa de salas en memoria está implementada en `internal/salas`: registro concurrente por PIN, una goroutine consumidora por sala, reloj inyectable, expiración por inactividad y suscripciones con cola acotada, sin conocer HTTP ni WebSocket. El transporte de identidad temporal y tiempo real está implementado en `internal/transporte`: creación de sala, alta de jugador, alta de observador, reanudación con credencial y canal WebSocket `/api/salas/{pin}/ws`, con límites de tamaño y frecuencia, verificación de origen y logs de metadatos redactados. En la interfaz, el cliente TypeScript de sesión y sincronización vive en `web/src/cliente/` (ver más abajo) y `web/src/App.tsx` con `web/src/pantallas/` implementan el inicio, la creación móvil, el alta de jugadores por PIN o enlace público con nombre y avatar, el alta exclusiva de observador de TV por PIN, la sesión recuperada con la credencial privada y el lobby sincronizado por WebSocket: participantes en vivo, control de inicio exclusivo del anfitrión, invitación con QR local generado a partir de `sala.url_publica`, PIN visible, enlace copiable y compositor reutilizable de preguntas anónimas en lobby, turno, pausa, resultado y espera; las validaciones están en `web/src/formulario.ts` y la colección de avatares en `web/src/avatares.ts`. El resto de controles de voto y flujo de las fases de juego se incorporan en tarjetas posteriores. `server.go` sirve la SPA (también en `/j/{pin}`), `/healthz` y `/api/...`; `/api` nunca se captura con la SPA.

## Dominio implementado

`internal/dominio` es un paquete puro de biblioteca estándar (sin `net`, `os`, `log`, reloj ni ficheros). Su estado inmutable se manipula con funciones que devuelven un estado nuevo y nunca modifican el recibido:

- `NuevaSala(Configuracion)` crea la sala en `lobby` con un único anfitrión (`anfitrion_jugador` o `anfitrion_director`) y `revision` inicial 1. El anfitrión jugador ocupa la primera plaza de jugador; el director solo tiene sesión de dirección.
- `Sesion` separa `Rol` de `Participacion`: el anfitrión director y los observadores no ocupan plaza, no son candidatos ni votantes y no figuran en la clasificación final. El observador se admite en cualquier fase activa, sin perfil, y se rechaza en `finalizado`.
- `AltaJugador(SolicitudAltaJugador)` normaliza el nombre (recorta extremos, colapsa espacios interiores, 1–24 caracteres sin controles), rechaza duplicados normalizados sin distinguir mayúsculas y valida el avatar `[a-z0-9_-]{1,32}`. El alta se rechaza con `sala_llena` al superar 20 jugadores; un alta tardía empieza con 0 aciertos y queda fuera de la ronda congelada en curso.
- `DesconectarSesion` y `DesconectarSesionEn(ahora, sesionID)` conservan la identidad, el voto, los aciertos y la presencia en la clasificación final, pero dejan de contar como jugador activo. Si cae el anfitrión durante `turno_abierto`, `DesconectarSesionEn` pausa la ronda en la misma transición con el restante congelado. `ReconectarSesion(sesionID)` restaura la sesión desconectada sin duplicar identidad, voto ni puntos (y es un no-op en `finalizado` o si ya estaba conectada). Una baja sigue en los candidatos/votantes congelados de la ronda actual y se excluye de la siguiente si sigue ausente al abrirla. Se puede esperar a que entren o vuelvan jugadores o finalizar cuando quedan menos de 3 activos.
- `Catalogo()` expone una copia del catálogo embebido desde `catalogo_preguntas.json` con `go:embed` (al menos 12 preguntas originales en español). `Configuracion` permite elegir `FuenteCatalogo`, `FuentePropias` (lista propia por líneas o lista explícita) o `FuenteMezcla`; el orden propio se conserva, el catálogo se baraja una sola vez al crear la sala con un `GeneradorAleatorio` inyectable y la mezcla coloca primero la lista propia y después el catálogo barajado. Las preguntas iniciales se normalizan y validan con el mismo límite de 3–200 caracteres que los aportes.
- `Aplicar(Comando)` admite los comandos de dirección (`iniciar_partida`, `saltar_pregunta`, `cerrar_ronda` en ronda ilimitada, `siguiente` y `finalizar`) con `ronda_id` coherente, además de `aportar_pregunta` para el anfitrión (jugador o director) y los jugadores invitados desde el lobby hasta antes de `finalizado`, también en pausa. El aporte normaliza el texto plano (recorta extremos, colapsa espacios, exige 3–200 caracteres sin controles), se rechaza si está vacío o es inválido, se guarda sin autor en el carril preferente FIFO y nunca sustituye la pregunta activa ni abre ronda por sí solo. Al abrir cada ronda se congelan `Votantes` y `Candidatos` con los jugadores conectados en ese momento; cada comando aceptado incrementa `revision` exactamente en uno y los rechazos no alteran el estado. La validación sigue el orden forma, sesión/permiso, fase/final, ronda y condiciones de dominio.
- Los IDs (`s-N`, `j-N`, `r-N`) son estables y secuenciales dentro de la sala; nunca se derivan del nombre ni se reutilizan. Al cerrar una ronda (manual o por plazo, una sola vez) se calculan el podio y los aciertos: cada votante cuyo último voto es para un candidato del conjunto más votado suma exactamente 1, recibir votos no puntúa y nadie suma dos veces por ronda. El podio público incluye como máximo 3 candidatos con algún voto, ordenados por votos reales descendentes y, en empate, por orden de entrada, con porcentaje entero `suelo(votos × 100 / N + 0,5)` (redondeo al alza desde 0,5 con aritmética entera; con `N = 0` queda vacío). La clasificación final ordena por aciertos acumulados descendentes con posiciones compartidas y orden de entrada, sin premios adicionales.
- La clasificación final es terminal: tras `finalizado` se rechazan comandos, altas y desconexiones con `partida_finalizada`.
- La votación vive en el dominio con la hora del servidor como dato explícito (`AplicarEn(ahora, Comando)`): `votar` y `cambiar_voto` aceptan un único voto por jugador elegible de la ronda, dirigido a un candidato congelado de esa ronda e incluido el autovoto. El voto solo se guarda en un mapa interno por ronda y jugador, nunca en eventos ni en JSON; un voto ya emitido se conserva ante una baja. `cambiar_voto` sustituye el anterior y, si repite el mismo candidato, se acepta como no-op sin incrementar `revision` ni emitir eventos.
- Los temporizadores admiten 15, 30, 45, 60 segundos o ilimitado (30 es el valor por defecto del protocolo cuando la creación omite el campo; en `Configuracion`, `TemporizadorS` nil representa el ilimitado explícito). Al abrir una ronda temporizada se fija `VenceEn = ahora + temporizador_s`; un voto o cambio en el instante exacto del vencimiento o después se rechaza con `plazo_cumplido` y cierra la ronda atómicamente una sola vez.
- `CumplirPlazo(ronda_id, ahora)` procesa el aviso del reloj inyectado: solo cierra si la ronda coincide con la ronda abierta temporizada y el vencimiento ya llegó; cualquier aviso obsoleto (otra ronda, pausa, ronda cerrada o antes de tiempo) se descarta sin alterar estado ni revisión. `pausar` congela el restante en `RestanteMS`, invalida el vencimiento y bloquea votos; `reanudar` fija un vencimiento nuevo en `ahora + RestanteMS` sin reiniciar el tiempo. `saltar_pregunta` (también en pausa) y `finalizar` (también en pausa) descartan los votos abiertos de la ronda.

## API de dominio para una partida completa

`internal/dominio/partida.go` expone `Partida`, la fachada determinista que coordina participantes, cola de preguntas, reloj inyectado y puntuación sin HTTP ni reloj real. Envuelve un `Estado`: `NuevaPartida(Configuracion)` crea la sala en `lobby` y cada operación (`AltaJugador`, `AltaObservador`, `DesconectarSesion`, `DesconectarSesionEn(ahora, sesionID)`, `ReconectarSesion(sesionID)`, `AplicarEn(ahora, Comando)`, `CumplirPlazo(rondaID, ahora)`) delega en las mismas reglas puras, actualiza la partida solo con la transición resultante y devuelve una `Transicion` con `Estado`, eventos ordenados y error estable. `Estado()` entrega una instantánea para consultar la fase, la ronda, el resultado o la clasificación. `Partida` no es segura para uso concurrente: la capa de salas la confina a la cola de su sala, y el `ahora` de cada operación procede del reloj inyectado de esa capa.

Ejemplo de uso completo, sin red y con un reloj controlable (`ahora` se obtiene del reloj de pruebas):

```go
p, err := dominio.NuevaPartida(dominio.Configuracion{
	PIN:              "K7M2QX",
	Modalidad:        dominio.ModalidadAnfitrionJugador,
	TemporizadorS:    dominio.TemporizadorPorDefecto(),
	Anfitrion:        &dominio.Perfil{Nombre: "Héctor", Avatar: "zorro"},
	Fuente:           dominio.FuentePropias,
	PreguntasPropias: "¿Quién organiza el plan?\n¿Quién llega tarde?",
})
// Cada alta devuelve la transición; se invita a María, Pablo, Laura y Carlos.
tr := p.AltaJugador(dominio.SolicitudAltaJugador{Nombre: "María", Avatar: "gata"})

host := p.Estado().AnfitrionSesionID
tr = p.AplicarEn(ahora, dominio.Comando{
	Nombre:   dominio.ComandoIniciarPartida,
	SesionID: host,
})
// Ronda activa con pregunta, candidatos y plaza; los votos se emiten con
// Comando{Nombre: ComandoVotar, SesionID, RondaID, CandidatoID}.
// Una sugerencia durante la ronda va al carril preferente:
tr = p.AplicarEn(ahora, dominio.Comando{
	Nombre:   dominio.ComandoAportarPregunta,
	SesionID: sesionDeMaria,
	Texto:    "¿Quién aparecería con el plan ya reservado?",
})
// El plazo del reloj inyectado cierra la ronda una sola vez y deja el
// resultado esperando la decisión manual del anfitrión:
tr = p.CumplirPlazo(p.Estado().Ronda.ID, ahora)
// El anfitrión decide cuándo continuar o finalizar:
tr = p.AplicarEn(ahora, dominio.Comando{Nombre: dominio.ComandoSiguiente, SesionID: host})
tr = p.AplicarEn(ahora, dominio.Comando{Nombre: dominio.ComandoFinalizar, SesionID: host})
// tr.Aceptada, tr.Error y tr.Eventos describen el resultado de cada paso;
// p.Estado().Resultado y p.Estado().Clasificacion son la salida de dominio.
```

El recorrido integrado reproducible vive en [integracion_test.go](../internal/dominio/integracion_test.go): crea una partida con los cinco participantes de `ejemplo_base`, introduce una sugerencia durante la ronda, cierra la primera ronda por plazo, juega un segundo turno empatado, avanza manualmente hasta una tercera ronda y finaliza durante ella; comprueba orden de jugadores, candidatos, preguntas y eventos, puntos acumulados exactos y que la ronda descartada no altera la clasificación. Añade el caso de anfitrión director sin voto ni presencia en la clasificación y dos salas simultáneas con estados distintos. `make scenario` ejecuta `go test -run '^TestIntegracion' ./internal/dominio` antes del recorrido del binario.

### Preguntas agotadas, salto y avance manual

- **Cola agotada:** cerrar o saltar la última pregunta pendiente, o pulsar «Siguiente» desde un resultado sin preguntas, deja la partida en `espera_pregunta`; no se repite la última ni se abre ronda sola. Un `iniciar_partida` con la cola vacía se rechaza con `sin_pregunta_pendiente`, y `siguiente` desde `espera_pregunta` sin preguntas también. En `espera_pregunta` se puede finalizar.
- **Aportar en espera:** un aporte del anfitrión o de un jugador entra en el carril preferente y queda pendiente, pero no abre ronda por sí solo. El anfitrión pulsa `siguiente`: si hay pregunta pendiente y al menos 3 jugadores activos se abre la siguiente ronda con ID y plazo nuevos; si faltan jugadores se rechaza con `minimo_jugadores` y la pregunta permanece pendiente.
- **Saltar pregunta:** `saltar_pregunta` (solo anfitrión, en `turno_abierto` o `pausa`) consume la pregunta activa y descarta la ronda con sus votos abiertos, sin puntos ni podio. Si quedan preguntas pendientes y al menos 3 jugadores activos, abre de inmediato la siguiente ronda; si no, pasa a `espera_pregunta` conservando la cola. La pregunta saltada nunca vuelve a la cola.
- **Resultado manual:** tras cerrar una ronda (por plazo o cierre manual en ronda ilimitada) la fase `resultado` permanece estable aunque el reloj avance; solo `siguiente` o `finalizar` del anfitrión cambian el estado. `finalizar` durante una ronda abierta o en pausa la descarta sin tocar los aciertos de rondas cerradas; la clasificación final solo aparece en `finalizado`.

## Cliente TypeScript de sesión y sincronización

`web/src/cliente/` implementa la capa de interfaz descrita arriba sin decidir reglas de juego:

- `protocolo.ts` define los tipos del contrato y los validadores estrictos de snapshots, confirmaciones, errores, comandos, autenticación, respuestas HTTP y cuerpos de error. Es el mismo módulo que usan los tests de `web/src/protocol.test.ts` y `web/src/cliente/protocolo.test.ts`, de modo que los siete JSON de `testdata/protocol/` se validan desde Go y desde TypeScript con idéntica exigencia.
- `http.ts` centraliza `POST /api/salas`, alta de jugadores, alta de observadores y `POST /api/salas/{pin}/reanudar`. La credencial viaja en el cuerpo de la respuesta de creación/alta o en `Authorization: Bearer` al reanudar, nunca en la URL ni en el cuerpo de reanudación; las respuestas se validan con `protocolo.ts` y los rechazos se traducen a un error tipado con `codigo`, `mensaje`, `reintentable` y estado HTTP.
- `almacen.ts` conserva la credencial privada por PIN en `sessionStorage` (o memoria temporal si el navegador lo restringe): sobrevive a la recarga de la misma pestaña y se borra al expirar, al invalidarse la credencial o al salir.
- `sesion.ts` abre `/api/salas/{pin}/ws` sin credenciales en la URL, envía `autenticar` como primer frame, valida cada mensaje entrante y aplica solo revisiones crecientes (descarta las obsoletas y no repinta las repetidas). Los comandos se generan con `id` opaco único, `ronda_id` y última `version` aplicada; un comando pendiente conserva su `id` y solo se reenvía si sigue vigente, sin reemitir votos de una ronda anterior, ya reflejados o reemplazados. Ante una caída pasa a estado `desconectado`, intenta rehidratar con `reanudar` si el WebSocket no está disponible y reconecta con espera creciente; `4401`/`401` dejan el estado `credencial_invalida`, `4404`/`404` el estado `expirada`, `4409` el estado `reemplazada` sin reconexión automática y `salir()` o desmontar la vista limpian socket, temporizadores, comandos pendientes y, al salir, el almacén.
- `tiempo.ts` calcula la cuenta atrás visible a partir de `hora_servidor`, `plazo.vence_en` y `plazo.restante_ms` (congelada en pausa, nula en ronda ilimitada) usando el desfase con el reloj local solo para presentación. Al llegar a cero expone `cerrando`, pero no cierra la ronda ni cambia `puede_votar`; el cierre y la puntuación siguen siendo del servidor.
- `useSesion.ts` expone el hook React compartido sobre ese cliente (`estado`, `snapshot`, `version`, errores, tiempo visible y acciones HTTP/WS) con suscripción externa, limpieza al desmontar y protección frente al doble montaje de `StrictMode` (una sola conexión y una sola autenticación; los temporizadores del primer montaje se cancelan).

## Motor Go sin red

El motor de juego es un núcleo Go determinista y sin efectos de red ni de tiempo implícitos:

- Recibe un estado de sala, una entrada (comando validado o evento de plazo/inactividad) y la hora del servidor `ahora` obtenida del reloj inyectado.
- Devuelve el nuevo estado, la lista ordenada de eventos de dominio y, si corresponde, la confirmación para quien envió el comando. Una transición aceptada incrementa `revision` en exactamente uno; un comando rechazado no aplica su efecto ni modifica el estado (salvo el cierre atómico previo de una ronda ya vencida, que es una transición propia de `plazo_cumplido`).
- No crea goroutines ni timers propios, no llama a `time.Now`, `time.After`, `time.Sleep` ni `time.Ticker`, no escribe logs y no lee ni escribe ficheros o sockets.
- Genera los identificadores de ronda y de jugador con un generador inyectable o en la capa de salas, para que las pruebas puedan fijarlos. Los comandos traen su propio `id` generado por el cliente.
- El orden de validación es fijo y está documentado en [PROTOCOL.md](PROTOCOL.md#comandos): primero forma, autenticación, idempotencia, versión, permiso, fase/pausa, ronda y, por último, datos de dominio. Un rechazo devuelve un código estable y deja el estado intacto.

### Fases e invariantes

El dominio modela las fases `lobby`, `turno_abierto`, `pausa`, `resultado`, `espera_pregunta` y `finalizado`. `pausa` es un subestado del turno abierto: la ronda sigue siendo la misma y los votos previos se conservan, pero el reloj queda congelado y no se admiten votos, pausas nuevas ni cierre manual.

Invariantes que el motor debe hacer cumplir y que las pruebas de tarjetas posteriores verificarán:

1. **Un solo cierre por ronda.** El cierre por plazo, el cierre manual en ronda ilimitada y el salto son transiciones atómicas dentro de la cola de la sala. Repetir un cierre o recibir un mensaje tardío no vuelve a puntuar ni a mostrar podio.
2. **Voto único y modificable.** Cada jugador elegible tiene como mucho un voto por ronda; `cambiar_voto` sustituye el anterior. Un voto ya emitido no se borra por desconexión. El último voto válido antes del cierre es el que cuenta.
3. **Plazo decidido por el servidor.** El plazo se fija al abrir la ronda con el reloj inyectado y se comprueba en cada entrada. Un voto recibido en el instante exacto del vencimiento o después se rechaza; si coincide con el cierre, solo existe un resultado.
4. **Pausa sin pérdida de tiempo.** Al pausar se guarda el tiempo restante y se invalida el vencimiento; al reanudar se fija un nuevo vencimiento a partir de `ahora` más el tiempo restante guardado. La pausa sobrevive a la reconexión porque es estado de la sala, no del socket.
5. **Cola de preguntas opaca.** La cola tiene un carril preferente FIFO (aportes de anfitrión e invitados mezclados, también durante la pausa) y un carril base formado por la lista propia en su orden o el catálogo embebido barajado una sola vez al crear la sala (o la mezcla de ambos). Al abrir una ronda se consume la siguiente pregunta; ninguna consumida vuelve automáticamente. Las preguntas pendientes, el número de pendientes y los autores nunca forman parte de una proyección; solo la pregunta activa se publica. El estado interno de la cola no guarda el autor de un aporte, solo texto normalizado y carril, y sus campos no se serializan.
6. **Puntuación al cerrar y ranking solo al final.** Los aciertos se calculan una sola vez al cerrar cada ronda (sin dividir entre cero y contando empates en cabeza como conjunto ganador). El estado interno acumula aciertos por jugador, pero ninguna proyección incluye puntos, ranking ni clasificación hasta `finalizado`.
7. **Final terminal.** Al finalizar se descarta una ronda abierta o en pausa sin puntos ni podio y se descarta la cola pendiente; si se finaliza desde `resultado`, los puntos ya cerrados se conservan. Después de `finalizado` no se aceptan votos, aportes, pausas, avances, saltos ni altas; la sala queda de solo lectura hasta expirar.
8. **Alta tardía.** Un jugador que entra durante `turno_abierto` o `pausa` no es candidato ni votante de esa ronda, empieza con 0 aciertos y no recibe puntos retroactivos. Puede aportar preguntas y será elegible en la siguiente ronda.
9. **Capacidad y mínimo.** Entre 3 y 20 jugadores; el anfitrión jugador ocupa plaza, el director y los observadores no. No se inicia la partida ni se abre una ronda nueva con menos de 3 jugadores activos; un nombre duplicado o una sala llena se rechazan.

La tabla de roles y fases de [GAME_RULES.md](GAME_RULES.md) es la fuente funcional; la tabla de proyecciones de [PROTOCOL.md](PROTOCOL.md#proyecciones-por-rol-y-fase) concreta exactamente qué campos recibe cada rol en cada fase.

## Salas en memoria implementadas

`internal/salas` implementa la capa de salas y ciclo de vida con dependencias solo de `internal/dominio` y de un reloj inyectable:

- `Nuevo(Opciones)` crea el `Registro`. Las opciones permiten inyectar `Reloj`, `GeneradorPIN`, `Inactividad`, `ColaEventos` y `ColaConexion`; los valores cero usan `InactividadPorDefecto` (30 minutos), cola de sala de 512 eventos y cola de conexión de 32 avisos. En producción el PIN se genera con `crypto/rand` en `[A-Z0-9]{6}` y el reloj es `RelojSistema`.
- `Registro.Crear(Configuracion)` valida la configuración de dominio, ignora el PIN recibido, genera un PIN aleatorio y reintenta hasta 64 veces si colisiona con una sala viva. El registro solo protege con mutex la creación, búsqueda y eliminación de salas.
- Cada `Sala` es un actor con una única goroutine consumidora y una cola FIFO acotada que serializa comandos, altas, bajas, consultas, suscripciones, avisos de plazo y avisos de inactividad. El estado de dominio solo se toca dentro de esa goroutine; `Estado()` devuelve una instantánea clonada a través de la cola. Los avisos de temporizador llevan la generación o la ronda que los programó para descartar los obsoletos.
- `Sala.Aplicar` toma siempre la hora de `Reloj.Ahora()`. Una transición aceptada incrementa la revisión y publica un `Aviso` con el estado y los eventos de dominio en orden a las suscripciones. Un voto tardío que el dominio cierra atómicamente también publica el resultado aunque el comando se rechace, sin reiniciar la inactividad.
- `Reiniciar` de la inactividad ocurre al crear, en cualquier alta o baja aceptada, en un comando aceptado (incluido el no-op de `cambiar_voto`) y en `ReanudarSesion` o `Suscribir` válidos. `Ping`, `Estado`, el envío de avisos y los comandos rechazados no reinician el contador. Al vencer los 30 minutos la sala se elimina del registro, cancela sus temporizadores, cierra todas las suscripciones con `CierreSalaCerrada` y cualquier operación posterior devuelve `sala_no_encontrada`.
- `Suscribir(sesionID)` valida que la sesión existe, sustituye una suscripción anterior de la misma sesión (`CierreReemplazada`), reconecta la sesión si estaba desconectada, reinicia la inactividad y entrega como primer aviso la instantánea actual. `ReanudarSesion(sesionID)` hace la misma reconexión sin abrir suscripción. Al cerrarse la suscripción vigente de una sesión sin sustituta, la sala marca la sesión desconectada con `DesconectarSesionEn` (pausando automáticamente si cae el anfitrión en `turno_abierto`); el cierre tardío de una suscripción ya reemplazada se ignora y no expulsa a la nueva. Cada aviso se intenta enviar sin bloquear a la cola acotada de la suscripción; si está llena, se cierra esa suscripción con `CierreSaturacion` y la sala y el resto de clientes siguen operando. El adaptador de transporte proyecta por rol antes de serializar; esta capa nunca envía votos, secretos ni autores.
- Los temporizadores se reprograman y cancelan al abrir, pausar, reanudar, saltar, cerrar o finalizar, y al cerrar el registro con `Registro.Cerrar()`, que espera a las goroutines de las salas. No hay almacenamiento persistente.

`internal/salas/salas_test.go` cubre con un reloj falso sin sleeps reales dos salas simultáneas aisladas, colisión de PIN forzada, expiración a los 30 minutos, reinicio de inactividad por actividad válida y no por pings, rechazo tras borrar sin afectar a otra sala, saturación de un suscriptor lento, cierre de registro y, bajo `go test -race`, último voto concurrente con plazo y con `finalizar` sin doble resultado ni operaciones bloqueadas.

## Transporte HTTP de identidad temporal

`internal/transporte` traduce las peticiones HTTP de [PROTOCOL.md](PROTOCOL.md) a operaciones de `internal/salas` y proyecta la respuesta con `dominio.Proyectar`:

- Expone `POST /api/salas`, `POST /api/salas/{pin}/jugadores`, `POST /api/salas/{pin}/observadores` y `POST /api/salas/{pin}/reanudar`. `server.go` monta el manejador bajo `/api/` y sirve la misma SPA en `/` y en `/j/{pin}`; `/api` y las rutas desconocidas nunca devuelven `index.html`.
- La decodificación es estricta (objeto JSON UTF-8, sin campos desconocidos ni contenido extra, campo obligatorio ausente o tipo incorrecto → `formato_invalido`; valor inválido o incoherente → `entrada_invalida`). El cuerpo admite hasta 16 KiB y la frecuencia se limita por IP con una cubeta de 120 peticiones de ráfaga y recarga de 10 por segundo usando el reloj del registro; el exceso devuelve `429 demasiadas_peticiones`.
- Cada creación o alta genera con `crypto/rand` una credencial `sr_` + base64url de 32 bytes y guarda solo su huella SHA-256 unida a PIN, ID de sesión, rol y jugador. La credencial se entrega una sola vez en el cuerpo de la respuesta de creación o alta; `reanudar` la recibe únicamente en `Authorization: Bearer`, comprueba que pertenece a esa sala y a una sesión existente, reinicia la inactividad con `ReanudarSesion` y devuelve solo el snapshot del rol, también en `finalizado`.
- El anfitrión nace con su rol y sesión al crear; el observador entra por un endpoint separado con cuerpo `{}`, sin nombre, avatar, plaza, controles ni posibilidad de reclamar la sesión del anfitrión. El alta tardía durante un turno abierto o en pausa usa la proyección del dominio y queda fuera de candidatos y votación de esa ronda.
- Los logs solo registran metadatos de la operación, estado HTTP, código de rechazo, revisión y fase. No incluyen PIN completo, ruta con PIN, cabeceras, cuerpos, credenciales ni identidades.

## Transporte WebSocket

`internal/transporte` implementa además `GET /api/salas/{pin}/ws` sobre `github.com/coder/websocket`:

- Antes del upgrade comprueba el origen: un `Origin` ajeno (o con esquema/host distintos de la petición) recibe `403` sin cuerpo JSON. Con TLS terminado en un túnel o proxy externo, el esquema de la petición se toma de `X-Forwarded-Proto` y el host debe conservarse en `Host` (ver [DEPLOYMENT.md](DEPLOYMENT.md)). El upgrade se acepta y el cliente debe enviar como primer frame `{"tipo":"autenticar","credencial":"sr_..."}`; sin autenticación en 5 segundos la conexión se cierra con `4408`, y cualquier otro primer frame recibe `no_autenticado` o `formato_invalido` y cierre `4401`.
- La credencial se valida contra el almacén de huellas y debe pertenecer a esa sala y a esa instancia de sala; una credencial ajena, caducada o desconocida recibe `credencial_invalida` y cierre `4401`, y una sala inexistente o expirada `sala_no_encontrada` y cierre `4404`. El rol nunca se toma del payload: se deriva de la sesión autenticada y de la proyección del dominio, así que un observador nunca se convierte en anfitrión.
- Tras autenticar se suscribe la sesión a la sala (`Sala.Suscribir`), que sustituye cualquier suscripción anterior de la misma sesión y cierra la vieja con `4409`; la sesión se marca conectada de nuevo si estaba desconectada. El cierre de la conexión vigente la marca desconectada conservando identidad, voto y aciertos, y si cae el anfitrión en `turno_abierto` la sala se pausa automáticamente; el cierre tardío del socket sustituido no afecta a la conexión nueva. Cada conexión tiene su propio bucle de lectura y escribe exclusivamente snapshots proyectados por `dominio.Proyectar` para su rol y fase, en orden de `revision` creciente; un `Aviso` con revisión ya aplicada se descarta.
- Los frames se limitan a 16 KiB: un frame mayor cierra con `1009`. Los comandos se decodifican de forma estricta (objeto JSON sin campos desconocidos, `id` de 1–64 caracteres `[A-Za-z0-9_-]`, `nombre` conocido, `ronda_id` cadena o `null`, `version` entera y `datos` exactos por comando) y se encolan en la sala. La cola serializada aplica la idempotencia por sesión (ventana acotada de 256 ids con huella del contenido), valida la versión contra la revisión autoritativa, rechaza comandos de una suscripción ya reemplazada y delega permiso, fase, ronda y reglas en el dominio. Un comando aceptado recibe primero su confirmación privada y después el snapshot de su nueva revisión; un rechazo recibe solo su `error` con `id` y `revision` sin modificar el estado.
- La escritura de cada connection se aísla con la cola acotada de la suscripción (`ColaConexion`, 32 avisos por defecto) y un plazo de escritura; si la conexión no consume, la sala la cierra por saturación sin bloquear al resto y la conexión se cierra con `1013`. La desconexión del cliente elimina la suscripción sin afectar a la sala. Los logs solo registran operación (`websocket`), estado o código de rechazo, revisión y fase, nunca PIN, credenciales, cabeceras, votos ni cuerpos.

## Una cola de eventos por sala

Cada sala es un actor con una única cola FIFO de eventos y un único consumidor:

- El registro de salas solo protege con un mutex la creación, búsqueda y eliminación de salas vivas. Una vez creada, **ningún estado mutable de la sala se toca fuera de su consumidor**.
- La cola recibe, como mínimo, estos eventos: `comando` (comando entrante con la sesión que lo envió, su `id` y el `ahora` del reloj), `plazo_cumplido` (con el `ronda_id` esperado para ignorar avisos obsoletos) e `inactividad` (con la generación del temporizador para ignorar avisos viejos).
- El consumidor procesa un evento cada vez: valida con la hora del reloj, aplica el cambio de dominio, incrementa `revision` como máximo una vez por transición aceptada y emite los eventos de dominio ordenados. La cola y la revisión forman un orden total por sala; dos comandos concurrentes o un último voto simultáneo con el plazo nunca se entrelazan.
- La cola tiene capacidad acotada y no se bloquea por la red. Si el consumidor llama a la proyección, esta es pura y no hace I/O. Las conexiones suscritas tienen su propia cola de salida acotada; si una conexión lenta la llena, se cierra esa conexión (código de cierre de saturación) y al reconectarse recibe un snapshot fresco. Nunca se frena la sala por un móvil o una TV lenta.
- La idempotencia se resuelve dentro de la cola: por cada sesión se recuerda una ventana acotada (por ejemplo, los últimos 256 `id` de comando con su huella y respuesta). Repetir el mismo `id` con el mismo contenido devuelve la confirmación o el error ya calculado sin volver a aplicarlo; reutilizar el `id` con otro contenido devuelve `id_reutilizado`.
- Un `comando` que llega con la hora en el plazo o después provoca, en el mismo turno del consumidor, el cierre atómico de la ronda si seguía abierta y el rechazo `plazo_cumplido`; así solo puede existir un cierre y un resultado. El evento `plazo_cumplido` que llegue después se ignora porque la ronda ya no coincide.
- Los eventos de dominio se guardan en un registro ordenado por `revision` de la sala (en memoria, sin persistencia) para que cada adaptador de conexión proyecte el snapshot correspondiente a su rol. No hay difusión de un payload común con campos privados que luego se “recorten”: **se proyecta por rol antes de serializar**.

El registro de salas elimina una sala cuando vence su inactividad, cancela sus temporizadores y cierra sus suscripciones; no deja goroutines ni entradas de mapa huérfanas. Un reinicio del proceso pierde todas las salas, como fija [PRODUCT.md](PRODUCT.md).

## Reloj inyectable

El dominio no lee el reloj. La capa de salas recibe un `Reloj` inyectado con esta forma conceptual (los nombres exactos pueden ajustarse al implementarlo):

```go
type Reloj interface {
    Ahora() time.Time
    Despues(d time.Duration) (<-chan time.Time, func())
}
```

- En producción se implementa con `time.Now` y un temporizador cancelable; en pruebas se inyecta un reloj falso con `Ahora()` controlado y un `Avanzar(d)` que dispara los avisos programados sin `sleep` reales.
- La hora que se guarda en el estado y se serializa como `hora_servidor` es siempre la del reloj inyectado, en UTC con milisegundos y formato RFC 3339 (`2026-11-18T18:00:00.000Z`).
- La capa de salas programa el aviso de `plazo_cumplido` a la hora del vencimiento y el aviso de `inactividad` a los 30 minutos del último reinicio. Si la pausa cancela el plazo, se invalida el aviso; al reanudar se programa otro con el tiempo restante. Los avisos llevan el `ronda_id` o la generación que los creó para que un aviso obsoleto no afecte al estado actual.
- Cualquier acción válida (crear, alta, reanudar, autenticar el WS o un comando aceptado) reinicia la inactividad; el envío de snapshots no. Al vencer la inactividad la sala se elimina y su PIN, URL y credenciales dejan de valer.
- Los clientes usan `hora_servidor`, `plazo.restante_ms` y `plazo.vence_en` solo para pintar la cuenta atrás: el servidor vuelve a comprobar su propio reloj al recibir cada voto o control. La pausa se muestra con `pausa.activa` y el `restante_ms` congelado.

## Proyecciones por rol

Toda salida hacia un cliente es un snapshot proyectado para **una sesión concreta**. Existen cuatro roles: `anfitrion_jugador`, `anfitrion_director`, `jugador` y `observador`.

- La proyección es una función pura `Proyectar(estado, sesion) Snapshot` que construye el resultado por lista blanca: empieza por los campos públicos de la fase y añade solo lo que corresponde al rol y a esa sesión.
- El campo `tu` es la vista propia: para un jugador (incluido el anfitrión jugador) contiene su perfil, su voto actual en la ronda activa (`null` fuera de ronda o si no ha votado), si puede votar o aportar y, si es anfitrión, los controles disponibles. El anfitrión director y el observador nunca tienen `jugador` ni `voto` propios; el observador tampoco tiene controles ni puede aportar.
- Un voto individual solo puede aparecer en el `tu.voto` del snapshot que recibe la propia sesión que lo emitió. Nunca aparece en el snapshot de otro jugador, del anfitrión, del director ni del observador; las confirmaciones no repiten la elección. Los eventos y mensajes de log no llevan votos.
- El podio de `resultado` contiene exclusivamente `pregunta` y hasta tres entradas con `nombre`, `avatar` y `porcentaje`. No lleva `votos`, `total_votos`, abstenciones, distribución completa, puntos, autores ni participantes fuera del podio. La clasificación y los aciertos solo aparecen en `finalizado`, y son iguales para los cuatro roles.
- Las preguntas pendientes, la siguiente pregunta y los autores no se proyectan nunca; `ronda` muestra solo la pregunta activa y sus candidatos. Los controles de host (`siguiente`, `iniciar`) son booleanos calculados por el servidor; no revelan textos ni recuentos de la cola.
- Los ejemplos JSON de `testdata/protocol/` son el contrato ejecutable de estas proyecciones: Go y TypeScript los parsean en `make verify`. La tabla completa por rol y fase está en [PROTOCOL.md](PROTOCOL.md#proyecciones-por-rol-y-fase).

## Credenciales, privacidad y logs

- El **PIN** y la URL pública `/j/{pin}` identifican la sala y permiten entrar como invitado o como observador; son públicos y no conceden privilegios de anfitrión ni acceso a una sesión existente.
- La **credencial** es un secreto aleatorio de alta entropía (por ejemplo, 32 bytes en base64url con prefijo `sr_`), distinto por dispositivo y por sesión, entregado una sola vez en la creación o el alta y guardado en el dispositivo del participante. El servidor guarda solo un hash y lo asocia a la sala, al rol y al jugador (si lo hay). Se envía en `Authorization: Bearer` en HTTP o en el primer frame `autenticar` del WebSocket; nunca en URL, QR ni query string. Nunca se escribe en logs ni en mensajes de otros participantes, y el anfitrión no puede leer las ajenas.
- La autorización de host en una sesión usa la credencial de esa sesión (creada con la sala), no el PIN ni el enlace. Copiar el enlace público solo permite entrar como invitado si hay plaza; no da controles.
- Los logs son de metadatos: código de evento, revisión, fase y resultado de la validación, sin credenciales, sin cuerpos de voto, sin texto de aportes ni autores, sin PIN completo si no es necesario. Los errores que vuelven al cliente tampoco incluyen secretos ajenos, votos ajenos ni autores.
- El almacenamiento interno de votos existe solo para calcular el resultado y los aciertos; se indexa por ronda y jugador y no se expone. Los aportes se guardan sin autor. La respuesta HTTP de alta o creación con la credencial propia lleva `Cache-Control: no-store`.

## Persistencia y ciclo de vida

Las salas viven solo en memoria. No hay base de datos, historial, revancha ni recuperación tras reinicio. La sala nace en `lobby`, pasa por las fases de juego, queda en `finalizado` como estado terminal de solo lectura y desaparece al vencer los 30 minutos de inactividad. Una sala nueva se crea siempre desde un móvil y tiene un PIN nuevo único mientras viva. El contenedor de [DEPLOYMENT.md](DEPLOYMENT.md) no añade persistencia: reiniciar, recrear, actualizar o volver a una imagen anterior borra todas las salas, y su healthcheck usa el propio binario para consultar `/healthz`.

## Pruebas y verificación

- **Dominio puro:** pruebas tabulares de permisos, límites 2/3/20/21, dos observadores, anfitrión jugador y director, alta tardía, baja entre rondas, catálogo embebido, fuentes de preguntas, barajado inyectable, cola FIFO prioritaria, aportes anónimos y límites de texto, empates, cero votos, cierre único y final terminal. Con un reloj falso se prueban votos y cambios antes del cierre, rechazo en el plazo exacto, pausa de 20 s con 7 s restantes, último voto simultáneo con el vencimiento, mensajes repetidos, ID de ronda viejo, avisos de reloj obsoletos, ronda ilimitada con baja y descarte de votos al saltar o finalizar. Se ejecutan sin sleeps reales y sin red.
- **Integración del dominio:** [integracion_test.go](../internal/dominio/integracion_test.go) recorre con `Partida` y reloj falso una partida completa de cinco jugadores con sugerencia en ronda, segundo turno empatado y final manual durante un tercer turno descartado; comprueba el caso de anfitrión director sin voto, la cola agotada con salto y dos salas con estados distintos. `make verify` la ejecuta con el resto de `go test -race ./...` y `make scenario` la enlaza antes del recorrido del binario.
- **Salas y concurrencia:** `internal/salas/salas_test.go` cubre registro concurrente por PIN con reintento de colisión, aislamiento de dos salas, una goroutine por sala, expiración con reloj falso, reinicio de inactividad sin contar pings, cierre de temporizadores y suscripciones, rechazo tras borrar y `go test -race ./...` sobre último voto y fin simultáneos sin doble resultado ni bloqueos. La idempotencia y la sustitución de conexión en el transporte se prueban en las tarjetas de protocolo.
- **Contrato compartido:** todos los ficheros de `testdata/protocol/` se validan con decodificación estricta (sin campos desconocidos) desde Go (`protocol_test.go`) y desde TypeScript (`web/src/protocol.test.ts`); `make verify` ejecuta ambas vertientes. Los tests comprueban además las prohibiciones de privacidad y la forma de los rechazos.
- **Transporte HTTP/WS y proyecciones:** `internal/dominio/proyeccion_test.go` contrasta la proyección de lobby con `testdata/protocol/alta.json` y recorre roles y fases (lobby, turno, pausa, resultado, espera y finalizado) comprobando voto propio, controles, plazo, alta tardía, anonimato y ausencia de secretos; `internal/dominio/reconexion_test.go` cubre con reloj falso la pausa automática al caer el host, la reconexión sin reiniciar el plazo, la identidad/voto/puntos conservados, la elegibilidad en el turno actual, la exclusión de la ronda siguiente si sigue ausente y el alta nueva a cero. `internal/transporte/transporte_test.go` usa `httptest` para creación, roles, PIN inválido, sala llena, nombre duplicado, entradas malformadas o excesivas, límite de frecuencia, credencial de otra sala, alta tardía que no vota en el turno abierto, reanudación en finalizado y redacción de logs y errores; `internal/transporte/websocket_test.go` usa clientes WebSocket reales contra `httptest.NewServer` para origen ajeno `403`, autenticación, cierres `4401`/`4404`/`4408`/`4409`/`1009`, bajas y reconexión en lobby con tres jugadores y dos observadores (mínimo de inicio), voto y cambio, idempotencia, versiones, no-op, confirmaciones privadas, reemplazo de conexión, caída del host con pausa automática y reconexión manual con restante congelado, cierre tardío del socket viejo sin expulsar a la nueva, rol de observador no escalable, cierre y avance, privacidad de snapshots y redacción de logs.
- **Integración del binario:** `make scenario` ejecuta primero el test integrado del dominio y después el recorrido del binario; incluye el recorrido HTTP real de creación, alta, observador, reanudación, rechazo de credencial ajena, cuerpo excesivo, ruta `/j/{pin}` y comprobación de logs sin credenciales, y el recorrido WebSocket real de `cmd/escenario` con dos salas, voto y cambio, confirmaciones privadas, control denegado desde observador y jugador, cierre y avance, inspección de los JSON completos, origen ajeno y frame sobredimensionado, más la recuperación de sesiones con HTTP y WS reales: recarga tras votar sin doble voto ni duplicados, cierre tardío del socket viejo, pausa automática al caer el host con reanudación manual y restante congelado, reconexión durante resultado, credencial caducada `401`/`4401` y otra sala operativa, y el recorrido Playwright de lobby en vivo con QR local decodificado, tres jugadores, dos observadores, baja y reconexión, mínimo de inicio, aportes vacíos y válidos sin interrumpir la ronda activa, TV sin controles y capturas móvil/TV, sin simular el backend.
- **Documentación:** `docs_test.go` comprueba que los enlaces Markdown de la documentación, incluidos los de este documento, apuntan a destinos y anclas existentes.
