# Experiencia y diseño — Sin Rencores

Este documento fija los recorridos, los esquemas de móvil y televisión, la visibilidad y las acciones por rol, los estados de la interfaz y las reglas de accesibilidad de Sin Rencores. Es la especificación de diseño de referencia: los estilos y componentes reutilizables viven en `web/src/styles.css` y `web/src/componentes/`, sin pantallas de juego ni rutas de demostración.

La fuente funcional es [GAME_RULES.md](GAME_RULES.md); el alcance y los valores iniciales, [PRODUCT.md](PRODUCT.md); las capas y la separación cliente-servidor, [ARCHITECTURE.md](ARCHITECTURE.md); y el contrato de endpoints, comandos, snapshots, rechazos y reconexión, [PROTOCOL.md](PROTOCOL.md). Los ejemplos compartidos están en [testdata/partidas.json](../testdata/partidas.json) y [testdata/protocol/alta.json](../testdata/protocol/alta.json). Las instrucciones del repositorio están en [AGENTS.md](../AGENTS.md) y la guía de desarrollo en [README.md](../README.md).

Estado implementado: la SPA ya resuelve las vistas de inicio (`/`), creación móvil (`/crear`), alta de jugador por PIN (`/entrar`), enlace directo (`/j/{pin}` con el PIN preseleccionado), alta de TV por PIN (`/tv`) y la sesión establecida tras crear o entrar, conectada por WebSocket con revisiones crecientes y recuperación de la sesión guardada al refrescar. El lobby sincroniza participantes en vivo, muestra PIN, URL pública y QR local derivado de `sala.url_publica` con origen absoluto, permite copiar el enlace público y ofrece el control de inicio exclusivo del anfitrión según `tu.controles.iniciar`; la TV muestra las tres opciones a distancia sin controles de edición. El compositor reutilizable de preguntas anónimas se ofrece cuando `tu.puede_aportar` es true en lobby, turno abierto, pausa, resultado y espera, sin listar autores, cola ni moderación y sin interrumpir la pregunta activa; la TV nunca lo recibe. En el turno abierto, el jugador y el anfitrión jugador comparten la papeleta táctil con la pregunta completa, el tiempo, los candidatos elegibles (incluido el autovoto), la selección propia modificable hasta el cierre y el estado «Enviando…» pendiente del acuse del servidor; solo el snapshot del votante pinta su elección y el resto de dispositivos no ve marcas ni recuentos. Quien llega tarde ve la ronda en modo de solo lectura con el aviso «Entraste tarde: en esta ronda no votas; sí en la siguiente». El botón de sugerencia se conserva en móvil; el anfitrión ve «Cerrar ronda» en ronda ilimitada según `tu.controles.cerrar_ronda`; la TV muestra la pregunta completa, el plazo y el progreso agregado (`progreso.emitidos` de `progreso.total`) sin desglose por persona ni por candidato. El rol y las capacidades salen siempre del snapshot y de la credencial, nunca de detectar el tamaño de la pantalla. En móvil, el anfitrión (jugador o director) ve una barra de dirección en el flujo de la sesión que no tapa la papeleta: «Iniciar partida» en el lobby según `tu.controles.iniciar`; «Cerrar ronda» (solo ilimitada) y «Pausar» en turno abierto; «Reanudar» en pausa; «Siguiente» y «Finalizar» en resultado y espera; y «Más opciones» con «Saltar pregunta» y «Finalizar partida» en turno abierto o pausa. Saltar y finalizar piden confirmación en diálogo; la espera explica cómo continuar o terminar cuando el servidor no habilita «Siguiente». Un corte muestra «Sin conexión. Reconectando…» con «Reintentar ahora» y una sala caducada lleva al aviso «La sala no existe o ha caducado» limpiando la sesión local. En `resultado`, `web/src/componentes/Podio.tsx` presenta la misma revelación agregada en móvil y TV: la pregunta, y solo las entradas de `resultado.podio` con nombre, avatar, porcentaje (32 px en móvil, al menos 64 px en TV de 1920 px), `aspecto` y, al revelar en vivo, la reacción de un solo uso recibida (`palazo` como golpe y `curacion` como cariño), respetando el orden y los empates recibidos, sin filas a cero; con `podio` vacío indica «Nadie votó en esta ronda.». La reacción solo se dibuja sobre las entradas que la traen y se sincroniza con la aparición de la entrada ganadora; en un empate reaccionan todos los líderes visibles, en cariño hay reacción afectuosa aunque el aspecto ya sea `feliz` y una pregunta neutra conserva la revelación habitual. La reacción se deduplica por `resultado.ronda_id`: al reconectar o recargar se conserva el `aspecto` resultante y se mantiene la descripción accesible («Recibe un palazo.» o «Recibe una muestra de cariño.») sin repetir la animación. El mismo `aspecto` público se aplica a los avatares del lobby, la papeleta, la vista de TV, el perfil propio, el podio y la clasificación final. El bloque del podio no contiene QR, recuentos, puntos, autores, indicador privado de acierto ni controles; los botones del anfitrión y el compositor quedan fuera, y el avance es siempre manual. La TV observadora sigue todas las fases sin botones ni dirección y nunca ve resultados adicionales. En `finalizado`, `web/src/componentes/ClasificacionFinal.tsx` muestra la clasificación completa en el orden y las posiciones del servidor, declara «Ganador» o «Ganadores» a las filas con posición 1 (empates compartidos), no muestra votos, porcentajes de acierto, premios extra ni revancha, y ofrece «Salir al inicio» para cerrar la sesión local (borra su credencial) y volver a `/` sin reutilizar la identidad en otra sala; la TV ve la misma clasificación con el enlace de salida y sin botones de juego.

## Principios

1. **El servidor es la única autoridad.** La interfaz presenta el último snapshot aplicado y envía comandos. No calcula plazos, permisos, votos, porcentajes, puntos ni clasificaciones, ni cierra o abre rondas por su cuenta.
2. **La pregunta es la protagonista, sin imponer tono.** Se muestra el texto exacto de la pregunta, completo, con la mayor jerarquía tipográfica. La interfaz no añade marcos, emojis, reacciones, adjetivos ni consignas que sugieran cómo tomarla. El resto de la pantalla se mantiene sobrio y deja respirar el texto.
3. **Móvil táctil para jugar y dirigir; televisión para mirar.** El móvil es la superficie principal de creación, dirección, aportes y voto. La televisión es una superficie opcional de solo lectura que se entra por PIN y no tiene controles de anfitrión, voto, aportes ni creación.
4. **Privacidad visible en las ausencias.** No se muestran votos ajenos, autores de preguntas, preguntas pendientes, recuentos de votos por candidato, distribución, desglose por persona, puntos ni ranking antes de finalizar. En la ronda activa solo se comparte el progreso agregado de participación que calcula el servidor (`progreso`: cuántos votantes congelados ya votaron sobre el total), sin identificar a nadie. Tampoco se muestran credenciales. El anfitrión ve exactamente lo mismo que el resto salvo sus controles de flujo y su propia identidad cuando es jugador.
5. **Interfaz en español y comprensible a distancia.** Todo texto visible está en español, con frases cortas, sin códigos técnicos ni nombres internos de fase o rol. Las etiquetas explican el estado y la siguiente acción; el color nunca es la única señal.
6. **Calma y control.** El avance es siempre manual en el podio, las acciones destructivas piden confirmación y el tiempo se presenta sin urgencia artificial. El movimiento se reduce o desaparece según la preferencia del dispositivo.

| Rol de sesión | Dispositivo previsto | Qué hace en la interfaz | Qué nunca ofrece la interfaz |
| --- | --- | --- | --- |
| Anfitrión jugador (`anfitrion_jugador`) | Móvil táctil | Crea, invita, aporta, vota y cambia su voto, pausa, reanuda, salta, cierra ronda ilimitada, avanza, finaliza | Votos ajenos, autores, preguntas pendientes, secretos ajenos |
| Anfitrión director (`anfitrion_director`) | Móvil táctil | Crea, invita, aporta, pausa, reanuda, salta, cierra ronda ilimitada, avanza, finaliza | Voto propio, candidatura, podio, clasificación, datos privados |
| Jugador invitado (`jugador`) | Móvil táctil | Entra por QR/URL/PIN, aporta, vota y cambia su voto, ve podio y clasificación final | Controles de flujo, votos ajenos, autores, datos pendientes |
| Observador (`observador`) | Televisión o pantalla a distancia | Entra por PIN y observa lobby, turno, pausa, espera, podio y final | Crear, votar, aportar, controles, identidad de jugador |

## Sistema visual y accesibilidad

### Tipografía y escala

La familia es la pila del sistema, sin fuentes externas ni peticiones de red: `system-ui, -apple-system, "Segoe UI", Roboto, "Noto Sans", sans-serif`. Los números de temporizador, porcentajes, posiciones y aciertos usan cifras tabulares (`font-variant-numeric: tabular-nums`). El PIN usa espaciado ligeramente abierto y una fuente monoespaciada del sistema para distinguir caracteres.

| Elemento | Móvil 360×800 | Televisión 1920×1080 | Reglas |
| --- | --- | --- | --- |
| Pregunta activa y pregunta del podio | 24–37 px, peso 1000, interlineado 1,1 | 52–77 px, peso 1000, interlineado 1,07 | Texto completo, sin puntos suspensivos ni recorte; ancho máximo 36 caracteres en móvil y 60 en TV; `overflow-wrap: anywhere`; altura flexible |
| Nombre de candidato o jugador | 16 px, peso 600, interlineado 1,25 | 28 px, peso 600, interlineado 1,25 | Hasta 24 caracteres; puede ocupar dos líneas; nunca se trunca |
| Texto general y botones | 16 px, interlineado 1,5 | 28 px, interlineado 1,5 | En móvil, campos con 16 px para evitar zoom automático; en TV, texto secundario mínimo 24 px |
| Etiqueta auxiliar y contador | 14 px, peso 500, interlineado 1,4 | 24 px, peso 500, interlineado 1,4 | Contraste de texto secundario; nunca es la única fuente de información |
| PIN de la sala | 32 px, monoespaciada, espaciado 0,08 em | 112 px, monoespaciada, espaciado 0,06 em | Seis caracteres `[A-Z0-9]{6}`, legibles a distancia en TV |
| Temporizador | 20 px, cifras tabulares | 56 px, cifras tabulares | En pausa se congela; en ronda ilimitada muestra «Sin límite» |
| Porcentaje del podio | 32 px, peso 1000, cifras tabulares | 77–102 px, peso 1000, cifras tabulares | Entero tal como lo envía el servidor, seguido de «%» |
| Posición, nombre y aciertos finales | 16 px; aciertos en cifras tabulares | 30 px; aciertos en cifras tabulares | Lista completa, también jugadores con 0 aciertos |

La pregunta admite hasta 200 caracteres según el contrato (recortados y con espacios colapsados por el servidor). En 360×800, una pregunta de 193 caracteres ocupa unas siete líneas a 24 px sin recortarse y desplaza la lista de candidatos, que se vuelve desplazable. En 1920×1080 ocupa tres o cuatro líneas a 52 px y cabe junto a los veinte candidatos. No se reduce dinámicamente el texto por debajo de la escala mínima ni se oculta el final de la pregunta.

### Color y contraste

La identidad Pegatinas vive en `web/src/pegatinas.css` y los colores base en `web/src/styles.css`. Se usa amarillo #ffdf41 en móvil y lavanda #bda4ff para el observador, con puntos suaves y tinta #211733. Las tarjetas de papel #fff9ec llevan contorno y sombra dura. El estado seleccionado combina rosa #ff99b8, marca y `aria-pressed`. Los 16 animales de `web/src/ilustraciones/` son SVG decorativos locales identificados por el ID estable de cada avatar. El nombre acompaña al dibujo.

En una transición desde la ronda, el podio entra después de los interrogantes. Los porcentajes iguales se revelan a la vez. En televisión el ganador único se sitúa en el centro de un podio de tres. El orden de lectura conserva el orden del servidor. Al cargar una sala que ya muestra resultados se omite la secuencia. El confeti es decorativo y no intercepta pulsaciones. Las preferencias de movimiento reducido se aplican también dentro de los SVG.

- El texto normal mantiene al menos 4,5:1 y los elementos de interfaz, bordes y texto grande al menos 3:1. Los estados deshabilitados siguen siendo legibles (texto secundario sobre superficie y borde visible) y se acompañan de una explicación textual cuando hace falta.
- El voto seleccionado no depende del color: lleva fondo `--rosa`, texto oscuro, borde grueso y una marca de verificación textual accesible. El estado de pausa lleva palabra («En pausa») e icono, no solo atenuación. Los errores llevan icono, texto y rol de alerta.
- El foco visible usa doble anillo: `box-shadow: 0 0 0 2px var(--fondo), 0 0 0 5px var(--foco)` o `outline: 3px solid var(--foco); outline-offset: 3px`, y nunca se elimina con `outline: none` sin sustituto. Funciona sobre fondo oscuro, sobre `--acento` y en modo de colores forzados.
- El podio usa el mismo color para porcentajes empatados y el mismo tratamiento visual; no se inventa un orden ni un desempate cromático.

### Foco, teclado y lectores de pantalla

- Todo control es un `button`, `a`, `input`, `textarea` o `select` nativo con nombre accesible en español; los candidatos son botones dentro de un grupo etiquetado «Elige a una persona» y exponen `aria-pressed` cuando hay voto propio.
- El orden de tabulación sigue el orden visual y de lectura: cabecera, pregunta, temporizador, contenido, controles. El foco solo se mueve automáticamente al abrir un diálogo o al desaparecer el elemento enfocado por un cambio de fase; en ese caso pasa al título de la nueva fase.
- Los diálogos de confirmación usan `<dialog>` o equivalente con `aria-modal="true"`, atraigan el foco, permitan cancelar con `Escape` o «Cancelar», devuelvan el foco al botón que los abrió y enfocan inicialmente la opción segura «Cancelar».
- Los errores de formulario se asocian al campo con `aria-describedby` y `aria-invalid`; los errores de comando se anuncian en una región `role="alert"` y no se autodestruyen si impiden continuar. Los cambios de fase y el resultado del podio se anuncian con `aria-live="polite"` una sola vez.
- El temporizador es `role="timer"` con actualización visual; no se anuncia cada segundo a lectores de pantalla. Solo se anuncia el cambio de fase y, si se desea, un aviso único al llegar a cero («El servidor está cerrando la ronda»). Los avatares son decorativos para el lector (`alt=""`) porque el nombre ya está en texto. El texto de pregunta y nombres se renderiza como texto plano, nunca como HTML.
- La interfaz admite zoom al 200 % y reflujo a una columna en móvil sin pérdida de contenido ni scroll horizontal. Las listas de candidatos, lobby y clasificación pueden desplazarse en vertical; el resto de la pantalla no usa scroll bidimensional.

### Movimiento reducido

Con `prefers-reduced-motion: reduce` activo:

- Se eliminan transiciones, animaciones de escala o desplazamiento, confeti, pulsos y barras animadas. Los cambios de podio y fase aparecen instantáneamente.
- La barra o el número del temporizador se actualizan por pasos discretos, sin animación continua; el estado de pausa no late.
- No hay desplazamientos automáticos de listas ni avisos parpadeantes. Los mensajes se muestran y se retiran sin movimiento.
- Aunque la preferencia no esté activa, no se usa destello, parpadeo rápido, animación que impida leer ni movimiento que tape la pregunta o los nombres. Ninguna información depende del movimiento.

### Avatares: aspectos, reacciones y sonido

`web/src/componentes/Avatar.tsx` y los estilos compartidos de `web/src/styles.css` y `web/src/pegatinas.css` dibujan las 16 siluetas locales con dos propiedades opcionales y desacopladas del servidor:

- **Aspectos progresivos y reversibles.** `aspecto` admite `feliz` (0), `tirita` (1), `ojo_morado` (2), `vendas` (3) y `alma` (4), o su número de nivel. Cada nivel añade una marca dibujada en SVG sobre la silueta, con formas distintas (tirita con punto central, anillo morado alrededor del ojo con marcas de hinchazón, dos vendas con rayado y pequeño fantasma saliendo de la cabeza) que no dependen solo del color. Al bajar de nivel desaparecen las marcas de los niveles superiores; nunca se añaden cifras, barras, medidores ni texto de daño. El avatar sigue oculto a lectores de pantalla (`aria-hidden`, `alt=""`) porque el nombre acompaña en texto.
- **Reacciones de un solo uso.** `reaccion="golpe"` hace entrar un palo desde arriba, muestra una estrella de impacto, aplasta un instante al avatar y lo rebota hasta su forma original. `reaccion="carino"` suelta corazones y retira las heridas del aspecto activo. Las capas de reacción terminarán invisibles (`pointer-events: none`) y no desplazan el diseño; `claveReaccion` permite repetir la misma reacción sin desmontar el avatar y `reaccion={null}` deja solo el aspecto persistente. No cubren caras ni controles de forma permanente. En el podio, `Podio.tsx` traduce `reaccion` del servidor a la reacción visual, retrasa su comienzo con la aparición de la entrada ganadora, acentúa el gesto cuando el apoyo visible es alto sin añadir texto ni cifras y describe la reacción en un texto solo para lectores de pantalla sin magnitudes.
- **Movimiento reducido.** Con `prefers-reduced-motion: reduce` no hay animaciones ni capas transitorias en movimiento: se muestra una viñeta estática pequeña en la esquina superior derecha (estrella de impacto o corazón), fuera del centro de la cara y con `pointer-events: none`, y el cariño retira las heridas de inmediato. La viñeta no depende solo del color. En el podio la reacción aparece igualmente como viñeta estática sobre cada líder visible, sin repetir el impacto al reconectar.
- **Sonido cómico silenciable.** `web/src/sonido.ts` sintetiza con Web Audio el golpe y el cariño, sin recursos externos ni peticiones de red, y lee/guarda la preferencia en almacenamiento local. La portada ofrece el botón «Sonido cómico: activado/silenciado» (`aria-pressed`, texto explícito, icono de altavoz con o sin ondas) para silenciarlo; si `AudioContext` no existe, la creación o reanudación falla por bloqueo del navegador, el sonido devuelve silencio sin lanzar errores y la animación continúa.
- **Portada interactiva.** En `web/src/pantallas/Inicio.tsx`, cada toque en el fondo de la portada, incluidos los márgenes de escritorio, avanza un estado solo local en memoria (sin almacenamiento ni cifras ni indicadores de vida) que se reinicia al recargar. El título pasa por «Sin Rencores.», «Sin Rencores..», «Sin Rencores...» y «Sin Rencores...?»; cada toque alterna zorro, gato y rana, aplica `reaccion="golpe"`, sube un nivel de deterioro visual al avatar golpeado hasta `alma` y lanza el sonido cómico si está activo. Al cuarto toque los tres avatares muestran cejas de desconfianza (`desconfianza`) y, al insistir desde el quinto, aparece «¿Pero tú qué problema tienes?». Quedan excluidos los enlaces, controles, gestos de desplazamiento y eventos duplicados. En 320 px el título reserva el espacio de su variante más larga y la queja tiene un hueco fijo para evitar saltos y desbordamiento; con movimiento reducido el golpe se queda en la viñeta estática y la desconfianza es un trazo fijo.

### Objetivos táctiles, márgenes y composición

**Móvil 360×800 (orientación vertical prioritaria).**

- Márgenes laterales de 16 px (contenido de 328 px) y respeto de `env(safe-area-inset-top/bottom/left/right)`.
- Botones y controles táctiles de al menos 44×44 px; las acciones principales («Crear sala», «Iniciar partida», «Siguiente», «Reanudar», «Finalizar partida») miden 56 px de alto; cada candidato es una tarjeta-botón de al menos 64 px de alto, con 8 px de separación entre objetivos.
- La lista de candidatos se presenta en dos columnas y se desplaza dentro de la pantalla; con 20 personas hay 10 filas, todas en el DOM y alcanzables. La barra inferior fija muestra el voto propio y la acción principal, con relleno inferior suficiente para no tapar la última fila. El contenedor desplazable de candidatos tiene 8 px de relleno interior para que el anillo de foco visible (3 px de grosor más 3 px de separación) no se recorte en los bordes.
- Los controles secundarios del anfitrión se agrupan en una hoja inferior («Más opciones») para no reducir los botones táctiles ni llenar la pantalla. Las etiquetas de estado y errores quedan dentro del área visible al foco.
- No se depende de hover ni de pulsación larga. Campos y botones ocupan el ancho disponible y las etiquetas van siempre visibles encima del campo.

**Televisión 1920×1080 (a distancia).**

- Margen seguro del 5 %: 96 px a izquierda y derecha y 54 px arriba y abajo, para un área útil de 1728×972 px. Nada esencial entra en la zona de overscan.
- La composición se centra y no depende de que alguien toque la pantalla: sin botones de dirección, sin voto, sin aportes y sin formularios de creación. El texto secundario no baja de 24 px; los nombres de candidatos, las posiciones y los aciertos no bajan de 26–30 px.
- En 1920×1080 el lobby distribuye los 20 participantes en cuatro columnas y la clasificación en dos. Durante el voto y la pausa, la televisión mantiene la marca, el temporizador, la pregunta y el progreso agregado. La lista de candidatos se conserva para lectores de pantalla. La selección se hace desde el móvil.
- La pantalla de la TV no muestra controles de anfitrión en ninguna fase. El botón «Iniciar partida», los controles de pausa o cierre, los formularios de creación y el compositor de preguntas no forman parte del DOM de la sesión observadora.

### Preguntas protagonistas sin imponer tono

- La pregunta se coloca en la parte superior del contenido, con el mayor tamaño tipográfico activo, el mayor contraste y el ancho de lectura principal. En el podio se mantiene como encabezado del bloque, sin reducirla a una etiqueta.
- Se muestra íntegra y literal: no se recorta, no se resume, no se le añaden comillas, mayúsculas forzadas, emojis, signos de admiración ni etiquetas de dificultad o tema. El servidor ya la normaliza; el cliente no la reescribe.
- La paleta y los fondos son neutros alrededor de la pregunta. No hay marcos temáticos, ilustraciones de reacción ni mensajes del tipo «¡Qué buena pregunta!» o «¡A ver quién se atreve!».
- La interfaz no anticipa ni comenta el resultado del podio con juicios, y no muestra nombres, avatares o porcentajes fuera de las entradas que envía el servidor.

## Recorridos y esquemas

Los esquemas son mapas de zonas y contenido, no capturas pixel-perfect. `(avatar)` representa el avatar de la colección asociado a `nombre`; los textos entre corchetes son botones o campos. Las anotaciones fuera de los recuadros explican estados y condiciones del contrato.

Mapa general:

```text
Creación (móvil) ──> Lobby ──> Turno abierto ──> Podio (resultado) ──> Siguiente ──> Turno abierto
                        │            │  ▲                  │                         │
                        │            │  │                  └─> Finalizar ──> Finalizado
                        │            ▼  │
                        │          Pausa ─┘
                        │            │
                        │            ├─ Saltar pregunta ──> Turno abierto o Espera
                        │            └─ Finalizar ──> Finalizado
                        ├─ Iniciar partida ──> Turno abierto
                        └─ (sin pregunta / mínimo) ──> Espera de pregunta ──> Siguiente
```

### Creación (solo móvil)

La creación solo existe en móvil. En televisión no hay ruta ni botón para crearla. El formulario envía `POST /api/salas` con `modalidad`, `temporizador_s`, `perfil` si la modalidad es `anfitrion_jugador` y la configuración opcional `preguntas` (`fuente`: `catalogo`, `propias` o `mezcla`, con `propias` como texto de una pregunta por línea). El servidor responde `201` con `credencial` y `snapshot` de `lobby`; la credencial se guarda en almacenamiento privado y nunca se pinta.

```text
┌──────────────────────────────────────┐ 360×800
│ Sin Rencores                         │
│ ──────────────────────────────────── │
│ Crea una sala                        │
│ Solo se crea desde el móvil.         │
│                                      │
│ ¿Cómo participas?                    │
│ (●) Juego y dirijo                   │
│     Anfitrión jugador: vota, puede   │
│     ser candidato y aparece en el    │
│     podio y en la clasificación.     │
│ ( ) Solo dirijo                      │
│     Anfitrión director: no vota, no  │
│     es candidato ni aparece en la    │
│     clasificación.                   │
│                                      │
│ Perfil (solo si juegas)              │
│ Nombre  [ Héctor                 ]   │
│ Avatar  ((zorro)) (gato) (buho) ...  │
│         colección de la interfaz     │
│                                      │
│ Tiempo por ronda                     │
│ [15 s] [30 s●] [45 s] [60 s]         │
│ [ Sin límite ]   (30 s por defecto)  │
│                                      │
│ Preguntas                            │
│ (●) Catálogo del juego               │
│ ( ) Mis preguntas  ( ) Mezcla        │
│ Lista propia (solo propias o mezcla) │
│ [ Una pregunta por línea          ]  │
│ Cada pregunta: 3–200 caracteres;     │
│ las líneas vacías se ignoran.        │
│                                      │
│ [ Crear sala ]                       │
│ La sala caduca tras 30 min sin       │
│ actividad. El PIN y el enlace son    │
│ públicos; la credencial es privada.  │
└──────────────────────────────────────┘
```

- Modalidad obligatoria: `anfitrion_jugador` (con `perfil.nombre` y `perfil.avatar`) o `anfitrion_director` (sin `perfil` o `perfil: null`). Al elegir director se oculta el bloque de perfil y el envío no incluye perfil.
- Temporizador: 15, 30, 45, 60 segundos o `null` para ilimitado; 30 s preseleccionado. La opción «Sin límite» envía `null`.
- Preguntas: fuente `catalogo` (por defecto; puede omitirse `preguntas` o enviar `{"fuente":"catalogo"}`), `propias` (lista propia por líneas) o `mezcla` (lista propia primero y después el catálogo barajado). Con `propias` o `mezcla` se envía `{"fuente":"propias"|"mezcla","propias":"..."}` con una pregunta por línea; las líneas en blanco se ignoran y hace falta al menos una pregunta válida de 3–200 caracteres sin controles. La interfaz oculta el campo de lista si se elige `catalogo`, avisa si no hay ninguna línea con texto y muestra `entrada_invalida` si el servidor rechaza la configuración; nunca envía `propias` con `catalogo`.
- Nombre y avatar usan las mismas reglas del alta: nombre normalizado de 1 a 24 caracteres sin controles, avatar `[a-z0-9_-]{1,32}` de la colección. Los errores `entrada_invalida` y `formato_invalido` se muestran junto al campo o en el resumen del formulario.
- El botón se muestra en estado ocupado («Creando sala…») mientras espera el `201`, se deshabilita para evitar envíos duplicados y conserva los valores si hay error. Al recibir la respuesta se guarda `credencial` y se aplica el `snapshot` de `lobby`. El formulario tiene desplazamiento vertical en 360×800 cuando el teclado reduce el alto disponible; «Crear sala» sigue siendo alcanzable al final.

### Acceso

**Acceso de jugador (móvil, por QR, URL pública o PIN).** El QR impreso o compartido codifica `sala.url_publica` (`/j/{pin}`), sin credenciales. La pantalla de acceso también permite escribir el PIN a mano. El alta envía `POST /api/salas/{pin}/jugadores` con `nombre` y `avatar`.

```text
┌──────────────────────────────────────┐ 360×800
│ Sin Rencores                         │
├──────────────────────────────────────┤
│ Entrar en la partida                 │
│ PIN  [ K7M2QX                    ]   │
│ (precargado desde /j/K7M2QX)         │
│                                      │
│ Nombre  [ Carlos                 ]   │
│ Avatar  ((gato)) (zorro) (buho) ...  │
│         colección de la interfaz     │
│                                      │
│ [ Entrar como jugador ]              │
│                                      │
│ La partida puede estar en curso: si  │
│ entras tarde no votas en la ronda    │
│ actual, pero sí en la siguiente.     │
└──────────────────────────────────────┘
```

- El alta se admite en `lobby`, `turno_abierto`, `pausa`, `resultado` y `espera_pregunta` si hay plaza y el nombre no está duplicado. Con 20 plazas ocupadas se muestra `sala_llena`; nombre repetido, `nombre_duplicado`; partida terminada, `partida_finalizada`; PIN inexistente o sala caducada, `sala_no_encontrada`.
- Si el alta ocurre durante `turno_abierto` o `pausa`, la interfaz muestra la ronda activa en modo de solo lectura para votar: los candidatos no son interactivos, aparece el aviso «Entraste tarde: en esta ronda no votas; sí en la siguiente», `tu.puede_votar` es `false` y el alta no aparece en `ronda.candidatos`. Sí puede aportar preguntas.
- La respuesta `201` trae `credencial` y `snapshot`; la credencial se guarda asociada al PIN y el snapshot decide la pantalla (`lobby`, turno, pausa, resultado o espera).
- Si el dispositivo ya tiene una credencial guardada para ese PIN, al abrir `/j/{pin}` o la pantalla de acceso se intenta primero la reanudación descrita en [Reconexión](#reconexión) y no se ofrece un alta nueva mientras siga siendo válida.

**Acceso de TV (observador, por PIN).** La TV no pide nombre ni avatar, no muestra opción de crear ni de jugar y no tiene controles de anfitrión. Envía `POST /api/salas/{pin}/observadores` con `{}` y, si se abre desde el menú de PIN de la TV, la terminal admite un teclado en pantalla navegable con mando.

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│                                                                              │
│                              Sin Rencores                                    │
│                                                                              │
│                    Ver la partida en la televisión                           │
│                                                                              │
│                  Introduce el PIN de 6 caracteres                            │
│                                                                              │
│          ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │
│          │   K    │ │   7    │ │   M    │ │   2    │ │   Q    │ │   X    │   │
│          └────────┘ └────────┘ └────────┘ └────────┘ └────────┘ └────────┘   │
│                                                                              │
│                         [ Entrar como TV ]                                   │
│                                                                              │
│        Teclado en pantalla para mando sin letras: A B C ... 0 1 ...          │
│                                                                              │
│                    Solo lectura · Sin voto ni aportes                        │
└──────────────────────────────────────────────────────────────────────────────┘
```

- La TV no ofrece «Crear sala», nombre, avatar, voto ni aportes. Si la sala no existe o caducó muestra `sala_no_encontrada`; si la partida ya terminó, `partida_finalizada` y no permite entrar. En `finalizado` solo puede reanudar una sesión observadora ya existente.
- La credencial del observador también es privada y se guarda en la TV; a partir de ahí la sesión recibe snapshots con `tu.rol = "observador"`, `tu.controles = null`, `tu.puede_aportar = false` y sin identidad de jugador.

### Lobby (sala de espera)

El lobby es la única fase con `lobby.jugadores`. Muestra el PIN, la URL pública y el QR derivado de `sala.url_publica` para que entren jugadores; el QR se genera localmente en el navegador con la URL absoluta (origen actual + ruta `/j/{pin}`, sin query, hash ni credenciales) y el botón «Copiar enlace» copia la ruta pública con alternativa manual visible de PIN y enlace. La lista viene ordenada por orden de entrada y marca con «Anfitrión» al jugador cuyo `anfitrion` es `true`; conserva la fila de jugadores desconectados, pero `tu.controles.iniciar` refleja solo jugadores activos. El anfitrión director no aparece en la lista ni ocupa plaza; los observadores tampoco.

```text
┌──────────────────────────────────────┐ 360×800
│ Sin Rencores            Anfitrión    │
├──────────────────────────────────────┤
│ Sala de espera                       │
│ PIN  K7M2QX        [ Copiar enlace ] │
│ ┌────────┐  /j/K7M2QX                │
│ │ Código │  El QR abre el alta de    │
│ │   QR   │  jugador; sin credenciales│
│ └────────┘                           │
│                                      │
│ Participantes · 20/20                │
│ ┌──────────────────────────────────┐ │
│ │ (zorro) Héctor        Anfitrión  │ │
│ │ (gato) Ana                       │ │
│ │ (buho) Bruno                     │ │
│ │ (osa) Carla                      │ │
│ │ ... lista desplazable: 20 filas  │ │
│ └──────────────────────────────────┘ │
│ [ Aportar pregunta ]                 │
│ [ Iniciar partida ]                  │
└──────────────────────────────────────┘
```

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│ PIN K7M2QX                       Participantes · 20/20                       │
│ /j/K7M2QX                                                                    │
│                                                                              │
│ ┌───────────┐  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐   │
│ │  Código   │  │ (zorro)    │ │ (gato)     │ │ (buho)     │ │ (osa)      │   │
│ │    QR     │  │ Héctor     │ │ Ana        │ │ Bruno      │ │ Carla      │   │
│ └───────────┘  │ Anfitrión  │ │            │ │            │ │            │   │
│  /j/K7M2QX     ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐   │
│ Escanea        │ (lobo)     │ │ (conejo)   │ │ (pato)     │ │ (rana)     │   │
│ para jugar     │ Diego      │ │ Elena      │ │ Fabio      │ │ Gabi       │   │
│ o entra por    │            │ │            │ │            │ │            │   │
│ PIN.           ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐   │
│                │ (zebra)    │ │ (pulpo)    │ │ (tiburon)  │ │ (aguila)   │   │
│                │ Hugo       │ │ Irene      │ │ Jaime      │ │ Kira       │   │
│                │            │ │            │ │            │ │            │   │
│                ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐   │
│                │ (mapache)  │ │ (ciervo)   │ │ (ballena)  │ │ (tortuga)  │   │
│                │ Luis       │ │ Mabel      │ │ Nico       │ │ Olga       │   │
│                │            │ │            │ │            │ │            │   │
│                ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐   │
│                │ (panda)    │ │ (koala)    │ │ (leon)     │ │ (delfin)   │   │
│                │ Pablo      │ │ Quique     │ │ Rosa       │ │ Tania      │   │
│                │            │ │            │ │            │ │            │   │
└──────────────────────────────────────────────────────────────────────────────┘
```

- En móvil, el anfitrión y los jugadores ven el PIN y la lista; el anfitrión (jugador o director) ve «Iniciar partida» solo si `tu.controles.iniciar` es `true` (mínimo 3 jugadores, máximo 20). Si es `false`, no se muestra el botón y se indica que se necesitan al menos 3 jugadores. Los invitados ven «Esperando a que empiece la partida» y no tienen controles. El botón no se calcula por cuenta local: refleja `tu.controles.iniciar`.
- Con 20 jugadores la lista móvil se desplaza en vertical; en TV caben las 20 entradas en la rejilla. Si la modalidad es director, el director no ocupa ninguna celda y el contador cuenta solo jugadores; si es jugador, el anfitrión ocupa la primera celda.
- El compositor «Aportar pregunta» solo aparece si `tu.puede_aportar` es `true` (anfitrión jugador/director o jugador). En TV nunca aparece, ni el botón de iniciar, ni la lista de pendientes, ni el número de preguntas en cola.
- Si al pulsar «Iniciar partida» el servidor responde `minimo_jugadores`, `sin_pregunta_pendiente`, `fase_invalida` o `permiso_denegado`, se muestra su mensaje en español y se mantiene el estado real del snapshot.

### Votación (turno abierto)

La votación muestra la pregunta completa, el número de ronda, el temporizador y los candidatos de `ronda.candidatos` en orden de entrada. El voto es privado: solo el dispositivo que votó conoce su selección mediante `tu.voto`; la TV y el resto no ven marcas ni recuentos por persona. La TV muestra además el progreso agregado de participación (`progreso.emitidos` de `progreso.total` votantes congelados) que calcula el servidor, sin desglose por persona ni por candidato.

```text
┌──────────────────────────────────────┐ 360×800
│ Ronda 3                    ⏱ 00:24   │
├──────────────────────────────────────┤
│ Cuando el grupo lleva más de una     │
│ hora esperando y nadie se decide     │
│ por un restaurante, ¿quién suele     │
│ sacar el móvil, proponer una         │
│ opción concreta y ponerse en         │
│ marcha aunque el resto siga          │
│ dudando?                             │
├──────────────────────────────────────┤
│ Elige a una persona                  │
│ ┌────────────────┐ ┌────────────────┐│
│ │ (zorro) Héctor │ │ (gato) Ana  ✓  ││
│ ├────────────────┤ ├────────────────┤│
│ │ (buho) Bruno   │ │ (osa) Carla    ││
│ ├────────────────┤ ├────────────────┤│
│ │ (lobo) Diego   │ │ (conejo) Elena ││
│ └────────────────┘ └────────────────┘│
│      ↑ lista desplazable: 20 filas   │
├──────────────────────────────────────┤
│ Tu voto: Ana (privado) [Pausar] [···]│
└──────────────────────────────────────┘
```

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│ Ronda 3                                                           ⏱ 00:24    │
│                                                                              │
│  Cuando el grupo lleva más de una hora esperando y nadie se decide por un    │
│  restaurante, ¿quién suele sacar el móvil, proponer una opción concreta y    │
│  ponerse en marcha aunque el resto siga dudando?                             │
│                                                                              │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐  │
│  │  (zorro)   │ │   (gato)   │ │   (buho)   │ │   (osa)    │ │   (lobo)   │  │
│  │  Héctor    │ │   Ana      │ │   Bruno    │ │   Carla    │ │   Diego    │  │
│  └────────────┘ └────────────┘ └────────────┘ └────────────┘ └────────────┘  │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐  │
│  │  (conejo)  │ │   (pato)   │ │   (rana)   │ │  (zebra)   │ │  (pulpo)   │  │
│  │  Elena     │ │   Fabio    │ │   Gabi     │ │   Hugo     │ │   Irene    │  │
│  └────────────┘ └────────────┘ └────────────┘ └────────────┘ └────────────┘  │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐  │
│  │ (tiburon)  │ │  (aguila)  │ │ (mapache)  │ │  (ciervo)  │ │ (ballena)  │  │
│  │  Jaime     │ │   Kira     │ │   Luis     │ │   Mabel    │ │   Nico     │  │
│  └────────────┘ └────────────┘ └────────────┘ └────────────┘ └────────────┘  │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐  │
│  │ (tortuga)  │ │  (panda)   │ │  (koala)   │ │  (leon)    │ │  (delfin)  │  │
│  │  Olga      │ │   Pablo    │ │   Quique   │ │   Rosa     │ │   Tania    │  │
│  └────────────┘ └────────────┘ └────────────┘ └────────────┘ └────────────┘  │
│                                                                              │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

- En móvil, el botón del candidato muestra avatar y nombre; al tocarlo envía `votar` si no hay `tu.voto` para `ronda.id`, o `cambiar_voto` si ya lo hay y elige otro candidato. Tocar el candidato ya seleccionado no cambia nada. Los candidatos son botones dentro del grupo «Elige a una persona», con `aria-pressed` cuando hay voto propio confirmado; el candidato propio se marca con «Tú» y se puede elegir como autovoto. El estado seleccionado solo se pinta cuando llega el snapshot con `tu.voto`; mientras tanto se muestra «Enviando…» y los botones quedan a la espera del acuse sin presentar el voto como confirmado. Un error del servidor se anuncia en la tarjeta del voto sin marcar la elección. Antes de votar se muestra «Aún no has votado.»; en pausa, «No has votado en esta ronda.» o «Tu voto guardado: Nombre (privado)» si ya votó.
- El anfitrión jugador comparte exactamente la misma papeleta que un jugador invitado, incluido el autovoto; además ve «Cerrar ronda» si `tu.controles.cerrar_ronda` es true (ronda ilimitada abierta) y su barra de dirección cuando corresponda. El anfitrión director no tiene papeleta: ve los candidatos en solo lectura y el progreso agregado.
- `tu.puede_votar` decide si los botones están habilitados. En `turno_abierto` temporizado, el temporizador se pinta a partir de `plazo.vence_en`, `plazo.restante_ms` y `hora_servidor`; al llegar la cuenta a cero se muestra «Cerrando…» y se espera el snapshot del servidor sin cerrar nada localmente ni recalcular `puede_votar`. En ronda ilimitada (`plazo.tipo = "ilimitado"`, `vence_en = null`, `restante_ms = null`) se muestra «Sin límite».
- Un alta tardía durante `turno_abierto` o `pausa` ve la pregunta y los candidatos con los botones deshabilitados, el aviso «Entraste tarde: en esta ronda no votas; sí en la siguiente», «Sin voto en esta ronda.» y conserva el compositor «Aportar pregunta» si `tu.puede_aportar` es true. No aparece en `ronda.candidatos` ni incrementa `progreso.total`.
- La TV observadora muestra la pregunta completa con la tipografía mayor, el plazo (o «Sin límite» / tiempo congelado en pausa), el progreso agregado «N de M han votado» con barra accesible y los candidatos en tarjetas pasivas en rejilla de cinco columnas, sin botones, marcas de voto, inputs, enlaces ni controles. En pausa muestra «En pausa» y conserva el progreso congelado; nunca ve el desglose por persona ni el voto ajeno.
- En ronda ilimitada, el anfitrión ve «Cerrar ronda» cuando `tu.controles.cerrar_ronda` es `true`; en temporizada ese control no existe en la interfaz y el servidor rechazaría `cerrar_ronda` con `fase_invalida`.
- El botón «Más opciones» del anfitrión (y la barra equivalente en todas las fases) contiene «Saltar pregunta» y «Finalizar partida» según `tu.controles.saltar` y `tu.controles.finalizar`; saltar y finalizar piden confirmación en diálogo y para el jugador y la TV no existe barra de anfitrión. El compositor «Aportar pregunta» está disponible si `tu.puede_aportar` es `true`, también durante la votación.
- Si un alta tardía entra en esta fase, ve la pregunta y los candidatos pero `tu.puede_votar = false`, no aparece en `ronda.candidatos` y no tiene botones de voto activos. La TV ve exactamente la misma pregunta y los mismos candidatos en tarjetas pasivas, sin marcas, sin voto y sin controles.

### Pausa

La pausa es un subestado de la ronda activa: la fase es `pausa`, `pausa.activa = true`, `plazo.vence_en = null` y, si era temporizada, `plazo.restante_ms` muestra el tiempo congelado. La pregunta y los candidatos siguen visibles, pero no se vota; `tu.voto` se conserva en el móvil del votante.

```text
┌──────────────────────────────────────┐ 360×800
│ Ronda 3                    EN PAUSA  │
├──────────────────────────────────────┤
│ Cuando el grupo lleva más de una     │
│ hora esperando y nadie se decide     │
│ por un restaurante, ¿quién suele     │
│ sacar el móvil, proponer una         │
│ opción concreta y ponerse en         │
│ marcha aunque el resto siga          │
│ dudando?                             │
│                                      │
│ Tiempo congelado            ⏸ 00:07  │
│ La votación está en pausa. Los       │
│ votos emitidos se conservan.         │
│                                      │
│ (candidatos deshabilitados)          │
├──────────────────────────────────────┤
│ [Reanudar] [···]   [Aportar pregunta]│
└──────────────────────────────────────┘
```

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│                                                                              │
│  Ronda 3 · EN PAUSA                                          ⏸ 00:07         │
│                                                                              │
│  Cuando el grupo lleva más de una hora esperando y nadie se decide por un    │
│  restaurante, ¿quién suele sacar el móvil, proponer una opción concreta y    │
│  ponerse en marcha aunque el resto siga dudando?                             │
│                                                                              │
│  La votación está en pausa. Los votos emitidos se conservan.                 │
│                                                                              │
│  [rejilla de candidatos atenuada, sin votos ni marcas; sin controles]        │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

- El tiempo se muestra congelado con `plazo.restante_ms`; en ronda ilimitada la pausa no tiene cuenta atrás y se indica «En pausa». Al reanudar, el servidor devuelve `turno_abierto` con un `vence_en` nuevo si era temporizada y el móvil retoma la cuenta sin descontar el tiempo de pausa.
- Los candidatos quedan deshabilitados para todos (`tu.puede_votar = false`); en el móvil del votante se ve «Tu voto guardado: Ana (privado)» a partir de `tu.voto`. La TV no tiene identidad ni voto y no muestra interacción alguna.
- El anfitrión ve «Reanudar» y agrupa «Saltar pregunta» y «Finalizar partida» en «Más opciones», según `tu.controles.reanudar`, `tu.controles.saltar` y `tu.controles.finalizar`; saltar y finalizar piden confirmación en diálogo. No se ofrece «Cerrar ronda» en pausa. El compositor de preguntas sigue disponible para quienes tienen `tu.puede_aportar = true`.
- Si llega `turno_en_pausa` por una acción enviada con un snapshot anterior, se muestra el mensaje del servidor y se deja de ofrecer la acción hasta el siguiente snapshot; no se reintenta en bucle.

### Espera de pregunta (cola vacía)

En `espera_pregunta` no hay ronda activa, ni resultado, ni plazo, ni lobby, ni clasificación: `ronda`, `resultado`, `plazo`, `lobby` y `clasificacion` son `null`. La interfaz no puede mostrar participantes, número de preguntas pendientes ni la próxima pregunta. Solo muestra la espera, permite aportar si `tu.puede_aportar` y ofrece al anfitrión «Siguiente» si `tu.controles.siguiente` es `true`.

```text
┌──────────────────────────────────────┐ 360×800
│ Sin Rencores                         │
├──────────────────────────────────────┤
│              ⏳                       │
│      Esperando la siguiente          │
│             pregunta                 │
│                                      │
│ El anfitrión decidirá cuándo         │
│ continuar. Puedes aportar una        │
│ pregunta; se guarda sin tu nombre.   │
│                                      │
│ [ Aportar pregunta ]                 │
│                                      │
│ (solo anfitrión, si controles:       │
│  [ Siguiente ]  [ Finalizar ])       │
└──────────────────────────────────────┘
```

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│                                                                              │
│                                                                              │
│                        Esperando la siguiente pregunta                       │
│                                                                              │
│              La partida continuará cuando el anfitrión lo indique.           │
│                                                                              │
│                                                                              │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

- La TV solo muestra la espera, sin controles ni compositor. El jugador invitado ve la espera y puede aportar; el anfitrión ve además «Siguiente» únicamente cuando `tu.controles.siguiente` es `true` (hay pregunta disponible y al menos 3 jugadores activos) y «Finalizar» según `tu.controles.finalizar`. Si `tu.controles.siguiente` es `false`, el anfitrión ve una explicación neutra de que hacen falta al menos 3 jugadores activos y una pregunta disponible, que puede aportar una pregunta o esperar y que también puede finalizar la partida; nunca se le dice cuál de las dos condiciones falta.
- No se muestra «No quedan preguntas» como dato ni un contador de cola: la espera puede deberse a que falten preguntas o a que no haya 3 jugadores activos, y el snapshot no expone cuál de las dos cosas ocurre. El texto es neutro y la interfaz confía en `tu.controles.siguiente`; si el servidor responde `sin_pregunta_pendiente` o `minimo_jugadores`, se muestra su mensaje.
- Tras enviar una aportación no se abre la ronda por sí sola ni se pinta un aviso de «siguiente pregunta». Solo se confirma el envío y, cuando el servidor habilite `tu.controles.siguiente`, el botón del anfitrión se activa.

### Podio (resultado)

En `resultado` el snapshot contiene únicamente `resultado.pregunta` y `resultado.podio`, una lista de hasta tres entradas con `nombre`, `avatar` y `porcentaje`. El podio no incluye votos, total de votos, abstenciones, distribución, puntos, autores, número de ronda ni participantes fuera del top 3. Si hubo cero votos, `podio` es `[]`: se muestra la pregunta y una indicación neutra de que no hubo votos, sin nombres ni porcentajes inventados.

```text
┌──────────────────────────────────────┐ 360×800
│                                      │
│ Cuando el grupo lleva más de una     │
│ hora esperando y nadie se decide     │
│ por un restaurante, ¿quién suele     │
│ sacar el móvil, proponer una         │
│ opción concreta y ponerse en         │
│ marcha aunque el resto siga          │
│ dudando?                             │
│                                      │
│ ┌──────────────────────────────────┐ │
│ │ (gato) Ana                   25 %│ │
│ ├──────────────────────────────────┤ │
│ │ (buho) Bruno                 25 %│ │
│ ├──────────────────────────────────┤ │
│ │ (osa) Carla                  25 %│ │
│ └──────────────────────────────────┘ │
│                                      │
│ [ Aportar pregunta ]                 │
│ [ Siguiente ] [ Finalizar ]          │
└──────────────────────────────────────┘
```

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│                                                                              │
│  Cuando el grupo lleva más de una hora esperando y nadie se decide por un    │
│  restaurante, ¿quién suele sacar el móvil, proponer una opción concreta y    │
│  ponerse en marcha aunque el resto siga dudando?                             │
│                                                                              │
│        ┌────────────────────┐  ┌────────────────────┐  ┌────────────────────┐│
│        │       (gato)       │  │       (buho)       │  │       (osa)        ││
│        │        Ana         │  │       Bruno        │  │       Carla        ││
│        │       25 %         │  │       25 %         │  │       25 %         ││
│        └────────────────────┘  └────────────────────┘  └────────────────────┘│
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

- El ejemplo muestra un empate múltiple: cuatro candidatos empatados a la cabeza con sendos porcentajes del 25 %; el podio público muestra como máximo las tres primeras entradas por orden de entrada (Ana, Bruno y Carla) y no muestra nombres, avatares ni porcentajes de la cuarta ni de ningún otro participante. Los porcentajes se muestran tal como llegan, sin sumar 100 ni recalcular; varios empatados muestran el mismo porcentaje.
- El bloque del podio contiene exclusivamente la pregunta, los nombres, los avatares y los porcentajes de las entradas recibidas. Las acciones del anfitrión («Siguiente», «Finalizar») y el compositor de preguntas están fuera del bloque del podio; los jugadores solo ven el compositor si `tu.puede_aportar` es `true`; la TV no ve ningún control ni compositor. El podio no se reordena en cliente: se respeta el orden de `resultado.podio`.
- El avance nunca es automático. El anfitrión ve «Siguiente» según `tu.controles.siguiente` y «Finalizar» según `tu.controles.finalizar`. Pulsar «Siguiente» quita el podio al llegar el snapshot siguiente; si no hay pregunta pendiente se pasa a `espera_pregunta`. La TV espera y no avanza nada.

### Final (finalizado)

`finalizado` es terminal y de solo lectura. La clasificación se muestra solo aquí y es idéntica para los cuatro roles: entradas con `posicion`, `nombre`, `avatar` y `aciertos`, ordenadas por aciertos descendentes y, en empate, por orden de entrada. Los empates comparten posición. Incluye a todos los jugadores que entraron (anfitrión jugador, altas tardías y desconectados), incluso con 0 aciertos; excluye al anfitrión director y a los observadores. No hay controles, no se puede aportar, votar ni volver a una ronda, y no se ofrece revancha en la misma sala.

```text
┌──────────────────────────────────────┐ 360×800
│ Sin Rencores                         │
│ ──────────────────────────────────── │
│ Partida finalizada                   │
│ Clasificación final · 20 jugadores   │
│ Ganadores: Ana, Bruno                │
│ Pos.  Jugador               Aciertos │
│ ┌──────────────────────────────────┐ │
│ │ 1.º  (gato) Ana             4    │ │
│ │ 1.º  (buho) Bruno           4    │ │
│ │ 3.º  (osa) Carla            3    │ │
│ │ 3.º  (lobo) Diego           3    │ │
│ │ 5.º  (zorro) Héctor         2    │ │
│ │ ... lista desplazable: 20 filas  │ │
│ └──────────────────────────────────┘ │
│                                      │
│ Sala en solo lectura. No hay más     │
│ rondas ni revancha en esta sala.     │
│ [ Salir al inicio ]                  │
└──────────────────────────────────────┘
```

```text
┌──────────────────────────────────────────────────────────────────────────────┐ 1920×1080
│ Partida finalizada · Clasificación final · Ganadores: Ana, Bruno             │
│                                                                              │
│ Pos.  Avatar     Jugador  Aciertos      Pos.  Avatar     Jugador  Aciertos   │
│ 1.º   (gato)     Ana      4             10.º  (tiburon)  Jaime    0          │
│ 1.º   (buho)     Bruno    4             10.º  (aguila)   Kira     0          │
│ 3.º   (osa)      Carla    3             10.º  (mapache)  Luis     0          │
│ 3.º   (lobo)     Diego    3             10.º  (ciervo)   Mabel    0          │
│ 5.º   (zorro)    Héctor   2             10.º  (ballena)  Nico     0          │
│ 5.º   (conejo)   Elena    2             10.º  (tortuga)  Olga     0          │
│ 7.º   (pato)     Fabio    1             10.º  (panda)    Pablo    0          │
│ 7.º   (rana)     Gabi     1             10.º  (koala)    Quique   0          │
│ 7.º   (zebra)    Hugo     1             10.º  (leon)     Rosa     0          │
│ 10.º  (pulpo)    Irene    0             10.º  (delfin)   Tania    0          │
│                                                                              │
│ Solo lectura · La sala caducará tras 30 minutos sin actividad                │
│ [ Salir al inicio ]                                                          │
└──────────────────────────────────────────────────────────────────────────────┘
```

- Las filas salen en el orden de `clasificacion`. La interfaz no reordena ni desempata por su cuenta, muestra la posición compartida y los aciertos enteros. Con 20 jugadores hay scroll vertical en el móvil y dos columnas de 10 en la TV.
- Las filas con `posicion = 1` se destacan y se resumen como «Ganador: Nombre» o «Ganadores: Nombre A, Nombre B»; el cliente no calcula el empate ni los aciertos, solo usa las posiciones y los aciertos del servidor. Si el servidor da la posición 1 a varias personas, todas figuran como ganadoras; no hay medallas, premios ni porcentajes de acierto añadidos.
- La cabecera «Partida finalizada» y el contador de jugadores derivan de la fase y de `clasificacion`; no se muestran el antiguo podio, puntos de ronda, votos ni controles. La TV no muestra botones de juego; en `finalizado` ofrece el mismo enlace «Salir al inicio» que el móvil. El anfitrión director y los observadores no figuran en la lista.
- «Salir al inicio» es un enlace de navegación, no un comando de juego: cierra el WebSocket, borra la credencial local de ese PIN y vuelve a `/`; no reutiliza nombre, avatar ni identidad en otra sala y no reabre ni modifica la sala, que sigue existiendo hasta caducar. No se ofrece revancha.
- Una recarga o reconexión en esta fase restaura la misma clasificación con la credencial privada; cualquier comando posterior recibe `partida_finalizada`. Al vencer los 30 minutos de inactividad la sala desaparece y la siguiente petición responde `sala_no_encontrada` (o cierre `4404`).

## Matriz de visibilidad por rol y fase

Todos los roles reciben siempre los campos públicos comunes: `tipo`, `revision`, `hora_servidor`, `fase`, `sala` (`pin`, `modalidad`, `temporizador_s`, `url_publica`) y `pausa` (`activa`, `desde`). En `turno_abierto` y `pausa` reciben además el mismo `progreso` agregado (`emitidos` y `total`) para todos los roles, sin desglose por persona. Las filas de abajo concretan el contenido público de fase y el objeto `tu` propio; la interfaz nunca muestra campos que no estén en su proyección.

| Fase | Anfitrión jugador | Anfitrión director | Jugador invitado | Observador (TV) |
| --- | --- | --- | --- | --- |
| `lobby` | `lobby.jugadores` (se incluye a sí mismo con `anfitrion: true`); `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `iniciar` según 3–20 jugadores y el resto en `false` | `lobby.jugadores` con los invitados (él no aparece); `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` iguales a los del anfitrión jugador | `lobby.jugadores`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `lobby.jugadores` y `sala.pin`; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles = null` |
| `turno_abierto` | `ronda` (id, número, pregunta, candidatos); `plazo`; `tu.jugador` propio; `tu.voto` propio si ya votó; `puede_votar` según elegibilidad y plazo; `puede_aportar = true`; `controles` con `pausar`, `saltar`, `cerrar_ronda` (solo ilimitada) y `finalizar` | `ronda` y `plazo`; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `pausar`, `saltar`, `cerrar_ronda` (solo ilimitada) y `finalizar` | `ronda` y `plazo`; `tu.jugador` propio; `tu.voto` propio si ya votó; `puede_votar` según elegibilidad y plazo (alta tardía: `false`); `puede_aportar = true`; `controles = null` | `ronda` y `plazo`; `tu.jugador = null`; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles = null` |
| `pausa` | `ronda`; `plazo` con `restante_ms` congelado y `vence_en = null`; `pausa.activa = true` y `pausa.desde`; `tu.jugador` propio; `tu.voto` propio conservado; `puede_votar = false`; `puede_aportar = true`; `controles` con `reanudar`, `saltar` y `finalizar` | Igual que el anfitrión jugador con `tu.jugador = null` y `tu.voto = null` | `ronda` y `plazo` congelado; `pausa.activa = true`; `tu.jugador` propio; `tu.voto` propio conservado; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `ronda` y `plazo` congelado; `pausa.activa = true`; `tu` sin identidad ni acciones (`jugador`, `voto`, `controles` en `null`; `puede_votar` y `puede_aportar` en `false`) |
| `resultado` | `resultado` (pregunta y podio top 3 con nombre, avatar y porcentaje); `plazo = null`, `lobby = null`, `ronda = null`, `clasificacion = null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `siguiente` y `finalizar` | Igual que el anfitrión jugador con `tu.jugador = null` y `tu.voto = null` | `resultado` (solo podio público); `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `resultado` (solo podio público); `tu` sin identidad ni acciones; no recibe puntos, votos totales ni clasificación |
| `espera_pregunta` | `lobby`, `ronda`, `resultado`, `plazo` y `clasificacion` en `null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles` con `siguiente` (solo si hay pregunta pendiente y ≥3 jugadores activos) y `finalizar` | Igual que el anfitrión jugador con `tu.jugador = null` | `lobby`, `ronda`, `resultado`, `plazo` y `clasificacion` en `null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = true`; `controles = null` | `lobby`, `ronda`, `resultado`, `plazo` y `clasificacion` en `null`; `tu` sin identidad ni acciones; espera sin controles |
| `finalizado` | `clasificacion` completa (posiciones y aciertos); `lobby`, `ronda`, `resultado` y `plazo` en `null`; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles` con todos los booleanos en `false` | `clasificacion` completa; `tu` sin identidad de jugador ni voto; `puede_votar = false`; `puede_aportar = false`; `controles` todos en `false`; el director no figura en la clasificación | `clasificacion` completa; `tu.jugador` propio; `tu.voto = null`; `puede_votar = false`; `puede_aportar = false`; `controles = null` | `clasificacion` completa; `tu` sin identidad ni acciones; solo lectura |

En `pausa` de ronda ilimitada, `plazo.tipo` sigue siendo `ilimitado` y tanto `vence_en` como `restante_ms` son `null`; no se pinta una cuenta atrás congelada inventada.

Reglas de visibilidad que la interfaz debe respetar:

- **Voto propio, nunca ajeno.** `tu.voto` solo se pinta en la sesión votante y solo durante `turno_abierto` o `pausa`. No existe lista ni mapa de votos ajenos; el resto de sesiones, incluida la del anfitrión, ven el mismo estado público sin marcas ni recuentos por persona.
- **Progreso agregado sin atribución.** `progreso` (`emitidos` y `total`) solo se presenta como avance agregado de participación; no se acompaña de nombres, candidatos ni marcas, no permite deducir el voto de nadie y queda congelado en pausa. Cambiar de voto no lo incrementa y un alta tardía no lo aumenta.
- **Autores y pendientes invisibles.** Los aportes no llevan autor en ningún snapshot ni confirmación. La interfaz no muestra lista de preguntas en cola, número de pendientes ni siguiente pregunta; solo la pregunta activa en `ronda` o `resultado`.
- **Ranking solo al final.** Durante lobby, turno, pausa, resultado y espera no hay puntos, aciertos, posiciones ni marcadores. El podio de `resultado` es público y agregado; `clasificacion` solo aparece en `finalizado`.
- **Sin credenciales visibles.** `credencial` solo llega en el cuerpo de creación o alta y se guarda en almacenamiento privado; no se pinta, no se copia a URL, QR, portapapeles ni consola, y no aparece en logs de la interfaz.
- **La TV no hereda privilegios.** Aunque la TV se abra en un dispositivo que antes fue anfitrión, la sesión observadora nace con `tu.rol = "observador"` y `tu.controles = null`. La interfaz no ofrece controles de anfitrión, voto, aportes ni creación en ninguna fase de TV.

## Matriz de acciones por rol y fase

Cada botón de la interfaz se muestra o habilita según el booleano correspondiente de `tu.controles` o `tu.puede_votar`/`tu.puede_aportar`; nunca se deduce del PIN, de la ruta o de una suposición local. Los botones de control del anfitrión solo se pintan cuando su booleano es `true`; los botones de candidato se pintan siempre con `ronda.candidatos` y quedan deshabilitados si `tu.puede_votar` es `false`; el compositor solo existe si `tu.puede_aportar` es `true`. El servidor vuelve a validar rol, fase y condiciones y rechaza sin cambiar el estado.

| Acción (comando) | Anfitrión jugador | Anfitrión director | Jugador invitado | Observador (TV) |
| --- | --- | --- | --- | --- |
| Crear sala (`POST /api/salas`) | Solo móvil; elige modalidad jugador y perfil | Solo móvil; elige modalidad director, sin perfil | No | No |
| Entrar / alta (`POST /jugadores` o `/observadores`) | No aplica tras crear; reanuda con su credencial | No aplica tras crear; reanuda con su credencial | Móvil, por QR/URL/PIN, si hay plaza y nombre libre | TV, por PIN, sin nombre ni avatar; no en `finalizado` |
| Aportar pregunta (`aportar_pregunta`) | Sí en lobby, turno abierto, pausa, resultado y espera si `puede_aportar` | Sí en las mismas fases si `puede_aportar` | Sí en las mismas fases si `puede_aportar` | No (`puede_aportar = false`) |
| Iniciar partida (`iniciar_partida`) | Lobby, solo si `controles.iniciar`; exige 3–20 | Lobby, solo si `controles.iniciar`; exige 3–20 (él no cuenta) | No | No |
| Votar / cambiar voto (`votar`, `cambiar_voto`) | Turno abierto, si `puede_votar` (incluido autovoto y alta tardía: false) | No; `puede_votar = false` | Turno abierto, si `puede_votar` (alta tardía de la ronda: false) | No |
| Pausar (`pausar`) | Turno abierto, si `controles.pausar` | Turno abierto, si `controles.pausar` | No | No |
| Reanudar (`reanudar`) | Pausa, si `controles.reanudar` | Pausa, si `controles.reanudar` | No | No |
| Saltar pregunta (`saltar_pregunta`) | Turno abierto o pausa, si `controles.saltar`; descarta sin puntos ni podio | Turno abierto o pausa, si `controles.saltar` | No | No |
| Cerrar ronda (`cerrar_ronda`) | Solo ronda ilimitada en turno abierto, si `controles.cerrar_ronda` | Solo ronda ilimitada en turno abierto, si `controles.cerrar_ronda` | No | No |
| Siguiente (`siguiente`) | Resultado, o espera si `controles.siguiente`; nunca avanza solo | Resultado, o espera si `controles.siguiente` | No | No |
| Finalizar (`finalizar`) | Turno abierto, pausa, resultado o espera si `controles.finalizar`; confirma en diálogo | Las mismas fases si `controles.finalizar`; confirma en diálogo | No | No |
| Ver/reanudar (`POST /reanudar`, WS `autenticar`) | Con su credencial privada | Con su credencial privada | Con su credencial privada | Con su credencial privada de observador |

- En `finalizado` todas las acciones de juego quedan apagadas para todos los roles: `puede_votar`, `puede_aportar` y los booleanos de `controles` están en `false` (o `controles` es `null` para jugador y observador). No se ofrece revancha ni reinicio; solo el enlace «Salir al inicio» cierra la sesión local sin alterar la sala.
- En `lobby`, `turno_abierto`, `pausa`, `resultado` y `espera_pregunta`, el compositor solo existe si `tu.puede_aportar` es `true`; los botones de control solo existen si `tu.controles` no es `null` y el booleano correspondiente es `true`. La TV nunca tiene `tu.controles` ni `tu.jugador`.
- Las acciones del anfitrión jugador conviven con su propia participación: puede votar como jugador y además pausar, saltar, avanzar o finalizar. El anfitrión director no tiene botones de voto ni de candidato, aunque vea la pregunta y los candidatos.

## Correspondencia con PROTOCOL

### Datos de pantalla y origen exacto

| Dato visible o usado en la interfaz | Origen en PROTOCOL | Regla de presentación |
| --- | --- | --- |
| Configuración de preguntas en la creación | Cuerpo de `POST /api/salas`: `preguntas.fuente` (`catalogo`, `propias`, `mezcla`) y `preguntas.propias` (texto, solo en `propias` o `mezcla`) | Solo se envía al crear; no viene de un snapshot ni se expone en proyecciones; `catalogo` puede omitir `preguntas`; `propias` exige al menos una línea válida de 3–200 caracteres |
| Pantalla activa y transición de fase | `snapshot.fase` (`lobby`, `turno_abierto`, `pausa`, `resultado`, `espera_pregunta`, `finalizado`) | El snapshot manda; no se navega a una fase por lógica local ni se muestran campos de otra fase |
| PIN y enlace público | `sala.pin` (`[A-Z0-9]{6}`) y `sala.url_publica` (`/j/{pin}`) | Se muestran y comparten; el QR se genera a partir de `sala.url_publica`; nunca contienen credenciales |
| Modalidad | `sala.modalidad` (`anfitrion_jugador` o `anfitrion_director`) | Se usa para explicar el rol en creación y lobby; no decide permisos en cliente |
| Temporizador configurado | `sala.temporizador_s` (`15`, `30`, `45`, `60` o `null`) | Opciones de creación con 30 s por defecto; en lobby se puede indicar el modo elegido; no se recalcula el plazo |
| Cuenta atrás y estado del plazo | `hora_servidor`; `plazo.tipo`, `plazo.vence_en`, `plazo.restante_ms` (solo en `turno_abierto` o `pausa`) | Solo presentación: se compensa el reloj local con `hora_servidor` para pintar la cuenta; no decide cierres, permisos ni `puede_votar`. En pausa se pinta `restante_ms` congelado y `vence_en = null`; en ilimitada (`tipo = "ilimitado"`, ambos `null`) se muestra «Sin límite» |
| Estado de pausa | `pausa.activa`, `pausa.desde`, `fase = "pausa"` | `activa` es `true` exactamente en `pausa`; se pinta «En pausa» y se conserva el voto propio; no se ofrece votar ni cerrar ronda |
| Jugadores del lobby | `lobby.jugadores[]`: `id`, `nombre`, `avatar`, `anfitrion` | Solo en `lobby`; se respeta el orden de entrada; «Anfitrión» si `anfitrion = true`; máximo 20; no incluye director ni observadores; el contador es la longitud de la lista |
| Identidad propia | `tu.jugador` (`id`, `nombre`, `avatar`) para anfitrión jugador y jugador; `null` para director y observador | Se usa para marcar la fila propia por `id` y para el perfil de lobby; nunca se muestran datos privados de otra sesión |
| Rol de la sesión | `tu.rol` (`anfitrion_jugador`, `anfitrion_director`, `jugador`, `observador`) | Decide qué chrome mostrar; los nombres internos de rol no se enseñan como texto de interfaz |
| Pregunta activa | `ronda.pregunta` en `turno_abierto`/`pausa`; `resultado.pregunta` en `resultado` | Texto literal, completo, sin truncar ni reinterpretar; se renderiza como texto plano |
| Número de ronda | `ronda.numero` (entero ≥ 1) | Se muestra «Ronda N» solo en `turno_abierto` o `pausa`; en `resultado` no existe `numero` y no se inventa |
| Candidatos de la ronda | `ronda.candidatos[]`: `id`, `nombre`, `avatar` | Orden de entrada; incluye solo a los jugadores congelados al abrir la ronda (no director, observadores ni altas tardías de esa ronda); no se ordena alfabéticamente |
| Voto propio | `tu.voto`: `{ronda_id, candidato_id}` o `null` | Solo existe en el snapshot de la sesión votante y solo en `turno_abierto` o `pausa`; se marca el candidato si `ronda_id` coincide con `ronda.id`; nunca hay votos ajenos |
| Elegibilidad para votar | `tu.puede_votar` (booleano), calculado por el servidor | Habilita o deshabilita los botones de candidato; `false` en pausa, en alta tardía, para director/observador y cuando el servidor considera que no procede |
| Progreso agregado de votación | `progreso.emitidos` y `progreso.total` en `turno_abierto`/`pausa`; `null` en el resto | Solo presentación agregada: «N de M han votado» y barra `progressbar` con nombre «Votos recibidos», `aria-valuenow`/`aria-valuemax`; sin desglose por persona ni por candidato; congelado en pausa; el cliente no lo recalcula |
| Elegibilidad para aportar | `tu.puede_aportar` (booleano) | Muestra u oculta el compositor; `false` para observador y en `finalizado`; el texto se envía como `aportar_pregunta` |
| Controles de anfitrión | `tu.controles`: `iniciar`, `pausar`, `reanudar`, `saltar`, `cerrar_ronda`, `siguiente`, `finalizar`; `null` para jugador y observador | Solo se pinta la barra de anfitrión si `tu.controles` no es `null`; cada botón sigue su booleano; `cerrar_ronda` solo existe si es `true` (ronda ilimitada); «Siguiente» en espera solo si es `true` |
| Resultado y podio | `resultado.pregunta`; `resultado.podio[]` con `nombre`, `avatar`, `porcentaje` (máximo 3; puede ser `[]`) | Solo en `resultado`; se respeta el orden recibido; `porcentaje` se pinta como entero con «%» sin normalizar; con `[]` no se inventan nombres ni porcentajes |
| Clasificación final | `clasificacion[]` con `posicion`, `nombre`, `avatar`, `aciertos` | Solo en `finalizado`; se respeta el orden; posiciones compartidas si empatan; las filas con `posicion = 1` se resumen como ganador o ganadores; incluye todos los jugadores con sus aciertos, también 0; idéntica para todos los roles; «Salir al inicio» cierra la sesión local y vuelve a `/` sin reutilizar identidad |
| Revisión | `revision` (entero ≥ 1) | No se pinta como dato de juego; se envía como `version` en el siguiente comando y se usa para descartar snapshots con revisión menor que la última aplicada |
| Credencial | `credencial` en la respuesta `201` de creación o alta; `Authorization: Bearer` en `reanudar`; primer frame `autenticar` en WS | Se guarda en almacenamiento privado asociada al PIN; no se pinta, ni se copia a URL/QR/historial/logs |

No forman parte de la interfaz porque no existen en las proyecciones: votos individuales ajenos, recuentos por candidato, distribución completa, desglose por persona, abstenciones, autores de preguntas, preguntas pendientes o siguiente pregunta, número de pendientes, puntos o ranking antes de `finalizado`, credenciales ajenas, `Authorization` y campos internos de la cola. El único agregado durante la ronda es `progreso` (`emitidos`/`total`), que no atribuye votos.

### Acciones y comandos emitidos

Todos los comandos se envían por el WebSocket autenticado con la forma `{ "tipo": "comando", "id", "nombre", "ronda_id", "version", "datos" }`. `id` es un identificador opaco nuevo por acción (`[A-Za-z0-9_-]{1,64}`), distinto de otros comandos y reutilizado exactamente igual solo al reintentar la misma acción; `version` es la última `revision` aplicada. `ronda_id` vale `ronda.id` en los comandos con alcance de ronda y `null` en los demás. Un comando aceptado devuelve primero `confirmacion` y después el `snapshot` nuevo (salvo el no-op de `cambiar_voto`, que confirma con la revisión actual sin snapshot nuevo); un rechazo devuelve `error` con `id`, `revision` y `reintentable` sin incrementar la revisión.

| Comando | Dónde se dispara en la interfaz | `ronda_id` | `datos` | Habilitación y efecto visible |
| --- | --- | --- | --- | --- |
| `iniciar_partida` | Botón «Iniciar partida» del anfitrión en lobby | `null` | `{}` | Solo si `tu.controles.iniciar`; al aceptar llega `turno_abierto` con pregunta, candidatos y plazo |
| `aportar_pregunta` | Compositor «Aportar pregunta» en lobby, turno, pausa, resultado y espera | `null` | `{"texto":"..."}` | Solo si `tu.puede_aportar`; texto normalizado de 3–200 caracteres; al aceptar se confirma el envío y se vacía el borrador; no abre ronda |
| `votar` | Toque en un candidato cuando no hay `tu.voto` para la ronda activa | `ronda.id` | `{"candidato_id":"j-..."}` | Solo en `turno_abierto` con `tu.puede_votar`; el snapshot propio pasa a mostrar `tu.voto`; el resto no ve la elección |
| `cambiar_voto` | Toque en otro candidato cuando `tu.voto` ya existe para la ronda activa | `ronda.id` | `{"candidato_id":"j-..."}` | Solo en `turno_abierto` con `tu.puede_votar`; sustituye el voto; mismo candidato es no-op confirmado sin snapshot nuevo |
| `pausar` | Botón «Pausar» del anfitrión en turno abierto | `ronda.id` | `{}` | Solo si `tu.controles.pausar`; llega `pausa` con tiempo congelado; no se ofrece en pausa |
| `reanudar` | Botón «Reanudar» del anfitrión en pausa | `ronda.id` | `{}` | Solo si `tu.controles.reanudar`; vuelve a `turno_abierto` con el mismo tiempo restante |
| `saltar_pregunta` | «Saltar pregunta» en el menú del anfitrión en turno abierto o pausa, tras confirmar | `ronda.id` | `{}` | Solo si `tu.controles.saltar`; consume la pregunta y descarta la ronda sin puntos ni podio; el siguiente snapshot abre otra ronda o pasa a `espera_pregunta` |
| `cerrar_ronda` | Botón «Cerrar ronda» del anfitrión solo en ronda ilimitada abierta | `ronda.id` | `{}` | Solo si `tu.controles.cerrar_ronda`; en temporizada no existe en la interfaz; al aceptar llega `resultado` |
| `siguiente` | Botón «Siguiente» del anfitrión en resultado o espera | `null` | `{}` | Solo si `tu.controles.siguiente`; quita el podio, abre la siguiente ronda o pasa a `espera_pregunta`; nunca es automático |
| `finalizar` | «Finalizar partida» en el diálogo de confirmación del anfitrión | `null` | `{}` | Solo si `tu.controles.finalizar` en turno, pausa, resultado o espera; al aceptar llega `finalizado` con la clasificación; en lobby no existe |

Operaciones HTTP y WebSocket:

| Operación | Uso en la interfaz | Cuerpo o cabecera | Respuesta que consume la interfaz |
| --- | --- | --- | --- |
| `POST /api/salas` | Formulario de creación móvil | `modalidad`, `temporizador_s`, `perfil` (obligatorio en jugador; omitido/null en director) y `preguntas` opcional (`fuente` `catalogo`/`propias`/`mezcla`; `propias` solo en las dos últimas) | `201` con `credencial` y `snapshot`; errores `400 entrada_invalida`/`formato_invalido` |
| `POST /api/salas/{pin}/jugadores` | Alta de jugador móvil por QR, URL o PIN | `nombre` y `avatar` | `201` con `credencial` y `snapshot`; errores `400`, `404 sala_no_encontrada`, `409 sala_llena`/`nombre_duplicado`/`partida_finalizada` |
| `POST /api/salas/{pin}/observadores` | Alta de TV por PIN | Objeto vacío `{}` | `201` con `credencial` y `snapshot` de rol `observador`; errores `400 formato_invalido`, `404 sala_no_encontrada`, `409 partida_finalizada` |
| `POST /api/salas/{pin}/reanudar` | Recuperar sesión guardada si el WS no está disponible o al volver | `Authorization: Bearer <credencial>`, sin cuerpo | `200` con `snapshot`; `401 credencial_invalida`, `404 sala_no_encontrada` |
| `GET /api/salas/{pin}/ws` | Canal de tiempo real tras crear, entrar o recuperar | Primer frame `{"tipo":"autenticar","credencial":"sr_..."}` | `snapshot`, `confirmacion` y `error`; cierres `4401`, `4404`, `4408`, `4409`, `1009`, `1013` o saturación |

La interfaz no usa `Authorization` en URL, no añade credenciales a `/j/{pin}`, no envía credenciales en cuerpos de `reanudar` y nunca registra en consola el contenido de credenciales, votos o textos de aportes.

## Estados, errores y reconexión

### Carga y estados transitorios

- **Carga inicial de una sala:** se muestra la marca, un esqueleto sobrio con `aria-busy="true"` y el texto «Recuperando sesión…» o «Conectando con la sala…». Si hay credencial guardada para ese PIN, se abre el WS y se envía `autenticar`; si el WS no está disponible, se intenta `POST /api/salas/{pin}/reanudar`. No se pinta contenido de juego hasta tener un snapshot.
- **Creación o alta:** el botón pasa a «Creando sala…» o «Entrando…», se deshabilita mientras hay una petición en curso y conserva el formulario si hay error. Al recibir `201` se guarda la credencial y se aplica el snapshot; no se muestra un estado intermedio inventado.
- **Envío de comando:** el botón afectado muestra estado ocupado y se evita duplicar el envío. El voto no se pinta como confirmado hasta el snapshot con `tu.voto`; para `votar` o `cambiar_voto` se indica «Enviando…» y, si la conexión se corta, se conserva el `id` para reenviar exactamente el mismo comando. Para `pausar`, `reanudar`, `saltar_pregunta`, `cerrar_ronda`, `siguiente` y `finalizar` se deshabilita mientras está en curso y se espera confirmación y snapshot.
- **Cambio de fase:** la interfaz cambia de pantalla cuando aplica un snapshot nuevo; no hay transiciones locales de lobby a turno, de turno a resultado ni de resultado a final. Al desaparecer un control enfocado se mueve el foco al título de la nueva vista.
- **Sin conexión:** un banner superior «Sin conexión. Reconectando…» mantiene visible el último contenido conocido, deshabilita los controles de envío y ofrece «Reintentar ahora» para relanzar la conexión de inmediato; deja de pintar una cuenta atrás que parezca fiable hasta recibir un snapshot fresco. La TV muestra el mismo aviso sin controles. No se usa un modal que tape la pregunta.
- **Errores de carga:** si no hay snapshot por `401` o `404`, se muestra la pantalla de acceso o de sala no encontrada descrita abajo; si es un fallo de red temporal, se reintenta con espera creciente y botón «Reintentar ahora». Los indicadores de carga no son la única señal: siempre hay texto en español.

### Errores

Los errores HTTP tienen el cuerpo uniforme `{"error":{"codigo","mensaje","reintentable"}}`; los errores de WebSocket tienen `{"tipo":"error","id","codigo","mensaje","revision","reintentable"}`. La interfaz muestra el `mensaje` en español tal como lo envía el servidor (sin sustituirlo por códigos técnicos ni traducirlo a otro idioma) y usa `codigo` y `reintentable` solo para decidir la presentación y si ofrecer reintento. Un error de comando no trae snapshot nuevo ni incrementa la revisión; `reintentable: false` no se reintenta automáticamente y `reintentable: true` solo se reintenta cuando cambia el estado que lo causó (o cuando la persona pulsa de nuevo con un comando nuevo; nunca en bucle).

| Código | Dónde aparece en la interfaz | Presentación y comportamiento |
| --- | --- | --- |
| `formato_invalido` | Formularios HTTP o comando mal formado | Error general en el formulario o aviso de error de la acción; no se reintenta; se corrige la entrada |
| `entrada_invalida` | Creación (incluida la configuración de preguntas), alta, PIN/nombre/avatar | Mensaje junto al campo o resumen del formulario con foco en el primer campo inválido; se conserva lo escrito |
| `pregunta_invalida` | Compositor de aporte | Ayuda de longitud (3–200 caracteres tras normalizar) y mensaje del servidor; se conserva el borrador |
| `credencial_invalida` | Reanudar, WS o primera autenticación (cierre `4401`) | Se borra la credencial guardada de ese PIN, se muestra «Tu sesión ya no es válida. Vuelve a entrar.» y se ofrece la pantalla de acceso; sin bucle de reconexión |
| `sala_no_encontrada` | Acceso, reanudar, WS (cierre `4404`) | Pantalla terminal «La sala no existe o ha caducado» con vuelta al inicio; se limpia la sesión local del PIN; el PIN y los enlaces dejan de valer |
| `sala_llena` | Alta de jugador | Aviso en el alta: «La sala ya está completa.»; se permite reintentar manualmente si se libera una plaza |
| `nombre_duplicado` | Alta de jugador | Mensaje junto al campo Nombre; foco en el campo; se propone probar otro nombre |
| `partida_finalizada` | Alta, observador o cualquier comando en `finalizado` | En acceso, mensaje y vuelta al inicio; en una sesión ya abierta, se aplica el snapshot de `finalizado` de solo lectura si llega y se oculta toda acción |
| `permiso_denegado` | Comando de rol sin permiso | No debería ofrecerse en la interfaz; si llega, se muestra el mensaje y se resincroniza con `reanudar`; no se reintenta |
| `fase_invalida` | Comando fuera de fase (por ejemplo, `cerrar_ronda` en temporizada o `finalizar` en lobby) | Se muestra el mensaje y se desactiva la acción; se espera snapshot o se resincroniza; el botón no se ofrece donde `controles` lo desmarca |
| `turno_en_pausa` | Voto o cierre enviado durante pausa | Aviso «La partida está en pausa»; se deshabilitan voto y cierre hasta que llegue `turno_abierto`; `reintentable: true` no implica reintento automático |
| `ronda_invalida` | Comando con `ronda_id` antiguo o ausente | Se descarta la acción local, se resincroniza con el snapshot y se usa el `ronda.id` vigente; no se reutiliza el comando fallido |
| `jugador_no_elegible` | Voto de alta tardía o jugador no activo | Aviso «No votas en esta ronda»; se mantiene la ronda visible en solo lectura y se informa de que el siguiente turno sí será elegible |
| `candidato_invalido` | Candidato fuera de `ronda.candidatos` | Aviso y resincronización de la lista; no se reintenta con el mismo candidato |
| `ya_voto` | «Votar» con voto ya emitido | Se muestra el mensaje y se refresca el estado; la siguiente acción usa `cambiar_voto` si el voto propio sigue vigente |
| `no_ha_votado` | «Cambiar voto» sin voto previo | Se refresca el estado; la siguiente acción usa `votar`; sin reintento ciego |
| `plazo_cumplido` | Voto o cambio recibido al vencer | Aviso «El tiempo ha terminado»; se espera el snapshot de `resultado` (la ronda se cerró de forma atómica en el servidor); no se reenvía el voto |
| `minimo_jugadores` | Iniciar partida o siguiente con menos de 3 activos | Aviso junto al botón explicando que hacen falta al menos 3 jugadores activos; se actualiza cuando cambie el snapshot |
| `sin_pregunta_pendiente` | «Siguiente» sin pregunta, o inicio sin pregunta | Aviso neutro y, si procede, se pasa a la vista de espera; se invita a aportar una pregunta; no se inventa una |
| `id_reutilizado` | Reintento con mismo `id` y contenido distinto | No ocurre si se respeta la regla de `id`; se muestra error genérico y se genera un `id` nuevo para una acción nueva |
| `version_invalida` | `version` negativa o mayor que la revisión actual | Se descarta el comando y se resincroniza con el snapshot vigente; no se confía en la versión local |
| `no_autenticado` | Frame antes de autenticar (cierre `4401`) | Se vuelve a autenticar con la credencial guardada una vez; si falla, se muestra credencial inválida |
| `cuerpo_demasiado_grande` | HTTP o frame > 16 KiB (cierre `1009`) | Se limita el texto de aporte a 200 caracteres y los frames del cliente son pequeños; se muestra error general sin reintento automático |

Cierres de WebSocket que la interfaz distingue por código: `4401` credencial inválida (limpiar y pedir acceso), `4404` sala inexistente o expirada (pantalla terminal), `4408` sin autenticación en 5 segundos (reintentar una vez la conexión), `4409` conexión reemplazada por otra con la misma credencial (aviso sin reconexión automática; opción explícita «Reconectar aquí»), `1009` frame demasiado grande (error general) y `1013` o cierre por saturación (reconectar con la misma credencial y snapshot fresco).

En todos los casos el error mostrado procede del servidor y nunca incluye votos ajenos, autores, preguntas pendientes ni secretos. La interfaz no registra en consola cuerpos de error con datos privados ni vuelca credenciales.

### Reconexión

La credencial privada de cada dispositivo es la única vía de reconexión; nunca se usa el PIN público, el enlace `/j/{pin}` ni la credencial de otra sesión. Al volver a abrir la aplicación (recarga, corte breve, pestaña recuperada) se lee la credencial guardada para ese PIN, se abre `/api/salas/{pin}/ws` con el primer frame `autenticar` y, si el WS no está disponible, se llama a `POST /api/salas/{pin}/reanudar` con `Authorization: Bearer`. La respuesta es un snapshot completo de la sesión; no se emite credencial nueva ni se duplica identidad, voto o punto.

| Situación | Comportamiento de la interfaz | Garantía visible |
| --- | --- | --- |
| Recarga o corte breve con la sala viva | Muestra la pantalla de carga; autentica WS o, si falla, reanuda por HTTP; aplica el snapshot recibido | Se restauran rol, identidad, voto propio y fase actual; la revisión no retrocede |
| Dos conexiones con la misma credencial | La más reciente autentica y recibe snapshot; la anterior recibe `4409` y muestra «Esta sesión se abrió en otra ventana o dispositivo» sin reconectarse sola; puede pulsar «Reconectar aquí» de forma explícita | Un socket viejo no duplica votos ni controles y su cierre tardío no expulsa a la conexión nueva |
| Caída de la conexión del anfitrión durante la votación | Al reautenticar o reanudar recibe `pausa` con el tiempo congelado y sus controles de reanudar; la interfaz no reanuda sola y espera la acción manual del anfitrión | La pausa conserva el restante y los votos; reanudar manualmente retoma exactamente ese restante sin reiniciar el plazo |
| Baja de un jugador durante la votación | Si vuelve dentro del turno conserva identidad, voto propio y puede seguir votando; si sigue ausente al abrirse la siguiente ronda, no aparece en sus candidatos y puede volver más adelante | Una baja no pierde ni duplica identidad, voto, puntos ni presencia en la clasificación final; un alta nueva empieza a cero |
| Reconexión durante `turno_abierto` temporizado | Se pinta `ronda`, `plazo.vence_en`, `plazo.restante_ms` y `tu.voto` si existe; la cuenta se recalcula con `hora_servidor` | El plazo no se reinicia ni regala tiempo; el voto previo no se pierde ni se duplica |
| Reconexión durante `pausa` | Se pinta «En pausa», pregunta, candidatos deshabilitados, `restante_ms` congelado y `vence_en = null`; el anfitrión recupera sus controles de reanudar/saltar/finalizar | La pausa sobrevive a la recarga y el tiempo restante no cambia; el voto propio se conserva |
| Reconexión durante `resultado` | Se pinta la pregunta y el podio top 3; el anfitrión recupera «Siguiente» y «Finalizar» si los controles lo permiten | El podio no se recalcula ni se duplica; no aparecen votos, distribución ni puntos; el avance sigue siendo manual |
| Reconexión durante `espera_pregunta` | Se pinta la espera sin ronda ni resultado; el anfitrión ve «Siguiente» solo si `tu.controles.siguiente` es `true` | No se expone la pregunta pendiente ni el autor; no avanza sola |
| Reconexión en `finalizado` | Se pinta la clasificación completa de solo lectura, con todos los controles apagados | La clasificación es idéntica para todos; cualquier comando posterior devuelve `partida_finalizada`; no se reabre |
| Credencial caducada, inexistente o de otra sala | `401 credencial_invalida` o WS `4401`: se limpia la credencial de ese PIN y se ofrece la pantalla de acceso | No se revela ni reutiliza la sesión ajena; solo se puede intentar alta nueva si la sala sigue activa y hay plaza |
| Sala expirada por inactividad o reinicio del servidor | `404 sala_no_encontrada` o WS `4404`: pantalla terminal de sala inexistente/caducada, sin reintento | El PIN, el enlace y las credenciales dejan de valer; no hay historial ni recuperación |
| Reintento de un comando tras un corte | Se reenvía el mismo comando con el mismo `id`, `version` actualizada si procede y el mismo contenido; el servidor devuelve la confirmación o el error ya registrados | No hay doble voto, doble punto ni doble control por reintentos; si se usa un `id` nuevo para un voto ya emitido, `votar` responde `ya_voto` |

Detalles de funcionamiento:

- Se guarda la credencial en almacenamiento privado del origen asociada al PIN (por ejemplo, `localStorage` bajo una clave por PIN); el valor no se muestra en la interfaz, no se incluye en el enlace para compartir y no se envía a analytics ni a logs. El botón «Copiar enlace» copia `sala.url_publica`, no la URL actual con posibles parámetros añadidos.
- Al recibir un snapshot se descarta si su `revision` es menor que la última aplicada; se actualiza la `version` del siguiente comando con la última revisión aplicada. Una reconexión con la misma revisión no repinta cambios falsos.
- Si el WS no está disponible, el fallback HTTP `reanudar` sirve para rehidratar la pantalla, pero los comandos de juego requieren el WS autenticado. Si la conexión se cae mientras hay una acción en curso, la acción queda «pendiente de confirmar» y no se crea otra con distinto `id`.
- La reconexión válida (autenticar o reanudar con éxito) reinicia la inactividad de la sala, pero no altera el plazo de la ronda ni el tiempo de pausa. El envío de snapshots por sí solo no reinicia la inactividad. La desconexión de la sesión vigente o su reconexión son transiciones de la sala y pueden incrementar la revisión.
- La TV observadora usa su propia credencial de observador para reconectarse; sigue sin controles y sin identidad de jugador. Si la TV se enciende de nuevo, entra por PIN como observadora si la sala sigue activa; en `finalizado` no puede hacer un alta nueva, solo reanudar una sesión observadora existente.
- La implementación de referencia de estas reglas es el cliente tipado y el hook `useSesion` en `web/src/cliente/` (`protocolo.ts`, `http.ts`, `almacen.ts`, `sesion.ts`, `tiempo.ts` y `useSesion.ts`): valida los mensajes con el contrato, aplica solo revisiones crecientes, conserva la credencial temporal por PIN en la pestaña, reintenta con espera creciente, resta tiempo visible desde `hora_servidor` y no decide cierres ni puntuaciones.

### Cola vacía y espera

La cola vacía se representa con la fase `espera_pregunta`, nunca con una pantalla inventada de «sin preguntas» o con una lista de pendientes. Cuando no hay ronda activa ni resultado:

- La interfaz muestra «Esperando la siguiente pregunta» y el texto neutral de que el anfitrión decidirá cuándo continuar; no muestra número de preguntas pendientes, ni siguiente pregunta, ni autores, ni participantes del lobby.
- Los jugadores y el anfitrión que tienen `tu.puede_aportar = true` pueden abrir el compositor y enviar una pregunta. Al confirmarse el envío no se abre ninguna ronda; el servidor actualiza `tu.controles.siguiente` cuando corresponda y el anfitrión pulsa «Siguiente» para continuar.
- Si `tu.controles.siguiente` es `false`, el botón del anfitrión no se muestra; si el servidor responde `sin_pregunta_pendiente` o `minimo_jugadores`, se muestra su mensaje en español. No se avanza automáticamente ni se repite la última pregunta.
- La TV solo pinta la espera, sin controles ni compositor. Un jugador invitado no tiene controles de avance.

### Cierre, finalización y expiración

- **Cierre automático de ronda temporizada.** Lo decide el servidor al vencer `plazo.vence_en`. La interfaz solo dibuja la cuenta atrás y muestra «Cerrando…» cuando la cuenta visual llega a cero; no dispara el cierre. Los votos recibidos antes del cierre cuentan; los llegados en el instante exacto o después se rechazan con `plazo_cumplido` y la ronda se cierra una sola vez. Al llegar `resultado`, se muestra el podio.
- **Cierre manual de ronda ilimitada.** El anfitrión ve «Cerrar ronda» solo cuando `tu.controles.cerrar_ronda` es `true` (turno abierto y `temporizador_s = null`). El envío de `cerrar_ronda` no pide confirmación adicional; al aceptarse llega `resultado` con el podio. En pausa no se ofrece (el servidor respondería `turno_en_pausa`); en temporizada no se ofrece y el servidor respondería `fase_invalida`.
- **Saltar pregunta.** El anfitrión elige «Saltar pregunta» en el menú y se abre un diálogo de confirmación: «¿Saltar esta pregunta? La ronda actual se descartará sin puntos ni podio y la pregunta no volverá a la cola.» Con «Cancelar» o `Escape` no se envía nada; con «Saltar pregunta» se envía `saltar_pregunta` con `ronda.id`. El resultado es una nueva ronda si hay pregunta y al menos 3 jugadores activos, o `espera_pregunta`; nunca un podio.
- **Siguiente tras el podio.** El anfitrión pulsa «Siguiente» según `tu.controles.siguiente`. No hay temporizador de avance ni autoavance. Si no hay pregunta disponible se pasa a `espera_pregunta`; si hay menos de 3 activos el servidor responde `minimo_jugadores` y el podio permanece. El podio anterior desaparece al recibir la siguiente ronda.
- **Finalizar.** El anfitrión pulsa «Finalizar partida» en turno abierto, pausa, resultado o espera y confirma en un diálogo. El diálogo muestra texto según la fase del snapshot: si hay ronda abierta o en pausa, avisa de que se descartará sin puntos ni podio y de que se descarta la cola; si está en resultado, de que se conservan los puntos ya cerrados; si está en espera, de que no hay ronda abierta. «Cancelar» o `Escape` no cambia nada; «Finalizar partida» envía `finalizar` con `ronda_id: null`. Al aceptarse llega `finalizado`, la sala queda en solo lectura y todos los controles se muestran apagados o ausentes. En `finalizado` cualquier comando posterior devuelve `partida_finalizada`.
- **Cierre de pestaña o salida.** Cerrar la pestaña no requiere ningún comando; la credencial guardada permite reanudar al volver. En `finalizado`, «Salir al inicio» cierra el WebSocket, borra la credencial local de ese PIN y vuelve a `/`; el siguiente acceso o sala nueva parte sin nombre, avatar ni credencial reutilizados. No hay botón de expulsión, cierre de sesión ajeno ni revancha. Si otra pestaña del mismo dispositivo abre la misma credencial, la anterior recibe `4409` y no reconecta sola.
- **Expiración de la sala.** A los 30 minutos sin actividad válida la sala se elimina en memoria; el PIN, la URL y todas las credenciales dejan de valer. La interfaz abierta que reciba `sala_no_encontrada` o cierre `4404` pasa al aviso «La sala no existe o ha caducado» y limpia la sesión local de ese PIN. El envío de snapshots no reinicia la inactividad; crear, entrar, reanudar, autenticar el WS o un comando aceptado sí.

### Diálogo de finalización y textos de confirmación

```text
┌────────────────────────────────────┐
│ ¿Finalizar la partida?             │
│                                    │
│ La ronda actual se descartará sin  │
│ puntos ni podio, y la cola de      │
│ preguntas pendientes se descartará.│
│ Se mostrará la clasificación final │
│ y la sala quedará en solo lectura. │
│                                    │
│ [ Cancelar ]  [ Finalizar partida ]│
└────────────────────────────────────┘
```

El texto cambia solo en la primera frase según la fase: en `resultado` dice «Se conservarán los puntos de las rondas cerradas, incluida esta»; en `espera_pregunta` dice «No hay una ronda abierta; se conservarán los puntos de las rondas cerradas»; en `turno_abierto` y `pausa` usa el aviso de descarte de arriba. El foco inicial queda en «Cancelar», el diálogo atrapa el foco y al cerrarse lo devuelve al botón que lo abrió. La acción destructiva usa `--peligro-fondo` con texto oscuro; «Cancelar» usa superficie y borde visibles.

## Textos y etiquetas en español

| Uso | Texto visible |
| --- | --- |
| Creación | «Crea una sala», «¿Cómo participas?», «Juego y dirijo», «Solo dirijo», «Perfil (solo si juegas)», «Nombre», «Avatar», «Tiempo por ronda», «Sin límite», «Preguntas», «Catálogo del juego», «Mis preguntas», «Mezcla», «Lista propia (solo propias o mezcla)», «Una pregunta por línea», «Crear sala», «Creando sala…» |
| Acceso | «Entrar en la partida», «PIN», «Nombre», «Avatar», «Entrar como jugador», «Entrando…», «Ver la partida en la televisión», «Introduce el PIN de 6 caracteres», «Entrar como TV» |
| Lobby | «Sala de espera», «Participantes», «Anfitrión», «Copiar enlace», «Iniciar partida», «Esperando a que empiece la partida», «Aportar pregunta» |
| Pregunta y voto | «Ronda N», «Elige a una persona», «Tú», «Tu voto: Nombre (privado)», «Tu voto guardado: Nombre (privado)», «Enviando…», «Aún no has votado.», «No has votado en esta ronda.», «Sin voto en esta ronda.», «Sin límite», «Cerrando…», «Entraste tarde: en esta ronda no votas; sí en la siguiente», «Cerrar ronda», «N de M han votado» (TV) |
| Pausa | «En pausa», «Tiempo congelado», «La votación está en pausa. Los votos emitidos se conservan.», «Reanudar», «Más opciones», «Saltar pregunta», «Finalizar partida» |
| Aporte | «Aportar pregunta», «Tu pregunta se guarda sin tu nombre.», «Escribe entre 3 y 200 caracteres.», «Enviar pregunta», «Pregunta enviada» |
| Espera | «Esperando la siguiente pregunta», «El anfitrión decidirá cuándo continuar.», «Siguiente», «Finalizar» |
| Podio | Solo pregunta, nombres, avatares y porcentajes; estado vacío: «Nadie votó en esta ronda» |
| Final | «Partida finalizada», «Clasificación final», «Ganador», «Ganadores», «Aciertos», «Sala en solo lectura. No hay más rondas ni revancha en esta sala.», «Salir al inicio» |
| Errores y red | «Sin conexión. Reconectando…», «Recuperando sesión…», «Conectando con la sala…», «Tu sesión ya no es válida. Vuelve a entrar.», «La sala no existe o ha caducado», «La sesión se abrió en otra ventana o dispositivo», «Reconectar aquí», «Reintentar ahora» |

No se muestran en la interfaz los nombres internos de fase (`turno_abierto`, `espera_pregunta`, `resultado`), los códigos de error ni los nombres internos de rol (`anfitrion_jugador`, `observador`). La pregunta y los nombres se muestran tal como llegan, sin añadir signos ni mayúsculas editoriales.

## Partida de demostración reproducible (solo pruebas)

`web/e2e/escenario.spec.ts` recorre en móvil 360×800 y TV 1920×1080 una partida de demostración reproducible que se ejecuta con `make scenario` y `make capturas`. Las preguntas de ejemplo con tono prefijado viven en `internal/transporte/escenario_preguntas.json` y solo se compilan en el binario de escenario (`go build -tags escenario -o build/sin-rencores-escenario .`): el binario de producción (`make build`), el contenedor y la interfaz no tienen rutas, campos ni selectores de tono, `internal/dominio/catalogo_preguntas.json` no se modifica y cualquier pregunta aportada por un jugador sigue siendo neutra. El fixture se aplica únicamente cuando la creación usa «Mis preguntas» con el texto exacto de esas preguntas de ejemplo; el resto de salas y listas propias conservan el comportamiento neutro.

El recorrido reproduce cuatro toques reales en la portada (título hasta «Sin Rencores...?», desconfianza y ausencia de cifras, medidores o indicadores de vida), la creación de la sala desde el móvil, la entrada de tres invitados y la TV, y cuatro rondas con resultados verificados por rol y por frame WebSocket:

1. **Pulla unánime y palazo:** todos votan a Ana; el podio muestra `100 %`, su aspecto pasa de `feliz` a `tirita`, la entrada lleva `reaccion = "palazo"`, se dibuja el palo y la estrella de impacto y se describe «Recibe un palazo» sin magnitudes.
2. **Cariño al mismo personaje:** tres votos a Ana y uno a Bruno; el podio muestra `75 %` y `25 %`, solo la líder recibe `reaccion = "curacion"`, su aspecto vuelve a `feliz`, los corazones se dibujan sobre Ana y Bruno no tiene reacción.
3. **Pregunta de un jugador sin tono:** Bruno la envía durante la ronda anterior; no se atribuye ni se muestra hasta que el anfitrión avanza, y su resultado es neutro (`reaccion = "ninguna"`, aspectos intactos).
4. **Empate:** dos líderes al `50 %` con el mismo tratamiento y sin reacción; después se finaliza con la clasificación completa, idéntica en los cuatro móviles y la TV, con los aciertos `Ana 4`, `Bruno 4`, `Héctor 3` y `Carla 2` y todos los aspectos en `feliz`.

La prueba reconecta la TV al revelar el palazo y al anfitrión al revelar el cariño: conservan identidad, podio, controles y aspecto, reciben el mismo `ronda_id` y no repiten la animación ni el impacto. Inspecciona los frames WebSocket y el DOM de todos los roles para comprobar que no viajan `ego`, `daño`, `deltas`, `tono`, `puntos` ni `aciertos` antes de `finalizado`, que no hay medidores en el podio o el final, que la clasificación solo aparece al finalizar, que ningún jugador ve votos ajenos, autores de preguntas ni preguntas pendientes, y que no hay credenciales en URL/DOM/`localStorage` ni en logs. La TV no tiene controles, voto ni aportes y su snapshot nunca contiene `candidato_id`.

`make capturas` y `make scenario` generan en `build/capturas/entrega/` las capturas reales de portada y partida en móvil y TV (`portada-movil.png`, `portada-tv.png`, `escenario-lobby-movil/tv.png`, `escenario-pulla-movil/tv.png`, `escenario-palazo-movil/tv.png`, `escenario-carino-movil/tv.png`, `escenario-curacion-movil/tv.png`, `escenario-neutro-movil/tv.png`, `escenario-empate-movil/tv.png`, `escenario-final-movil/tv.png`), la secuencia de seis fotogramas por vista del palazo (pregunta, entrada, palo, impacto, rebote y aspecto `tirita`) y de la curación (pregunta, entrada, aparición de corazones, retirada de heridas y aspecto `feliz`) en `secuencia-palazo-{movil,tv}-01..06.png` y `secuencia-curacion-{movil,tv}-01..06.png`, y `escenario-evidencia.json` con las rondas, la clasificación, la reconexión y las comprobaciones de privacidad. El escenario exige todos esos artefactos y vuelve a revisar los logs del servidor tras Playwright.

## Comprobación de aceptación de esta especificación

- **360×800:** los esquemas de creación, acceso, lobby con 20 participantes, votación con la pregunta larga de 193 caracteres y 20 candidatos, pausa, espera, podio con empate múltiple y final con 20 filas describen las zonas, el desplazamiento vertical y la barra fija; la pregunta nunca se recorta y todos los objetivos táctiles miden al menos 44 px (los candidatos 64 px).
- **1920×1080:** los esquemas de acceso, lobby, votación, pausa, espera, podio y final muestran los 20 participantes en rejilla o lista de dos columnas, la pregunta larga completa y el empate múltiple con porcentajes iguales; los márgenes de TV son del 5 % (96×54 px), la tipografía mínima secundaria es de 24 px y no hay scroll en las fases principales. La TV no incluye creación ni controles de anfitrión en ningún esquema.
- **Correspondencia con PROTOCOL:** cada dato visible tiene origen en una tabla de snapshots de PROTOCOL y cada acción se corresponde con un endpoint o comando y respeta sus campos, `ronda_id`, `version`, condiciones de rol y proyecciones; la interfaz no introduce votos, autores, pendientes, puntos fuera de `finalizado` ni credenciales.
- **Podio:** el bloque de podio contiene exclusivamente `resultado.pregunta` y las entradas de `resultado.podio` con `nombre`, `avatar` y `porcentaje`; el empate múltiple se dibuja con porcentajes iguales y solo con las tres entradas que envía el servidor; no hay votos, totales, puntos, posiciones, autores ni participantes fuera del top 3.
- **Acceso, lobby, invitaciones y votación implementados:** `web/src/App.tsx` enruta inicio, creación, entrada de jugador, entrada de TV y sesión viva; `web/src/pantallas/` contiene las vistas, `Sesion.tsx` conecta el snapshot inicial con `useSesion` y presenta lobby, turno, pausa, resultado, espera y final de solo lectura, `InvitacionSala.tsx` y `web/src/componentes/CodigoQR.tsx` generan localmente QR, PIN y enlace, y `web/src/componentes/CompositorPregunta.tsx` es el compositor anónimo reutilizable. `web/src/componentes/Papeleta.tsx` aporta la papeleta táctil con autovoto, la lista pasiva de candidatos y el progreso agregado; `web/src/componentes/Campos.tsx` aporta campos y selectores accesibles, `web/src/formulario.ts` las validaciones, `web/src/avatares.ts` la colección y `web/src/cliente/` el cliente tipado y `useSesion`. Playwright Chromium con contextos separados comprueba la creación con ambas modalidades, el alta por PIN y enlace directo tras refrescar, la TV sin perfil ni controles, los errores de nombre duplicado y sala inexistente, el lobby en vivo con tres jugadores y dos observadores, baja y reconexión, mínimo de inicio, envío vacío y válido de preguntas sin interrumpir la ronda activa, copia del enlace sin privilegios, decodificación del QR de la captura con origen y ruta sin secreto y las capturas `lobby-movil.png` y `lobby-tv.png` en `build/capturas/`, fuera de git, además de resoluciones, contraste y movimiento reducido. La prueba Playwright de votación (`web/e2e/votacion.spec.ts`) usa pregunta larga, nombres extensos, ronda ilimitada y ambos tamaños de pantalla para comprobar el autovoto del anfitrión jugador (que comparte papeleta), el cambio de voto antes del último voto sin duplicar el progreso agregado, la selección visible solo en el dispositivo votante, la TV con pregunta legible, plazo y progreso agregado sin desglose por persona, la entrada durante la ronda con aviso de que entra en la siguiente, el botón de sugerencia conservado, el cierre simultáneo con el último voto, el rechazo de un intento tardío y las capturas `votacion-movil.png` y `votacion-tv.png`. La prueba Playwright de revelación (`web/e2e/revelacion.spec.ts`) cubre un empate múltiple al 25 % en móvil y TV con pregunta larga y nombres extensos: comprueba que el podio muestra solo las tres primeras entradas, excluye la cuarta empatada, presenta porcentajes iguales con el mismo tratamiento y tamaño legible, separa los controles del anfitrión del bloque del podio, deja la TV sin controles ni QR, no filtra datos en el árbol de accesibilidad, nunca avanza sola y elimina la revelación previa al pulsar «Siguiente»; las pruebas de `web/src/pantallas/sesion.test.tsx` renderizan con `testdata/partidas.json` los casos 60/20/20, unanimidad, dos candidatos, 4/3/2/2/1 y cero votos. Las capturas `revelacion-movil.png` y `revelacion-tv.png` se guardan en `build/capturas/`. No hay rutas de demostración ni lógica de juego en el cliente. La prueba Playwright de final (`web/e2e/final.spec.ts`) recorre en vivo empate en cabeza, alta tardía, salida de una jugadora antes de cerrar la primera ronda, finalización durante una pregunta posterior con votos abiertos que no suman, anfitrión jugador y director, misma clasificación en móvil y TV, rechazo `partida_finalizada` tras finalizar y «Salir al inicio» limpiando la identidad local; genera `final-movil.png` y `final-tv.png` en `build/capturas/`. La prueba Playwright multijugador (`web/e2e/multijugador.spec.ts`) usa cinco contextos de jugador incluido el anfitrión y una TV contra el binario real: reproduce el ejemplo base con podio María 60 %, Héctor 20 % y Pablo 20 %, aporta X e Y con B pendiente para confirmar el orden A→X→Y→B, cambia un voto sin duplicar el progreso agregado, pausa con recarga del anfitrión y reanudación, verifica empate 40/40/20 en la ronda siguiente, cierre sin votos con podio vacío y finalización durante la ronda B abierta sin sumar sus votos, comparando podio y clasificación final conocida (2/2/2/1/0 aciertos) en todos los roles; inspecciona frames WebSocket y DOM por rol sin registrar ni pintar credenciales, comprueba que el progreso agregado solo expone `emitidos` de `total` sin atribuciones y que solo el dispositivo votante ve su voto, y añade un caso de alta tardía y recarga que conserva identidad, voto y elegibilidad en la ronda siguiente; genera `multijugador-tv.png`, `multijugador-final-movil.png` y `multijugador-final-tv.png` en `build/capturas/`. La partida de demostración reproducible (`web/e2e/escenario.spec.ts`, con el fixture de solo pruebas `internal/transporte/escenario_preguntas.json` en el binario `-tags escenario`) recorre portada, creación, pulla unánime con palazo, cariño al mismo personaje, pregunta propia neutra, empate, reconexión y final, y genera capturas y secuencias en `build/capturas/entrega/`; el binario de producción no incluye ese fixture ni ninguna vía especial. La comprobación de enlaces de `go test` (`docs_test.go`) valida este documento y sus enlaces.
