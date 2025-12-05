.PHONY: build run test tidy docker-build docker-up docker-down

DOCKERFILE = jcdigital-docker-container/Dockerfile
COMPOSE = deployments/docker-compose.yml
IMAGE = jcdservice

build:
	go build -o bin/jcdservice ./cmd/jcdservice

run:
	go run ./cmd/jcdservice

test:
	go test ./... -v

tidy:
	go mod tidy

docker-build:
	docker build --no-cache -t $(IMAGE) -f $(DOCKERFILE) .

docker-up:
	docker compose -f $(COMPOSE) up -d --build

docker-down:
	docker compose -f $(COMPOSE) down
