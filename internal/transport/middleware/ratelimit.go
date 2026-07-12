package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/SoWieMarkus/schmubble/internal/transport/httpx"
)

// keyFunc derives the rate-limit bucket key from a request. Requests with an
// empty key bypass the limiter (e.g. an unauthenticated request on a per-user
// limiter).
type keyFunc func(r *http.Request) string

// rateLimiter is a keyed token-bucket limiter. Each key (IP or user id) gets
// its own bucket; idle buckets are evicted periodically to bound memory.
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    rate.Limit
	burst   int
	ttl     time.Duration
	lastGC  time.Time
	keyFn   keyFunc
	nowFn   func() time.Time
}

type bucket struct {
	limiter *rate.Limiter
	seen    time.Time
}

// RateLimit builds a middleware that allows at most rps requests per second per
// key with the given burst. Requests exceeding the limit receive 429.
func RateLimit(keyFn keyFunc, rps float64, burst int) func(http.Handler) http.Handler {
	rl := &rateLimiter{
		buckets: make(map[string]*bucket),
		rate:    rate.Limit(rps),
		burst:   burst,
		ttl:     10 * time.Minute,
		keyFn:   keyFn,
		nowFn:   time.Now,
	}
	rl.lastGC = rl.nowFn()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := rl.keyFn(r)
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}
			if !rl.allow(key) {
				w.Header().Set("Retry-After", "1")
				httpx.Error(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.nowFn()
	rl.gcLocked(now)

	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{limiter: rate.NewLimiter(rl.rate, rl.burst)}
		rl.buckets[key] = b
	}
	b.seen = now
	return b.limiter.Allow()
}

// gcLocked evicts buckets idle for longer than ttl. Callers must hold rl.mu.
func (rl *rateLimiter) gcLocked(now time.Time) {
	if now.Sub(rl.lastGC) < rl.ttl {
		return
	}
	for k, b := range rl.buckets {
		if now.Sub(b.seen) > rl.ttl {
			delete(rl.buckets, k)
		}
	}
	rl.lastGC = now
}

// KeyByIP limits per client IP (chi's RealIP middleware sets RemoteAddr).
func KeyByIP(r *http.Request) string {
	return r.RemoteAddr
}

// KeyByUser limits per authenticated user id; unauthenticated requests bypass
// the limiter (they are covered by the IP limiter instead).
func KeyByUser(r *http.Request) string {
	if uid, ok := UserIDFromContext(r.Context()); ok {
		return "u:" + strconv.FormatInt(uid, 10)
	}
	return ""
}
