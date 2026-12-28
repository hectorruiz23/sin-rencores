SHELL := /bin/bash
GO ?= go
NPM ?= npm
BIN := build/sin-rencores

.PHONY: verify scenario deps frontend build clean

web/node_modules/.ci-stamp: web/package.json web/package-lock.json
	cd web && $(NPM) ci
	@touch $@

deps: web/node_modules/.ci-stamp

frontend: deps
	cd web && $(NPM) run build

build: frontend
	@mkdir -p build
	$(GO) build -o $(BIN) .

verify: frontend
	cd web && $(NPM) run test
	cd web && $(NPM) run typecheck
	$(GO) test -race ./...
	@mkdir -p build
	$(GO) build -o $(BIN) .

scenario: build
	$(GO) test -count=1 -v -run '^TestIntegracion' ./internal/dominio
	BIN="$(BIN)" NPM="$(NPM)" ./scripts/scenario.sh

clean:
	rm -rf build web/dist web/node_modules
