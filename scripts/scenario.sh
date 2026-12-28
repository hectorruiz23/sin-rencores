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

if ! (cd web && \
  PLAYWRIGHT_BASE_URL="$base_url" \
  PLAYWRIGHT_OUTPUT_DIR="$repo_dir/build/capturas" \
  "$NPM" run test:e2e); then
  fail "el recorrido Playwright falló contra el binario real; instala Chromium con: (cd web && npx playwright install --with-deps chromium)"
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

echo "scenario OK: health, HTML, recurso real, ruta profunda, /api fuera de la SPA y SPA real en Chromium (móvil y TV)"
