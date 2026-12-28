SHELL := /bin/bash
GO ?= go
NPM ?= npm
BIN := build/sin-rencores
BIN_ESCENARIO := build/sin-rencores-escenario

.PHONY: verify scenario capturas contenedor deps frontend build build-escenario build-arm64 clean

web/node_modules/.ci-stamp: web/package.json web/package-lock.json
	cd web && $(NPM) ci
	@touch $@

deps: web/node_modules/.ci-stamp

frontend: deps
	cd web && $(NPM) run build

build: frontend
	@mkdir -p build
	$(GO) build -o $(BIN) .

build-escenario: frontend
	@mkdir -p build
	$(GO) build -tags escenario -o $(BIN_ESCENARIO) .

verify: frontend
	cd web && $(NPM) run test
	cd web && $(NPM) run typecheck
	$(GO) test -race ./...
	@mkdir -p build
	$(GO) build -o $(BIN) .

build-arm64: frontend
	@mkdir -p build
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o build/sin-rencores-linux-arm64 .
	@file build/sin-rencores-linux-arm64

scenario: build-escenario
	$(GO) test -count=1 -v -run '^TestIntegracion' ./internal/dominio
	$(GO) test -count=1 -tags escenario -run '^TestEscenario' ./internal/transporte
	BIN="$(BIN_ESCENARIO)" NPM="$(NPM)" ./scripts/scenario.sh

capturas: build-escenario
	cd web && PLAYWRIGHT_BIN="$(CURDIR)/$(BIN_ESCENARIO)" VISUAL_CAPTURAS_DIR="$(CURDIR)/build/capturas/entrega" $(NPM) run test:e2e -- e2e/visual.spec.ts e2e/escenario.spec.ts

contenedor:
	./scripts/contenedor.sh

clean:
	rm -rf build web/dist web/node_modules
