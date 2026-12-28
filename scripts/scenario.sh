#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
repo_dir="$(pwd -P)"

BIN="${BIN:-build/sin-rencores}"
NPM="${NPM:-npm}"
if [[ ! -x "$BIN" ]]; then
  echo "scenario: no existe el binario $BIN; ejecuta make build" >&2
  exit 1
fi

workdir="$(mktemp -d)"
server_pid=""

cleanup() {
  if [[ -n "$server_pid" ]] && kill -0 "$server_pid" 2>/dev/null; then
    kill -TERM "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi
  rm -rf "$workdir"
}
trap cleanup EXIT

fail() {
  echo "scenario: FALLO: $*" >&2
  exit 1
}

peticion_api() {
  local ruta="$1" cuerpo="$2" fichero="$3" cabeceras="$4"
  shift 4
  local argumentos=(-sS --max-time 5 -D "$cabeceras" -o "$fichero" -w '%{http_code}'
    -X POST "$base_url$ruta" -H 'Content-Type: application/json' "$@")
  if [[ -n "$cuerpo" ]]; then
    argumentos+=(--data-binary "$cuerpo")
  fi
  curl "${argumentos[@]}"
}

extraer_campo() {
  local campo="$1" fichero="$2"
  sed -n "s/.*\"$campo\":\"\\([^\"]*\\)\".*/\\1/p" "$fichero" | head -n 1
}

"$BIN" -addr 127.0.0.1:0 >"$workdir/server.out" 2>"$workdir/server.err" &
server_pid=$!

base_url=""
for _ in $(seq 1 100); do
  if grep -q '^Listening on http://' "$workdir/server.out" 2>/dev/null; then
    base_url="$(sed -n 's/^Listening on \(http:\/\/[^[:space:]]*\).*/\1/p' "$workdir/server.out" | head -n 1)"
    break
  fi
  if ! kill -0 "$server_pid" 2>/dev/null; then
    cat "$workdir/server.err" >&2
    fail "el servidor terminó antes de anunciar su dirección"
  fi
  sleep 0.05
done
[[ -n "$base_url" ]] || fail "el servidor no anunció una dirección http"

status="$(curl -sS --max-time 5 -o "$workdir/health.json" -w '%{http_code}' "$base_url/healthz")" ||
  fail "GET /healthz falló"
[[ "$status" == "200" ]] || fail "GET /healthz devolvió $status, esperaba 200"
grep -q '"status":"ok"' "$workdir/health.json" ||
  fail "GET /healthz no devolvió {\"status\":\"ok\"}"

if ! "$BIN" -addr "${base_url#http://}" -healthcheck; then
  fail "el modo -healthcheck del binario no aceptó /healthz"
fi

status="$(curl -sS --max-time 5 -D "$workdir/index.headers" -o "$workdir/index.html" -w '%{http_code}' "$base_url/")" ||
  fail "GET / falló"
[[ "$status" == "200" ]] || fail "GET / devolvió $status, esperaba 200"
grep -qi '^content-type: text/html' "$workdir/index.headers" ||
  fail "GET / no devolvió Content-Type text/html"
grep -q 'id="root"' "$workdir/index.html" ||
  fail "GET / no devolvió el HTML de la SPA"

mapfile -t assets < <(grep -oE '"/assets/[^"]+"' "$workdir/index.html" | tr -d '"' | sort -u)
[[ ${#assets[@]} -gt 0 ]] || fail "index.html no referencia ningún recurso real en /assets/"

js_assets=0
for asset in "${assets[@]}"; do
  slug="$(printf '%s' "$asset" | tr -c 'A-Za-z0-9._-' '_')"
  body="$workdir/asset_$slug"
  headers="$body.headers"
  status="$(curl -sS --max-time 5 -D "$headers" -o "$body" -w '%{http_code}' "$base_url$asset")" ||
    fail "GET $asset falló"
  [[ "$status" == "200" ]] || fail "GET $asset devolvió $status, esperaba 200"
  [[ -s "$body" ]] || fail "GET $asset devolvió un cuerpo vacío"
  if [[ "$asset" == *.js ]]; then
    js_assets=$((js_assets + 1))
    grep -qi '^content-type: .*javascript' "$headers" ||
      fail "$asset no se sirvió como JavaScript"
  fi
done
[[ $js_assets -gt 0 ]] || fail "no se comprobó ningún recurso JavaScript del build"

status="$(curl -sS --max-time 5 -o "$workdir/deep.html" -w '%{http_code}' "$base_url/sala/PRUEBA/ronda/2")" ||
  fail "GET de ruta profunda falló"
[[ "$status" == "200" ]] || fail "la ruta profunda devolvió $status, esperaba 200"
cmp -s "$workdir/index.html" "$workdir/deep.html" ||
  fail "la ruta profunda no devolvió el mismo HTML que la raíz"

status="$(curl -sS --max-time 5 -o "$workdir/api.json" -w '%{http_code}' "$base_url/api/salas")" ||
  fail "GET /api/salas falló"
[[ "$status" == "404" ]] || fail "GET /api/salas devolvió $status, esperaba 404"
if grep -q 'id="root"' "$workdir/api.json"; then
  fail "GET /api/salas devolvió la SPA en vez de 404"
fi

# Humo reutilizable (el mismo que ejecuta make contenedor): salud, SPA y
# recursos de /j/{pin}, ruta profunda, catálogo embebido y actualización WS
# observada por un observador contra el binario real.
if ! (cd "$repo_dir" && go run ./cmd/escenario humo "$base_url"); then
  fail "el recorrido de humo del binario real falló"
fi

# Identidad temporal por HTTP: creación, alta, observador, reanudación, límites
# y redacción de logs contra el binario real.
status="$(peticion_api "/api/salas" \
  '{"modalidad":"anfitrion_jugador","perfil":{"nombre":"Héctor","avatar":"zorro"}}' \
  "$workdir/crear.json" "$workdir/crear.headers")" || fail "POST /api/salas falló"
[[ "$status" == "201" ]] || fail "POST /api/salas devolvió $status, esperaba 201"
grep -qi '^content-type: application/json' "$workdir/crear.headers" ||
  fail "POST /api/salas no devolvió JSON"
grep -qi '^cache-control: no-store' "$workdir/crear.headers" ||
  fail "POST /api/salas no devolvió Cache-Control: no-store"
pin="$(extraer_campo pin "$workdir/crear.json")"
credencial="$(extraer_campo credencial "$workdir/crear.json")"
[[ "$pin" =~ ^[A-Z0-9]{6}$ ]] || fail "PIN creado inválido: $pin"
[[ "$credencial" =~ ^sr_[A-Za-z0-9_-]{43,}$ ]] || fail "credencial creada inválida"
grep -q "\"url_publica\":\"/j/$pin\"" "$workdir/crear.json" ||
  fail "el snapshot no contiene la URL pública /j/$pin"
grep -q '"rol":"anfitrion_jugador"' "$workdir/crear.json" ||
  fail "el snapshot de creación no identifica al anfitrión jugador"
ocurrencias="$(grep -oF "$credencial" "$workdir/crear.json" | wc -l | tr -d ' ')"
[[ "$ocurrencias" == "1" ]] || fail "la credencial de anfitrión no aparece una sola vez en el cuerpo"

status="$(curl -sS --max-time 5 -o "$workdir/publica.html" -w '%{http_code}' "$base_url/j/$pin")" ||
  fail "GET /j/$pin falló"
[[ "$status" == "200" ]] || fail "GET /j/$pin devolvió $status, esperaba 200"
cmp -s "$workdir/index.html" "$workdir/publica.html" ||
  fail "GET /j/$pin no devolvió la SPA"
if grep -qF "$credencial" "$workdir/publica.html"; then
  fail "la URL pública /j/$pin contiene una credencial"
fi

status="$(peticion_api "/api/salas/$pin/jugadores" '{"nombre":"Carlos","avatar":"gato"}' \
  "$workdir/alta.json" "$workdir/alta.headers")" || fail "POST alta de jugador falló"
[[ "$status" == "201" ]] || fail "POST alta de jugador devolvió $status, esperaba 201"
credencial_jugador="$(extraer_campo credencial "$workdir/alta.json")"
[[ "$credencial_jugador" =~ ^sr_[A-Za-z0-9_-]{43,}$ ]] ||
  fail "credencial de jugador inválida"
[[ "$credencial_jugador" != "$credencial" ]] ||
  fail "el jugador recibió la misma credencial que el anfitrión"
grep -q '"rol":"jugador"' "$workdir/alta.json" ||
  fail "el snapshot de alta no identifica el rol jugador"

status="$(peticion_api "/api/salas/$pin/jugadores" '{"nombre":"  CARLOS  ","avatar":"oso"}' \
  "$workdir/duplicado.json" "$workdir/duplicado.headers")" || fail "POST alta duplicada falló"
[[ "$status" == "409" ]] || fail "el nombre duplicado devolvió $status, esperaba 409"
grep -q '"codigo":"nombre_duplicado"' "$workdir/duplicado.json" ||
  fail "el nombre duplicado no devolvió nombre_duplicado"
if grep -qF "$credencial" "$workdir/duplicado.json" || grep -qF "$credencial_jugador" "$workdir/duplicado.json"; then
  fail "un error devolvió una credencial"
fi

status="$(peticion_api "/api/salas/$pin/observadores" '{}' \
  "$workdir/observador.json" "$workdir/observador.headers")" || fail "POST alta de observador falló"
[[ "$status" == "201" ]] || fail "POST alta de observador devolvió $status, esperaba 201"
credencial_observador="$(extraer_campo credencial "$workdir/observador.json")"
grep -q '"rol":"observador"' "$workdir/observador.json" ||
  fail "el snapshot de observador no identifica el rol observador"
grep -q '"puede_aportar":false' "$workdir/observador.json" ||
  fail "el observador no debe poder aportar"

status="$(peticion_api "/api/salas/$pin/reanudar" "" "$workdir/reanudar.json" "$workdir/reanudar.headers" \
  -H "Authorization: Bearer $credencial_observador")" || fail "POST reanudar falló"
[[ "$status" == "200" ]] || fail "POST reanudar devolvió $status, esperaba 200"
grep -q '"tipo":"snapshot"' "$workdir/reanudar.json" ||
  fail "reanudar no devolvió snapshot"
grep -q '"rol":"observador"' "$workdir/reanudar.json" ||
  fail "reanudar no conservó el rol observador"
if grep -qF "$credencial_observador" "$workdir/reanudar.json"; then
  fail "la respuesta de reanudar devolvió la credencial"
fi

status="$(peticion_api "/api/salas" '{"modalidad":"anfitrion_director"}' \
  "$workdir/otra.json" "$workdir/otra.headers")" || fail "POST segunda sala falló"
[[ "$status" == "201" ]] || fail "POST segunda sala devolvió $status, esperaba 201"
pin_otra="$(extraer_campo pin "$workdir/otra.json")"
status="$(peticion_api "/api/salas/$pin_otra/reanudar" "" "$workdir/ajena.json" "$workdir/ajena.headers" \
  -H "Authorization: Bearer $credencial")" || fail "POST reanudar con credencial ajena falló"
[[ "$status" == "401" ]] || fail "la credencial de otra sala devolvió $status, esperaba 401"
grep -q '"codigo":"credencial_invalida"' "$workdir/ajena.json" ||
  fail "la credencial de otra sala no devolvió credencial_invalida"
if grep -qF "$credencial" "$workdir/ajena.json"; then
  fail "el error de credencial ajena devolvió la credencial"
fi

relleno="$(head -c 17000 /dev/zero | tr '\0' 'a')"
cuerpo_grande="{\"modalidad\":\"anfitrion_director\",\"preguntas\":{\"fuente\":\"propias\",\"propias\":\"$relleno\"}}"
status="$(peticion_api "/api/salas" "$cuerpo_grande" "$workdir/grande.json" "$workdir/grande.headers")" ||
  fail "POST de cuerpo excesivo falló"
[[ "$status" == "413" ]] || fail "el cuerpo excesivo devolvió $status, esperaba 413"
grep -q '"codigo":"cuerpo_demasiado_grande"' "$workdir/grande.json" ||
  fail "el cuerpo excesivo no devolvió cuerpo_demasiado_grande"

for token in "$credencial" "$credencial_jugador" "$credencial_observador"; do
  if grep -qF "$token" "$workdir/server.err"; then
    fail "los logs del servidor contienen una credencial"
  fi
done
if grep -qE 'Bearer|Authorization' "$workdir/server.err"; then
  fail "los logs del servidor contienen cabeceras de autorización"
fi
if grep -qF "$pin" "$workdir/server.err" || grep -qF "$pin_otra" "$workdir/server.err"; then
  fail "los logs del servidor contienen un PIN completo"
fi
grep -q 'operacion=crear_sala' "$workdir/server.err" ||
  fail "el servidor no registró los metadatos de las peticiones HTTP"

# Recorrido WebSocket real contra el mismo binario: dos salas, votos y cambio,
# privacidad de confirmaciones y snapshots, rechazos de control y límites.
if ! (cd "$repo_dir" && go run ./cmd/escenario "$base_url"); then
  fail "el recorrido WebSocket real falló"
fi
if grep -qE 'sr_[A-Za-z0-9_-]{43,}' "$workdir/server.err"; then
  fail "los logs del servidor contienen una credencial tras el recorrido WebSocket"
fi
if grep -qE 'Bearer|Authorization' "$workdir/server.err"; then
  fail "los logs del servidor contienen cabeceras tras el recorrido WebSocket"
fi
grep -q 'operacion=websocket' "$workdir/server.err" ||
  fail "el servidor no registró los metadatos de las conexiones WebSocket"

if ! (cd web && \
  PLAYWRIGHT_BASE_URL="$base_url" \
  PLAYWRIGHT_OUTPUT_DIR="$repo_dir/build/capturas" \
  VISUAL_CAPTURAS_DIR="$repo_dir/build/capturas/entrega" \
  "$NPM" run test:e2e); then
  fail "el recorrido Playwright falló contra el binario real; instala Chromium con: (cd web && npx playwright install --with-deps chromium)"
fi

for captura in \
  lobby-movil.png lobby-tv.png \
  votacion-movil.png votacion-tv.png \
  pausa-movil.png pausa-tv.png \
  podio-movil.png podio-tv.png \
  clasificacion-movil.png clasificacion-tv.png \
  foco-movil.png foco-tv.png \
  movimiento-reducido-movil.png movimiento-reducido-tv.png \
  evidencia.json clasificacion.txt \
  portada-movil.png portada-tv.png \
  escenario-lobby-movil.png escenario-lobby-tv.png \
  escenario-pulla-movil.png escenario-pulla-tv.png \
  escenario-palazo-movil.png escenario-palazo-tv.png \
  escenario-carino-movil.png escenario-carino-tv.png \
  escenario-curacion-movil.png escenario-curacion-tv.png \
  escenario-neutro-movil.png escenario-neutro-tv.png \
  escenario-empate-movil.png escenario-empate-tv.png \
  escenario-final-movil.png escenario-final-tv.png \
  escenario-evidencia.json; do
  [[ -s "$repo_dir/build/capturas/entrega/$captura" ]] ||
    fail "falta la captura de revisión visual build/capturas/entrega/$captura"
done
for reaccion in palazo curacion; do
  for vista in movil tv; do
    for indice in 01 02 03 04 05 06; do
      captura="secuencia-$reaccion-$vista-$indice.png"
      [[ -s "$repo_dir/build/capturas/entrega/$captura" ]] ||
        fail "falta la secuencia de revisión visual build/capturas/entrega/$captura"
    done
  done
done
if grep -qE 'sr_[A-Za-z0-9_-]{43,}' "$workdir/server.err"; then
  fail "los logs del servidor contienen una credencial tras Playwright"
fi
if grep -qE 'Bearer|Authorization' "$workdir/server.err"; then
  fail "los logs del servidor contienen cabeceras tras Playwright"
fi

kill -TERM "$server_pid"
for _ in $(seq 1 100); do
  kill -0 "$server_pid" 2>/dev/null || break
  sleep 0.05
done
if kill -0 "$server_pid" 2>/dev/null; then
  fail "el servidor no terminó tras SIGTERM"
fi
wait "$server_pid" 2>/dev/null || true
server_pid=""

echo "scenario OK: health, HTML, recurso real, ruta profunda, /j/{pin}, humo del binario (assets de /j/{pin}, ruta profunda, catálogo, actualización WS del observador), HTTP de identidad temporal (crear, alta, observador, reanudar, límites, logs redactados), WebSocket real (dos salas, voto cambiable, confirmaciones privadas, progreso agregado sin desglose por persona, control denegado, cierre y avance, privacidad JSON, origen ajeno y frame gigante; recarga tras votar sin doble voto ni duplicados, cierre tardío de socket viejo, caída del host con pausa automática y reanudación manual con restante congelado, reconexión en resultado, credencial caducada 401/4401 y otra sala operativa), /api fuera de la SPA y SPA real en Chromium (móvil y TV, creación con ambas modalidades, alta por PIN y enlace tras refrescar, observador sin perfil, errores con datos conservados, lobby sincronizado con altas y bajas, mínimo de inicio, QR local decodificado, copia de enlace sin privilegios, aportes anónimos vacíos y válidos sin interrumpir la ronda activa, TV sin controles de edición, papeleta móvil con autovoto y cambio de voto, privacidad de la selección, TV con pregunta larga y progreso agregado, alta tardía, cierre simultáneo e intento tardío rechazado; revelación del podio con empate múltiple al 25 % en móvil y TV, pregunta larga y nombres extensos, solo top 3, porcentajes iguales legibles, controles separados, TV sin controles ni QR ni datos privados en el árbol accesible, sin autoavance y desaparición tras Siguiente con capturas revelacion-movil.png y revelacion-tv.png; dirección móvil con pausa de reloj y votos congelados, recarga del host, reanudación con el mismo restante y reintento tras corte, cancelación y confirmación de salto y finalización, cola agotada con aporte y continuación, invitada sin mandos, anfitrión director sin voto, TV siguiendo todas las fases sin dirigir y aviso de sala caducada; final con empate en cabeza, alta tardía, salida antes de cerrar la primera ronda, final durante pregunta posterior sin sumar el turno abierto, anfitrión jugador y director, clasificación idéntica en móvil y TV, rechazo partida_finalizada de comandos de juego tras finalizar y salida al inicio limpiando la identidad local, con capturas final-movil.png y final-tv.png; multijugador con cinco jugadores y una TV: ejemplo base 60/20/20, cola A→X→Y→B, cambio de voto, pausa con recarga y reanudación, empate 40/40/20 en la ronda siguiente, podio vacío, final durante la ronda abierta sin sumar, clasificación final conocida 2/2/2/1/0, privacidad de WS y DOM por rol sin credenciales ni atribuciones en el progreso agregado, alta tardía y recarga con capturas multijugador-tv.png, multijugador-final-movil.png y multijugador-final-tv.png); partida de demostración reproducible con preguntas de ejemplo de tono prefijado solo en el binario de escenario -tags escenario (cuatro toques de portada, creación de sala, pulla unánime y palazo, cariño al mismo personaje, pregunta propia sin tono con resultado neutro, empate, reconexión sin repetir reacción y final con clasificación intacta, capturas y secuencias de palazo y curación en móvil y TV, ausencia de indicadores de ego/daño y privacidad de WS y DOM); recorrido visual reproducible con 20 identidades sintéticas en móvil 360×800 y TV 1920×1080 (lobby 4×5, votación con progreso agregado y pregunta de 193 caracteres, pausa, podio con empate al 25 %, clasificación 10×2 con tres ganadores, foco visible sin recorte y movimiento reducido) con capturas en build/capturas/entrega/ y evidencia en evidencia.json y clasificacion.txt"
