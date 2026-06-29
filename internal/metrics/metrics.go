package metrics

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type Recorder struct {
	mu           sync.Mutex
	requests     map[string]int64
	rejections   map[string]int64
	apiLatency   *Histogram
	redisLatency *Histogram
}

type Histogram struct {
	buckets []float64
	counts  []int64
	sum     float64
	count   int64
}

func NewRecorder() *Recorder {
	buckets := []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}
	return &Recorder{
		requests:     make(map[string]int64),
		rejections:   make(map[string]int64),
		apiLatency:   NewHistogram(buckets),
		redisLatency: NewHistogram(buckets),
	}
}

func NewHistogram(buckets []float64) *Histogram {
	return &Histogram{buckets: append([]float64(nil), buckets...), counts: make([]int64, len(buckets))}
}

func (r *Recorder) Observe(route string, allowed bool, apiLatency time.Duration, redisLatency time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests[route]++
	if !allowed {
		r.rejections[route]++
	}
	r.apiLatency.Observe(apiLatency.Seconds())
	if redisLatency > 0 {
		r.redisLatency.Observe(redisLatency.Seconds())
	}
}

func (h *Histogram) Observe(value float64) {
	h.sum += value
	h.count++
	for i, bucket := range h.buckets {
		if value <= bucket {
			h.counts[i]++
		}
	}
}

func (r *Recorder) Prometheus() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	writeCounter(&b, "rate_limiter_requests_total", "Total API requests evaluated by the limiter.", r.requests)
	writeCounter(&b, "rate_limiter_rejections_total", "Total API requests rejected by the limiter.", r.rejections)
	writeHistogram(&b, "rate_limiter_api_latency_seconds", "End-to-end API latency.", r.apiLatency)
	writeHistogram(&b, "rate_limiter_redis_latency_seconds", "Redis limiter command latency.", r.redisLatency)
	return b.String()
}

func writeCounter(b *strings.Builder, name, help string, values map[string]int64) {
	b.WriteString("# HELP " + name + " " + help + "\n")
	b.WriteString("# TYPE " + name + " counter\n")
	routes := make([]string, 0, len(values))
	for route := range values {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	for _, route := range routes {
		fmt.Fprintf(b, "%s{route=%q} %d\n", name, route, values[route])
	}
}

func writeHistogram(b *strings.Builder, name, help string, h *Histogram) {
	b.WriteString("# HELP " + name + " " + help + "\n")
	b.WriteString("# TYPE " + name + " histogram\n")
	for i, bucket := range h.buckets {
		fmt.Fprintf(b, "%s_bucket{le=%q} %d\n", name, fmt.Sprintf("%.3f", bucket), h.counts[i])
	}
	fmt.Fprintf(b, "%s_bucket{le=\"+Inf\"} %d\n", name, h.count)
	fmt.Fprintf(b, "%s_sum %.9f\n", name, h.sum)
	fmt.Fprintf(b, "%s_count %d\n", name, h.count)
}
