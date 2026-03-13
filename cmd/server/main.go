package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tucredito/credit-service/internal/handler"
	"github.com/tucredito/credit-service/internal/repository/postgres"
	"github.com/tucredito/credit-service/internal/server"
	"github.com/tucredito/credit-service/internal/service"
)

func main() {
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/credits?sslmode=disable"
	}
	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := server.Migrate(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")

	clientRepo := postgres.NewClientRepo(pool)
	bankRepo := postgres.NewBankRepo(pool)
	creditRepo := postgres.NewCreditRepo(pool)

	clientSvc := service.NewClientService(clientRepo)
	bankSvc := service.NewBankService(bankRepo)
	creditSvc := service.NewCreditService(creditRepo)

	healthHandler := handler.NewHealthHandler(pool)
	clientHandler := handler.NewClientHandler(clientSvc)
	bankHandler := handler.NewBankHandler(bankSvc)
	creditHandler := handler.NewCreditHandler(creditSvc)

	router := server.NewRouter(healthHandler, clientHandler, bankHandler, creditHandler)
	srv := &http.Server{Addr: addr, Handler: router}

	go func() {
		log.Printf("server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
