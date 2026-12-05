BIN := bin/cactus
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build test lint clean preview

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/cactus

test:
	go test ./...

lint:
	go vet ./...
	bash -n install.sh shell/preview/render.sh shell/preview/test.sh shell/preview/lib.sh scripts/cactus-vm.sh

clean:
	rm -rf bin dist

# Capturas de cactushell (barra y dock) en docs/capturas, sin Quickshell.
preview:
	shell/preview/render.sh
