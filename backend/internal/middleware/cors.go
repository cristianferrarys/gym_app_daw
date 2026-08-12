package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS retorna un middleware Gin que habilita CORS únicamente para los
// orígenes listados en allowedOrigins, comparados por igualdad exacta de
// string contra el header Origin de la request entrante — nunca regex,
// nunca wildcard, nunca reflejando el Origin recibido sin validar
// (mitigación R1 del threat model FEAT-003).
//
// Si el Origin matchea, se setean los headers Access-Control-Allow-Origin,
// Access-Control-Allow-Methods y Access-Control-Allow-Headers. Nunca se
// setea Access-Control-Allow-Credentials (no hay cookies/sesión). Si el
// Origin no matchea, no se setea ningún header CORS: la request llega igual
// al backend y se procesa normal — CORS restringe la lectura de la
// respuesta del lado del navegador del cliente, no es control de acceso del
// servidor.
//
// Toda request OPTIONS (preflight) responde 204 de inmediato, sin pasar al
// siguiente handler.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && allowed[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
