// Command api es el entrypoint del backend de GymApp.
//
// Conecta config -> pool de DB -> repositorios -> services -> handlers ->
// router -> middlewares -> http.ListenAndServe.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"golang.org/x/time/rate"

	"github.com/gymapp/backend/internal/config"
	"github.com/gymapp/backend/internal/database"
	"github.com/gymapp/backend/internal/handlers"
	"github.com/gymapp/backend/internal/middleware"
	"github.com/gymapp/backend/internal/repository"
	"github.com/gymapp/backend/internal/router"
	"github.com/gymapp/backend/internal/services"
)

// rateLimitPerMinute y rateLimitBurst configuran el token bucket del
// middleware de rate limiting (mitigación #1 del threat model FEAT-001):
// 30 requests por minuto por IP sobre el grupo /api/v1.
const (
	rateLimitPerMinute = 30
	rateLimitBurst     = 30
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

	clienteRepo := repository.NewClienteRepository(pool)
	pagoRepo := repository.NewPagoRepository(pool)
	planRepo := repository.NewPlanRepository(pool)
	pagoService := services.NewPagoService(clienteRepo, pagoRepo, planRepo)
	pagoHandler := handlers.NewPagoHandler(pagoService)
	clienteService := services.NewClienteService(clienteRepo)
	clienteHandler := handlers.NewClienteHandler(clienteService)
	planService := services.NewPlanService(planRepo)
	planHandler := handlers.NewPlanHandler(planService)

	rateLimiter := middleware.RateLimit(rate.Limit(float64(rateLimitPerMinute)/60.0), rateLimitBurst)
	corsMiddleware := middleware.CORS(cfg.CORSAllowedOrigins)
	engine := router.New(pagoHandler, clienteHandler, planHandler, rateLimiter, corsMiddleware)

	addr := ":" + cfg.APIPort
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, engine); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
