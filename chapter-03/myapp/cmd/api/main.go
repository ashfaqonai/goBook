package main

import (
	"context"
	"net/http"

	"myapp/internal/config"
	"myapp/internal/handlers"
	"myapp/internal/repository"
	"myapp/internal/services"
	"myapp/pkg/logging"
)

func main() {
	ctx := context.Background()

	cfg := config.LoadFromEnv()
	logger := logging.New(cfg.LogLevel)
	db := repository.NewDatabase(cfg.Database)
	userRepo := repository.NewPostgresUserRepository(db)
	userService := services.NewUserService(
		userRepo,
		logger,
	)
	userHandler := handlers.NewUserHandler(
		userService,
		logger,
	)
	router := http.NewServeMux()
	router.Handle(
		"/api/v1/users/",
		userHandler,
	)
	server := &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: router,
	}
	logger.Info(
		"starting server",
		"address",
		cfg.ListenAddr,
	)
	if err := server.ListenAndServe(); err != nil {
		logger.Error(
			"server stopped",
			"error",
			err,
		)
	}

	_ = ctx
}
