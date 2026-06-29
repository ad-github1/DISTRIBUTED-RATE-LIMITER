package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/example/distributed-rate-limiter/internal/limiter"
	"github.com/example/distributed-rate-limiter/internal/metrics"
)

func TestServerRateLimitsAndExportsMetrics(t *testing.T) {
	lim := limiter.NewLocalSlidingWindowLimiter(time.Second, 1, 100)
	rec := metrics.NewRecorder()
	srv := New(lim, rec, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req, err := http.NewRequest(http.MethodGet, "/v1/resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-User-ID", "u1")
	first := httptest.NewRecorder()
	srv.Handler.ServeHTTP(first, req)
	if first.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", first.Code)
	}

	req2, err := http.NewRequest(http.MethodGet, "/v1/resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	req2.Header.Set("X-User-ID", "u1")
	second := httptest.NewRecorder()
	srv.Handler.ServeHTTP(second, req2)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", second.Code)
	}

	metricsReq, err := http.NewRequest(http.MethodGet, "/metrics", nil)
	if err != nil {
		t.Fatal(err)
	}
	metricsResp := httptest.NewRecorder()
	srv.Handler.ServeHTTP(metricsResp, metricsReq)
	body := metricsResp.Body.Bytes()
	text := string(body)
	if !strings.Contains(text, "rate_limiter_requests_total") {
		t.Fatalf("metrics output missing request counter: %s", text)
	}
	if !strings.Contains(text, "rate_limiter_rejections_total") {
		t.Fatalf("metrics output missing rejection counter: %s", text)
	}
}
