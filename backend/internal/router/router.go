// Package router arma el router Gin de la API a partir de los handlers y
// middlewares ya construidos por el caller (cmd/api/main.go).
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/gymapp/backend/internal/handlers"
	"github.com/gymapp/backend/internal/middleware"
)

// New arma el router Gin de la API. El grupo /api/v1 lleva logging
// estructurado y rate limiting (mitigaciones #6 y #1 del threat model
// FEAT-001) sobre socios/*/pagos.
//
// SetTrustedProxies(nil) deshabilita confiar en headers de proxy
// (X-Forwarded-For) para resolver la IP del cliente: en ausencia de un
// proxy reverso configurado explícitamente, confiar en esos headers
// permitiría falsificar la IP y evadir el rate limiting por IP.
func New(pagoHandler *handlers.PagoHandler, rateLimiter gin.HandlerFunc) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	_ = engine.SetTrustedProxies(nil)

	v1 := engine.Group("/api/v1")
	v1.Use(middleware.RequestLog())
	v1.Use(rateLimiter)
	{
		v1.GET("/socios/:codigo_acceso/pagos", pagoHandler.GetHistorial)
	}

	return engine
}
