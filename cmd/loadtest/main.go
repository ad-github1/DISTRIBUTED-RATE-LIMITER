package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:8080/v1/resource", "target URL")
	requests := flag.Int("requests", 1000, "total requests")
	concurrency := flag.Int("concurrency", 32, "concurrent workers")
	users := flag.Int("users", 50, "number of synthetic users")
	flag.Parse()

	client := &http.Client{Timeout: 5 * time.Second}
	latencies := make([]time.Duration, 0, *requests)
	var latMu sync.Mutex
	var sent atomic.Int64
	var rejected atomic.Int64
	start := time.Now()
	jobs := make(chan int)
	var wg sync.WaitGroup

	for worker := 0; worker < *concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				userID := fmt.Sprintf("user-%d", id%(*users))
				req, err := http.NewRequest(http.MethodGet, *url, nil)
				if err != nil {
					continue
				}
				req.Header.Set("X-User-ID", userID)
				reqStart := time.Now()
				resp, err := client.Do(req)
				latency := time.Since(reqStart)
				if err == nil {
					if resp.StatusCode == http.StatusTooManyRequests {
						rejected.Add(1)
					}
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
				sent.Add(1)
				latMu.Lock()
				latencies = append(latencies, latency)
				latMu.Unlock()
			}
		}()
	}

	for i := 0; i < *requests; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	elapsed := time.Since(start)
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	fmt.Printf("requests=%d rejected=%d rejection_rate=%.2f%% rps=%.2f\n",
		sent.Load(),
		rejected.Load(),
		100*float64(rejected.Load())/float64(max(sent.Load(), 1)),
		float64(sent.Load())/elapsed.Seconds(),
	)
	fmt.Printf("latency_ms p50=%.3f p95=%.3f p99=%.3f max=%.3f\n",
		ms(percentile(latencies, 0.50)),
		ms(percentile(latencies, 0.95)),
		ms(percentile(latencies, 0.99)),
		ms(latencies[len(latencies)-1]),
	)
}

func percentile(values []time.Duration, p float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	index := int(float64(len(values)-1) * p)
	return values[index]
}

func ms(value time.Duration) float64 {
	return float64(value.Microseconds()) / 1000
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
