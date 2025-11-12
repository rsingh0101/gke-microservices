APP_NAME=brief-api
CMD_PATH=cmd/server
DOCKER_IMAGE=briefio/backend:latest

.PHONY: run build test docker fmt tidy lint docker-run sqlc-sqlite sqlc-pg api compose compose-down


run:
	go run $(CMD_PATH)/main.go --config-path config.yaml

build:
	go build -o bin/$(APP_NAME) $(CMD_PATH)/main.go

test:
	go test -v ./...

lint:
	golangci-lint run ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

docker:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker run -p 8080:8080 $(DOCKER_IMAGE)

sqlc-sqlite:
	sqlc generate -f internal/sqlc/sqlc-sqlite.yaml

sqlc-pg:
	sqlc generate -f internal/sqlc/sqlc-pg.yaml
api: 
	ogen --target internal/api/gen --clean internal/api/openapi.yaml

compose:
	docker-compose up -d

compose-down:
	docker-compose down -v