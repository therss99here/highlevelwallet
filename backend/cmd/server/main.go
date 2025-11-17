package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/config"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/database"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/handler/balance"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/handler/deposit"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/handler/history"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/handler/payment"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/repository"
	balanceService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/balance"
	depositService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/deposit"
	historyService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/history"
	paymentService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/payment"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	// Run migrations
	if err := database.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repository
	walletRepo := repository.NewWalletRepository(database.DB)

	// Initialize services
	depositSvc := depositService.NewService(walletRepo)
	paymentSvc := paymentService.NewService(walletRepo)
	balanceSvc := balanceService.NewService(walletRepo)
	historySvc := historyService.NewService(walletRepo)

	// Initialize handlers
	depositHandler := deposit.NewHandler(depositSvc)
	paymentHandler := payment.NewHandler(paymentSvc)
	balanceHandler := balance.NewHandler(balanceSvc)
	historyHandler := history.NewHandler(historySvc)

	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/api/deposit", depositHandler.HandleDeposit)
	mux.HandleFunc("/api/payment", paymentHandler.HandlePayment)
	mux.HandleFunc("/api/balance", balanceHandler.HandleGetBalance)
	mux.HandleFunc("/api/transactions", historyHandler.HandleGetHistory)

	// CORS middleware
	handler := corsMiddleware(mux)

	// Create server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
