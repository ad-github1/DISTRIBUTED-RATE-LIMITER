package limiter

import (
	"context"
	"strconv"
	"time"

	"github.com/example/distributed-rate-limiter/internal/redisresp"
)

type RedisSlidingWindowLimiter struct {
	client     *redisresp.Client
	sha        string
	window     time.Duration
	userLimit  int64
	routeLimit int64
	keyPrefix  string
}

func NewRedisSlidingWindowLimiter(addr string, window time.Duration, userLimit, routeLimit int64) (*RedisSlidingWindowLimiter, error) {
	client, err := redisresp.Dial(addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	sha, err := client.ScriptLoad(context.Background(), SlidingWindowLua)
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	return &RedisSlidingWindowLimiter{
		client:     client,
		sha:        sha,
		window:     window,
		userLimit:  userLimit,
		routeLimit: routeLimit,
		keyPrefix:  "rl:",
	}, nil
}

func (l *RedisSlidingWindowLimiter) Allow(ctx context.Context, req Request) (Decision, error) {
	req = NormalizeRequest(req)
	start := time.Now()
	args := []string{
		strconv.FormatInt(req.Now.UnixMilli(), 10),
		strconv.FormatInt(l.window.Milliseconds(), 10),
		strconv.FormatInt(req.Cost, 10),
		"2",
	}
	for _, rule := range Rules(req, l.userLimit, l.routeLimit) {
		args = append(args, rule.Name, l.keyPrefix+rule.Key, strconv.FormatInt(rule.Limit, 10))
	}
	reply, err := l.client.EvalSHA(ctx, l.sha, nil, args)
	latency := time.Since(start)
	if err != nil && redisresp.IsNoScript(err) {
		sha, loadErr := l.client.ScriptLoad(ctx, SlidingWindowLua)
		if loadErr != nil {
			return Decision{RedisLatency: latency}, loadErr
		}
		l.sha = sha
		reply, err = l.client.EvalSHA(ctx, l.sha, nil, args)
		latency = time.Since(start)
	}
	if err != nil {
		return Decision{RedisLatency: latency}, err
	}
	values, err := redisresp.AsArray(reply)
	if err != nil {
		return Decision{RedisLatency: latency}, err
	}
	allowed, _ := redisresp.AsInt64(values[0])
	reason, _ := redisresp.AsString(values[1])
	limit, _ := redisresp.AsInt64(values[2])
	remaining, _ := redisresp.AsInt64(values[3])
	retryAfterMs, _ := redisresp.AsInt64(values[4])
	return Decision{
		Allowed:      allowed == 1,
		Reason:       reason,
		Limit:        limit,
		Remaining:    remaining,
		RetryAfter:   time.Duration(retryAfterMs) * time.Millisecond,
		RedisLatency: latency,
	}, nil
}

func (l *RedisSlidingWindowLimiter) Close() error {
	return l.client.Close()
}
