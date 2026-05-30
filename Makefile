SHELL := /bin/bash

.PHONY: all build build-uci build-perft build-windows test fmt vet lint clean run-uci run-perft check install

BINS := bin/uci bin/perft
WIN_BINS := bin/uci.exe bin/perft.exe
GOOS_WINDOWS ?= windows
GOARCH_WINDOWS ?= amd64
CMD_UCI := ./cmd/uci
CMD_PERFT := ./cmd/perft

all: build

build: $(BINS)

build-windows: $(WIN_BINS)

bin/uci:
	@mkdir -p bin
	@echo "Building uci -> $@"
	go build -o $@ $(CMD_UCI)

bin/perft:
	@mkdir -p bin
	@echo "Building perft -> $@"
	go build -o $@ $(CMD_PERFT)

bin/uci.exe:
	@mkdir -p bin
	@echo "Building uci (windows) -> $@"
	GOOS=$(GOOS_WINDOWS) GOARCH=$(GOARCH_WINDOWS) go build -o $@ $(CMD_UCI)

bin/perft.exe:
	@mkdir -p bin
	@echo "Building perft (windows) -> $@"
	GOOS=$(GOOS_WINDOWS) GOARCH=$(GOARCH_WINDOWS) go build -o $@ $(CMD_PERFT)

install:
	go install $(CMD_UCI) $(CMD_PERFT)

test:
	go test ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, skipping"; \
	fi

run-uci: build
	./bin/uci

run-perft: build
	./bin/perft

check: fmt vet test

clean:
	rm -rf bin
