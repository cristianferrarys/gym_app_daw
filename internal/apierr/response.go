// Package apierr centraliza el shape de las respuestas JSON de la API —
// tanto éxito como error — para que todos los handlers respondan con el
// mismo contrato (snake_case, convención de AGENTS.md).
package apierr

import "github.com/gin-gonic/gin"

// errorBody es el cuerpo de un error de la API: {"code": ..., "message": ...}.
type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// errorEnvelope envuelve errorBody bajo la clave "error", per el contrato
// del spec: {"error": {"code": ..., "message": ...}}.
type errorEnvelope struct {
	Error errorBody `json:"error"`
}

// successEnvelope es el shape de una respuesta exitosa:
// {"data": ..., "total": N}.
type successEnvelope struct {
	Data  interface{} `json:"data"`
	Total int         `json:"total"`
}

// Success escribe una respuesta 2xx con el shape {"data": ..., "total": N}.
func Success(c *gin.Context, status int, data interface{}, total int) {
	c.JSON(status, successEnvelope{Data: data, Total: total})
}

// Error escribe una respuesta de error con el shape
// {"error": {"code": ..., "message": ...}}. El mensaje debe ser siempre
// genérico para el cliente — el detalle interno se loguea server-side por el
// caller, nunca viaja en el body (mitigación de fuga de información).
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, errorEnvelope{Error: errorBody{Code: code, Message: message}})
}
