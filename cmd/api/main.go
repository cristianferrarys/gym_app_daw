// Command api es el entrypoint del backend de GymApp.
//
// Bloque 1: boot mínimo — carga config, levanta el pool de conexiones a
// Postgres, loguea éxito o fallo. El router HTTP se agrega en el Bloque 3.
package main

import (
	"context"
	"log"
	"time"

	"github.com/gymapp/backend/internal/config"
	"github.com/gymapp/backend/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DSN())
	if err != nil {
		// Nunca falla en silencio: se loguea el error y se sale con
		// código distinto de cero.
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("database connection established")
}
