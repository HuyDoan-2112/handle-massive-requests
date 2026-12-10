# cache-platform

## What is this

## Status

## Project layout

```
cmd/api/            entrypoint (main.go): starts the HTTP server
internal/handler/   routes + handlers (and their tests)
internal/ticket/    ticket domain model
deploy/             docker-compose for local infra
```

## How to run

```bash
make tidy   # first time: downloads dependencies, writes go.sum
make up     # start local infra (docker compose)
make run    # API on :8080  →  curl localhost:8080/health
make test
```

## Lint and format

Needs [golangci-lint](https://golangci-lint.run) v2 (`brew install golangci-lint`). Settings live in `.golangci.yml`.

```bash
make fmt    # gofmt + goimports
make lint   # golangci-lint run
make check  # format check, vet, lint and tests; run before every commit
```

## Team
