# Reglas del juego — Sin Rencores

Este documento fija el contrato de juego de Sin Rencores: roles, fases, cola de preguntas, votación, pausa, cierre, podio, finalización y privacidad. El alcance de producto y los valores iniciales están en [PRODUCT.md](PRODUCT.md); los recorridos, esquemas y accesibilidad en [UX.md](UX.md); la arquitectura interna y los mensajes de red en [ARCHITECTURE.md](ARCHITECTURE.md) y [PROTOCOL.md](PROTOCOL.md). Los ejemplos verificables están en [testdata/partidas.json](../testdata/partidas.json) y [testdata/protocol/alta.json](../testdata/protocol/alta.json) (con el resto de casos en `testdata/protocol/`).

## Roles y permisos

- **Anfitrión**: crea la sala desde su móvil. Tiene los controles de flujo del juego y puede aportar preguntas. Nunca puede leer votos individuales, autores de preguntas, preguntas pendientes ni secretos de reconexión ajenos. Existe en dos modalidades excluyentes elegidas al crear la sala:
  - **Anfitrión jugador**: además es jugador; cuenta como uno de los 3–20 jugadores, vota, puede ser candidato y aparece en el podio y en la clasificación final.
  - **Anfitrión director**: solo dirige; no vota, no es candidato, no aparece en el podio ni en la clasificación final y no cuenta para el mínimo ni el máximo de jugadores.
- **Jugador invitado**: entra por QR, URL pública o PIN mientras la sala esté activa y haya plaza. Tiene nombre y avatar temporales dentro de la sala, vota y cambia su voto, puede aportar preguntas anónimas y aparece en el podio y en la clasificación final. No puede controlar el flujo.
- **Observador (TV)**: entra por PIN como sesión de solo lectura. Puede haber varias sesiones observadoras; no tienen identidad de jugador, no ocupan plaza, no votan, no aportan preguntas y no tienen controles. Ven la misma información pública que el resto: lobby, pregunta activa, temporizador y pausa, podio y clasificación final.

Toda acción no permitida para un rol se rechaza en el servidor sin modificar el estado. El anfitrión tampoco obtiene privilegios de lectura sobre datos privados: los permisos de dirección se limitan a los controles de flujo enumerados. El rol se fija al nacer la sesión y no cambia al reanudar, reconectar o sustituir una conexión: un observador nunca se convierte en anfitrión ni en jugador.

## Fases y acciones por rol

| Fase | Anfitrión jugador | Anfitrión director | Jugador invitado | Observador (TV) |
| --- | --- | --- | --- | --- |
| Creación (solo móvil) | Crea la sala, elige modalidad jugador y temporizador; recibe PIN, URL y QR; queda como jugador | Crea la sala, elige modalidad director y temporizador; recibe PIN, URL y QR; no es jugador | No puede crear | No puede crear |
| Lobby | Permanece como jugador; ve participantes y PIN; aporta preguntas; inicia la partida con 3–20 jugadores | Ve participantes y PIN; aporta preguntas; inicia la partida con 3–20 jugadores (él no cuenta) | Entra por QR/URL/PIN si hay plaza y el nombre está libre; aporta preguntas; puede salir; espera el inicio | Entra por PIN; ve el lobby y el PIN; sin identidad de jugador, aportes ni controles |
| Turno abierto (votación) | Vota o cambia su voto (incluido autovoto); pausa; salta sin puntos; cierra la ronda si es ilimitada; aporta preguntas; puede finalizar (descarta la ronda abierta) | No vota ni es candidato; pausa; salta sin puntos; cierra la ronda si es ilimitada; aporta preguntas; puede finalizar (descarta la ronda abierta) | Vota o cambia su voto mientras no haya pausa ni cierre; aporta preguntas; sin controles de flujo | Ve pregunta, candidatos, temporizador o pausa; no vota, no aporta, no controla |
| Pausa (subestado del turno abierto) | Reloj y votación congelados; puede reanudar, saltar sin puntos o finalizar (descarta la ronda); no vota mientras dura la pausa | Reloj y votación congelados; puede reanudar, saltar sin puntos o finalizar; no vota | No puede votar ni cambiar voto mientras dura la pausa; los votos previos se conservan; puede aportar preguntas | Ve la pausa y el tiempo restante congelado; sin acciones |
| Resultado / podio | Ve el podio público del top 3; pulsa «Siguiente» manualmente para avanzar; aporta preguntas; puede finalizar; nunca avanza solo | Ve el podio público del top 3; pulsa «Siguiente» manualmente; aporta preguntas; puede finalizar; nunca avanza solo | Ve el mismo podio público; aporta preguntas; sin controles; no ve puntos acumulados ni ranking | Ve el mismo podio público; sin controles |
| Espera de pregunta (cola vacía) | Ve que no hay pregunta pendiente; puede aportar una; cuando hay alguna pulsa «Siguiente» para continuar; puede finalizar | Ve la espera; puede aportar una; cuando hay alguna pulsa «Siguiente»; puede finalizar | Ve la espera; puede aportar una pregunta; sin controles | Ve la espera; sin acciones |
| Finalizado | Ve el ganador o ganadores y la clasificación final; ya no puede votar, aportar, pausar, avanzar ni reiniciar; puede salir al inicio | Ve el ganador o ganadores y la clasificación final; ya no puede aportar ni dirigir; no figura en la clasificación; puede salir al inicio | Ve la misma clasificación final; ya no puede votar, aportar ni pasar a otra ronda; puede salir al inicio | Ve la misma clasificación final; sin acciones de juego; puede salir al inicio |
| Sala expirada | Todas las acciones se rechazan; PIN y enlaces dejan de valer | Todas las acciones se rechazan | Todas las acciones se rechazan | Todas las acciones se rechazan |

## Sala y valores iniciales

- La sala se crea **solo desde un móvil**. Al crearla, el anfitrión elige modalidad (jugador o director) y temporizador (15, 30, 45, 60 segundos o ilimitado; por defecto 30 s).
- La sala recibe un PIN único mientras esté viva y una URL pública de invitación (`/j/{pin}`) que también alimenta el QR. El QR, la URL y el PIN son públicos y no contienen credenciales ni secretos de reconexión.
- Capacidad inicial revisable: **3 a 20 jugadores**. El anfitrión jugador ocupa una plaza; el director y los observadores no. Para iniciar la partida y para abrir una nueva ronda se requieren al menos 3 jugadores; nunca se admiten más de 20. Un nombre de jugador duplicado en la sala o una entrada cuando está llena se rechaza.
- Si entre rondas salen jugadores o quedan menos de 3 activos, el anfitrión puede esperar a que vuelvan o entren nuevos jugadores, o finalizar la partida. No se abre otra ronda por debajo del mínimo.
- **Sala inactiva: 30 minutos** (valor inicial revisable). Cualquier acción válida reinicia el contador de inactividad. Al vencer, la sala se elimina y su PIN y enlaces dejan de valer. Las salas viven solo en memoria: reiniciar el servidor pierde las salas anteriores.
- No hay cuentas, historial, revancha, premios extra ni moderación. El tiempo y los plazos los decide el servidor.

Los valores iniciales completos están en [PRODUCT.md](PRODUCT.md#valores-iniciales-revisables).

## Entrada, invitaciones y alta tardía

- Los invitados entran por QR, URL pública o PIN. El enlace copiado solo permite entrar como invitado; no concede privilegios de anfitrión ni acceso a secretos de otras sesiones. La credencial privada de reconexión se guarda en el dispositivo de cada participante y nunca viaja en URL, QR, historial ni logs.
- Un jugador puede entrar mientras la sala está activa (lobby, turno abierto, pausa, resultado o espera de pregunta), haya plaza y su nombre no esté ocupado. En una sala finalizada o expirada la entrada se rechaza.
- **Alta tardía**: es un jugador que entra después de iniciada la partida.
  - Empieza con 0 aciertos y nunca recibe puntos ni porcentajes retroactivos de rondas anteriores.
  - Si entra durante un **turno abierto** (también si está en pausa), no vota en esa ronda y no forma parte de los candidatos de esa ronda: no puede recibir votos ni ser elegido, y no se cuenta en el total de votos de esa ronda. Su primer turno elegible es la siguiente ronda.
  - Si entra durante un **resultado**, **espera** o **lobby**, es elegible para la siguiente ronda cuando esta se abra.
  - Puede aportar preguntas a la cola desde que entra, sea cual sea la fase activa.
- **Baja o desconexión**:
  - Un voto ya emitido permanece válido hasta el cierre aunque el jugador se desconecte o salga; no puede retirarse, solo sustituirse por otro voto del mismo jugador mientras siga siendo elegible para votar.
  - Perder la conexión o salir no elimina los puntos ya ganados. La reconexión con la credencial privada restaura la sesión con la misma identidad, el mismo voto propio y los mismos aciertos, sin duplicar jugador, voto ni puntos; la credencial de un observador sigue siendo de observador. Un jugador que salió o quedó desconectado sigue figurando una sola vez en la clasificación final con los aciertos que consiguió.
  - Una baja sigue siendo elegible en el turno ya abierto: permanece en los candidatos y votantes congelados de esa ronda y, si se reconecta dentro del turno, puede votar o cambiar su voto. Si cuando se abre la siguiente ronda sigue ausente, queda excluida de sus candidatos y votantes; reconectar después no la incorpora retroactivamente a esa ronda, pero sí a la siguiente. Un alta nueva empieza siempre con 0 aciertos y no recibe puntos retroactivos.
  - Si cae la conexión del anfitrión durante un turno abierto, el servidor pausa automáticamente la ronda con el tiempo restante congelado; la reconexión no la reanuda sola y exige que el anfitrión envíe `reanudar` manualmente. La pausa conserva los votos y el restante. Si cae otro jugador, la ronda no se cancela automáticamente; en una ronda ilimitada el anfitrión puede saltarla para no quedarse bloqueado.
  - Una conexión nueva con la misma credencial sustituye a la anterior, que recibe el cierre `4409`; el cierre tardío del socket viejo no expulsa a la nueva ni la desconecta.
  - En el lobby la fila de un jugador desconectado se conserva, pero deja de contar como jugador activo para el mínimo de inicio hasta que vuelva a autenticar con su credencial; las listas congeladas de una ronda abierta no cambian por una baja.

## Cola de preguntas

- Orígenes de una pregunta:
  1. **Catálogo base**: preguntas predefinidas embebidas desde JSON con al menos 12 preguntas originales en español. Al crear la sala el anfitrión elige **catálogo**, **lista propia por líneas** o **mezcla**. El catálogo se baraja una sola vez con aleatoriedad inyectable; la lista propia conserva su orden; la mezcla usa primero la lista propia y después el catálogo barajado.
  2. **Aporte del anfitrión**: pregunta enviada desde el móvil del anfitrión (sea jugador o director).
  3. **Aporte de invitado**: pregunta enviada desde el móvil de un jugador invitado.
- Desde el lobby hasta antes de finalizar (lobby, turno abierto, pausa, resultado y espera de pregunta), el anfitrión y los jugadores pueden aportar sin identificación pública ni moderación. Los observadores no pueden aportar preguntas. El texto plano de un aporte se recorta y colapsa sus espacios interiores; exige entre **3 y 200 caracteres** sin caracteres de control. Un aporte vacío, formado solo por espacios o fuera de esos límites se rechaza con `pregunta_invalida` y no altera la sala. Todos los aportes son anónimos: el autor no se guarda con la pregunta, no se envía a ningún cliente ni aparece en los logs, y el anfitrión tampoco puede consultar quién propuso cada pregunta.
- **Cola colaborativa FIFO prioritaria**: hay dos carriles de pendientes.
  1. **Preferente**: aportes del anfitrión y de invitados, mezclados en orden FIFO de llegada al servidor, incluso mientras la sala está en pausa.
  2. **Base**: preguntas restantes de la lista propia o del catálogo barajado, en su orden de cola.
  El servidor elige siempre la siguiente pregunta del carril preferente si tiene alguna; solo cuando está vacío toma del carril base. Una aportación nunca sustituye la pregunta activa ni abre una ronda por sí sola.
- Ejemplo de orden: con una pregunta `A` activa y una pregunta de catálogo `B` pendiente, entran los aportes `X` y después `Y`. El orden de reproducción es `A → X → Y → B`.
- Al abrirse una pregunta se **consume** y sale de su carril. Una pregunta consumida no vuelve automáticamente a la cola tras cerrar, saltar, descartar o finalizar. Los clientes nunca reciben las preguntas pendientes ni la siguiente pregunta: solo se publica la pregunta activa; las instantáneas no incluyen autores ni preguntas próximas.
- Si al cerrar, saltar o pulsar «Siguiente» no queda ninguna pregunta pendiente, la partida entra en **Espera de pregunta**: no se repite la última ni se avanza solo. El anfitrión o los invitados pueden aportar una pregunta; cuando exista, el anfitrión pulsa «Siguiente» para continuar, o puede finalizar. Una nueva aportación tampoco abre ronda por sí sola.

## Turno abierto y votación

- Al iniciar la partida o continuar desde un resultado, el servidor consume la siguiente pregunta de la cola y abre un turno con un identificador de ronda nuevo. En ese momento fija la lista de candidatos con los jugadores presentes en la sala (incluido el anfitrión si es jugador; nunca el anfitrión director ni los observadores). Un alta tardía posterior no entra en los candidatos ni en los votantes de esa ronda.
- **Un solo voto por jugador y ronda**, incluido el **autovoto**: un jugador puede votarse a sí mismo. El voto solo puede ser por un candidato de la ronda actual; no se admiten votos a observadores, al anfitrión director, a no participantes ni a identificadores de rondas antiguas.
- El voto es **modificable** mientras el turno esté abierto y no esté en pausa: cada voto válido nuevo sustituye al anterior y solo cuenta el último. Mensajes repetidos o el mismo voto reenviado no duplican el voto ni los puntos. Un voto que llega en el instante exacto del plazo o después se rechaza.
- **Abstención**: es no emitir voto antes del cierre. No existe voto nulo ni retirada del voto emitido; quien ya votó solo puede cambiarlo por otro candidato. Quien se abstiene no suma al total de votos, no entra en el denominador de porcentajes y recibe 0 puntos en la ronda. Un alta tardía durante el turno abierto tampoco vota en esa ronda.
- Los jugadores pueden aportar preguntas mientras el turno está abierto o en pausa; las aportaciones van al carril preferente.
- El servidor fija el plazo y lo hace cumplir con su reloj. El último voto pendiente cierra la ronda de inmediato, también sin límite de tiempo. Solo cuentan los votantes de la lista fijada al abrir la ronda. Cambiar un voto no aumenta el total. Un voto válido recibido antes del cierre cuenta; si el último voto coincide con el vencimiento, el servidor resuelve el cierre de forma atómica y solo existe un cierre y un resultado por ronda. Repetir un cierre o recibir mensajes tardíos no vuelve a puntuar ni a mostrar el podio.
- **Privacidad del voto**: la elección y la confirmación de voto solo llegan al dispositivo del votante. Nunca se envían votos individuales al anfitrión, a la televisión, a otros jugadores ni a los logs. Hasta el cierre solo el votante conoce su elección. El progreso agregado de participación (cuántos votantes congelados ya votaron sobre el total, sin desglose por persona ni por candidato) sí es público y se muestra en la televisión; un cambio de voto no lo duplica.

## Pausa, cierre y avance manual

- **Pausa**: solo el anfitrión (jugador o director) puede pausar un turno abierto, también si es ilimitado. La pausa congela el tiempo restante y suspende la votación: no corren los plazos, no se cierra automáticamente la ronda y no se aceptan votos nuevos ni cambios de voto; los votos ya emitidos se conservan intactos. La pausa sobrevive a una recarga o reconexión del anfitrión y el resto de sesiones ve el estado en pausa.
- **Reanudar**: solo el anfitrión; el turno continúa con exactamente el mismo tiempo restante que tenía al pausar. Por ejemplo, si quedaban 7 segundos y la pausa dura 20, al reanudar quedan 7 segundos. Reanudar no altera votos ni puntuaciones.
- **Cierre temporizado**: si faltan votos, el servidor cierra la ronda al vencer el plazo.
- **Cierre de ronda ilimitada**: si faltan votos, el anfitrión puede pulsar «Cerrar ronda» durante el turno abierto (no en pausa) para cerrar la votación, calcular puntos y entrar en el resultado.
- **Saltar pregunta**: el anfitrión puede saltar la pregunta activa durante el turno abierto o en pausa. El salto descarta la ronda sin repartir puntos y sin mostrar podio, consume la pregunta activa y pasa a la siguiente pregunta pendiente si existe; si no hay pendiente, entra en espera de pregunta. El salto lo decide el anfitrión; ningún otro rol puede usarlo.
- **Avance manual tras el podio**: al cerrar una ronda y revelar el podio, la partida no avanza sola ni por temporizador. El anfitrión pulsa «Siguiente» cuando quiere; si hay pregunta pendiente se abre el siguiente turno y el podio anterior desaparece por completo. Si la cola está vacía, se pasa a espera de pregunta. El anfitrión también puede finalizar desde el podio.

## Resultados y podio

- El cierre de una ronda (automático o manual en ilimitada) se calcula una sola vez. Sea `N` el número de votos válidos emitidos en la ronda; las abstenciones no suman a `N`.
- **Cero votos (`N = 0`)**: no hay ganadores, no se reparten puntos y el podio queda vacío. No se divide entre cero ni se muestran nombres o porcentajes. La ronda espera igualmente el avance manual o la finalización del anfitrión.
- **Con votos (`N > 0`)**:
  - Sea `M` el máximo de votos recibidos por un candidato. El **conjunto ganador** está formado por todos los candidatos con exactamente `M` votos; un empate en cabeza incluye a todos los empatados.
  - Cada jugador cuyo último voto sea para un candidato del conjunto ganador suma exactamente **1 punto** en esa ronda. Quien se abstuvo, votó a un no ganador o no era elegible suma 0. Los puntos se ganan por **acertar el voto**, no por recibir votos: ser el más votado no da puntos por sí mismo si el propio candidato no acertó con su voto. Nadie puede sumar dos veces por ronda.
  - **Podio**: se consideran solo los candidatos con al menos un voto, ordenados por votos de mayor a menor y, en caso de empate, por orden de entrada a la sala (quien entró antes va primero). Se muestran como máximo las **3 primeras** entradas.
  - **Porcentaje**: para cada entrada del podio se publica un porcentaje entero calculado como `suelo(votos × 100 / N + 0,5)` (redondeo al alza desde 0,5, nunca bancario; por ejemplo, 2 de 12 votos dan 17 % y 1 de 3 da 33 %). Por el redondeo, los porcentajes mostrados pueden no sumar 100. Dos candidatos con los mismos votos muestran el mismo porcentaje.
  - **Empate en cabeza**: todos los empatados a `M` son ganadores y los votantes de cualquiera de ellos suman su punto. El podio los muestra ordenados por orden de entrada y limitado a 3 nombres; si hay más de tres líderes empatados, los que quedan fuera de la visualización siguen siendo ganadores a efectos de puntos para quienes les votaron.
  - **Empate al corte**: si hay empate en la posición de corte del tercer puesto, el orden de entrada a la sala decide qué nombre entra en el podio y cuál queda fuera de la visualización. El desempate visual no modifica los puntos, que solo dependen del conjunto ganador de cabeza.
- El podio público contiene únicamente la pregunta, los nombres, los avatares y los porcentajes de sus hasta tres entradas. No contiene votos individuales, autores de preguntas, puntos, distribución completa, votos totales ni participantes fuera del podio.
- Al pulsar «Siguiente», el podio anterior desaparece por completo al abrirse la siguiente pregunta.

## Ego oculto y tono interno de la pregunta

- Cada pregunta tiene un **tono interno opcional**: `pulla`, `cariño` o neutra. Las preguntas sin tono, las aportadas por los usuarios y las del catálogo actual se tratan como **neutras**. El tono no se elige en la interfaz, no se muestra en ningún rol, no se clasifica a partir del texto y no modifica el catálogo ni los aportes.
- Cada jugador tiene un **ego interno** en el rango ajustable `0–100` que empieza al máximo (`100`) al entrar en la sala. Su valor numérico es estado privado del dominio Go: no se incluye en instantáneas, mensajes, eventos ni logs, y ninguna magnitud o indicador de ego se muestra en móvil o televisión.
- El ego se resuelve **una sola vez por ronda**, al cerrarla por último voto válido, por vencimiento del plazo o por cierre manual en ronda ilimitada. Los cierres repetidos o tardíos no lo vuelven a aplicar. Saltar la pregunta o finalizar durante una ronda abierta **cancela** la ronda sin tocar el ego; la pausa no resuelve nada hasta el cierre.
- La resolución usa solo los **votos válidos** (`N`); las abstenciones no suman ni entran en el denominador. Sea `M` el máximo de votos recibidos, los **líderes** son todos los candidatos con `M` votos, también los empatados que no caben en el podio visible de tres. El apoyo que se evalúa para cada líder es `M / N` (en un empate no se suman los votos de los distintos líderes).
- Efectos propuestos y ajustables según el apoyo:
  - apoyo inferior al 50 %: `10`;
  - apoyo desde el 50 % y antes del 75 %: `15`;
  - apoyo desde el 75 % sin unanimidad: `20`;
  - unanimidad con dos votos válidos o más: `30`;
  - un único voto válido cuenta siempre como efecto mínimo (`10`), aunque sea el único y represente el 100 %;
  - sin votos válidos (`N = 0`) no hay líderes ni efecto.
- **Pulla** resta el efecto del ego de cada líder; **cariño** lo suma; **neutral** no altera el ego. El ego se acota siempre a `0–100`: una pulla en `10` deja `0` y siguientes pullas no bajan de `0`; un cariño en `0` recupera desde cero y un cariño en `95` con efecto `20` se queda en `100` sin superarlo.
- El ego **no elimina a nadie** ni afecta a la elegibilidad, los candidatos, los votantes, el podio, los aciertos, la clasificación final ni la finalización: los puntos y el orden de la clasificación se mantienen exactamente igual. Un jugador con ego `0` sigue jugando, votando y apareciendo en la clasificación.
- **Aspecto público del personaje:** el servidor traduce el ego oculto a una única etiqueta visual cerrada que sí se proyecta: `feliz` (ego `90–100`), `tirita` (`70–89`), `ojo_morado` (`50–69`), `vendas` (`30–49`) o `alma` (`0–29`). Se actualiza solo al resolver una ronda y aparece en `lobby.jugadores`, `ronda.candidatos`, `tu.jugador`, `resultado.podio` y `clasificacion`. El ego numérico, el daño, los deltas y los umbrales son estado interno y nunca viajan a ningún rol.
- **Reacción al revelar el podio:** al cerrar una ronda con votos válidos, una pregunta con tono `pulla` produce la reacción `palazo` y una con tono `cariño` produce `curacion`; las preguntas neutras y las rondas sin votos válidos producen `ninguna`. La reacción se publica solo en `resultado` (nunca antes del podio): cada entrada visible del podio lleva la reacción que le corresponde al líder afectado o `ninguna` si no es líder, conservando el límite de tres entradas y los porcentajes. Los líderes empatados fuera del top 3 reciben igualmente el efecto interno, pero no se añaden al podio.
- **Identificador de ronda y reconexión:** `resultado.ronda_id` conserva el identificador de la ronda cerrada para deduplicar la reacción en el cliente. Repetir el cierre, recibir mensajes tardíos o reconectar no vuelve a aplicar el efecto ni cambia el resultado: la reconexión devuelve el mismo `ronda_id`, el aspecto ya resuelto y la misma reacción, de modo que el dispositivo puede recuperar el aspecto sin repetir el impacto. El cliente no puede enviar etiquetas de aspecto, reacción o tono; el servidor las decide y rechaza campos desconocidos con `formato_invalido`.
- Los ejemplos con tono distintos de neutro viven únicamente en las pruebas locales del dominio ([ego_test.go](../internal/dominio/ego_test.go) y [visual_test.go](../internal/dominio/visual_test.go)); el catálogo embebido no incluye tonos.

## Clasificación final

- La clasificación se calcula y se muestra **solo al finalizar la partida**; nunca antes, ni en instantáneas, ni en mensajes de WebSocket, ni en el DOM. Durante la partida no hay marcador acumulado visible ni ranking provisional; solo existe el podio público de la ronda cerrada.
- **Finalizar**: el anfitrión pulsa finalizar y confirma en un diálogo de confirmación. Cancelar el diálogo no cambia nada. Confirmar deja la partida en estado terminal:
  - Si hay una ronda abierta o en pausa, se **descarta**: no reparte puntos, no muestra podio y sus votos se ignoran; la pregunta activa se consume y la cola pendiente se descarta.
  - Si se finaliza durante un resultado ya revelado, los puntos de esa ronda ya cerrada se conservan.
  - Los puntos de todas las rondas cerradas se mantienen.
  - Tras finalizar no se admiten votos, aportes, pausas, avances, saltos ni nuevas entradas; la partida no se puede reanudar ni se ofrece revancha en la misma sala.
- La clasificación final incluye exactamente una vez a todos los jugadores que entraron como jugadores (incluido el anfitrión jugador si lo hay, las altas tardías y quienes se desconectaron o salieron), con sus aciertos acumulados de rondas cerradas. Quedan excluidos el anfitrión director y los observadores. Un jugador con 0 aciertos también figura.
- Orden de la clasificación: aciertos de mayor a menor. Los empates comparten la misma posición y se muestran en orden de entrada a la sala. No hay desempate por porcentaje, popularidad ni premios adicionales. Todos los roles (móviles, anfitrión y observadores) ven la misma clasificación final.
- Las entradas con posición 1 son el ganador o ganadores: si varias comparten la misma posición, todas se muestran como ganadoras. La interfaz usa la posición y los aciertos que decide el servidor; no recalcula el desempate, no muestra porcentajes de acierto ni historial de votos.
- La pantalla final permanece visible en solo lectura hasta que la sala expira por inactividad. En cualquier rol, «Salir al inicio» cierra la sesión local del dispositivo (borra su credencial) y vuelve al inicio sin reutilizar la identidad para otra sala; no modifica ni reabre la sala finalizada.

## Privacidad y anonimato

- El servidor decide plazos, permisos, votos y puntuaciones; la lógica de dominio está separada del transporte. Los clientes solo reciben información pública o propia de su sesión.
- Nunca se envían a ningún cliente ni se escriben en logs:
  - votos individuales (el votante solo recibe la confirmación de su propio voto en su dispositivo);
  - autores de preguntas;
  - secretos de reconexión ajenos;
  - preguntas pendientes o la siguiente pregunta;
  - la distribución completa de votos, los recuentos por candidato, el desglose por persona y tampoco marcadores o rankings antes del final.
- El anfitrión tampoco puede ver votos individuales, autores ni secretos ajenos. Los observadores no tienen identidad de jugador ni acciones. Lo único agregado que se comparte durante la ronda es `progreso` (`emitidos` de `total` votantes congelados), sin atribución a personas ni a candidatos.
- Los enlaces públicos, QR y PIN solo identifican la sala. Copiar un enlace no concede privilegios de anfitrión; la credencial privada de reconexión nunca viaja en URL, QR, historial ni logs.
- Las pantallas están en español; el móvil táctil es la superficie prioritaria para jugar y dirigir y la televisión la superficie opcional de observación a distancia.

## Ejemplos y salidas esperadas

Los ejemplos compartidos viven en [testdata/partidas.json](../testdata/partidas.json) y son legibles desde Go y TypeScript:

- Campos de cada partida: `id`, `descripcion`, `pregunta`, `jugadores` (orden de entrada), `votos` (solo los votos emitidos; un jugador ausente se abstiene) y `esperado`.
- `esperado` contiene `total_votos` (votos válidos), `abstenciones` (en orden de entrada), `podio` (entradas con `nombre`, `votos` y `porcentaje`) y `puntos` (alineados con `jugadores`: 1 si acertó el conjunto ganador, 0 en otro caso).
- El campo `votos` del podio es dato de prueba para verificar porcentajes y desempates; el podio público del juego solo muestra pregunta, nombres, avatares y porcentajes.

| Caso (`id`) | Situación | Salida esperada |
| --- | --- | --- |
| `ejemplo_base` | Orden Héctor, María, Pablo, Laura, Carlos; votos María, María, Héctor, María, Pablo | Podio María 60 %, Héctor 20 %, Pablo 20 %; puntos 1/1/0/1/0 |
| `empate_primero` | María y Pablo empatan a 2 votos sobre 5 | Ambos son ganadores; podio María 40 %, Pablo 40 %, Héctor 20 %; puntos 1/1/1/1/0 |
| `empate_al_corte` | Doce votos repartidos 4/3/2/2/1; Carla y Diego empatan a 2 en el corte | Podio Ana 33 %, Bruno 25 %, Carla 17 % (Diego fuera por orden de entrada); puntos 1/1/1/1/0/0/0/0/0/0/0/0 |
| `abstencion` | Laura y Carlos no votan; 3 votos válidos | Podio María 67 %, Pablo 33 %; abstenciones Laura y Carlos; puntos 1/0/1/0/0 |
| `cero_votos` | Nadie vota antes del cierre | Sin ganador ni puntos; podio vacío; todas las personas se abstienen; puntos 0/0/0/0/0 |
| `unanimidad` | Los cuatro jugadores votan a Carla | Podio Carla 100 %; puntos 1/1/1/1 |
| `un_voto_por_candidato` | Cada uno de los cinco recibe un voto (20 % cada uno) | Podio Héctor, María y Pablo al 20 % por orden de entrada; los cinco votantes aciertan un líder empatado y suman 1 |

La validación de este JSON, de los ejemplos de protocolo y de los enlaces de la documentación se ejecuta en `make verify` mediante [testdata_test.go](../testdata_test.go), [protocol_test.go](../protocol_test.go), [docs_test.go](../docs_test.go), [partidas.test.ts](../web/src/partidas.test.ts) y [protocol.test.ts](../web/src/protocol.test.ts). El recorrido integrado del motor sin red, con reloj falso, se ejecuta en `make scenario` mediante [integracion_test.go](../internal/dominio/integracion_test.go); el recorrido Playwright multijugador (`web/e2e/multijugador.spec.ts`) reproduce `ejemplo_base` y `empate_primero` con cinco jugadores, la TV conjunta, la cola `A → X → Y → B`, el cambio de voto, la pausa, el cierre y la finalización durante otra ronda contra el binario real. El contrato de mensajes no añade lógica de aplicación: solo documentación, ejemplos y comprobaciones de validez.
