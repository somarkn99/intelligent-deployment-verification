APP_NAME := idv
BIN_DIR := bin
VERSION ?= dev

.PHONY: build run test fmt vet check clean

build:
	mkdir -p $(BIN_DIR)
	go build -ldflags="-X main.version=$(VERSION)" -o $(BIN_DIR)/$(APP_NAME) ./cmd/idv

run:
	go run ./cmd/idv

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

check: vet test

clean:
	rm -rf $(BIN_DIR)

.PHONY: coverage race

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

race:
	go test -race ./...