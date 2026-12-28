#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

image="sin-rencores:contenedor-$$"
workdir="$(mktemp -d)"
contenedores=()

cleanup() {
  if [[ ${#contenedores[@]} -gt 0 ]]; then
    for nombre in "${contenedores[@]}"; do
      docker rm -f "$nombre" >/dev/null 2>&1 || true
    done
  fi
  docker image rm -f "$image" >/dev/null 2>&1 || true
  rm -rf "$workdir"
}
trap cleanup EXIT
trap 'exit 130' INT TERM

fail() {
  echo "contenedor: FALLO: $*" >&2
  exit 1
}

command -v docker >/dev/null 2>&1 || fail "docker no está disponible"
command -v curl >/dev/null 2>&1 || fail "curl no está disponible"

echo "contenedor: construyendo imagen nativa $image"
if ! docker build -t "$image" . >"$workdir/build.log" 2>&1; then
  cat "$workdir/build.log" >&2
  fail "docker build falló"
fi

arrancar() {
  local nombre="$1"
  contenedores+=("$nombre")
  docker run -d --name "$nombre" \
    --read-only --cap-drop ALL --security-opt no-new-privileges:true \
    -p 127.0.0.1::8080 "$image" >/dev/null || fail "no se pudo arrancar el contenedor"
  local puerto
  puerto="$(docker port "$nombre" 8080/tcp | head -n 1 | sed 's/.*://')"
  [[ "$puerto" =~ ^[0-9]+$ ]] || fail "no se pudo obtener el puerto temporal del contenedor"
  base="http://127.0.0.1:$puerto"
  local intento
  for intento in $(seq 1 100); do
    if curl -fsS --max-time 2 "$base/healthz" >/dev/null 2>&1; then
      return 0
    fi
    if ! docker inspect -f '{{.State.Running}}' "$nombre" 2>/dev/null | grep -q true; then
      docker logs "$nombre" >&2 || true
      fail "el contenedor terminó antes de responder /healthz"
    fi
    sleep 0.1
  done
  docker logs "$nombre" >&2 || true
  fail "el contenedor no respondió /healthz a tiempo"
}

detener() {
  local nombre="$1"
  docker stop --time 5 "$nombre" >/dev/null || fail "el contenedor no se detuvo con SIGTERM"
  local codigo
  codigo="$(docker inspect -f '{{.State.ExitCode}}' "$nombre")"
  [[ "$codigo" == "0" ]] || fail "el contenedor terminó con código $codigo, esperaba 0"
}

revisar_logs() {
  local nombre="$1" pin="$2" operacion="$3" fichero="$workdir/$1.log"
  docker logs "$nombre" >"$fichero" 2>&1
  if grep -qE 'sr_[A-Za-z0-9_-]{43,}' "$fichero"; then
    fail "los logs del contenedor contienen una credencial"
  fi
  if grep -qE 'Bearer|Authorization' "$fichero"; then
    fail "los logs del contenedor contienen cabeceras de autorización"
  fi
  if [[ -n "$pin" ]] && grep -qF "$pin" "$fichero"; then
    fail "los logs del contenedor contienen el PIN completo"
  fi
  grep -q "operacion=$operacion" "$fichero" ||
    fail "los logs del contenedor no registraron la operación $operacion"
}

primer_nombre="sin-rencores-contenedor-1-$$"
arrancar "$primer_nombre"
salida="$(go run ./cmd/escenario humo "$base")" ||
  fail "la prueba de humo del contenedor falló"
printf '%s\n' "$salida"
pin="$(printf '%s\n' "$salida" | sed -n 's/.*pin=\([A-Z0-9]\{6\}\).*/\1/p' | head -n 1)"
[[ "$pin" =~ ^[A-Z0-9]{6}$ ]] || fail "la prueba de humo no informó de un PIN válido"
detener "$primer_nombre"
revisar_logs "$primer_nombre" "$pin" crear_sala

segundo_nombre="sin-rencores-contenedor-2-$$"
arrancar "$segundo_nombre"
credencial="sr_$(printf 'a%.0s' $(seq 1 43))"
estado="$(curl -sS --max-time 5 -o "$workdir/reanudar.json" -w '%{http_code}' \
  -X POST "$base/api/salas/$pin/reanudar" \
  -H "Authorization: Bearer $credencial")" || fail "POST /api/salas/$pin/reanudar falló"
[[ "$estado" == "404" ]] || fail "tras reiniciar, la sala $pin devolvió $estado, esperaba 404"
grep -q '"codigo":"sala_no_encontrada"' "$workdir/reanudar.json" ||
  fail "la sala anterior no devolvió sala_no_encontrada tras reiniciar"
detener "$segundo_nombre"
revisar_logs "$segundo_nombre" "$pin" reanudar

echo "contenedor OK: imagen nativa, salud, assets de /j/$pin, ruta profunda, catálogo, actualización WS del observador, logs sin credenciales y sala perdida tras detener y arrancar"
