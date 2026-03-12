package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Konstantin-Korolyov/subscriptions-service/internal/config"
	"github.com/Konstantin-Korolyov/subscriptions-service/internal/handler"
	"github.com/Konstantin-Korolyov/subscriptions-service/internal/logger"
	"github.com/Konstantin-Korolyov/subscriptions-service/internal/repository"
	"github.com/Konstantin-Korolyov/subscriptions-service/internal/service"
	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	_ "github.com/Konstantin-Korolyov/subscriptions-service/docs" // для swagger
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Subscriptions Service API
// @version 1.0
// @description REST API for managing user subscriptions
// @host localhost:8080
// @BasePath /
func main() {
	log := logger.NewLogger()

	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal("Failed to load config: ", err)
	}

	// Подключение к БД
	dbDSN := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	db, err := sqlx.Connect("postgres", dbDSN)
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer db.Close()
	log.Info("Database connected")

	// Инициализация слоёв
	subRepo := repository.NewSubscriptionRepository(db)
	subService := service.NewSubscriptionService(subRepo)
	subHandler := handler.NewSubscriptionHandler(subService, log)

	// Маршрутизация
	r := mux.NewRouter()
	r.HandleFunc("/subscriptions", subHandler.Create).Methods(http.MethodPost)
	r.HandleFunc("/subscriptions/{id}", subHandler.Get).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/{id}", subHandler.Update).Methods(http.MethodPut)
	r.HandleFunc("/subscriptions/{id}", subHandler.Delete).Methods(http.MethodDelete)
	r.HandleFunc("/subscriptions", subHandler.List).Methods(http.MethodGet)
	r.HandleFunc("/subscriptions/total-cost", subHandler.GetTotalCost).Methods(http.MethodGet)

	// Swagger
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           r,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("Server started on port ", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server error: ", err)
		}
	}()

	<-quit
	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}
	log.Info("Server exited")
}
