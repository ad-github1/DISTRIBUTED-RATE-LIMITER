# Distributed Rate Limiter Microservice

A Go API rate limiter with per-user and per-route throttling, Redis-backed atomic Lua scripts, a mutex-based local baseline, Docker Compose, pprof, Prometheus-style metrics, and synthetic load testing.

## Features

- Sliding-window counter limiter.
- Per-user and per-route limits evaluated together.
- Redis backend using a single atomic Lua script.
- Local mutex baseline for comparison and tests.
- HTTP service with `X-User-ID` identity extraction.
- `429 Too Many Requests` responses with `Retry-After` and `X-RateLimit-*` headers.
- Prometheus metrics for request rate, rejection rate, Redis latency, and API latency.
- pprof endpoints under `/debug/pprof/`.
- Docker Compose stack with Redis.
- Synthetic load tester and benchmark script.

## Quick Start

Run locally without Redis using the mutex baseline:

```bash
git clone https://github.com/ad-github1/DISTRIBUTED-RATE-LIMITER.git
cd DISTRIBUTED-RATE-LIMITER
BACKEND=local USER_LIMIT=5 ROUTE_LIMIT=20 go run ./cmd/ratelimiter
```

In another terminal:

```bash
go run ./cmd/loadtest --url http://127.0.0.1:8080/v1/resource --requests 1000 --concurrency 32 --users 20
curl http://127.0.0.1:8080/metrics
```

Run with Redis:

```bash
docker compose up --build ratelimiter redis
```

Load test the Docker stack:

```bash
docker compose --profile loadtest up --build loadtest
```

## Configuration

| Env var | Default | Description |
|---|---:|---|
| `ADDR` | `:8080` | HTTP bind address |
| `BACKEND` | `local` | `local` or `redis` |
| `REDIS_ADDR` | `127.0.0.1:6379` | Redis address |
| `WINDOW_MS` | `1000` | Sliding-window size |
| `USER_LIMIT` | `50` | Max requests per user/window |
| `ROUTE_LIMIT` | `200` | Max requests per route/window |

## Metrics

`/metrics` exposes:

- `rate_limiter_requests_total`
- `rate_limiter_rejections_total`
- `rate_limiter_api_latency_seconds`
- `rate_limiter_redis_latency_seconds`

## Profiling

pprof is enabled:

```bash
go tool pprof http://127.0.0.1:8080/debug/pprof/profile?seconds=20
```

## Benchmark Baseline

With Redis running locally:

```bash
sh scripts/bench.sh
```

The script compares the local mutex baseline against the Redis Lua backend under the same synthetic traffic profile.
