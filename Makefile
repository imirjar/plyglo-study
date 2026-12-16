PROJECT_NAME := plyglo-study

.PHONY: docs build test fmt vet

docs:
	swag init -g server.go -d ./internal/controller/http,./internal/domain -o docs/

build:
	go build -o ./bin/$(PROJECT_NAME) ./cmd/main.go

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...
