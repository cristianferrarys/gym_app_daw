// Package config lee la configuración de la aplicación desde variables de
// entorno. Nunca hardcodea secretos (mitigación #4 del threat model
// FEAT-001): las credenciales de Postgres siempre vienen de .env / el
// entorno del proceso.
package config

import (
	"fmt"
	"os"
)

// Config agrupa la configuración mínima que necesita el servicio para
// arrancar: la conexión a la base de datos y el puerto HTTP.
type Config struct {
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresHost     string
	PostgresPort     string
	APIPort          string
}

// Load lee la configuración desde variables de entorno. Retorna un error
// envuelto (nunca panic) si falta una variable requerida.
func Load() (*Config, error) {
	cfg := &Config{
		PostgresUser:     os.Getenv("POSTGRES_USER"),
		PostgresPassword: os.Getenv("POSTGRES_PASSWORD"),
		PostgresDB:       os.Getenv("POSTGRES_DB"),
		PostgresHost:     getEnvDefault("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnvDefault("POSTGRES_PORT", "5432"),
		APIPort:          getEnvDefault("API_PORT", "8080"),
	}

	required := map[string]string{
		"POSTGRES_USER":     cfg.PostgresUser,
		"POSTGRES_PASSWORD": cfg.PostgresPassword,
		"POSTGRES_DB":       cfg.PostgresDB,
	}
	for name, value := range required {
		if value == "" {
			return nil, fmt.Errorf("load config: missing required environment variable %s", name)
		}
	}

	return cfg, nil
}

// DSN construye el connection string de Postgres a partir de la config.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.PostgresUser, c.PostgresPassword, c.PostgresHost, c.PostgresPort, c.PostgresDB,
	)
}

func getEnvDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
