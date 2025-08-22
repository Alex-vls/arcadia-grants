package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/sirupsen/logrus"

	"arcadia-grants/internal/api"
	"arcadia-grants/internal/blockchain"
	"arcadia-grants/internal/config"
	"arcadia-grants/internal/database"
	"arcadia-grants/internal/metrics"
	"arcadia-grants/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup logging
	setupLogging(cfg)

	// Initialize database
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run database migrations
	if err := database.RunMigrations(cfg.Database); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Initialize blockchain client
	bc, err := blockchain.NewClient(cfg.Blockchain)
	if err != nil {
		log.Fatalf("Failed to initialize blockchain client: %v", err)
	}

	// Initialize services
	grantsService := services.NewGrantsService(db, bc)
	votingService := services.NewVotingService(db, bc)
	distributionService := services.NewDistributionService(db, bc)
	charityService := services.NewCharityService(db, bc)
	authService := services.NewAuthService(db, bc)

	// Initialize handlers
	grantsHandler := api.NewGrantsHandler(grantsService)
	votingHandler := api.NewVotingHandler(votingService)
	distributionHandler := api.NewDistributionHandler(distributionService)
	charityHandler := api.NewCharityHandler(charityService)
	authHandler := api.NewAuthHandler(authService)

	// Setup router
	router := setupRouter(cfg)

	// Setup API routes
	api.SetupRoutes(router, &api.Services{
		Grants:       grantsHandler,
		Voting:       votingHandler,
		Distribution: distributionHandler,
		Charity:      charityHandler,
		Auth:         authHandler,
	})

	// Setup metrics
	metrics.SetupMetrics()

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logrus.Infof("Starting server on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
}

func setupLogging(cfg *config.Config) {
	// Set log level
	level, err := logrus.ParseLevel(cfg.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	// Set log format
	if cfg.Log.Format == "json" {
		logrus.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	// Set zerolog level for gin
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if cfg.Log.Level == "debug" {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
}

func setupRouter(cfg *config.Config) *gin.Engine {
	router := gin.New()

	// Add middleware
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = cfg.CORS.AllowedOrigins
	corsConfig.AllowMethods = cfg.CORS.AllowedMethods
	corsConfig.AllowHeaders = cfg.CORS.AllowedHeaders
	corsConfig.AllowCredentials = true
	router.Use(cors.New(corsConfig))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
			"version":   cfg.App.Version,
		})
	})

	// Metrics endpoint for Prometheus
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API documentation
	if cfg.Server.EnableSwagger {
		router.GET("/swagger/*any", gin.WrapH(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Swagger UI will be served here
			w.Write([]byte("Swagger UI - Coming Soon"))
		})))
	}

	return router
}
