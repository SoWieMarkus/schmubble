package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// staticKey keys every request to the same bucket so the limiter is exercised
// deterministically regardless of the request contents.
func staticKey(*http.Request) string { return "k" }

func TestRateLimitAllowsBurstThenRejects(t *testing.T) {
	mw := RateLimit(staticKey, 1, 3)
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// The first `burst` requests pass; the next is rejected with 429.
	for i := 0; i < 3; i++ {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d: got status %d, want 200", i, rr.Code)
		}
	}

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("got status %d, want 429", rr.Code)
	}
	if got := rr.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want %q", got, "1")
	}
}

func TestRateLimitEmptyKeyBypasses(t *testing.T) {
	mw := RateLimit(func(*http.Request) string { return "" }, 0, 0)
	calls := 0
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 5; i++ {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d: got status %d, want 200", i, rr.Code)
		}
	}
	if calls != 5 {
		t.Fatalf("handler called %d times, want 5", calls)
	}
}

func TestRateLimitGCEvictsIdleBuckets(t *testing.T) {
	now := time.Now()
	rl := &rateLimiter{
		buckets: make(map[string]*bucket),
		rate:    1,
		burst:   1,
		ttl:     10 * time.Minute,
		keyFn:   staticKey,
		nowFn:   func() time.Time { return now },
	}
	rl.lastGC = now

	// Create a bucket, then advance the clock past the TTL and touch a new key
	// to trigger GC of the now-idle bucket.
	if !rl.allow("old") {
		t.Fatal("first allow should pass")
	}
	if len(rl.buckets) != 1 {
		t.Fatalf("expected 1 bucket, got %d", len(rl.buckets))
	}

	now = now.Add(11 * time.Minute)
	if !rl.allow("new") {
		t.Fatal("allow for new key should pass")
	}
	if _, ok := rl.buckets["old"]; ok {
		t.Fatal("idle 'old' bucket should have been evicted")
	}
	if _, ok := rl.buckets["new"]; !ok {
		t.Fatal("'new' bucket should exist")
	}
}
