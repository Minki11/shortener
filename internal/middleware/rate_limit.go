package middleware

import (
	"context"
	"net"
	"net/http"
	"shortener/internal/handlers"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type client struct {
	limiter *rate.Limiter
	lastReq time.Time
}

type IPRateLimit struct {
	ips map[string]*client
	mu  sync.Mutex
	r   rate.Limit
	b   int
}

func NewIPRateLimit(ctx context.Context, wg *sync.WaitGroup, r rate.Limit, b int) *IPRateLimit {
	rl := &IPRateLimit{
		ips: make(map[string]*client),
		r:   r,
		b:   b,
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		rl.cleanClient(ctx)
	}()
	return rl
}

func (rl *IPRateLimit) cleanClient(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rl.mu.Lock()
			for key, val := range rl.ips {
				if time.Since(val.lastReq) >= 5*time.Minute {
					delete(rl.ips, key)
				}
			}
			rl.mu.Unlock()
		}
	}
}

func (rl *IPRateLimit) getLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	c, ok := rl.ips[ip]
	if !ok {
		limiter := rate.NewLimiter(rl.r, rl.b)
		rl.ips[ip] = &client{limiter: limiter, lastReq: time.Now()}
		return limiter
	}

	c.lastReq = time.Now()
	return c.limiter
}

func RateLimitMiddleware(limiter *IPRateLimit, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		if !limiter.getLimiter(ip).Allow() {
			handlers.WriteError(w, "too many request", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
