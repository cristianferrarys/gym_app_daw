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
// FEAT-001) sobre socios/*/pagos. corsMiddleware se monta antes del grupo
// /api/v1 para que también aplique a un eventual preflight OPTIONS sobre
// cualquier ruta (mitigación R1 del threat model FEAT-003).
//
// SetTrustedProxies(nil) deshabilita confiar en headers de proxy
// (X-Forwarded-For) para resolver la IP del cliente: en ausencia de un
// proxy reverso configurado explícitamente, confiar en esos headers
// permitiría falsificar la IP y evadir el rate limiting por IP.
func New(
	pagoHandler *handlers.PagoHandler,
	clienteHandler *handlers.ClienteHandler,
	planHandler *handlers.PlanHandler,
	rateLimiter gin.HandlerFunc,
	corsMiddleware gin.HandlerFunc,
) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(corsMiddleware)
	_ = engine.SetTrustedProxies(nil)

	v1 := engine.Group("/api/v1")
	v1.Use(middleware.RequestLog())
	v1.Use(rateLimiter)
	{
		v1.GET("/socios/:codigo_acceso/pagos", pagoHandler.GetHistorial)
		v1.GET("/socios/:codigo_acceso", clienteHandler.GetPerfil)
		v1.POST("/clientes", clienteHandler.CrearCliente)
		v1.GET("/clientes", clienteHandler.ListarClientes)
		v1.PUT("/clientes/:id", clienteHandler.ActualizarCliente)
		v1.PATCH("/clientes/:id/estado", clienteHandler.CambiarEstado)
		v1.POST("/planes", planHandler.CrearPlan)
		v1.GET("/planes", planHandler.ListarPlanes)
		v1.PUT("/planes/:id", planHandler.ActualizarPlan)
		v1.DELETE("/planes/:id", planHandler.EliminarPlan)
		v1.POST("/pagos", pagoHandler.RegistrarPago)
		v1.GET("/pagos", pagoHandler.ListarPagos)
		v1.DELETE("/pagos/:id", pagoHandler.EliminarPago)
	}

	return engine
}
