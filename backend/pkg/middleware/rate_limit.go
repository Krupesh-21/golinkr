package middleware

import (
	"net/http"
	"strings"
	"sync"

	"golang.org/x/time/rate"
)

type IPRateLimiter struct {
	ips       map[string]*rate.Limiter
	mu        *sync.RWMutex
	rateLimit rate.Limit
	burst     int // to allow short burst
}

func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	return &IPRateLimiter{
		ips:       make(map[string]*rate.Limiter),
		mu:        &sync.RWMutex{},
		rateLimit: r,
		burst:     b,
	}
}

func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.RLock()
	limiter, exists := i.ips[ip]
	i.mu.RUnlock()

	if !exists {
		i.mu.Lock()
		limiter, exists = i.ips[ip]
		if !exists {
			limiter = rate.NewLimiter(i.rateLimit, i.burst)
			i.ips[ip] = limiter
		}
		i.mu.Unlock()
	}
	return limiter
}

func RateLimit(limiter *IPRateLimiter) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			ip := r.RemoteAddr
			xff := r.Header.Get("X-Forwarded-For")
			if xff != "" {
				parts := strings.Split(xff, ",")
				if len(parts) > 0 {
					ip = strings.TrimSpace(parts[0])
				}
			}

			if ip == r.RemoteAddr {
				if colon := strings.LastIndex(ip, ":"); colon > 0 {
					ip = ip[:colon]
				}
			}

			if ip == "" || ip == "::1" || ip == "127.0.0.1" || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.") {
				ip = "unknown"
			}

			l := limiter.GetLimiter(ip)

			if !l.Allow() {
				http.Error(w, "Too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
