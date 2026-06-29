package limiter

import (
	"context"
	"time"
)

type Request struct {
	UserID string
	Route  string
	Cost   int64
	Now    time.Time
}

type Decision struct {
	Allowed      bool
	Reason       string
	Limit        int64
	Remaining    int64
	RetryAfter   time.Duration
	RedisLatency time.Duration
}

type Limiter interface {
	Allow(ctx context.Context, req Request) (Decision, error)
	Close() error
}

type Rule struct {
	Name  string
	Key   string
	Limit int64
}

func NormalizeRequest(req Request) Request {
	if req.UserID == "" {
		req.UserID = "anonymous"
	}
	if req.Route == "" {
		req.Route = "/"
	}
	if req.Cost <= 0 {
		req.Cost = 1
	}
	if req.Now.IsZero() {
		req.Now = time.Now()
	}
	return req
}

func Rules(req Request, userLimit, routeLimit int64) []Rule {
	return []Rule{
		{Name: "user", Key: "user:" + req.UserID, Limit: userLimit},
		{Name: "route", Key: "route:" + req.Route, Limit: routeLimit},
	}
}
