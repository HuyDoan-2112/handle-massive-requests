# Benchmarks

## Architecture v1

![Architecture v1](load/architecture-v1.svg)

| Route | Handler | Postgres |
|---|---|---|
| `GET /api/v1/tickets?from=&to=&date=` | search | index scan on `idx_tickets_route_time` |
| `GET /api/v1/tickets/:id` | get | primary key lookup |
| `POST /api/v1/tickets` | create | insert, check constraints |
| `PATCH /api/v1/tickets/:id` | update | `COALESCE` update |
| `DELETE /api/v1/tickets/:id` | delete | delete by primary key |

## Load test

```bash
make up && make run          # API on :8080
make bench                   # go run ./bench/load
go run ./bench/load -url http://localhost:8080 -rate 1000 -duration 1m
```

The test seeds 700 tickets (20 routes, 7 days, 5 per day), sends 70% search, 25% get and 5% create at a steady rate, then deletes everything it created. It exits with status 1 when a threshold fails.

| Scenario | p95 limit | p99 limit | Error limit |
|---|---|---|---|
| search | 100 ms | 250 ms | 1% |
| get | 50 ms | 150 ms | 1% |
| create | 100 ms | 250 ms | 1% |

## Results v1

10 Dec 2026, Apple Silicon Mac, API on the host, Postgres in Docker on the same machine, 500 requests/s for 20 s, near-empty table.

| Scenario | Requests | Success | p50 | p95 | p99 | Max |
|---|---|---|---|---|---|---|
| search | 7000 | 100% | 1.1 ms | 4.4 ms | 17.3 ms | 66.0 ms |
| get | 2500 | 100% | 1.0 ms | 4.4 ms | 17.3 ms | 46.3 ms |
| create | 500 | 100% | 4.0 ms | 12.9 ms | 31.7 ms | 80.2 ms |

![Latency v1](load/latency-v1.svg)

These numbers come from a table with only the seeded rows. Search on a table with millions of rows will be slower.

## Results v1 by rate

10 Dec 2026, same setup, 15 s per rate, 100% success at every rate.

![Latency by rate v1](load/latency-by-rate-v1.svg)

| Rate (req/s) | Search p95 / p99 | Get p95 / p99 | Create p95 / p99 | API CPU | Postgres CPU |
|---|---|---|---|---|---|
| 100 | 2.8 / 4.1 ms | 2.7 / 3.4 ms | 9.9 / 21.3 ms | 7% | 4% |
| 500 | 2.4 / 4.0 ms | 2.3 / 4.5 ms | 8.3 / 14.9 ms | 15% | 18% |
| 1,000 | 1.2 / 1.9 ms | 1.2 / 1.9 ms | 4.0 / 6.2 ms | 25% | 6% |
| 5,000 | 0.35 / 1.4 ms | 0.38 / 1.3 ms | 1.4 / 7.3 ms | 43% | 17% |

CPU is percent of one core. Latency falls as the rate rises because an idle Mac lowers its CPU clock and connections sit idle between requests; compare changes at the same rate.
