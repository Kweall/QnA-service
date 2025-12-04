package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"QnA-service/internal/handlers"
	"QnA-service/internal/logger"
	"QnA-service/internal/repo"
	"QnA-service/internal/service"
)

func mustEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	dsn := mustEnv("DATABASE_DSN", "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable")
	port := mustEnv("PORT", "8080")
	logLevel := mustEnv("LOG_LEVEL", "info")

	appLog := logger.NewStdLogger(os.Stdout, logLevel)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		appLog.Error("failed to connect db", "error", err)
		os.Exit(1)
	}

	sqlDB, err := db.DB()
	if err != nil {
		appLog.Error("failed to get sql db", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	repository := repo.NewPostgresRepo(db)
	svc := service.NewService(repository, appLog)
	h := handlers.NewHTTPHandler(svc, appLog)

	r := mux.NewRouter()
	r.PathPrefix("/").Handler(h.Router())

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	go func() {
		appLog.Info("server starting", "port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	appLog.Info("shutdown signal received")

	svc.StopWorkers()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		appLog.Error("server forced to shutdown", "error", err)
	}

	appLog.Info("server exited properly")
}
