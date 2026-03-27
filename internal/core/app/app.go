package app

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"promocode/internal/core/config"
	promocode_http "promocode/internal/features/promocode/delivery/http"
	promocode_postgres "promocode/internal/features/promocode/repository/postgres"
	promocode_service "promocode/internal/features/promocode/service"
	"promocode/pkg/middleware"
	"syscall"
)

func App() (context.Context, http.Handler, *config.Config, func()) {
	router := http.NewServeMux()

	// Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("config error: ", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	// Database
	postgresDB, err := config.NewPostgres(ctx, cfg)
	if err != nil {
		stop()
		log.Fatal("db error: ", err)
	}

	// Repository
	categoryRepository := promocode_postgres.NewPromocodePostgres(postgresDB)

	// Service
	category := promocode_service.NewPromocodeService(categoryRepository)

	// Handlers
	promocode_http.NewHandler(router, &promocode_http.HandlerDeps{
		Service: category,
	})

	// Middlewares
	stack := middleware.Chain(
		middleware.CORS,
	)

	cleanup := func() {
		stop()
		postgresDB.Close()
	}

	return ctx, stack(router), cfg, cleanup
}
