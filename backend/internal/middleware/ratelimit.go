// Package middleware agrupa los middlewares Gin transversales del grupo
// /api/v1: rate limiting y logging estructurado (mitigaciones #1 y #6 del
// threat model FEAT-001).
package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/gymapp/backend/internal/apierr"
)

// RateLimit retorna un middleware Gin que aplica un token bucket por IP:
// rps requests/segundo sostenidos, con ráfagas de hasta burst requests
// inmediatos. Cada IP obtiene su propio limiter, creado de forma perezosa y
// conservado durante la vida del proceso — mitigación #1 del threat model
// FEAT-001 (reduce la viabilidad de fuerza bruta sobre codigo_acceso).
func RateLimit(rps rate.Limit, burst int) gin.HandlerFunc {
	var mu sync.Mutex
	limiters := make(map[string]*rate.Limiter)

	getLimiter := func(ip string) *rate.Limiter {
		mu.Lock()
		defer mu.Unlock()
		l, ok := limiters[ip]
		if !ok {
			l = rate.NewLimiter(rps, burst)
			limiters[ip] = l
		}
		return l
	}

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !getLimiter(ip).Allow() {
			apierr.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "demasiadas solicitudes, intentá de nuevo más tarde")
			c.Abort()
			return
		}
		c.Next()
	}
}
