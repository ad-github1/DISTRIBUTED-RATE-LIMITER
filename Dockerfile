FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o /out/ratelimiter ./cmd/ratelimiter
RUN go build -o /out/loadtest ./cmd/loadtest

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/ratelimiter /usr/local/bin/ratelimiter
COPY --from=build /out/loadtest /usr/local/bin/loadtest
EXPOSE 8080
ENTRYPOINT ["ratelimiter"]
