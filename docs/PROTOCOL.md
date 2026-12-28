# Protocolo — Sin Rencores

Este documento fija el contrato de red y de mensajes de Sin Rencores: endpoints de creación, alta, reanudación y WebSocket; credenciales; comandos; snapshots; revisiones; tiempo, plazo y pausa; proyecciones por rol en cada fase; rechazos y reconexión. La arquitectura que lo sostiene está en [ARCHITECTURE.md](ARCHITECTURE.md), las reglas funcionales en [GAME_RULES.md](GAME_RULES.md), los recorridos y esquemas de interfaz en [UX.md](UX.md) y el alcance en [PRODUCT.md](PRODUCT.md).

El contrato y sus ejemplos compartidos están definidos. La capa de salas en memoria implementa el registro, el ciclo de vida, los plazos y las suscripciones en `internal/salas`; las proyecciones por rol viven en `internal/dominio/proyeccion.go` e incluyen el progreso agregado de participación (`progreso`) de la ronda activa sin desglose por persona, el aspecto visual cerrado (`aspecto`) derivado del ego oculto y la reacción de la ronda (`resultado.ronda_id` y `reaccion`) solo al revelar el podio; y el transporte de creación, alta, observador, reanudación y canal WebSocket `/api/salas/{pin}/ws` está implementado en `internal/transporte`, junto con la ruta pública SPA `/j/{pin}`. El cálculo de puntuaciones, podio y clasificación final vive en el dominio. Los ejemplos de `testdata/protocol/` son la fuente ejecutable del contrato y se validan desde Go y TypeScript en `make verify`.

## Alcance y versionado

- La versión del contrato es `1`. Cada fichero de ejemplo de `testdata/protocol/` declara `"version": 1` y su `"caso"`.
- Todos los cuerpos son JSON UTF-8. La decodificación del servidor y de los ejemplos es estricta: un campo desconocido, un tipo incorrecto o un campo obligatorio ausente se rechazan con `formato_invalido` y no modifican el estado.
- Los identificadores de campos, roles, fases, códigos de error y valores de enum son estables para la versión 1; cualquier cambio incompatible requiere otra versión del protocolo y actualizar los ejemplos y tests.
- La interfaz está en español; los mensajes de error que ve la persona usuaria están en español. Los códigos de error son la parte estable para la lógica del cliente.
- El servidor es la única autoridad. El cliente no calcula plazos, permisos, votos, porcentajes ni puntuaciones: presenta snapshots y envía comandos.

## Roles y sesiones

Existen exactamente cuatro roles de sesión:

| Rol | Cómo se obtiene | Identidad de jugador | Puede aportar preguntas | Puede votar | Controles de flujo |
| --- | --- | --- | --- | --- | --- |
| `anfitrion_jugador` | Al crear la sala con modalidad `anfitrion_jugador` | Sí, propia | Sí | Sí, cuando es elegible | Sí |
| `anfitrion_director` | Al crear la sala con modalidad `anfitrion_director` | No | Sí | No | Sí |
| `jugador` | Alta por PIN o enlace público con nombre y avatar | Sí, propia | Sí | Sí, cuando es elegible | No |
| `observador` | Alta por PIN como TV o pantalla de solo lectura | No | No | No | No |

- El **anfitrión jugador** ocupa una plaza de jugador y figura en el lobby, los candidatos de cada ronda, el podio y la clasificación final. El **anfitrión director** cuenta para los controles pero no ocupa plaza, no es candidato, no vota, no aporta identidad al podio ni a la clasificación final.
- El **observador** no tiene nombre ni avatar de jugador, no ocupa plaza, no puede aportar, votar ni controlar el flujo y puede haber varias sesiones observadoras a la vez. Ve la misma información pública que el resto.
- El **jugador invitado** puede aportar preguntas mientras la sala esté activa y no haya finalizado, votar o cambiar su voto cuando proceda y ver la misma información pública y su propia vista privada.
- Toda sesión tiene un rol fijado al nacer. El rol de anfitrión no se puede transferir ni obtener copiando el PIN o el enlace, y reanudar o reconectar nunca convierte un observador en anfitrión ni en jugador.

## Red y endpoints

La URL pública de invitación es `/j/{pin}` y el QR codifica esa misma URL pública; ninguno contiene credenciales. Los endpoints de API viven bajo `/api/` y no se sirven con la SPA. Todas las respuestas llevan `Content-Type: application/json; charset=utf-8` y `Cache-Control: no-store` cuando contienen una credencial o un snapshot.

### Creación de sala

`POST /api/salas` — solo desde un móvil. Crea la sala en fase `lobby`, genera un PIN único mientras viva, la URL pública y la credencial del anfitrión.

```json
{
  "modalidad": "anfitrion_jugador",
  "temporizador_s": 30,
  "perfil": {
    "nombre": "Héctor",
    "avatar": "zorro"
  }
}
```

- `modalidad`: obligatorio, `anfitrion_jugador` o `anfitrion_director`.
- `temporizador_s`: opcional; `15`, `30`, `45`, `60` o `null` para ilimitado. Si se omite, el valor por defecto es `30`. Cualquier otro valor se rechaza con `entrada_invalida`.
- `perfil`: obligatorio si la modalidad es `anfitrion_jugador`; debe omitirse o ser `null` si es `anfitrion_director`. Contiene `nombre` y `avatar` con las reglas de alta de jugador.
- `preguntas`: opcional; objeto `{"fuente": "catalogo"|"propias"|"mezcla", "propias": "..."}`. Si se omite, la fuente es `catalogo`. `propias` es obligatorio para `propias` y `mezcla` y debe omitirse para `catalogo`; es texto plano con una pregunta por línea. Cada línea no vacía se normaliza recortando extremos y colapsando espacios, y exige 3–200 caracteres sin caracteres de control; las líneas en blanco se ignoran y hace falta al menos una pregunta propia válida. Si la configuración de preguntas es inválida se rechaza con `entrada_invalida`. `catalogo` usa el catálogo embebido de al menos 12 preguntas originales barajado una sola vez con aleatoriedad inyectable del servidor; `propias` conserva el orden indicado; `mezcla` usa primero la lista propia en orden y después el catálogo barajado.
- El anfitrión jugador es el primer jugador de la sala (posición 1 de entrada) y cuenta para el mínimo y el máximo; el director no.

Respuesta `201`:

```json
{
  "credencial": "sr_...",
  "snapshot": {
    "tipo": "snapshot",
    "revision": 1
  }
}
```

El snapshot es el completo de la fase `lobby` para el rol del anfitrión; aquí se abrevia. La credencial solo se entrega en esta respuesta, va en el cuerpo y no aparece en la URL, el QR, el PIN ni los logs. Errores posibles: `entrada_invalida`, `formato_invalido`.

### Alta de jugador

`POST /api/salas/{pin}/jugadores` — alta de invitado por QR, URL pública o PIN.

```json
{
  "nombre": "Carlos",
  "avatar": "gato"
}
```

- `nombre`: se normaliza recortando espacios exteriores y colapsando espacios interiores a uno; longitud entre 1 y 24 caracteres, sin caracteres de control. La comparación de duplicados es insensible a mayúsculas tras esa normalización; un nombre duplicado se rechaza con `nombre_duplicado`.
- `avatar`: identificador de avatar `[a-z0-9_-]{1,32}` de la colección de la interfaz; si es inválido, `entrada_invalida`.
- Se admite en `lobby`, `turno_abierto`, `pausa`, `resultado` y `espera_pregunta` mientras queden plazas (máximo 20 jugadores incluido el anfitrión jugador). En `finalizado` se rechaza con `partida_finalizada`; con 20 plazas ocupadas, `sala_llena`.
- Si el alta ocurre durante `turno_abierto` o `pausa`, es un **alta tardía**: el snapshot muestra la ronda activa, pero la persona no está en `ronda.candidatos`, `tu.puede_votar` es `false`, no vota en esa ronda y no recibe puntos retroactivos. Su primera ronda elegible es la siguiente; sí figura en la clasificación final con sus aciertos.
- La respuesta es `201` con `{"credencial":"sr_...","snapshot":{...}}`; la credencial es nueva, privada de ese dispositivo y diferente de las demás y del PIN. Errores posibles: `entrada_invalida`, `formato_invalido`, `sala_no_encontrada`, `sala_llena`, `nombre_duplicado`, `partida_finalizada`.

### Alta de observador

`POST /api/salas/{pin}/observadores` — sesión de TV o pantalla de solo lectura por PIN. El cuerpo es un objeto vacío `{}`.

- No requiere nombre ni avatar, no crea identidad de jugador, no ocupa plaza y no cuenta para el mínimo. Puede haber varias sesiones observadoras simultáneas.
- Se admite mientras la sala esté activa; en `finalizado` se rechaza con `partida_finalizada`. En sala inexistente o expirada, `sala_no_encontrada`.
- Respuesta `201` con `{"credencial":"sr_...","snapshot":{...}}`, donde el snapshot tiene `tu.rol = "observador"` y ninguna capacidad de acción. Errores posibles: `formato_invalido`, `sala_no_encontrada`, `partida_finalizada`.

### Reanudación de sesión

`POST /api/salas/{pin}/reanudar` — restaura la sesión existente de un dispositivo sin crear otra identidad ni otro voto.

- Cabecera obligatoria: `Authorization: Bearer <credencial>`. No se acepta la credencial en la URL ni en el cuerpo; esta petición no lleva cuerpo.
- La credencial debe pertenecer a esa sala y a una sesión existente (también en `finalizado`, donde la sala es de solo lectura). Credencial ausente, mal formada, desconocida o de otra sala: `401` con `credencial_invalida`. Sala inexistente o expirada: `404` con `sala_no_encontrada`.
- Respuesta `200` con `{"snapshot":{...}}`; no se emite una credencial nueva. El snapshot corresponde al rol de la sesión y a la fase actual: conserva identidad, aciertos, la pausa y el tiempo restante congelado, el voto propio si la ronda sigue activa, el resultado o la clasificación final. Si la sesión estaba desconectada, reanudar la marca conectada de nuevo con una transición de revisión nueva; si ya estaba conectada no altera la revisión.
- Una reanudación válida reinicia el contador de inactividad de la sala. La operación no adelanta ni reinicia el plazo de la ronda. Si el anfitrión cayó durante un turno abierto, la sala sigue en `pausa` tras reanudar y exige el comando manual `reanudar` para continuar.

### WebSocket

`GET /api/salas/{pin}/ws` — canal de tiempo real de una sesión ya existente.

- Solo se acepta el upgrade desde el mismo origen que sirve la aplicación; un `Origin` ajeno se rechaza antes de abrir con `403` sin cuerpo JSON. Detrás de un túnel o proxy que termina TLS y reenvía HTTP al servidor, el proxy debe conservar `Host` con el nombre público y enviar `X-Forwarded-Proto: https`; el servidor usa esa cabecera para aceptar el esquema `https` del `Origin` cuando no hay TLS directo, pero sigue exigiendo que el host coincida. La comprobación de origen no sustituye la autenticación por credencial.
- La URL no lleva credenciales, query de sesión ni PIN secreto (el PIN ya es público). Tras el upgrade, el cliente debe enviar como **primer frame**:

```json
{
  "tipo": "autenticar",
  "credencial": "sr_..."
}
```

- El servidor responde con un `snapshot` de la sesión o con un `error` y cierra con `4401` si la credencial no vale para esa sala (`4404` si la sala no existe o expiró). Si no llega autenticación en 5 segundos, cierra con `4408`. Antes de autenticar no se envía ningún snapshot ni se aceptan comandos.
- Si la misma credencial abre otra conexión autenticada, la conexión anterior se cierra con `4409` (`conexion_reemplazada`); solo la más reciente recibe snapshots y puede actuar, de modo que un socket viejo no puede duplicar votos ni controles. El cierre tardío de la conexión sustituida no desconecta ni expulsa a la nueva.
- Si se cierra la conexión vigente de una sesión sin que la sustituya otra, la sesión queda desconectada conservando identidad, voto y aciertos. Si quien cae es el anfitrión durante `turno_abierto`, la ronda pasa automáticamente a `pausa` en la misma transición con el `plazo.restante_ms` congelado y no se reanuda sola al reconectar: el anfitrión debe enviar `reanudar`. Una baja sigue elegible en la ronda ya abierta y queda excluida de la siguiente si sigue ausente cuando se abre.
- Tras autenticar, el cliente envía frames de tipo `comando` (ver [Comandos](#comandos)) y el servidor envía `snapshot`, `confirmacion` y `error`. Un frame de más de 16 KiB se rechaza cerrando con `1009`; JSON mal formado o con campos desconocidos devuelve `formato_invalido` sin cambiar el estado. Un comando repetido con el mismo `id` es idempotente; ver la sección de comandos.
- El servidor proyecta un snapshot por conexión. Los cambios de estado se notifican en orden de `revision` creciente; el cliente debe descartar cualquier snapshot con `revision` menor que la última aplicada. Una conexión lenta se cierra por saturación y se recupera al reconectar con la misma credencial.

### Errores HTTP

Los errores HTTP tienen este cuerpo uniforme:

```json
{
  "error": {
    "codigo": "sala_llena",
    "mensaje": "La sala ya está completa.",
    "reintentable": false
  }
}
```

|código HTTP|Estado|Uso|
| --- | --- | --- |
| `400` | `formato_invalido`, `entrada_invalida` | JSON o campos inválidos, modalidad/temporizador/nombre/avatar fuera de rango |
| `401` | `credencial_invalida` | Credencial ausente, inválida o de otra sala en `reanudar` |
| `404` | `sala_no_encontrada` | PIN inexistente o sala expirada |
| `413` | `cuerpo_demasiado_grande` | Cuerpo HTTP por encima del límite (16 KiB) |
| `409` | `sala_llena`, `nombre_duplicado`, `partida_finalizada` | Conflicto con el estado de la sala |
| `429` | `demasiadas_peticiones` | Límite de frecuencia por cliente superado; incluye `Retry-After` en segundos |
| `500` | `error_interno` | Fallo interno inesperado; nunca incluye detalles privados |
| `503` | `servicio_ocupado` | Cola interna de la sala saturada o registro cerrado; reintentable |

El detalle de cada código, incluidos los errores de WebSocket, está en la [tabla de rechazos](#tabla-de-rechazos).

### Validación, límites y logs del transporte HTTP

- **Validación estricta:** todo cuerpo HTTP es un único objeto JSON UTF-8 sin campos desconocidos ni contenido extra. La ausencia de un campo obligatorio (incluidos `modalidad`, `nombre`, `avatar` y `perfil` en modalidad `anfitrion_jugador`) o un tipo incorrecto se rechaza con `400 formato_invalido`. Un valor presente pero inválido o incoherente (modalidad desconocida, `temporizador_s` fuera de `{15,30,45,60,null}`, `perfil` nulo en jugador o no nulo en director, nombre o avatar inválidos, `preguntas` incoherentes o texto propio vacío) se rechaza con `400 entrada_invalida`. Las peticiones rechazadas no modifican la sala ni crean una.
- **Tamaño:** el cuerpo HTTP admite como máximo 16 KiB (16384 bytes, inclusive); por encima se rechaza con `413 cuerpo_demasiado_grande` antes de parsearlo o aplicarlo. `POST /api/salas/{pin}/reanudar` no lleva cuerpo: con una credencial válida, un cuerpo no vacío se rechaza con `400 formato_invalido`.
- **Frecuencia:** los endpoints `POST /api/salas` y `POST /api/salas/{pin}/...` aplican una cubeta de fichas por IP de conexión (`RemoteAddr`): ráfaga de 120 peticiones y recarga de 10 peticiones por segundo. Al agotarla se responde `429 demasiadas_peticiones`, `reintentable: true`, con `Retry-After` en segundos; las peticiones rechazadas no alteran ninguna sala. No se confía en cabeceras de reenvío del cliente para identificar la IP.
- **Ruta pública SPA:** `GET /j/{pin}` sirve la misma SPA que `/` (enlace público de invitación) sin consultar credenciales ni devolver secretos. Las rutas `/api/...` nunca caen en la SPA; un método distinto de `POST` en las rutas API conocidas responde `404` sin HTML.
- **Logs redactados:** el transporte registra solo metadatos: operación (`crear_sala`, `alta_jugador`, `alta_observador`, `reanudar`), estado HTTP, código de rechazo, revisión y fase. Nunca escribe en logs el PIN completo, la ruta concreta con PIN, cabeceras, cuerpos, credenciales, votos, identidades ni textos de preguntas. Las credenciales se almacenan solo como huella SHA-256 asociada a sala, sesión y rol, con al menos 32 bytes aleatorios de `crypto/rand` en base64url tras el prefijo `sr_`.

## Credencial individual separada del PIN

- El **PIN** (seis caracteres `[A-Z0-9]{6}`, por ejemplo `K7M2QX`) identifica la sala y es público: se muestra en el lobby, en el QR y en la URL `/j/{pin}`. Sirve para entrar como jugador invitado (si hay plaza y el nombre está libre) o como observador, nunca para reanudar una sesión ajena ni para dirigir.
- La **credencial** es un secreto individual por dispositivo y sesión: cadena opaca con prefijo `sr_` seguido de al menos 32 bytes aleatorios codificados en base64url (`[A-Za-z0-9_-]`). El servidor genera una nueva en cada creación, alta de jugador u alta de observador; la almacena solo como hash junto al rol, la sala y el jugador asociado; y la entrega una única vez en el cuerpo de esa respuesta.
- El dispositivo la guarda en almacenamiento privado de la aplicación (por ejemplo, `sessionStorage` o almacenamiento local de su origen), asociada al PIN, y la envía en `Authorization: Bearer` para `reanudar` o en el primer frame `autenticar` del WebSocket. **Nunca** viaja en URL, QR, query string, historial del navegador, logs del servidor ni mensajes dirigidos a otros clientes. El anfitrión tampoco puede leer las credenciales ajenas.
- La credencial de anfitrión se obtiene solo al crear la sala y es la que autoriza los controles de flujo de esa sesión. Copiar el enlace público o el PIN no concede credencial de anfitrión. El servidor no acepta el PIN como sustituto de una credencial para reanudar o para controlar.
- El voto individual y la confirmación de voto pertenecen a la sesión que votó. El campo `tu.voto` solo aparece en el snapshot de esa sesión; el resto de sesiones, incluida la del anfitrión, reciben el mismo snapshot público sin `tu.voto` ni recuentos por persona o candidato (solo el `progreso` agregado de participación).

## Mensajes

### Sobre común

Todos los frames WebSocket y los cuerpos HTTP usan un objeto JSON con un campo `tipo` cuando son mensajes de sesión. Los únicos valores de `tipo` son:

- Cliente → servidor: `autenticar` (primer frame) y `comando`.
- Servidor → cliente: `snapshot`, `confirmacion` y `error`.

El servidor no envía una lista de preguntas pendientes, ni votos de otros, ni secretos, ni eventos internos con datos privados.

### Comandos

Un comando se envía por WebSocket ya autenticado con esta forma:

```json
{
  "tipo": "comando",
  "id": "cmd-4",
  "nombre": "votar",
  "ronda_id": "r-1",
  "version": 6,
  "datos": {
    "candidato_id": "j-maria"
  }
}
```

- `id`: identificador opaco generado por el cliente, de 1 a 64 caracteres `[A-Za-z0-9_-]`, único por comando. El servidor recuerda una ventana acotada de IDs por sesión: si repite exactamente el mismo `id` con el mismo contenido, devuelve la misma confirmación o el mismo error sin volver a aplicar el comando ni duplicar votos o puntos; si reutiliza el `id` con otro contenido, responde `id_reutilizado`.
- `nombre`: uno de los comandos de la tabla siguiente.
- `ronda_id`: cadena con el `ronda.id` activo para los comandos con alcance de ronda (`votar`, `cambiar_voto`, `pausar`, `reanudar`, `saltar_pregunta`, `cerrar_ronda`). Debe ser `null` para los comandos sin alcance de ronda (`iniciar_partida`, `aportar_pregunta`, `siguiente`, `finalizar`). Si no coincide con la ronda activa, se rechaza con `ronda_invalida`.
- `version`: entero no negativo con la última `revision` de snapshot aplicada por el cliente. El servidor rechaza con `version_invalida` si es negativo o mayor que la revisión actual; si es menor, **no** rechaza el comando: lo valida contra el estado autoritativo actual y el snapshot resultante lleva la revisión vigente. El cliente usa `version` para diagnosticar desfases y descartar respuestas viejas; nunca es la autoridad del estado.
- `datos`: objeto con los campos del comando; el servidor rechaza campos desconocidos.
- Orden de validación: forma/JSON → autenticación → idempotencia → versión → permiso de rol → fase/pausa/finalizado → ronda → datos y reglas de dominio. El primer fallo devuelve un `error` con `id` del comando y `revision` actual (o `null` si no hay sala autenticada) sin modificar el estado.

Comandos disponibles:

| Comando | `ronda_id` | Roles | Fases | `datos` | Efecto y reglas |
| --- | --- | --- | --- | --- | --- |
| `iniciar_partida` | `null` | anfitrión jugador o director | `lobby` | `{}` | Exige 3–20 jugadores; consume la siguiente pregunta y abre la ronda 1 con los jugadores actuales como candidatos y el temporizador configurado. |
| `aportar_pregunta` | `null` | anfitrión jugador/director o jugador | lobby, turno abierto, pausa, resultado o espera | `{"texto":"..."}` | Normaliza el texto plano (recorta extremos y colapsa espacios interiores) y exige 3–200 caracteres sin caracteres de control; si está vacío o no cumple, `pregunta_invalida`. Se guarda sin autor y entra en el carril preferente FIFO, también durante la pausa. Nunca sustituye la pregunta activa y no abre ronda por sí solo; si la sala está en `espera_pregunta`, puede habilitar `controles.siguiente`. |
| `votar` | ronda activa | jugador o anfitrión jugador | `turno_abierto` | `{"candidato_id":"j-..."}` | Primer voto de la ronda. El votante debe ser elegible en esa ronda (un alta tardía no lo es) y el candidato debe estar en `ronda.candidatos` (autovoto permitido). Si ya votó en la ronda: `ya_voto`. Guarda el voto; solo la sesión votante recibe `tu.voto`. |
| `cambiar_voto` | ronda activa | jugador o anfitrión jugador | `turno_abierto` | `{"candidato_id":"j-..."}` | Sustituye el voto anterior en la ronda; sin voto previo: `no_ha_votado`. Si el candidato es el mismo que el voto actual, se acepta como no-op (confirmación con la revisión actual, sin incrementar revisión ni crear otro voto). |
| `pausar` | ronda activa | anfitrión jugador o director | `turno_abierto` | `{}` | Congela el tiempo restante (`restante_ms`), invalida el vencimiento y pasa a `pausa`; funciona también en ronda ilimitada. No se admite ya en pausa (`fase_invalida`). |
| `reanudar` | ronda activa | anfitrión jugador o director | `pausa` | `{}` | Vuelve a `turno_abierto` con el mismo tiempo restante; si es temporizada fija un vencimiento nuevo a partir de `ahora + restante_ms`. En ilimitada sigue sin plazo. |
| `saltar_pregunta` | ronda activa | anfitrión jugador o director | `turno_abierto` o `pausa` | `{}` | Consume la pregunta activa y descarta la ronda sin puntos ni podio. Si hay pregunta pendiente y al menos 3 jugadores activos, abre ya la siguiente ronda; si no, pasa a `espera_pregunta` sin abrir ronda por debajo del mínimo. |
| `cerrar_ronda` | ronda activa | anfitrión jugador o director | `turno_abierto` | `{}` | Cierre manual solo en ronda ilimitada (`temporizador_s: null`); en temporizada se rechaza con `fase_invalida`. Calcula una sola vez puntos y podio y pasa a `resultado`. En pausa: `turno_en_pausa`. |
| `siguiente` | `null` | anfitrión jugador o director | `resultado` o `espera_pregunta` | `{}` | Si hay pregunta pendiente y al menos 3 jugadores activos, consume una y abre la siguiente ronda (el podio anterior desaparece); si no hay pendiente desde `resultado`, pasa a `espera_pregunta`; desde `espera_pregunta` sin pendiente devuelve `sin_pregunta_pendiente`. Con menos de 3 activos: `minimo_jugadores`. Nunca avanza solo. |
| `finalizar` | `null` | anfitrión jugador o director | `turno_abierto`, `pausa`, `resultado` o `espera_pregunta` | `{}` | Confirma la finalización en el servidor (la interfaz ya pidió confirmación). En ronda abierta o en pausa la descarta sin puntos ni podio y consume la pregunta activa; descarta la cola pendiente; desde `resultado` conserva los puntos ya cerrados. Pasa a `finalizado` terminal y calcula la clasificación final. En `lobby` es `fase_invalida`; en `finalizado`, `partida_finalizada`. |

Confirmaciones y errores de un comando:

- Un comando aceptado devuelve primero una `confirmacion` a la sesión que lo envió y después el `snapshot` actualizado (salvo el no-op de `cambiar_voto`, que no crea revisión ni snapshot nuevo). El resto de sesiones recibe su `snapshot` proyectado en la revisión nueva.
- Un comando rechazado devuelve un `error` con el `id` del comando; no se envía confirmación ni se incrementa la revisión. Un `votar` o `cambiar_voto` que llega cuando el plazo ya venció se rechaza con `plazo_cumplido`; si la ronda seguía abierta en el estado, el servidor la cierra atómicamente en la misma cola antes de rechazar, de modo que hay un único resultado.

### Snapshot

Cada snapshot es una proyección completa del estado de la sala para una sesión y una fase. Campos de primer nivel:

| Campo | Tipo | Descripción |
| --- | --- | --- |
| `tipo` | `"snapshot"` | Tipo de mensaje. |
| `revision` | entero ≥ 1 | Revisión monotónica de la sala. Empieza en 1 al crearla y aumenta en 1 por cada transición aceptada; es la base de `version` en los comandos. |
| `hora_servidor` | cadena RFC 3339 UTC con milisegundos | Hora del reloj del servidor en el momento de generar el snapshot (`2026-11-18T18:00:00.000Z`). El cliente calcula el desfase con su reloj para pintar cuentas atrás; no decide plazos. |
| `fase` | `lobby`, `turno_abierto`, `pausa`, `resultado`, `espera_pregunta` o `finalizado` | Fase visible de la sala. |
| `sala` | objeto | `pin` (público), `modalidad` (`anfitrion_jugador` o `anfitrion_director`), `temporizador_s` (`15`, `30`, `45`, `60` o `null` para ilimitado) y `url_publica` (`/j/{pin}`). Nunca contiene credenciales. |
| `plazo` | objeto o `null` | Solo en `turno_abierto` y `pausa`. `tipo`: `temporizado` o `ilimitado`; `vence_en`: RFC 3339 UTC o `null` (ilimitada o pausa); `restante_ms`: entero ≥ 0 o `null` (ilimitada); en pausa de una ronda temporizada `vence_en` es `null` y `restante_ms` es el tiempo congelado. |
| `progreso` | objeto o `null` | Solo en `turno_abierto` y `pausa`: `{ "emitidos": entero ≥ 0, "total": entero ≥ 1 }` con `emitidos ≤ total`. `emitidos` es cuántos votantes congelados únicos de la ronda ya emitieron su voto y `total` cuántos votantes congelados tiene la ronda (`ronda.candidatos`). En `pausa` queda congelado. Es idéntico para todos los roles, sin desglose por persona ni por candidato. En el resto de fases es `null`. |
| `pausa` | objeto | Siempre presente: `activa` (booleano) y `desde` (RFC 3339 UTC o `null`). `activa` es `true` exactamente en `fase: "pausa"`. |
| `lobby` | objeto o `null` | Solo en `lobby`: `jugadores`, lista en orden de entrada con `id`, `nombre`, `avatar`, `aspecto` y `anfitrion` (booleano). El director no aparece. |
| `ronda` | objeto o `null` | Solo en `turno_abierto` y `pausa`: `id` (nuevo por ronda, nunca reutilizado), `numero` (entero ≥ 1), `pregunta` (texto de la pregunta activa) y `candidatos` (lista en orden de entrada con `id`, `nombre`, `avatar` y `aspecto`; no incluye altas tardías de esa ronda). |
| `resultado` | objeto o `null` | Solo en `resultado`: `ronda_id` (identificador de la ronda cerrada, estable para deduplicar la reacción), `pregunta` y `podio`, lista de hasta 3 entradas con `nombre`, `avatar`, `porcentaje` (entero), `aspecto` y `reaccion` (`palazo`, `curacion` o `ninguna`). Si hubo cero votos, `podio` es `[]`. No incluye `votos`, `total_votos`, `abstenciones`, distribución, puntos, autores ni participantes fuera del podio. |
| `clasificacion` | lista o `null` | Solo en `finalizado`: entradas con `posicion`, `nombre`, `avatar`, `aspecto` y `aciertos`, una por cada jugador que entró como jugador (incluido el anfitrión jugador, altas tardías y quienes se desconectaron), ordenadas por aciertos descendentes y, en empate, por orden de entrada; los empates comparten `posicion`. |
| `tu` | objeto | Vista propia de la sesión (ver abajo). Nunca contiene datos de otra sesión. |

`tu` contiene:

| Campo | Tipo | Descripción |
| --- | --- | --- |
| `rol` | rol de la sesión | Uno de `anfitrion_jugador`, `anfitrion_director`, `jugador` u `observador`. |
| `jugador` | objeto o `null` | `{id, nombre, avatar, aspecto}` propio para `anfitrion_jugador` y `jugador`; `null` para `anfitrion_director` y `observador`. |
| `voto` | objeto o `null` | Solo en la sesión de un votante y solo durante `turno_abierto` o `pausa` si ya votó en la ronda activa: `{ "ronda_id": "r-1", "candidato_id": "j-..." }`. `null` para director, observador, fuera de ronda activa o si aún no votó. |
| `puede_votar` | booleano | `true` solo si la sesión es jugador o anfitrión jugador, está en `turno_abierto`, no está en pausa, es elegible en la ronda activa y el plazo sigue vigente. |
| `puede_aportar` | booleano | `true` para anfitrión jugador/director y jugadores en fases no finalizadas; `false` para observador y en `finalizado`. |
| `controles` | objeto o `null` | Solo para `anfitrion_jugador` y `anfitrion_director`; `null` para jugador y observador. Contiene los booleanos `iniciar`, `pausar`, `reanudar`, `saltar`, `cerrar_ronda`, `siguiente` y `finalizar` calculados por el servidor según la fase y las condiciones actuales (por ejemplo, `cerrar_ronda` solo es `true` en ronda ilimitada abierta y `siguiente` en `espera_pregunta` solo si hay una pregunta disponible). |

El campo `aspecto` es una etiqueta cerrada decidida por el servidor a partir del ego oculto: `feliz` (ego `90–100`), `tirita` (`70–89`), `ojo_morado` (`50–69`), `vendas` (`30–49`) o `alma` (`0–29`). Nunca se envía el ego numérico, el daño ni los deltas. `resultado.ronda_id` identifica la ronda cerrada; `resultado.podio[].reaccion` es `palazo` para los líderes de una pregunta con tono `pulla`, `curacion` para los de una pregunta con tono `cariño`, y `ninguna` para el resto de entradas o para preguntas neutras y rondas sin votos. La reacción solo existe en `resultado` (nunca antes del podio); el cliente la deduplica por `ronda_id` para no repetir el impacto al reconectar.

### Confirmación

Mensaje privado para la sesión que envió un comando aceptado:

```json
{
  "tipo": "confirmacion",
  "id": "cmd-4",
  "comando": "votar",
  "ronda_id": "r-1",
  "revision": 7
}
```

Campos: `tipo: "confirmacion"`, `id` (el del comando), `comando` (su nombre), `ronda_id` (cadena o `null`, igual que el comando) y `revision` (revisión resultante o actual en un no-op). No repite la elección de voto ni el texto de un aporte; esos datos propios se ven en el snapshot de la sesión.

### Error

Mensaje de rechazo para la sesión que envió el comando (o para la sesión que falló al autenticar):

```json
{
  "tipo": "error",
  "id": "cmd-7",
  "codigo": "turno_en_pausa",
  "mensaje": "No se puede votar mientras la partida está en pausa.",
  "revision": 9,
  "reintentable": true
}
```

Campos: `tipo: "error"`, `id` (id del comando, o `null` si el error no corresponde a un comando parseable, como un fallo de autenticación o de formato), `codigo` (estable), `mensaje` (texto en español para mostrar), `revision` (revisión actual de la sala o `null` si no se conoce) y `reintentable` (booleano: si la misma orden podría aceptarse más adelante cuando cambie el estado). Un error nunca incluye votos, autores, credenciales ni el contenido de preguntas pendientes.

## Revisión, hora del servidor, plazo y pausa

- **Revisión creciente:** `revision` empieza en 1 al crear la sala y es estrictamente creciente por transición aceptada, incluida la apertura de ronda, un voto, un cambio, una pausa, una reanudación, un salto, un cierre, un avance, una aportación, una baja, una reconexión de una sesión que estaba desconectada y un final. Una reconexión de una sesión ya conectada, un rechazo o una operación de solo lectura no cambian `revision`. Un snapshot con revisión menor que la última aplicada por el cliente se descarta; una reconexión recibe el snapshot actual con su revisión, y si no hubo cambios coincide con la última.
- **Hora del servidor:** `hora_servidor` es siempre la hora del reloj inyectado en el servidor, en UTC con milisegundos. El cliente no envía horas para decidir plazos.
- **Último voto.** Cuando todos los votantes de la ronda han votado, el servidor confirma el comando y publica directamente el estado `resultado` en la misma revisión. No hay un estado intermedio de votación completa ni se requiere `cerrar_ronda`. El anfitrión conserva el avance manual.
- **Plazo:** el servidor fija el vencimiento al abrir la ronda (`ahora + temporizador_s`). En `turno_abierto` temporizado, `plazo.vence_en` es absoluto y `plazo.restante_ms` es el tiempo restante calculado en el instante del snapshot; el servidor cierra automáticamente al vencer, con una única transición a `resultado`. Las rondas ilimitadas tienen `plazo.tipo = "ilimitado"`, `vence_en = null`, `restante_ms = null` y no se cierran solas; solo el anfitrión puede cerrarlas con `cerrar_ronda` o saltarlas. Un voto o cambio llegado en el instante exacto del vencimiento o después se rechaza con `plazo_cumplido`.
- **Pausa:** solo el anfitrión puede pausar un `turno_abierto` (también ilimitado); además, si su conexión vigente cae durante `turno_abierto`, el servidor lo pausa automáticamente sin esperar un comando. Al pausar, `fase` pasa a `pausa`, `pausa.activa` a `true`, `pausa.desde` guarda el instante y `plazo.vence_en` pasa a `null`; si era temporizada, `plazo.restante_ms` conserva el tiempo que quedaba (por ejemplo, 7000 ms). Los votos ya emitidos se conservan y siguen apareciendo en `tu.voto` de su votante. Durante la pausa no se aceptan `votar`, `cambiar_voto` (`turno_en_pausa`), `pausar` ni `cerrar_ronda`; sí `reanudar`, `saltar_pregunta`, `finalizar` y `aportar_pregunta`. La reconexión del anfitrión devuelve la pausa con el restante intacto y no la reanuda por sí sola.
- **Reanudación:** `reanudar` devuelve `fase` a `turno_abierto`, `pausa.activa` a `false`, `pausa.desde` a `null` y, en ronda temporizada, fija `plazo.vence_en = ahora + restante_ms`; en ilimitada sigue sin plazo. El tiempo restante no se reinicia ni se altera por pausas prolongadas ni por reconexiones.
- El reloj se prueba con un reloj inyectable en el dominio; las pruebas de plazos, pausa y reconexión no usan esperas reales.

## Proyecciones por rol y fase

### Tabla por rol y fase

Todos los roles reciben siempre los campos públicos comunes (`tipo`, `revision`, `hora_servidor`, `fase`, `sala`, `pausa`) y, según la fase, el contenido público correspondiente (`lobby`, `ronda` y `plazo`, `resultado`, o `clasificacion`). Además, cada rol recibe su `tu` proyectado:

| Fase | Anfitrión jugador | Anfitrión director | Jugador invitado | Observador (TV) |
| --- | --- | --- | --- | --- |
| `lobby` | `lobby.jugadores`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `iniciar` si hay 3–20 jugadores activos (conectados) y demás controles en `false` | Igual que el anfitrión jugador pero `tu.jugador = null`; no aparece en `lobby.jugadores` | `lobby.jugadores`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `lobby.jugadores` y PIN; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles = null` |
| `turno_abierto` | `ronda` (pregunta y candidatos); `plazo`; `tu.jugador`; `tu.voto` propio si ya votó; `puede_votar` según elegibilidad y plazo; `puede_aportar = true`; `controles` con `pausar`, `saltar`, `cerrar_ronda` (solo ilimitada) y `finalizar` | `ronda`; `plazo`; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `pausar`, `saltar`, `cerrar_ronda` (solo ilimitada) y `finalizar` | `ronda`; `plazo`; `tu.jugador` propio; `tu.voto` propio si ya votó; `puede_votar` según elegibilidad y plazo (alta tardía: `false`); `puede_aportar = true`; `controles = null` | `ronda`; `plazo`; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles = null` |
| `pausa` | `ronda`; `plazo` con `restante_ms` congelado y `vence_en = null`; `pausa.activa = true`; `tu.jugador`; `tu.voto` propio conservado; `puede_votar = false`; `puede_aportar = true`; `controles` con `reanudar`, `saltar` y `finalizar` | `ronda`; `plazo` congelado; `pausa.activa = true`; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `reanudar`, `saltar` y `finalizar` | `ronda`; `plazo` congelado; `pausa.activa = true`; `tu.jugador`; `tu.voto` propio conservado; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `ronda`; `plazo` congelado; `pausa.activa = true`; `tu` sin identidad ni acciones (`jugador`, `voto`, `controles` en `null`; `puede_votar` y `puede_aportar` en `false`) |
| `resultado` | `resultado` (pregunta y podio top 3 con nombre, avatar y porcentaje); `plazo = null`; `lobby = null`; `ronda = null`; `clasificacion = null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `siguiente` y `finalizar` | Igual que el anfitrión jugador con `tu.jugador = null` y `tu.voto = null` | `resultado` (solo podio público); `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `resultado` (solo podio público); `tu` sin identidad ni acciones; no recibe puntos, votos totales ni clasificación |
| `espera_pregunta` | `lobby`, `ronda`, `resultado`, `plazo` y `clasificacion` en `null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `siguiente` (si hay pregunta pendiente y ≥ 3 jugadores) y `finalizar` | Igual que el anfitrión jugador con `tu.jugador = null` | Sin ronda ni resultado; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles = null` | Sin ronda ni resultado; `tu` sin identidad ni acciones; espera sin controles |
| `finalizado` | `clasificacion` completa (posiciones y aciertos); `lobby`, `ronda`, `resultado` y `plazo` en `null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles` con todos los booleanos en `false` | `clasificacion` completa; `tu` sin identidad de jugador ni voto; `puede_votar = false`; `puede_aportar = false`; `controles` todos en `false`; el director no figura en la clasificación | `clasificacion` completa; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles = null` | `clasificacion` completa (la misma que ven todos); `tu` sin identidad ni acciones; solo lectura |

Reglas adicionales de proyección:

- `lobby.jugadores` conserva la fila de los jugadores desconectados para no perder su identidad; `controles.iniciar` depende de los jugadores activos (conectados), no de la longitud visible de la lista. Un cliente no deduce `iniciar` contando filas: usa el booleano del servidor.
- `tu.voto` solo existe en la ronda activa (`turno_abierto` o `pausa`) y solo para la sesión que emitió el voto. Un jugador que no votó recibe `voto: null`.
- Un alta tardía durante `turno_abierto` o `pausa` recibe la `ronda` activa y sus `candidatos`, pero no aparece en `candidatos`, su `puede_votar` es `false` y su primer turno elegible es la siguiente ronda.
- El anfitrión director y el observador nunca reciben `tu.jugador` ni `tu.voto`. El observador nunca recibe `controles` y no puede aportar.
- La clasificación final es idéntica para los cuatro roles; los únicos datos distintos por rol en `finalizado` son los de `tu` (identidad propia del jugador o anfitrión jugador).
- El `aspecto` es público e idéntico para los cuatro roles donde aparece (`lobby.jugadores`, `ronda.candidatos`, `tu.jugador`, `resultado.podio` y `clasificacion`). La `reaccion` solo aparece en las entradas de `resultado.podio` y es la misma para todos los roles; en el resto de fases no existe ningún campo de reacción ni se anticipa la del siguiente podio.
- Las preguntas pendientes, la siguiente pregunta, el número de preguntas pendientes, los autores, la distribución de votos, los recuentos por candidato o persona y cualquier marcador anterior a `finalizado` no existen en ninguna proyección; durante la ronda activa solo existe el agregado público `progreso`.

### Resultados, anonimato y datos prohibidos

Los snapshots de `resultado` y `finalizado`, las confirmaciones, los errores y los logs cumplen estas prohibiciones, comprobadas por los tests de contrato:

- **Resultado solo agregado:** `resultado` contiene únicamente `ronda_id`, `pregunta` y `podio`; cada entrada del podio tiene solo `nombre`, `avatar`, `porcentaje`, `aspecto` y `reaccion`, con un máximo de tres entradas. No incluye `votos`, `total_votos`, `abstenciones`, `distribucion`, `puntos`, `aciertos` ni `clasificacion`.
- **Sin ego numérico, daño, deltas ni etiquetas del cliente:** ningún snapshot, confirmación, error, log ni ejemplo contiene `ego`, `dano`, `daño`, `delta`, `deltas`, `tono`, `pulla`, `carino`, medidores ni cifras de daño. Solo viajan las etiquetas cerradas `aspecto` y `reaccion`; ambas las decide el servidor y las peticiones HTTP o comandos que incluyan campos como `aspecto`, `reaccion` o `tono` se rechazan con `formato_invalido`.
- **Sin votos ajenos:** ningún snapshot contiene votos de otra sesión ni un mapa o lista de votos individuales. Las únicas excepciones son `tu.voto` en el snapshot de la propia sesión votante durante la ronda activa y el agregado `progreso` (`emitidos` y `total`), que no asocia un voto con una persona ni con un candidato y es idéntico para todos los roles. En `resultado` y `finalizado`, `tu.voto` y `progreso` son siempre `null`.
- **Progreso agregado sin atribución:** en `turno_abierto` y `pausa` todos los roles reciben el mismo `progreso`. `emitidos` cuenta votantes congelados únicos que ya votaron: un cambio de voto no lo aumenta y la pausa lo congela. `total` es el número de votantes congelados de la ronda e incluye a quienes se desconectaron durante ella; un alta tardía no entra en `total`. No existe desglose por persona ni recuento por candidato hasta `resultado`.
- **Sin autores:** no existe ningún campo `autor`, `autores`, `propuesto_por` o similar en snapshots, confirmaciones, errores, logs ni ejemplos; los aportes se guardan sin autor y la pregunta activa no lo revela.
- **Sin secretos:** las credenciales solo aparecen en el cuerpo de la creación o alta que las emite (campo `credencial` de la sesión propia). Ningún snapshot, confirmación, error, URL pública, QR, log ni mensaje ajeno contiene credenciales, `Authorization` ni tokens. Los ejemplos de protocolo usan credenciales ficticias y los tests verifican que no se filtran a snapshots ni a otros campos.
- **Sin preguntas pendientes ni marcadores anticipados:** fuera de `resultado` y `finalizado` no se exponen puntos, aciertos, ranking ni posiciones; en `resultado` no hay clasificación ni puntos; `clasificacion` solo aparece en `finalizado`. Las preguntas pendientes y la siguiente pregunta nunca se envían; los controles solo exponen booleanos de disponibilidad calculados por el servidor.
- **Sin autores en logs:** los logs no registran cuerpos de voto, credenciales, texto de aportes ni autores; solo metadatos de evento, revisión y resultado de validación.

## Tabla de rechazos

Todos los rechazos dejan el estado de la sala sin cambios (salvo que el servidor cierre atómicamente una ronda vencida antes de rechazar un voto tardío, que es la transición normal de `plazo_cumplido`). `reintentable` indica si la misma orden con los mismos datos podría aceptarse más adelante sin cambiarla, cuando cambie el estado.

|código|Canal / HTTP|Cuándo se produce|reintentable|
| --- | --- | --- | --- |
| `formato_invalido` | HTTP `400` / WS `error` | JSON inválido, campos desconocidos, tipos incorrectos o comando sin forma válida | No |
| `entrada_invalida` | HTTP `400` | Modalidad inválida, temporizador fuera de `{15,30,45,60,null}`, perfil/director incoherente, nombre o avatar inválidos | No |
| `pregunta_invalida` | WS `error` | Aporte vacío, fuera de 3–200 caracteres tras normalizar o con caracteres de control | No |
| `credencial_invalida` | HTTP `401` / WS `error` y cierre `4401` | Credencial ausente, mal formada, desconocida o de otra sala | No |
| `sala_no_encontrada` | HTTP `404` / WS cierre `4404` | PIN inexistente o sala expirada/eliminada por inactividad o reinicio | No |
| `sala_llena` | HTTP `409` | Alta de jugador con 20 plazas de jugador ocupadas | Sí (si se libera plaza) |
| `nombre_duplicado` | HTTP `409` | Alta de jugador con un nombre ya ocupado en la sala tras normalizar | No (usar otro nombre) |
| `partida_finalizada` | HTTP `409` / WS `error` | Alta de jugador u observador en partida terminada, o cualquier comando en fase `finalizado` | No |
| `permiso_denegado` | WS `error` | Rol sin permiso para el comando: jugador u observador intentando controlar, observador votando o aportando, director votando | No |
| `fase_invalida` | WS `error` | Comando no permitido en la fase actual (p. ej. `iniciar_partida` fuera de lobby, `pausar` en pausa, `cerrar_ronda` en temporizada, `finalizar` en lobby) | No |
| `turno_en_pausa` | WS `error` | `votar`, `cambiar_voto` o `cerrar_ronda` durante `pausa` | Sí (al reanudar) |
| `ronda_invalida` | WS `error` | `ronda_id` ausente, no es la ronda activa, corresponde a una ronda cerrada/antigua o se envía no `null` en un comando sin alcance de ronda | No |
| `jugador_no_elegible` | WS `error` | Votante que no es candidato/votante de la ronda activa (alta tardía) o que no está activo en la sala | No |
| `candidato_invalido` | WS `error` | `candidato_id` no pertenece a `ronda.candidatos` (observador, director, jugador externo, alta tardía o ronda antigua) | No |
| `ya_voto` | WS `error` | `votar` cuando ya existe voto en la ronda; debe usarse `cambiar_voto` | No |
| `no_ha_votado` | WS `error` | `cambiar_voto` sin voto previo en la ronda | No |
| `plazo_cumplido` | WS `error` | Voto, cambio o cierre recibido en el instante exacto del vencimiento o después; si la ronda seguía abierta se cierra atómicamente una sola vez | No |
| `minimo_jugadores` | WS `error` | `iniciar_partida`, `siguiente` o apertura de ronda con menos de 3 jugadores activos | Sí (cuando entren jugadores) |
| `sin_pregunta_pendiente` | WS `error` | `siguiente` en `espera_pregunta` sin ninguna pregunta disponible, o inicio sin pregunta | Sí (cuando se aporte una) |
| `id_reutilizado` | WS `error` | Mismo `id` de comando con contenido distinto al ya procesado en la ventana de idempotencia | No |
| `version_invalida` | WS `error` | `version` negativa, no entera o mayor que la `revision` actual de la sala | No |
| `no_autenticado` | WS `error` / cierre `4401` | Cualquier frame distinto de `autenticar` antes de autenticar, o comando antes de tener snapshot | No |
| `cuerpo_demasiado_grande` | HTTP `413` / WS cierre `1009` | Cuerpo HTTP o frame por encima de 16 KiB | No |
| `demasiadas_peticiones` | HTTP `429` | Cubeta de frecuencia por IP agotada en los endpoints HTTP de salas | Sí (al recargarse) |
| `error_interno` | HTTP `500` | Fallo interno inesperado del servidor; sin detalles privados | Sí |
| `servicio_ocupado` | HTTP `503` | Cola interna de la sala saturada o registro cerrado | Sí |

Códigos de cierre WebSocket además de los anteriores: `4408` (tiempo de autenticación agotado), `4409` (conexión reemplazada por otra con la misma credencial), `1009` (mensaje demasiado grande), `1013`/cierre de saturación cuando la cola de salida de una conexión lenta se llena.

## Reconexión

La reconexión usa siempre la **credencial privada de ese dispositivo**; nunca el PIN, el enlace público ni una credencial ajena. El cliente conserva la credencial en almacenamiento privado, no la vuelve a poner en la URL y la envía por `Authorization` o por el frame `autenticar`.

| Situación | Flujo del cliente | Respuesta del servidor | Garantías |
| --- | --- | --- | --- |
| Recarga o corte breve con la sala viva | Abre `/api/salas/{pin}/ws` y envía `autenticar` con la credencial guardada; si el WS no está disponible, `POST /api/salas/{pin}/reanudar` con `Authorization: Bearer` | `snapshot` de la sesión con la `revision` actual (o `{"snapshot":...}` en HTTP) | Restaura rol e identidad sin duplicar jugador ni voto; la revisión no retrocede; el voto propio, la pausa y el plazo se ven como están en el servidor |
| Dos conexiones con la misma credencial | La nueva conexión se autentica y sustituye a la anterior | La conexión vieja se cierra con `4409`; la nueva recibe `snapshot` | Un socket viejo no puede emitir votos ni controles; su cierre tardío no expulsa ni desconecta a la nueva; no se duplica identidad |
| Caída del anfitrión durante `turno_abierto` | Se corta la conexión vigente del anfitrión; al volver, este autentica o reanuda y después envía manualmente `reanudar` | La sala pasa a `pausa` automáticamente con `restante_ms` congelado y `vence_en = null`; la reconexión devuelve `pausa` con `tu.voto` y controles de reanudar | La pausa conserva el restante exacto y los votos; reconectar no reanuda ni reinicia el plazo; solo `reanudar` del anfitrión vuelve a `turno_abierto` |
| Baja de un jugador y siguiente ronda | Se corta su conexión; si se reconecta dentro del turno puede seguir votando; si sigue ausente al abrir la siguiente ronda, queda fuera | `snapshot` con `tu.voto` preservado si reconecta; en la siguiente ronda no aparece en `ronda.candidatos` | La baja no borra identidad, voto ni aciertos; no se duplica ni se añade retroactivamente a la ronda siguiente; un alta nueva empieza a cero |
| Reconexión durante `turno_abierto` temporizado | Autenticar o reanudar con la misma credencial | `snapshot` con `fase: "turno_abierto"`, `ronda`, `plazo.vence_en`, `plazo.restante_ms` y `tu.voto` si votó | El plazo no se reinicia ni se regala tiempo; el voto previo no se pierde; un voto ya emitido no se duplica |
| Reconexión durante `pausa` | Autenticar o reanudar; si es anfitrión, ve los controles de reanudar, saltar y finalizar | `snapshot` con `fase: "pausa"`, `pausa.activa = true`, `pausa.desde`, `plazo.restante_ms` congelado y `vence_en = null` | La pausa sobrevive a la recarga; al reanudar se conserva exactamente el tiempo restante; los votos previos siguen intactos |
| Reconexión durante `resultado` | Autenticar o reanudar | `snapshot` con `resultado` (`ronda_id`, pregunta y podio top 3 con `aspecto` y `reaccion`) y `tu.voto = null`; el anfitrión ve `siguiente` y `finalizar` | El podio no se recalcula ni se duplica; `ronda_id` y `reaccion` se conservan para deduplicar el impacto; no se vuelve a aplicar el ego; no aparecen votos individuales ni distribución; el avance sigue siendo manual |
| Reconexión durante `espera_pregunta` | Autenticar o reanudar | `snapshot` sin ronda ni resultado; el anfitrión ve `siguiente` solo si hay pregunta pendiente y `finalizar` | No se expone la pregunta pendiente ni el autor; la espera no avanza sola |
| Reconexión en `finalizado` | Autenticar o reanudar | `snapshot` con `clasificacion` completa de solo lectura y todos los controles en `false` | La clasificación final es la misma para todos los roles; cualquier comando posterior devuelve `partida_finalizada`; no se reabre la partida |
| Credencial caducada, de otra sala o inexistente | El cliente intenta autenticar o reanudar | HTTP `401 credencial_invalida` o WS `error credencial_invalida` y cierre `4401` | No se revela ni se reutiliza la sesión ajena; solo se puede intentar un alta nueva si la sala sigue activa y hay plaza |
| Sala expirada por inactividad o reinicio del servidor | Cualquier reanudación, alta o WS | HTTP `404 sala_no_encontrada` o cierre WS `4404` | El PIN, el enlace y las credenciales dejan de valer; no hay historial ni recuperación |
| Reintento de un comando tras un corte | Reenviar el mismo comando con el mismo `id` y contenido | Se devuelve la confirmación o el error ya registrados sin reaplicar; si se usa un `id` nuevo para un voto ya emitido, `votar` responde `ya_voto` | No hay doble voto, doble punto ni doble control por reintentos |

Una acción válida de reconexión (autenticar WS con éxito o `reanudar` con éxito) reinicia el contador de inactividad de la sala, pero no altera el plazo de la ronda. El envío de snapshots por sí solo no reinicia la inactividad. La reconexión devuelve el `aspecto` vigente de los jugadores y, en `resultado`, el mismo `ronda_id` y la misma `reaccion` sin volver a aplicar el efecto.

## Ejemplos compartidos y validación

Los ficheros de `testdata/protocol/` son casos completos de intercambio (`entrada` y `salida`) con `"version": 1`. Cada entrada declara su `transporte` (`http` o `ws`); las HTTP llevan `metodo`, `ruta` y `cuerpo`, y las WebSocket llevan `ruta` y `mensaje`. Cada salida HTTP lleva `estado` y `cuerpo`; cada salida WebSocket lleva `mensajes` en orden.

| Caso | Fichero | Qué fija |
| --- | --- | --- |
| `alta` | [alta.json](../testdata/protocol/alta.json) | `POST /api/salas/{pin}/jugadores` con respuesta `201`, credencial propia separada del PIN y snapshot de `lobby` con rol `jugador`, `aspecto` feliz y sin cifras de ego |
| `voto` | [voto.json](../testdata/protocol/voto.json) | Primer `votar` por WS, confirmación privada y snapshot `turno_abierto` con `tu.voto` propio, `aspecto` en candidatos y `tu.jugador` y progreso agregado `1 de 5`, sin votos ajenos, reacciones ni recuentos por candidato |
| `cambio` | [cambio.json](../testdata/protocol/cambio.json) | `cambiar_voto` en la misma ronda, confirmación y snapshot con el voto sustituido sin duplicar; el progreso agregado sigue en `1 de 5` |
| `pausa` | [pausa.json](../testdata/protocol/pausa.json) | `pausar` del anfitrión, fase `pausa`, `plazo.vence_en = null`, `restante_ms = 7000`, progreso congelado `2 de 5`, voto propio conservado y controles de host |
| `error` | [error.json](../testdata/protocol/error.json) | Rechazo `turno_en_pausa` con `id`, `revision` sin cambios, `reintentable: true` y mensaje en español |
| `resultado` | [resultado.json](../testdata/protocol/resultado.json) | Cierre manual en sala ilimitada, `resultado` solo agregado (`ronda_id`, pregunta y podio top 3 con porcentajes, `aspecto` y `reaccion` `ninguna` por ser pregunta de catálogo neutra), `progreso = null`, sin votos, distribución, autores ni puntos |
| `final` | [final.json](../testdata/protocol/final.json) | `finalizar` desde resultado, snapshot `finalizado` con clasificación por aciertos, `aspecto` y posiciones compartidas, `progreso = null`, controles apagados y sin secretos |

Los ficheros se validan con decodificación estricta (sin campos desconocidos), comprobaciones de campos obligatorios, coherencia de revisiones, confirmaciones y errores, y aserciones de privacidad desde los dos lenguajes del repositorio:

- Go: [protocol_test.go](../protocol_test.go) recorre `testdata/protocol/` y usa los mismos tipos de mensaje que consumirá el servidor.
- TypeScript: [protocolo.ts](../web/src/cliente/protocolo.ts) contiene los tipos y la validación estricta compartida por el cliente de sesión; [protocol.test.ts](../web/src/protocol.test.ts) importa los siete JSON y comprueba la misma estructura, los roles, las fases y las prohibiciones de privacidad, y [protocolo.test.ts](../web/src/cliente/protocolo.test.ts) valida con el mismo módulo las respuestas HTTP, los frames de servidor y los comandos usados por el cliente.

`make verify` ejecuta ambos tests (`go test -race ./...` y Vitest), las pruebas HTTP y WebSocket del transporte en [internal/transporte/transporte_test.go](../internal/transporte/transporte_test.go) y [internal/transporte/websocket_test.go](../internal/transporte/websocket_test.go), las de proyección en [internal/dominio/proyeccion_test.go](../internal/dominio/proyeccion_test.go), las de reconexión y pausa automática en [internal/dominio/reconexion_test.go](../internal/dominio/reconexion_test.go) y la comprobación de enlaces de [docs_test.go](../docs_test.go); `make scenario` ejecuta primero el test integrado del dominio, [integracion_test.go](../internal/dominio/integracion_test.go), y después el recorrido del binario real, que incluye creación de sala, alta de jugador y observador, reanudación con credencial propia, rechazo de credencial ajena, cuerpo excesivo, ruta `/j/{pin}`, límites y logs redactados por HTTP, seguido del recorrido WebSocket real con `cmd/escenario`: dos salas, voto y cambio de voto, confirmación privada sin destinatario ajeno, control rechazado desde observador y jugador, cierre y avance, inspección de los mensajes JSON completos para excluir votos ajenos, autores, secretos, ranking prematuro y participantes fuera del podio, rechazo de origen ajeno y de frame sobredimensionado, y el bloque de recuperación de sesiones: recarga HTTP/WS tras votar sin doble voto ni duplicados, cierre tardío del socket viejo `4409` sin expulsar a la nueva, caída del anfitrión con pausa automática y reanudación manual con el restante congelado correcto, baja elegible en el turno actual y excluida del siguiente, alta nueva a cero, reconexión durante `resultado`, credencial caducada `401`/`4401` y otra sala operativa; y el recorrido de navegador con lobby en vivo, QR local decodificado, tres jugadores, dos observadores, baja y reconexión, mínimo de inicio, aportes vacíos y válidos sin interrumpir la ronda activa y TV sin controles.
