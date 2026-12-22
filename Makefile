SHELL := /bin/bash

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
RELEASE_BUILD_DATE ?= $(shell git log -1 --format=%cI 2>/dev/null | grep . || echo unknown)
BIN := bin/audiofonyx
LDFLAGS := -s -w \
	-X github.com/kiwinho/audiofonyx/internal/buildinfo.Version=$(VERSION) \
	-X github.com/kiwinho/audiofonyx/internal/buildinfo.Commit=$(COMMIT) \
	-X github.com/kiwinho/audiofonyx/internal/buildinfo.Date=$(BUILD_DATE)
GO_PACKAGES := ./cmd/... ./internal/...

.DEFAULT_GOAL := help
.PHONY: help setup web-deps web-build go-build build release-bundles run dev dev-server dev-web \
	test test-go test-web test-release lint fmt tidy clean

help:
	@echo "Audiofonyx development tasks"
	@echo ""
	@echo "  make setup       Install frontend dependencies"
	@echo "  make run         Build web + server and run on http://127.0.0.1:8080"
	@echo "  make dev         Run Go server and Vite dev server together"
	@echo "  make build       Build embedded web assets and the static Go binary"
	@echo "  make release-bundles RELEASE_DIR=/path/to/output   Build local Linux tarballs and SHA256SUMS"
	@echo "  make test        Run Go and frontend tests/checks"
	@echo "  make test-release Run the release and installer tests"
	@echo "  make lint        Check formatting and static analysis"
	@echo "  make fmt         Format Go and frontend sources"
	@echo "  make clean       Remove build output (keeps the web embed placeholder)"

setup: web-deps

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci

web-deps: web/node_modules

web-build: web/node_modules
	cd web && npm run build
	rm -rf internal/webui/dist
	mkdir -p internal/webui/dist
	cp -R web/build/. internal/webui/dist/
	touch internal/webui/dist/.gitkeep

go-build: web-build
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/audiofonyx

build: go-build

release-bundles: export RELEASE_DIR := $(RELEASE_DIR)
release-bundles: export RELEASE_VERSION := $(VERSION)
release-bundles: export RELEASE_COMMIT := $(COMMIT)
release-bundles: export RELEASE_BUILD_DATE := $(RELEASE_BUILD_DATE)
release-bundles: export AUDIOFONYX_WEB_BUILD_ID := $(VERSION):$(COMMIT)
release-bundles: web-build
	go run ./scripts/release-bundles.go

run: build
	./$(BIN)

dev-server:
	go run ./cmd/audiofonyx

dev-web: web/node_modules
	cd web && npm run dev

dev: web/node_modules
	bash scripts/dev.sh

test: test-go test-web

test-go:
	go test $(GO_PACKAGES)

test-web: web/node_modules
	cd web && npm run test && npm run check

# The installer tests need the openssl command.
test-release:
	bash -n install.sh scripts/release.sh scripts/release-image-tags.sh
	go test ./scripts/sign-release
	cd scripts && go test release-bundles.go release-bundles_test.go
	python3 -B scripts/test-release.py
	python3 -B scripts/test-system-installer.py
	python3 -B scripts/test-system-schema-enable.py
	python3 -B scripts/test-system-schema-maintenance.py
	python3 -B scripts/test-native-release.py
	python3 -B scripts/test-native-channel-port.py
	python3 -B -m unittest discover -s scripts -p 'test_native_*.py'
	python3 -B scripts/test-native-migration-preflight.py
	python3 -B scripts/test-native-migration-maintenance.py
	python3 -B scripts/test-native-web-migration.py

lint:
	@test -z "$$(gofmt -l cmd internal)" || (echo "gofmt needed. Run 'make fmt'." && exit 1)
	go vet $(GO_PACKAGES)
	cd web && npm run lint

fmt:
	gofmt -w cmd internal
	cd web && npm run format

tidy:
	go mod tidy

clean:
	rm -rf bin web/build web/.svelte-kit
	rm -rf internal/webui/dist
	mkdir -p internal/webui/dist
	touch internal/webui/dist/.gitkeep
