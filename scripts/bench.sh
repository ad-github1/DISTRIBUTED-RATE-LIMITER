#!/usr/bin/env sh
set -eu

REQUESTS="${REQUESTS:-20000}"
CONCURRENCY="${CONCURRENCY:-128}"
USERS="${USERS:-200}"

echo "== local mutex baseline =="
BACKEND=local USER_LIMIT=100000 ROUTE_LIMIT=100000 ADDR=:8081 go run ./cmd/ratelimiter &
LOCAL_PID=$!
sleep 1
go run ./cmd/loadtest --url http://127.0.0.1:8081/v1/resource --requests "$REQUESTS" --concurrency "$CONCURRENCY" --users "$USERS"
kill "$LOCAL_PID"
wait "$LOCAL_PID" 2>/dev/null || true

echo "== redis lua limiter =="
BACKEND=redis REDIS_ADDR="${REDIS_ADDR:-127.0.0.1:6379}" USER_LIMIT=100000 ROUTE_LIMIT=100000 ADDR=:8082 go run ./cmd/ratelimiter &
REDIS_PID=$!
sleep 1
go run ./cmd/loadtest --url http://127.0.0.1:8082/v1/resource --requests "$REQUESTS" --concurrency "$CONCURRENCY" --users "$USERS"
kill "$REDIS_PID"
wait "$REDIS_PID" 2>/dev/null || true
