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

## Benchmark Results

Environment:
- Machine: MacBook Air
- Requests: 20,000 synthetic requests
- Backend comparison: local mutex baseline vs Redis Lua limiter
- Redis: local Redis server via Homebrew
- Date: 29 June 2026

| Backend | Requests | Rejected | Rejection Rate | Throughput | p50 Latency | p95 Latency | p99 Latency | Max Latency |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Local mutex baseline | 20,000 | 0 | 0.00% | 35,155.42 req/sec | 2.089 ms | 5.835 ms | 9.087 ms | 103.013 ms |
| Redis Lua limiter | 20,000 | 0 | 0.00% | 19,384.02 req/sec | 6.408 ms | 7.214 ms | 14.285 ms | 27.778 ms |

The local mutex baseline is faster in single-process local testing, while the Redis Lua backend provides distributed atomic rate limiting across service instances with centralized state.

The script compares the local mutex baseline against the Redis Lua backend under the same synthetic traffic profile.
