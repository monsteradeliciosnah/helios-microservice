APP=helios
BIN=bin/$(APP)

.PHONY: dev build run test tidy codegen

dev:
	go run ./cmd/server

build:
	mkdir -p bin && go build -o $(BIN) ./cmd/server

run:
	$(BIN)

test:
	go test ./... -v

tidy:
	go mod tidy

codegen:
	@echo "Placeholder for OpenAPI codegen; integrate oapi-codegen if desired."

