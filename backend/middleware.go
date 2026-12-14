package main

import (
	"net"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// secure adds headers that stop caching and content sniffing.
func secure(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Cache-Control", "no-store")
	c.Next()
}

// rateLimit allows max requests per client IP in each window (in memory, single instance).
func rateLimit(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	hits, reset := map[string]int{}, time.Now().Add(window)
	return func(c *gin.Context) {
		ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
		mu.Lock()
		if time.Now().After(reset) {
			hits, reset = map[string]int{}, time.Now().Add(window)
		}
		hits[ip]++
		over := hits[ip] > max
		mu.Unlock()
		if over {
			fail(c, 429, "too many attempts, try again later")
			c.Abort()
			return
		}
		c.Next()
	}
}
