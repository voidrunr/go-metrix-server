APP_NAME:= go-metrix-server
APP_MAIN:= ./cmd/server/main.go
BUILD_DIR:= ./build

.PHONY: all build run clean test lint format vet help

all: run

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) $(APP_MAIN)

run:
	go run $(APP_MAIN)

test:
	go test -v ./...

lint:
	go vet ./...

format:
	gofmt -w .

vet: lint

clean:
	rm -rf $(BUILD_DIR)

help:
	@echo "Usage: make <target>"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:' $(MAKEFILE_LIST) | sort | sed 's/:/ -/' | sed 's/^/  /'
