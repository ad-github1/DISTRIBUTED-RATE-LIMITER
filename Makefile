GOCACHE ?= $(CURDIR)/.gocache

.PHONY: test build run-local run-redis loadtest bench

test:
	GOCACHE=$(GOCACHE) go test ./...

build:
	GOCACHE=$(GOCACHE) go build -o bin/ratelimiter ./cmd/ratelimiter
	GOCACHE=$(GOCACHE) go build -o bin/loadtest ./cmd/loadtest

run-local:
	BACKEND=local go run ./cmd/ratelimiter

run-redis:
	BACKEND=redis REDIS_ADDR=127.0.0.1:6379 go run ./cmd/ratelimiter

loadtest:
	go run ./cmd/loadtest --url http://127.0.0.1:8080/v1/resource --requests 10000 --concurrency 128 --users 200

bench:
	sh scripts/bench.sh
