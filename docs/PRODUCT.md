# Producto — Sin Rencores

## Qué es

Sin Rencores es un juego presencial de votación anónima en español para móvil y televisión. Un grupo de 3 a 20 personas comparte una sala efímera: el anfitrión la crea desde su móvil, los invitados entran escaneando un QR, abriendo una URL pública o introduciendo el PIN, y una televisión opcional puede seguir la partida como observadora introduciendo ese mismo PIN.

En cada ronda se plantea una pregunta anónima y cada jugador vota desde su propio móvil por la persona del grupo que mejor encaja con ella. El voto es único y modificable hasta el cierre, incluido el autovoto. Al cerrar la ronda se revela solo un podio de hasta tres personas con sus porcentajes y el anfitrión decide cuándo avanzar. Quien votó a un candidato ganador (o a uno de los empatados en cabeza) suma un acierto. La clasificación por aciertos se muestra únicamente al finalizar la partida. Las salas son efímeras y no requieren cuentas.

Las reglas detalladas están en [GAME_RULES.md](GAME_RULES.md) y los ejemplos compartidos en [testdata/partidas.json](../testdata/partidas.json).

## Alcance

### Incluido

- Creación de sala **solo desde móvil**. El anfitrión elige una de dos modalidades: **anfitrión jugador** (compite, vota y puede ser candidato) o **anfitrión director** (dirige sin votar ni aparecer en la clasificación).
- Invitaciones por **QR, URL pública y PIN**. Los invitados entran como jugadores con identidad temporal (nombre y avatar) dentro de la sala; no hay cuentas ni perfiles persistentes.
- **Televisión opcional observadora por PIN**: vista pública de solo lectura, sin identidad de jugador, sin voto, sin aportaciones y sin controles, pensada para leerse a distancia; muestra la pregunta completa, el plazo y el progreso agregado de votación sin desglose por persona.
- Capacidad inicial de **3 a 20 jugadores** por sala. Los observadores no ocupan plaza de jugador y el anfitrión director no cuenta como jugador; el anfitrión jugador sí cuenta.
- Preguntas procedentes de tres orígenes: **catálogo base**, **aportes del anfitrión** y **aportes de invitados**. La sala puede usar el catálogo embebido, una lista propia escrita por el anfitrión (una pregunta por línea) o una mezcla de ambas; el orden propio se conserva y el catálogo se baraja una sola vez con aleatoriedad inyectable. Todos los aportes son anónimos y el autor no se revela a ningún cliente ni a los logs, tampoco al anfitrión.
- **Cola colaborativa FIFO prioritaria**: los aportes del anfitrión y de los invitados tienen prioridad sobre el catálogo pendiente, respetando el orden de llegada dentro de cada carril, también durante la pausa. Ninguna pregunta consumida vuelve automáticamente a la cola y una aportación nunca sustituye la pregunta activa.
- **Voto único y modificable** por jugador y ronda, con autovoto permitido; el último voto válido antes del cierre es el que cuenta. Abstención significa no votar.
- Temporizador configurable entre **15, 30, 45 o 60 segundos, o ilimitado**, con 30 segundos por defecto y decidido por el servidor. Incluye pausa controlada por el anfitrión.
- Cierre automático por plazo en rondas temporizadas; cierre manual por el anfitrión en rondas ilimitadas; opción de saltar una pregunta sin repartir puntos; avance manual tras el podio y descarte de la ronda abierta al finalizar la partida.
- Podio por ronda limitado al **top 3** con pregunta, nombres, avatares y porcentajes. **Ranking solo al final**, por aciertos acumulados y visible para todos los roles.
- Salas efímeras en memoria, con expiración por inactividad (valor inicial revisable de 30 minutos). La reconexión usa una credencial privada por dispositivo, nunca el PIN ni el enlace público.
- **Privacidad**: el servidor decide plazos, permisos, votos y puntuaciones. Nunca se envían votos individuales, autores de preguntas ni secretos de reconexión ajenos a un cliente o a los logs; el anfitrión tampoco puede verlos. Durante la ronda solo se comparte el progreso agregado de participación (cuántos votantes congelados ya votaron), sin desglose por persona ni por candidato.

### Fuera de alcance

- Cuentas, registro, inicio de sesión, perfiles persistentes o cookies compartidas entre participantes.
- Historial de partidas, estadísticas persistentes, base de datos o recuperación de salas tras reiniciar el servidor.
- Revancha o repetición dentro de la misma sala: para jugar otra partida se crea una sala nueva desde un móvil.
- Premios extra, bonificaciones o recompensas distintas de la clasificación final por aciertos.
- Moderación: no hay expulsión, silencio, bloqueo ni borrado de aportes ajenos. El anfitrión solo tiene los controles de flujo del juego.
- Crear una sala o dirigir la partida desde la televisión o desde una sesión observadora.
- Cualquier lógica de juego en el cliente: la interfaz solo presenta y envía acciones; los permisos, plazos, votos y puntuaciones pertenecen al servidor.

## Dispositivos y roles

| Rol | Dispositivo | Puede hacer | No puede hacer |
| --- | --- | --- | --- |
| Anfitrión jugador | Móvil táctil | Crear la sala, elegir modalidad y temporizador, invitar, aportar preguntas, votar y cambiar su voto, pausar, saltar, cerrar ronda ilimitada, avanzar y finalizar | Ver votos individuales, autores de preguntas, preguntas pendientes o secretos ajenos |
| Anfitrión director | Móvil táctil | Crear la sala, elegir modalidad y temporizador, invitar, aportar preguntas, pausar, saltar, cerrar ronda ilimitada, avanzar y finalizar | Votar, ser candidato, aparecer en el podio o en la clasificación final; ver datos privados ajenos |
| Jugador invitado | Móvil táctil | Entrar por QR/URL/PIN, aportar preguntas anónimas, votar y cambiar su voto (incluido autovoto), ver el podio y la clasificación final | Controlar el flujo, votar por sí mismo fuera de la ronda o en pausa, ver votos o autores ajenos, acceder a la pantalla de dirección |
| Observador (TV) | Televisión o pantalla a distancia | Entrar por PIN, ver lobby, turno activo, pausa, podio y clasificación final | Crear sala, votar, aportar preguntas, controlar el flujo o tener identidad de jugador |

La interfaz está en español. El móvil táctil es el dispositivo prioritario para jugar y dirigir; la televisión es opcional y de solo observación. La tabla de fases y acciones por rol está en [GAME_RULES.md](GAME_RULES.md#fases-y-acciones-por-rol).

## Ciclo de vida de la sala

1. **Creación en móvil**: el anfitrión elige si juega o dirige y el temporizador. La sala nace con un PIN único mientras esté viva y con QR/URL pública de invitación (`/j/{pin}`); el QR y la URL no contienen secretos.
2. **Lobby**: los invitados entran por QR, URL o PIN; la TV opcional entra por PIN como observadora. Pueden llegar aportes anónimos. Se puede iniciar con 3 a 20 jugadores.
3. **Partida**: se consumen preguntas de la cola prioritaria, se vota por ronda, se puede pausar y cerrar según el temporizador o la acción manual del anfitrión. El podio de cada ronda espera el avance manual del anfitrión.
4. **Final**: el anfitrión confirma la finalización. Si había una ronda abierta o en pausa, se descarta sin puntos ni podio. Solo entonces se muestra el ganador o ganadores (posiciones compartidas en caso de empate) y la clasificación final por aciertos. La sala queda en estado terminal de solo lectura y se elimina al vencer su inactividad o al reiniciar el servidor; desde cualquier rol se puede salir al inicio cerrando la sesión local sin reutilizar la identidad en otra sala.

La sala vive únicamente en memoria y expira tras 30 minutos de inactividad (valor inicial revisable); cualquier acción válida reinicia ese contador. Tras expirar o reiniciar el servidor, el PIN y los enlaces dejan de valer. No hay historial ni revancha. El enlace o PIN público permite entrar como invitado, nunca otorga privilegios de anfitrión ni la credencial privada de reconexión de otra persona.

## Privacidad y confianza

- El servidor es la única autoridad sobre plazos, permisos, votos y puntuaciones; el dominio no depende del transporte.
- Un voto es privado: solo el dispositivo que lo emite conoce su elección y su confirmación. El anfitrión, la televisión y los demás jugadores nunca reciben votos individuales.
- Quien propone una pregunta permanece anónimo para todos los clientes, incluido el anfitrión, y para los logs.
- Las preguntas pendientes y la siguiente pregunta no se exponen en las instantáneas ni en los mensajes antes de activarse.
- No se expone la distribución completa de votos, el desglose por persona ni recuentos por candidato ni marcadores o rankings anticipados. Solo se comparte el progreso agregado de participación durante la ronda. El podio público muestra solo pregunta, nombres, avatares y porcentajes del top 3; la clasificación completa aparece solo al finalizar.
- Las credenciales de reconexión son privadas de cada sesión, nunca viajan en URL, QR, historial ni logs, y el anfitrión tampoco puede leer las ajenas.

El detalle normativo está en [GAME_RULES.md](GAME_RULES.md).

## Valores iniciales (revisables)

| Parámetro | Valor inicial | Nota |
| --- | --- | --- |
| Jugadores por sala | 3–20 | Mínimo para iniciar o abrir una nueva ronda y máximo para admitir jugadores. El anfitrión jugador cuenta; el director y los observadores no. |
| Temporizador de turno | 15, 30, 45, 60 s o ilimitado | Se elige al crear la sala. Por defecto, 30 s. El servidor decide el plazo. |
| Cierre en ronda ilimitada | Manual por el anfitrión | «Cerrar ronda» reparte puntos y muestra el podio; «Saltar pregunta» descarta sin puntos. |
| Inactividad de sala | 30 min | Cualquier acción válida reinicia el contador; al vencer se elimina la sala. |
| Puntos por acierto | 1 | Por ronda y jugador, si su último voto es para un candidato del conjunto más votado (incluidos los empates en cabeza). |
| Podio de ronda | Top 3 | Solo candidatos con al menos un voto; porcentaje entero redondeado; empates visuales por orden de entrada. |
| Ranking | Solo al finalizar | Por aciertos acumulados; los empates comparten posición y no se desempatan por popularidad. |
| Catálogo base | Al menos 12 preguntas originales en español | Se incrusta en el ejecutable desde JSON; se baraja una vez al crear la sala con aleatoriedad inyectable. |
| Pregunta aportada | Texto plano de 3–200 caracteres | Se recorta y colapsa espacios; vacías o con controles se rechazan. |

Estos son valores iniciales y revisables: se fijan aquí para las primeras entregas y pueden ajustarse más adelante actualizando esta tabla y los contratos o ejemplos afectados.

## Documentación relacionada

- [Reglas del juego](GAME_RULES.md)
- [Arquitectura](ARCHITECTURE.md)
- [Protocolo de red y mensajes](PROTOCOL.md)
- [Experiencia y diseño](UX.md)
- [Ejemplos de rondas con salidas esperadas](../testdata/partidas.json)
- [Instrucciones para agentes del repositorio](../AGENTS.md)
- [Guía de desarrollo y comprobaciones](../README.md)
