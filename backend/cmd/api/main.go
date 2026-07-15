package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/internal/api/handlers"
	"backend/internal/api/routes"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/notifications"
	"backend/internal/repository"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting Authentication & User Management Service...")

	// 1. Load Configurations
	cfg := config.LoadConfig()

	// 2. Initialize Database and run migrations
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// 3. Setup Repositories (Dependency Injection)
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewRefreshTokenRepository(db)
	otpRepo := repository.NewOTPRepository(db)

	// 4. Setup Providers
	var notifier notifications.NotificationProvider
	switch cfg.SMSProvider {
	case "twilio":
		log.Println("CORS/SMS: Using Twilio SMS Provider")
		notifier = notifications.NewTwilioNotificationProvider(cfg.TwilioAccountSid, cfg.TwilioAuthToken, cfg.TwilioPhoneNumber)
	case "fast2sms":
		log.Println("CORS/SMS: Using Fast2SMS Provider")
		notifier = notifications.NewFast2SMSNotificationProvider(cfg.Fast2SMSAPIKey)
	default:
		log.Println("CORS/SMS: Using Mock (Console Log) SMS Provider")
		notifier = notifications.NewMockNotificationProvider()
	}

	// 5. Setup Services
	authService := services.NewAuthService(userRepo, tokenRepo, db, cfg)
	otpService := services.NewOTPService(userRepo, otpRepo, db, notifier)

	// 6. Setup Handlers
	authHandler := handlers.NewAuthHandler(authService, otpService)

	// 7. Setup Background worker for expired OTP cleanup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go startOTPCleanupWorker(ctx, otpRepo)

	// 8. Setup HTTP Server
	r := gin.Default()
	routes.SetupRoutes(r, authHandler, cfg)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server listening on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen failed: %v", err)
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Cancel background workers
	cancel()

	// Shutdown server with 5 second timeout
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelTimeout()
	if err := server.Shutdown(ctxTimeout); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}

func startOTPCleanupWorker(ctx context.Context, otpRepo repository.OTPRepository) {
	// Runs every 30 minutes to purge expired OTP records from database
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	log.Println("OTP Expired Cleanup Worker started (30m interval)")

	for {
		select {
		case <-ctx.Done():
			log.Println("OTP Expired Cleanup Worker stopping")
			return
		case <-ticker.C:
			if err := otpRepo.DeleteExpiredOTPs(); err != nil {
				log.Printf("[CLEANUP ERROR] Failed to delete expired OTPs: %v", err)
			}
		}
	}
}
