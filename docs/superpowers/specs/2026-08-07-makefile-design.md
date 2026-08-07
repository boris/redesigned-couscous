# Makefile for commits-api — Design

Date: 2026-08-07
Status: Approved by user

## Purpose

Provide a `Makefile` for the commits-api Go/Docker project that wraps the frequent development tasks: building the Docker image, running/stopping the container, testing, linting, local builds, and cleanup.

## Requirements

- Targets: `build` (default), `run`, `stop`, `logs`, `test`, `lint`, `local`, `clean`, `help`.
- Variables at top: `IMAGE=commits-api`, `CONTAINER=commits-api`, `PORT=8080`.
- `build` — `docker build -t $(IMAGE) .` (declared default target via first-target rule).
- `run` — `docker run --rm -d --name $(CONTAINER) -p $(PORT):$(PORT) $(IMAGE)` with a readiness wait before returning.
- `stop` — `docker stop $(CONTAINER)` (plus removal of any leftover container of the same name).
- `logs` — `docker logs -f $(CONTAINER)`.
- `test` — `go test ./...`.
- `lint` — `go vet ./...`.
- `local` — `go build -o app .` (host binary; `app` already gitignored).
- `clean` — force-remove the container and image: `docker rm -f $(CONTAINER); docker rmi -f $(IMAGE)`.
- `help` — prints all targets and descriptions, populated from `## comment` lines placed above each target:

```make
## <description>
target:
	...
```

Help implementation (only matches comment lines starting with `## ` so shell comments stay invisible):

```make
help: ## List all targets with their descriptions
	@grep -E '^## ' Makefile | sed 's/## //'
```

- No Makefile framework or extra dependencies; standard POSIX make syntax.

## Verification

- `make help` lists all targets with descriptions.
- `make build` produces the `commits-api` image.
- `make test` / `make lint` pass on the existing codebase.
