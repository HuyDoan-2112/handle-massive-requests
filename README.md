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
cp .env.example .env   # first time
make tidy   # first time: downloads dependencies, writes go.sum
make up     # start local infra (docker compose)
make run    # API on :8080  →  curl localhost:8080/health
make test
```

## Configuration

The API reads its settings from environment variables. `make run` loads `.env` first when it exists.

| Variable | Default | Values |
|---|---|---|
| `POSTGRES_URL` | required | Postgres connection URL |
| `APP_ENV` | required | `development`, `staging`, `production` |
| `PORT` | required | 1 to 65535 |
| `GIN_MODE` | `debug` | `debug`, `release`, `test`; read by Gin itself |

Invalid values stop the API at startup with an error naming the setting.

## Lint and format

Needs [golangci-lint](https://golangci-lint.run) v2 (`brew install golangci-lint`). Settings live in `.golangci.yml`.

```bash
make fmt    # gofmt + goimports
make lint   # golangci-lint run
make check  # format check, vet, lint and tests; run before every commit
```

## Team
