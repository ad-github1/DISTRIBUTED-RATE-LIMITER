package limiter

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestLocalLimiterRejectsUserOverSlidingWindow(t *testing.T) {
	lim := NewLocalSlidingWindowLimiter(time.Second, 3, 100)
	now := time.Unix(100, 0)

	for i := 0; i < 3; i++ {
		decision, err := lim.Allow(context.Background(), Request{UserID: "u1", Route: "/a", Now: now})
		if err != nil {
			t.Fatal(err)
		}
		if !decision.Allowed {
			t.Fatalf("request %d unexpectedly rejected: %+v", i, decision)
		}
	}

	decision, err := lim.Allow(context.Background(), Request{UserID: "u1", Route: "/a", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed {
		t.Fatal("expected fourth request to be rejected")
	}
	if decision.Reason != "user" {
		t.Fatalf("expected user rejection, got %q", decision.Reason)
	}

	decision, err = lim.Allow(context.Background(), Request{UserID: "u1", Route: "/a", Now: now.Add(2 * time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allowed {
		t.Fatalf("expected request after window to be allowed: %+v", decision)
	}
}

func TestLocalLimiterRejectsRouteAcrossUsers(t *testing.T) {
	lim := NewLocalSlidingWindowLimiter(time.Second, 100, 2)
	now := time.Unix(200, 0)

	for _, user := range []string{"u1", "u2"} {
		decision, err := lim.Allow(context.Background(), Request{UserID: user, Route: "/expensive", Now: now})
		if err != nil {
			t.Fatal(err)
		}
		if !decision.Allowed {
			t.Fatalf("unexpected rejection for %s", user)
		}
	}

	decision, err := lim.Allow(context.Background(), Request{UserID: "u3", Route: "/expensive", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed || decision.Reason != "route" {
		t.Fatalf("expected route rejection, got %+v", decision)
	}
}

func TestLuaScriptUsesAtomicRedisOperations(t *testing.T) {
	for _, needle := range []string{"redis.call(\"GET\"", "redis.call(\"INCRBY\"", "redis.call(\"PEXPIRE\""} {
		if !strings.Contains(SlidingWindowLua, needle) {
			t.Fatalf("lua script missing %s", needle)
		}
	}
}
