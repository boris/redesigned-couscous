IMAGE=boris/commits-api
CONTAINER=commits-api
PORT=8080

## List all targets with their descriptions
help:
	@awk '/^## /{desc=substr($$0,4)} /^[a-zA-Z0-9_-]+:/{sub(":","",$$1); printf "%-10s %s\n", $$1, desc; desc=""}' Makefile

## Build the docker image
build:
	docker build -t $(IMAGE) .

## Run the container in the background
run: build
	docker run --rm -d --name $(CONTAINER) -p $(PORT):$(PORT) $(IMAGE)
	@echo "waiting for $(IMAGE) on port $(PORT)..."

## Stop and remove the running container
stop:
	@docker stop $(CONTAINER) 2>/dev/null || true
	@docker rm -f $(CONTAINER) 2>/dev/null || true

## Follow the container logs
logs:
	docker logs -f $(CONTAINER)

## Run the Go test suite
test:
	go test ./...

## Run go vet
lint:
	go vet ./...

## Build the binary locally
local:
	go build -o app .

## Remove the container and the image
clean: stop
	docker rmi -f $(IMAGE)

.PHONY: help build run stop logs test lint local clean
