package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/fakelozic/user-count/internal/config"
	"github.com/fakelozic/user-count/internal/database/sqlc"
	"github.com/fakelozic/user-count/internal/handlers"
	"github.com/fakelozic/user-count/internal/logger"
	"github.com/fakelozic/user-count/internal/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.LoadConfig()
	logger := logger.NewLogger()

	if err != nil {
		logger.Logger.Error("Error loading config", "error:", err)
	}
	pgxPoolConfig, err := pgxpool.ParseConfig(cfg.Database.DSN)
	if err != nil {
		log.Fatal("Failed to parse pgx pool config:", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dbPool, err := pgxpool.NewWithConfig(ctx, pgxPoolConfig)
	if err != nil {
		log.Fatal("Failed to create pgx pool:", err)
	}
	defer dbPool.Close()

	handlerApi := handlers.DatabaseApi{DB: sqlc.New(dbPool)}
	middlewaresApi := middlewares.DatabaseApi{DB: sqlc.New(dbPool)}

	router := chi.NewRouter()
	router.Use(middleware.Logger)

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link", "Set-Cookie"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	v1Router := chi.NewRouter()

	v1Router.Group(func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware)
		r.Use(middlewaresApi.StatsMiddleware)

		r.Get("/fd", handlers.FDHandler)
		r.Get("/health", handlers.HealthHandler)
		r.Get("/health/{id}", handlers.HealthHandler)
		r.Get("/health/{id}/edit/{editId}", handlers.HealthHandler)
	})

	v1Router.Post("/login", handlerApi.LoginHandler)
	v1Router.Post("/register", handlerApi.RegisterHandler)
	v1Router.Post("/logout", handlerApi.LogoutHandler)

	router.Mount("/v1", v1Router)

	srv := &http.Server{
		Handler: router,
		Addr:    ":" + cfg.Server.Port,
	}

	logger.Logger.Info("server starting", "port", 8080, "env", "development")
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal("Error starting server", err)
	}
}
