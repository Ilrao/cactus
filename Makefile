BIN := bin/cactus
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build test lint clean

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/cactus

test:
	go test ./...

lint:
	go vet ./...
	bash -n install.sh installer/*.sh

clean:
	rm -rf bin dist
