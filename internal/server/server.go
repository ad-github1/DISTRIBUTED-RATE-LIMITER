package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"strconv"
	"strings"
	"time"

	"github.com/example/distributed-rate-limiter/internal/limiter"
	"github.com/example/distributed-rate-limiter/internal/metrics"
)

type Server struct {
	limiter limiter.Limiter
	metrics *metrics.Recorder
	logger  *slog.Logger
}

func New(limiter limiter.Limiter, recorder *metrics.Recorder, logger *slog.Logger) *http.Server {
	app := &Server{limiter: limiter, metrics: recorder, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", app.healthz)
	mux.HandleFunc("/metrics", app.metricsHandler)
	mux.HandleFunc("/v1/resource", app.rateLimited(app.resource))
	mux.HandleFunc("/v1/search", app.rateLimited(app.resource))
	mux.HandleFunc("/v1/payments", app.rateLimited(app.resource))
	mountPprof(mux)
	return &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) metricsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = w.Write([]byte(s.metrics.Prometheus()))
}

func (s *Server) resource(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"route":  r.URL.Path,
		"userID": userID(r),
	})
}

func (s *Server) rateLimited(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		decision, err := s.limiter.Allow(r.Context(), limiter.Request{
			UserID: userID(r),
			Route:  routeKey(r),
			Cost:   1,
			Now:    time.Now(),
		})
		if err != nil {
			s.metrics.Observe(routeKey(r), false, time.Since(start), decision.RedisLatency)
			s.logger.Error("limiter error", "err", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "limiter unavailable"})
			return
		}
		w.Header().Set("X-RateLimit-Limit", intHeader(decision.Limit))
		w.Header().Set("X-RateLimit-Remaining", intHeader(decision.Remaining))
		if !decision.Allowed {
			w.Header().Set("Retry-After", intHeader(int64(decision.RetryAfter.Seconds()+1)))
			s.metrics.Observe(routeKey(r), false, time.Since(start), decision.RedisLatency)
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error":        "rate limited",
				"reason":       decision.Reason,
				"retryAfterMs": decision.RetryAfter.Milliseconds(),
			})
			return
		}
		next(w, r)
		s.metrics.Observe(routeKey(r), true, time.Since(start), decision.RedisLatency)
	}
}

func userID(r *http.Request) string {
	user := r.Header.Get("X-User-ID")
	if user == "" {
		user = r.URL.Query().Get("user")
	}
	if user == "" {
		user = "anonymous"
	}
	return user
}

func routeKey(r *http.Request) string {
	path := strings.TrimSpace(r.URL.Path)
	if path == "" {
		return "/"
	}
	return path
}

func intHeader(value int64) string {
	return strconv.FormatInt(value, 10)
}

func writeJSON(w http.ResponseWriter, status int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func mountPprof(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}

func Shutdown(ctx context.Context, srv *http.Server, lim limiter.Limiter) error {
	defer func() { _ = lim.Close() }()
	return srv.Shutdown(ctx)
}
