package main

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// secure adds headers that stop caching and content sniffing.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// rateLimit allows max requests per client IP in each window (in memory, single instance).
func rateLimit(max int, window time.Duration) func(http.HandlerFunc) http.HandlerFunc {
	var mu sync.Mutex
	hits, reset := map[string]int{}, time.Now().Add(window)
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			mu.Lock()
			if time.Now().After(reset) {
				hits, reset = map[string]int{}, time.Now().Add(window)
			}
			hits[ip]++
			over := hits[ip] > max
			mu.Unlock()
			if over {
				fail(w, 429, "too many attempts, try again later")
				return
			}
			next(w, r)
		}
	}
}
