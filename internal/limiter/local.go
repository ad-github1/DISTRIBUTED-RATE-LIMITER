package limiter

import (
	"context"
	"math"
	"sync"
	"time"
)

type LocalSlidingWindowLimiter struct {
	mu         sync.Mutex
	window     time.Duration
	userLimit  int64
	routeLimit int64
	counters   map[string]*bucketCounter
}

type bucketCounter struct {
	currentBucket int64
	currentCount  int64
	previousCount int64
}

func NewLocalSlidingWindowLimiter(window time.Duration, userLimit, routeLimit int64) *LocalSlidingWindowLimiter {
	return &LocalSlidingWindowLimiter{
		window:     window,
		userLimit:  userLimit,
		routeLimit: routeLimit,
		counters:   make(map[string]*bucketCounter),
	}
}

func (l *LocalSlidingWindowLimiter) Allow(_ context.Context, req Request) (Decision, error) {
	req = NormalizeRequest(req)
	l.mu.Lock()
	defer l.mu.Unlock()

	nowMs := req.Now.UnixMilli()
	windowMs := l.window.Milliseconds()
	bucket := nowMs / windowMs
	elapsed := nowMs % windowMs
	weight := float64(windowMs-elapsed) / float64(windowMs)

	decision := Decision{Allowed: true, Limit: math.MaxInt64, Remaining: math.MaxInt64}
	for _, rule := range Rules(req, l.userLimit, l.routeLimit) {
		counter := l.counter(rule.Key)
		rollCounter(counter, bucket)
		estimated := int64(math.Ceil(float64(counter.currentCount) + float64(counter.previousCount)*weight))
		remaining := rule.Limit - estimated - req.Cost
		if remaining < decision.Remaining {
			decision.Remaining = remaining
			decision.Limit = rule.Limit
		}
		if estimated+req.Cost > rule.Limit {
			decision.Allowed = false
			decision.Reason = rule.Name
			decision.RetryAfter = time.Duration(windowMs-elapsed) * time.Millisecond
			return decision, nil
		}
	}

	for _, rule := range Rules(req, l.userLimit, l.routeLimit) {
		counter := l.counter(rule.Key)
		counter.currentCount += req.Cost
	}
	if decision.Remaining < 0 {
		decision.Remaining = 0
	}
	return decision, nil
}

func (l *LocalSlidingWindowLimiter) Close() error {
	return nil
}

func (l *LocalSlidingWindowLimiter) counter(key string) *bucketCounter {
	counter := l.counters[key]
	if counter == nil {
		counter = &bucketCounter{currentBucket: -1}
		l.counters[key] = counter
	}
	return counter
}

func rollCounter(counter *bucketCounter, bucket int64) {
	switch {
	case counter.currentBucket == bucket:
		return
	case counter.currentBucket == bucket-1:
		counter.previousCount = counter.currentCount
		counter.currentCount = 0
		counter.currentBucket = bucket
	default:
		counter.previousCount = 0
		counter.currentCount = 0
		counter.currentBucket = bucket
	}
}
