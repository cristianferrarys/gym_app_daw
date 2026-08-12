package middleware

import (
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// codigoAccesoPattern ubica el segmento codigo_acceso dentro de
// /api/v1/socios/{codigo_acceso}/pagos para poder enmascararlo antes de
// loguear el path — mitigación #6 del threat model FEAT-001.
var codigoAccesoPattern = regexp.MustCompile(`(/api/v1/socios/)([^/]+)(/pagos)`)

// RequestLog loguea una línea estructurada por request: timestamp, método,
// path (con codigo_acceso enmascarado a sus últimos 2 caracteres), status y
// latencia.
func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		maskedPath := maskCodigoAcceso(path)
		log.Printf(
			"timestamp=%s method=%s path=%s status=%d latency=%s",
			start.Format(time.RFC3339), method, maskedPath, c.Writer.Status(), latency,
		)
	}
}

// maskCodigoAcceso reemplaza el segmento codigo_acceso del path por una
// máscara que conserva únicamente sus últimos 2 caracteres, p. ej.
// "AAA111" -> "****11".
func maskCodigoAcceso(path string) string {
	return codigoAccesoPattern.ReplaceAllStringFunc(path, func(match string) string {
		sub := codigoAccesoPattern.FindStringSubmatch(match)
		return sub[1] + maskLastTwo(sub[2]) + sub[3]
	})
}

// maskLastTwo enmascara todo salvo los últimos 2 caracteres de codigo. Si
// codigo tiene 2 caracteres o menos, se devuelve sin cambios (no hay nada
// que ocultar sin perder el valor entero).
func maskLastTwo(codigo string) string {
	if len(codigo) <= 2 {
		return codigo
	}
	visible := codigo[len(codigo)-2:]
	return strings.Repeat("*", len(codigo)-2) + visible
}
