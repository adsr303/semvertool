# Makefile for semvertool

BINARY := semvertool

.PHONY: all build test fmt vet lint install clean check

all: build

build:
	go build -o $(BINARY) ./cmd

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || (echo "golangci-lint not installed, skipping lint" && exit 0)

install:
	go install ./cmd

check: fmt vet test

clean:
	rm -f $(BINARY)
