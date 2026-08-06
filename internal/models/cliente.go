// Package models define las entidades de dominio compartidas entre las
// capas repository/service/handlers.
package models

import "github.com/google/uuid"

// Cliente representa un socio del gimnasio (tabla `clientes`). Refleja las
// columnas expuestas por ClienteRepository.FindByCodigoAcceso — no incluye
// created_at porque ningún caller de este ticket lo necesita.
type Cliente struct {
	ID           uuid.UUID `json:"id"`
	Nombre       string    `json:"nombre"`
	Email        string    `json:"email"`
	Telefono     string    `json:"telefono"`
	CodigoAcceso string    `json:"codigo_acceso"`
	Estado       string    `json:"estado"`
}
