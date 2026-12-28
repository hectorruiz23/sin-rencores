# Despliegue en contenedor — Sin Rencores

Este documento describe la imagen de contenedor y la operación de Sin Rencores en una Raspberry Pi o en cualquier host compatible. El contrato de red y de mensajes sigue en [PROTOCOL.md](PROTOCOL.md); la arquitectura que sostiene el binario está en [ARCHITECTURE.md](ARCHITECTURE.md). No se publica ninguna imagen ni se aprovisionan credenciales desde este repositorio.

## Aviso: reiniciar borra las salas

Las salas viven solo en memoria, sin base de datos ni volumen persistente. **Detener, reiniciar, recrear o actualizar el contenedor borra todas las salas activas, sus PIN, sus credenciales y sus partidas en curso.** Tampoco se recuperan tras un reinicio del host. El disco del contenedor es de solo lectura y no hay ningún volumen de datos. Programa las actualizaciones fuera de una partida y avisa a los participantes antes de reiniciar.

## Imagen y Compose

- [Dockerfile](../Dockerfile) es multietapa: una etapa Node 24 compila la SPA de `web/`, otra etapa Go 1.24 compila el binario con `web/dist` incrustada mediante `go:embed` y la etapa final `scratch` contiene únicamente el binario y la SPA. En runtime no hay Node, shell, `curl`, `wget` ni gestor de paquetes.
- El proceso corre con el usuario numérico no privilegiado `65532:65532` y escucha en el puerto configurable de `ADDR` (por defecto `:8080`).
- El healthcheck usa el propio binario, `sin-rencores -healthcheck`, que consulta `GET /healthz` por loopback con un cliente HTTP de Go. No depende de utilidades de la imagen ni de la red externa.
- [compose.yaml](../compose.yaml) es un Compose independiente con un único servicio: sin servicios auxiliares, sin credenciales, sin volúmenes y sin dependencias de desarrollo. Monta el contenedor con raíz de solo lectura, retira todas las capacidades (`cap_drop: ALL`) y `no-new-privileges`.
- [.dockerignore](../.dockerignore) deja fuera del contexto `.git`, `build/`, `web/node_modules`, `web/dist`, documentación y pruebas; el frontend se compila dentro de la imagen.

## Configuración y puerto

El puerto se configura con la variable `PORT` de Compose; se usa tanto para el puerto publicado en el host como para `ADDR` dentro del contenedor. `BIND_ADDR` decide en qué interfaz del host se publica; por defecto solo loopback, para que el único acceso externo sea el túnel o proxy.

| Variable | Valor por defecto | Uso |
| --- | --- | --- |
| `PORT` | `8080` | Puerto del contenedor y del host. Dentro del contenedor `ADDR` pasa a ser `:${PORT}`. Usa un puerto mayor que 1024 porque el proceso no es root. |
| `BIND_ADDR` | `127.0.0.1` | Interfaz del host donde Compose publica el puerto. `0.0.0.0` solo es adecuado si se quiere acceso directo en la red local y hay firewall. |
| `SIN_RENCORES_IMAGE` | `sin-rencores:local` | Etiqueta de la imagen local que usa Compose. Para actualizaciones y vueltas atrás se usan etiquetas inmutables. |
| `ADDR` | `:8080` | Dirección de escucha del binario lanzado fuera de Compose (o pasado con `-addr`). Compose lo deriva de `PORT`. |

Ejemplo con otro puerto:

```sh
PORT=9090 docker compose up -d --build
curl -fsS http://127.0.0.1:9090/healthz
```

`docker compose config` valida la interpolación y el archivo sin arrancar nada. Si el binario se ejecuta sin contenedor, `make build && ./build/sin-rencores -addr 127.0.0.1:3000` (o `ADDR=127.0.0.1:3000`) sigue funcionando igual.

## Detección de arquitectura

Antes de construir la imagen, comprueba la arquitectura del host y del motor de Docker:

```sh
uname -m
getconf LONG_BIT
docker version --format '{{.Server.Arch}}'
```

| Salida de `uname -m` | Arquitectura | Nota |
| --- | --- | --- |
| `aarch64` o `arm64` | `linux/arm64` | Raspberry Pi con sistema operativo de 64 bits. Es el objetivo ARM de esta tarjeta. |
| `x86_64` o `amd64` | `linux/amd64` | Host de desarrollo o CI; puede construir ARM64 en cruz. |
| `armv7l` | 32 bits | No es compatible con esta imagen ARM64; usa un sistema operativo de 64 bits. |

`docker version --format '{{.Server.Arch}}'` debe responder `arm64` en la Raspberry. El `docker compose build` nativo construye para la arquitectura del motor; desde un host `amd64` usa `buildx` con `--platform linux/arm64`.

## Construcción para ARM64

En la Raspberry Pi (ARM64 nativa):

```sh
docker compose build
docker image inspect sin-rencores:local --format '{{.Architecture}}'
```

Debe imprimir `arm64`. En un host `amd64`, sin emulación de CPU para compilar:

```sh
docker buildx build --platform linux/arm64 -t sin-rencores:arm64 --load .
docker image inspect sin-rencores:arm64 --format '{{.Architecture}}'
```

El Dockerfile declara `--platform=$BUILDPLATFORM` en las etapas de Node y Go: node y Go se ejecutan con la arquitectura del host que construye, mientras `CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build` produce el binario `linux/arm64` y la etapa final `scratch` solo contiene ese binario. Por eso no hace falta QEMU ni binfmt para construir la imagen ARM64 en cruz.

También se puede compilar solo el binario ARM64 con los recursos de la SPA ya incrustados:

```sh
make build-arm64
file build/sin-rencores-linux-arm64
grep -a -q 'id="root"' build/sin-rencores-linux-arm64
```

`make build-arm64` ejecuta antes `make frontend`, de modo que `web/dist` existe y se incrusta en el binario. `file` debe informar de un ejecutable `ELF 64-bit` para `ARM aarch64` (o equivalente) y la comprobación con `grep` confirma que el HTML de la SPA está dentro del binario. El smoke test nativo del proyecto se ejecuta con `make verify` y `make scenario`; este último arranca el binario nativo y recorre HTTP, WebSocket, SPA y `/healthz`, incluido el modo `-healthcheck`.

Para usar la imagen ARM64 construida en cruz en este mismo host amd64, carga la imagen en el motor y pásale la etiqueta a Compose; en la Raspberry funcionará de forma nativa:

```sh
SIN_RENCORES_IMAGE=sin-rencores:arm64 docker compose up -d --no-build
```

## Prueba de salud

El contenedor declara un `HEALTHCHECK` que ejecuta `/usr/local/bin/sin-rencores -healthcheck`; el modo `-healthcheck` sale con código 0 solo si `GET /healthz` responde `200` con `{"status":"ok"}` y sale con error en cualquier otro caso. Usa el mismo `ADDR` que el servidor, así que respeta el puerto configurado y no necesita `curl` ni shell.

```sh
docker compose up -d --build
docker compose ps
curl -fsS http://127.0.0.1:8080/healthz
# {"status":"ok"}
docker inspect --format '{{.State.Health.Status}}' "$(docker compose ps -q sin-rencores)"
# healthy
```

La primera comprobación del healthcheck se hace tras `start-period` (5 s) y luego cada 15 s; `docker inspect` puede mostrar `starting` durante ese primer tramo. El healthcheck del contenedor solo comprueba que el proceso HTTP responde en `/healthz`; no comprueba el túnel externo, la resolución DNS ni el estado de las salas (que son efímeras). Para diagnosticar un fallo: `docker compose logs sin-rencores` y `docker inspect` del contenedor. `docker compose stop` o `docker compose down` detienen el servicio y borran las salas.

## Túnel externo HTTP y WebSocket

La aplicación sirve HTTP y WebSocket en el mismo puerto. Compose publica el puerto en `127.0.0.1` por defecto para que solo un túnel o proxy en el host acceda a él; la URL pública debe ser la misma para la SPA, los endpoints `/api/...` y el WebSocket `wss://<host>/api/salas/{pin}/ws`.

Requisitos del túnel o proxy externo:

- Reenviar tanto HTTP como WebSocket, incluidas las cabeceras `Upgrade`, `Connection`, `Sec-WebSocket-*` y un tiempo de espera de lectura suficiente para conexiones largas.
- Conservar la cabecera `Host` con el nombre público (incluido el puerto si no es el estándar). El servidor comprueba que el `Origin` del WebSocket coincide en host y esquema con la petición; si el proxy reescribe `Host` a `127.0.0.1:8080`, el navegador recibe `403` sin cuerpo en el WebSocket.
- Terminar TLS en el túnel o proxy y enviar `X-Forwarded-Proto: https` al servicio (o `http` si publicas sin TLS). El servidor acepta `https://<host>` como origen cuando ve esa cabecera, además de cuando hay TLS directo.
- No reenviar credenciales en la URL: la credencial de cada dispositivo viaja en el cuerpo de creación/alta, en `Authorization: Bearer` para reanudar y en el primer frame del WebSocket, nunca en la ruta.

Ejemplo con Caddy en el host (conserva `Host` y añade `X-Forwarded-Proto` automáticamente, y soporta WebSocket):

```caddyfile
juego.example.es {
    reverse_proxy 127.0.0.1:8080
}
```

Ejemplo con nginx como terminador TLS:

```nginx
server {
    listen 443 ssl;
    server_name juego.example.es;
    # Los certificados se gestionan fuera de este repositorio.

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 3600s;
    }
}
```

Con `cloudflared`, el túnel debe apuntar a `http://127.0.0.1:${PORT:-8080}` conservando el `Host` público y enviando `X-Forwarded-Proto: https`. Si el túnel se ejecuta en otro contenedor, no puede acceder al loopback del host: ejecútalo con red del host o cambia `BIND_ADDR`/la red de Compose con cuidado y sin exponer el puerto a Internet. El limitador de frecuencia del servidor usa la IP de conexión (`RemoteAddr`), no `X-Forwarded-For`: detrás de un túnel todos los clientes comparten esa IP (ráfaga de 120 peticiones y recarga de 10 por segundo), lo cual es suficiente para una partida presencial pero debes conocerlo si compartes el túnel con otros usos.

Para comprobar el túnel desde fuera, abre la URL pública, crea una sala desde el móvil y confirma en las herramientas del navegador que el WebSocket `wss://.../api/salas/{pin}/ws` conecta y recibe snapshots. Un `403` en el upgrade indica un `Origin`/`Host` no coincidente o un proxy que no conserva `Host`/`X-Forwarded-Proto`; un `404` indica PIN o sala inexistente.

## Actualización

1. Etiqueta la imagen nueva con un identificador inmutable (por ejemplo el SHA corto del commit) y constrúyela en la arquitectura del host, sin borrar la imagen anterior:

   ```sh
   git rev-parse --short HEAD
   SIN_RENCORES_IMAGE=sin-rencores:$(git rev-parse --short HEAD) docker compose build
   ```

   En un host `amd64` que prepare la imagen para la Raspberry, constrúyela en cruz con `docker buildx build --platform linux/arm64 -t sin-rencores:<sha> --load .` y lleva la imagen al host ARM64 (o constrúyela allí mismo).

2. Sustituye el contenedor por la imagen nueva. Esto **reinicia el servicio y borra todas las salas**:

   ```sh
   SIN_RENCORES_IMAGE=sin-rencores:<sha> docker compose up -d --no-build
   ```

3. Verifica la salud y los logs con `docker compose ps`, `docker inspect` y `docker compose logs sin-rencores`; repite `curl -fsS http://127.0.0.1:${PORT:-8080}/healthz`. Si algo falla, vuelve a la imagen anterior.

Conserva al menos una imagen anterior (`docker image ls sin-rencores`) antes de limpiar; no ejecutes `docker image prune -a` mientras necesites la vuelta atrás. El contenedor no guarda estado, así que actualizar no requiere migraciones ni copias de seguridad, pero sí interrumpe las partidas en curso.

## Vuelta a la imagen anterior

Las imágenes locales no se borran al recrear el contenedor (`docker compose up -d` ni `docker compose down` eliminan el contenedor, no la imagen). Para volver a una versión anterior:

```sh
docker image ls sin-rencores
SIN_RENCORES_IMAGE=sin-rencores:<anterior> docker compose up -d --no-build
docker inspect --format '{{.State.Health.Status}}' "$(docker compose ps -q sin-rencores)"
```

Esto vuelve a crear el contenedor con la imagen anterior y, de nuevo, **borra las salas existentes**. Si la imagen anterior ya no está en el host, reconstruye el commit anterior con una etiqueta nueva (`git checkout <commit-anterior>` en un clon limpio, `docker compose build` o `docker buildx build --platform linux/arm64 -t sin-rencores:<anterior> --load .`) y repite el `up -d --no-build`. Confirma siempre `/healthz` y una partida de prueba antes de dar la vuelta atrás por buena.

## Verificación reproducible

Desde la raíz del repositorio:

```sh
docker compose config
docker buildx build --platform linux/arm64 -t sin-rencores:arm64 --load .
make build-arm64
file build/sin-rencores-linux-arm64
make verify
make scenario
make contenedor
```

`make verify` y `make scenario` no requieren Docker y siguen siendo ejecutables en un runner sin motor de contenedores. La construcción de la imagen, `docker compose config` y `make contenedor` sí requieren Docker.

`make contenedor` construye una imagen nativa para la arquitectura del host y la arranca en un puerto temporal publicado solo en `127.0.0.1`, con raíz de solo lectura, sin capacidades y con `no-new-privileges`. Un `trap` garantiza el apagado por SIGTERM y la retirada del contenedor y de la imagen aunque falle alguna comprobación. La misma comprobación de humo se ejecuta contra el binario en `make scenario`; reutiliza el cliente de `cmd/escenario humo` para validar `/healthz`; que `/`, `/j/{pin}` y una ruta profunda sirvan el mismo HTML y que todos los recursos referenciados de `/assets/` respondan `200` con su tipo; crea una sala con el catálogo embebido y comprueba que la pregunta de la ronda pertenece a ese catálogo; abre WebSocket como anfitrión y como observador y verifica que el observador recibe la actualización de revisión al iniciar la partida; detiene el contenedor con código de salida 0, arranca otro con la misma imagen y comprueba que la sala anterior responde `404 sala_no_encontrada`; y revisa los logs de ambos contenedores para confirmar que no contienen credenciales, cabeceras de autorización ni el PIN completo. En CI, el job `tests` ejecuta `make verify`, `make scenario` y `make contenedor`; el job `container` valida `docker compose config` y construye la imagen `linux/arm64`. Ninguna de estas órdenes publica la imagen ni se conecta a la Raspberry.
