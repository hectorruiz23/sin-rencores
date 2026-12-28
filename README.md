# Sin Rencores

Juego presencial de votación anónima para móvil y televisión. Go sirve la aplicación y los recursos compilados desde un único ejecutable; la interfaz es una SPA de React y TypeScript dentro de `web/`. Las salas son efímeras. El alcance y las reglas están en [docs/PRODUCT.md](docs/PRODUCT.md) y [docs/GAME_RULES.md](docs/GAME_RULES.md); la arquitectura y el contrato de mensajes, en [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) y [docs/PROTOCOL.md](docs/PROTOCOL.md); los recorridos, esquemas de móvil y televisión y reglas de accesibilidad, en [docs/UX.md](docs/UX.md); los ejemplos compartidos, en [testdata/partidas.json](testdata/partidas.json) y [testdata/protocol/alta.json](testdata/protocol/alta.json) (y el resto de casos de `testdata/protocol/`). El dominio puro de `internal/dominio` ya modela participantes, roles, fases, transiciones del anfitrión, el catálogo embebido de preguntas, la cola FIFO prioritaria de aportes, la votación modificable, los plazos con reloj del servidor, la pausa, la puntuación de aciertos, el podio porcentual y la clasificación final, y expone `Partida` para ejecutar una partida completa sin red. La capa `internal/salas` ya implementa el registro concurrente de salas en memoria por PIN aleatorio con reintento de colisiones, una goroutine consumidora por sala, el reloj inyectable, la expiración tras 30 minutos sin actividad de juego (sin contar pings), las suscripciones con cola acotada y la cancelación de temporizadores y conexiones. En la interfaz, `web/src/cliente/` centraliza HTTP y WebSocket en un cliente tipado y `useSesion` como hook React compartido, con validación estricta de los mensajes del protocolo, revisiones crecientes, identidad temporal por sala en la pestaña, reconexión con espera creciente, tiempo visible calculado desde el servidor y limpieza al salir; el transporte HTTP/WS y las pantallas de juego se añaden en tarjetas posteriores.
## Requisitos

Las versiones son las que usa el job `tests` de CI (`.github/workflows/tests.yml`):

- Go: la versión declarada en `go.mod` (1.24). `actions/setup-go` instala esa versión.
- Node.js 24 y npm (probado con npm 12; el lockfile es compatible con npm 10+).
- Chromium de Playwright para el recorrido de navegador de `make scenario`: tras `make deps`, instala el navegador con `cd web && npx playwright install --with-deps chromium`. `--with-deps` instala también las bibliotecas del sistema (en Ubuntu/Debian usa `apt` y requiere permisos de administrador; en un runner sin root, instala antes las dependencias del sistema o ejecuta `npx playwright install chromium` si ya están presentes). La versión de Playwright está fijada en `web/package-lock.json` (`@playwright/test` 1.65.2, Chromium 1255).
- `make`, `bash` y `curl` para las comprobaciones locales.

## Arranque local

```sh
make build
./build/sin-rencores -addr 127.0.0.1:3000
```

El binario escucha por defecto en `:8080`; `-addr` o la variable `ADDR` cambian la dirección. Al arrancar imprime la dirección real (`Listening on http://...`), también cuando se pide el puerto efímero `:0`.

- `GET /healthz` responde `200` con `{"status":"ok"}`.
- `/` y cualquier ruta profunda de la SPA (por ejemplo `/sala/ABC/ronda/2`) sirven `index.html`.
- Los recursos reales de `/assets/` se sirven desde el build incrustado.
- `/api` y `/api/...` no se capturan con la SPA: hoy responden `404`. El contrato de los endpoints de salas está en [docs/PROTOCOL.md](docs/PROTOCOL.md).

Para desarrollar la interfaz con recarga en caliente:

```sh
cd web
npm ci
npm run dev
```

## Comprobaciones

Desde la raíz del repositorio, también desde un clon limpio:

```sh
make deps
(cd web && npx playwright install --with-deps chromium)
make verify
make scenario
```

- `make verify`: instala con `npm ci`, compila el frontend con Vite antes de incrustarlo con `go:embed`, ejecuta Vitest (que valida `testdata/partidas.json` y los siete casos de `testdata/protocol/` con el mismo validador que usa el cliente, cubre los componentes accesibles: teclado, foco, diálogo y estados deshabilitados, y prueba el cliente de sesión y el hook compartido: respuestas desordenadas, montaje doble en StrictMode, pérdida de red con espera creciente, restauración de pausa, credencial inválida, expiración, limpieza al salir, no reenvío de votos antiguos y ausencia de secretos en URL, logs e historial), comprueba tipos con TypeScript estricto (`tsc --noEmit`), pasa `go test -race ./...` (que ejecuta las pruebas tabulares del dominio en `internal/dominio`, incluidos votos, plazos, pausa, puntuación contra los ejemplos compartidos y el recorrido integrado de `integracion_test.go`, con reloj falso sin sleeps reales, las pruebas de salas en `internal/salas` con reloj falso y aislamiento por PIN, y valida `testdata/partidas.json`, `testdata/protocol/` y los enlaces de la documentación, incluido `docs/UX.md`, desde Go) y genera `build/sin-rencores`. No necesita Chromium.- `make scenario`: construye lo necesario si hace falta, ejecuta el test integrado del dominio (`TestIntegracion...`: partida completa de cinco jugadores, director sin voto, cola agotada y salto, y dos salas con estados distintos), después arranca `build/sin-rencores` en un puerto efímero y comprueba con `curl` `/healthz`, el HTML de la SPA, un recurso real del build, una ruta profunda y que `/api` no se captura. Después ejecuta Playwright Chromium contra ese mismo binario real (sin simular el backend): carga la SPA a 360×800 y 1920×1080 sin scroll horizontal, comprueba el contraste WCAG de los tokens y del texto visible y verifica `prefers-reduced-motion: reduce`; termina el proceso al acabar. Las capturas de prueba se guardan en `build/capturas/`, fuera de git. Falla con código distinto de cero ante cualquier regresión; si falta Chromium, indica el comando de instalación.

Para ejecutar solo las pruebas de navegador tras `make build`, desde `web/`: `npm run test:e2e` (arranca `../build/sin-rencores` en `127.0.0.1:4173` salvo que se pase `PLAYWRIGHT_BASE_URL`).

Las pruebas de navegador usan Chromium de Playwright. En CI (`ubuntu-latest`) el job instala dependencias y navegador con `npx playwright install --with-deps chromium`; en el runner, tras `make deps`, usa el mismo comando si hay permisos de administrador, o `npx playwright install chromium` si las bibliotecas del sistema ya están instaladas (también pueden instalarse aparte con `npx playwright install-deps chromium`). El navegador no se versiona: si se define `PLAYWRIGHT_BROWSERS_PATH`, se guarda en esa ruta (en este entorno, `build/browsers/`, ignorada por git).

`build/`, `web/dist/` y `web/node_modules/` son artefactos ignorados por git; `build/capturas/` conserva las capturas generadas por Playwright sin ensuciar el árbol.

## Estructura

- `main.go`: arranque del servidor HTTP, `-addr`, apagado ordenado e incrustación de `web/dist`.
- `server.go`: rutas, `/healthz`, estáticos y caída a `index.html` para la SPA.
- `internal/dominio/`: motor puro sin red ni reloj real con participantes, roles, participación, fases, transiciones del anfitrión, catálogo de preguntas, cola prioritaria de aportes, votación, plazos, pausa, puntuación, podio y clasificación final; `partida.go` expone la fachada `Partida` que coordina todo el flujo sin HTTP; `catalogo_preguntas.json` es el catálogo embebido con al menos 12 preguntas originales en español. `dominio_test.go` cubre permisos, límites, observadores, ambas modalidades de anfitrión, altas tardías, bajas entre rondas, final terminal y comandos inválidos sin cambios de estado; `preguntas_test.go` cubre fuentes de preguntas, barajado inyectable, aportes anónimos, orden A→X→Y→B, fin de cola y privacidad; `votacion_test.go` cubre con reloj falso votos y cambios, plazo exacto, pausa y reanudación, timeout simultáneo, mensajes repetidos, ronda vieja, ronda ilimitada con baja y descarte de votos abiertos; `puntuacion_test.go` cubre los ejemplos de `testdata/partidas.json`, el redondeo porcentual, el cierre duplicado sin doble punto, la desconexión sin pérdida de puntos, el alta tardía sin premio retroactivo y el final con ronda incompleta; `integracion_test.go` cubre el recorrido completo con sugerencia en ronda, empate, final manual durante el tercer turno, director sin voto, salto y cola agotada, y dos salas con estados distintos.
- `internal/salas/`: registro concurrente de salas en memoria, PIN aleatorio con reintento de colisión, una goroutine consumidora por sala, reloj inyectable, expiración por inactividad de 30 minutos sin contar pings, cancelación de temporizadores y suscripciones con cola acotada; `salas_test.go` cubre aislamiento, colisión, expiración, reinicio de inactividad, rechazo tras borrar y concurrencia con `-race`.
- `docs/PRODUCT.md`: alcance, roles, exclusiones, ciclo de vida y valores iniciales revisables.
- `docs/GAME_RULES.md`: reglas detalladas, tabla de fases y acciones por rol y salidas esperadas.
- `docs/ARCHITECTURE.md`: motor Go sin red, una cola de eventos por sala, reloj inyectable, proyecciones por rol y privacidad.
- `docs/PROTOCOL.md`: endpoints HTTP/WS, credencial separada del PIN, comandos, snapshots, fases, rechazos y reconexión.
- `docs/UX.md`: recorridos, esquemas de móvil 360×800 y televisión 1920×1080, matriz de visibilidad y acciones por rol, correspondencia con PROTOCOL y reglas de tipografía, contraste, foco, movimiento reducido y accesibilidad.
- `testdata/partidas.json`: ejemplos de rondas con salidas esperadas, legibles desde Go y TypeScript.
- `testdata/protocol/`: ejemplos JSON de alta, voto, cambio, pausa, error, resultado y final, legibles desde Go y TypeScript.
- `testdata_test.go`, `protocol_test.go` y `docs_test.go`: validación estricta del JSON compartido, del contrato de protocolo y de los enlaces Markdown.
- `web/`: aplicación React + TypeScript (estricto) + Vite con `package-lock.json`; `web/src/styles.css` contiene los tokens y estilos de [docs/UX.md](docs/UX.md) y `web/src/componentes/` los componentes reutilizables (`Boton`, `Avatar`, `Lista`, `Progreso`, `Temporizador`, `Estados` y `Dialogo`), cubiertos por `web/src/componentes/componentes.test.tsx`; `web/src/partidas.test.ts` y `web/src/protocol.test.ts` validan los ejemplos compartidos desde TypeScript. `web/src/cliente/` contiene el cliente tipado y el hook compartido: `protocolo.ts` (tipos y validación estricta del contrato), `http.ts` (creación, alta y reanudación), `almacen.ts` (credencial temporal por PIN en `sessionStorage`), `sesion.ts` (WebSocket, autenticación, revisiones, comandos idempotentes, reconexión, estados y limpieza), `tiempo.ts` (cuenta atrás visible desde `hora_servidor` y plazo) y `useSesion.ts` (hook React seguro en StrictMode); sus pruebas viven junto a ellos en `web/src/cliente/*.test.ts` y `web/src/cliente/useSesion.test.tsx`.
- `web/e2e/spa.spec.ts` y `web/playwright.config.ts`: pruebas Playwright Chromium de la SPA real (resoluciones, scroll horizontal, contraste, movimiento reducido y capturas); no hay rutas de demostración.
- `scripts/scenario.sh`: recorrido de integración del binario real con `curl` y Playwright Chromium.
- `.github/workflows/tests.yml`: job `tests`, que instala dependencias y Chromium (`npx playwright install --with-deps chromium`) y ejecuta `make verify && make scenario`.
