package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
	mu       sync.Mutex
}

type limiterStore struct {
	clients map[string]*client
	mu      sync.RWMutex
}

var (
	stores   []*limiterStore
	storesMu sync.Mutex
)

func RateLimiterMiddleware(lmt rate.Limit, burst int) gin.HandlerFunc {
	store := &limiterStore{
		clients: make(map[string]*client),
	}

	storesMu.Lock()
	stores = append(stores, store)
	storesMu.Unlock()

	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}

		ip := c.ClientIP()
		if ip == "" {
			ip = "127.0.0.1"
		}

		store.mu.RLock()
		cl, ok := store.clients[ip]
		store.mu.RUnlock()

		if !ok {
			store.mu.Lock()
			cl, ok = store.clients[ip]
			if !ok {
				cl = &client{
					limiter:  rate.NewLimiter(lmt, burst),
					lastSeen: time.Now(),
				}
				store.clients[ip] = cl
			}
			store.mu.Unlock()
		}

		cl.mu.Lock()
		cl.lastSeen = time.Now()
		allowed := cl.limiter.Allow()
		cl.mu.Unlock()

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		c.Next()
	}
}

func StartCleanup() {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			storesMu.Lock()
			snapshot := make([]*limiterStore, len(stores))
			copy(snapshot, stores)
			storesMu.Unlock()

			now := time.Now()
			for _, store := range snapshot {
				store.mu.Lock()
				for ip, cl := range store.clients {
					cl.mu.Lock()
					stale := now.Sub(cl.lastSeen) > time.Hour
					cl.mu.Unlock()
					if stale {
						delete(store.clients, ip)
					}
				}
				store.mu.Unlock()
			}
		}
	}()
}
