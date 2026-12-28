# Sin Rencores

Juego presencial de votación anónima para móvil y televisión. Go sirve la aplicación y los recursos compilados desde un único ejecutable; la interfaz es una SPA de React y TypeScript dentro de `web/`. Las salas son efímeras. Todavía no hay lógica de juego.

## Requisitos

Las versiones son las que usa el job `tests` de CI (`.github/workflows/tests.yml`):

- Go: la versión declarada en `go.mod` (1.24). `actions/setup-go` instala esa versión.
- Node.js 24 y npm (probado con npm 12; el lockfile es compatible con npm 10+).
- `make` y `curl` para las comprobaciones locales.

## Arranque local

```sh
make build
./build/sin-rencores -addr 127.0.0.1:3000
```

El binario escucha por defecto en `:8080`; `-addr` o la variable `ADDR` cambian la dirección. Al arrancar imprime la dirección real (`Listening on http://...`), también cuando se pide el puerto efímero `:0`.

- `GET /healthz` responde `200` con `{"status":"ok"}`.
- `/` y cualquier ruta profunda de la SPA (por ejemplo `/sala/ABC/ronda/2`) sirven `index.html`.
- Los recursos reales de `/assets/` se sirven desde el build incrustado.
- `/api` y `/api/...` no se capturan con la SPA: hoy responden `404`.

Para desarrollar la interfaz con recarga en caliente:

```sh
cd web
npm ci
npm run dev
```

## Comprobaciones

Desde la raíz del repositorio, también desde un clon limpio:

```sh
make verify
make scenario
```

- `make verify`: instala con `npm ci`, compila el frontend con Vite antes de incrustarlo con `go:embed`, ejecuta Vitest, comprueba tipos con TypeScript estricto (`tsc --noEmit`), pasa `go test -race ./...` y genera `build/sin-rencores`.
- `make scenario`: construye lo necesario si hace falta, arranca `build/sin-rencores` en un puerto efímero, comprueba `/healthz`, el HTML de la SPA, un recurso real del build, una ruta profunda, que `/api` no se captura, y termina el proceso al acabar. Falla con código distinto de cero ante cualquier regresión.

`build/`, `web/dist/` y `web/node_modules/` son artefactos ignorados por git.

## Estructura

- `main.go`: arranque del servidor HTTP, `-addr`, apagado ordenado e incrustación de `web/dist`.
- `server.go`: rutas, `/healthz`, estáticos y caída a `index.html` para la SPA.
- `web/`: aplicación React + TypeScript (estricto) + Vite con `package-lock.json`.
- `scripts/scenario.sh`: recorrido de integración del binario.
- `.github/workflows/tests.yml`: job `tests`, que ejecuta `make verify && make scenario`.
