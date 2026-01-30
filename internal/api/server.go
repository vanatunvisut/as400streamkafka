// Package api provides the HTTP API server for 400Stream.
package api

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/api/handlers"
	"github.com/datasync/internal/api/middleware"
	"github.com/datasync/internal/api/routes"
	"github.com/datasync/internal/metrics"
	"github.com/datasync/internal/repository"
	"github.com/datasync/internal/services"
	"github.com/datasync/pkg/config"
)

// Server represents the API server.
type Server struct {
	app                  *fiber.App
	config               *config.Config
	logger               zerolog.Logger
	db                   *repository.DB
	cdcService           *services.CDCService
	initialLoadService   *services.InitialLoadService
	alertService         *services.AlertService
	metricsCollector     *metrics.Collector
}

// NewServer creates a new API server instance.
func NewServer(cfg *config.Config, db *repository.DB, logger zerolog.Logger) (*Server, error) {
	// Validate security configuration in production
	environment := "development"
	if cfg.Log.Level == "warn" || cfg.Log.Level == "error" {
		environment = "production"
	}
	if err := middleware.SecureConfig(cfg.Auth.SecretKey, cfg.Encryption.Key, cfg.CORS.AllowedOrigins, environment); err != nil {
		logger.Error().Err(err).Msg("Security configuration validation failed")
		return nil, err
	}

	// Create Fiber app with configuration
	app := fiber.New(fiber.Config{
		AppName:               "400Stream API",
		ReadTimeout:           cfg.Server.ReadTimeout,
		WriteTimeout:          cfg.Server.WriteTimeout,
		IdleTimeout:           cfg.Server.IdleTimeout,
		DisableStartupMessage: true,
		ErrorHandler:          handlers.ErrorHandler,
	})

	// Initialize alert service
	alertService := services.NewAlertService(db, cfg)

	// Initialize CDC service for health monitoring
	cdcService := services.NewCDCService(cfg, db, logger)
	cdcService.SetAlertService(alertService)

	// Initialize Initial Load service
	initialLoadService := services.NewInitialLoadService(cfg, db, logger)
	initialLoadService.SetAlertService(alertService)

	// Initialize metrics collector
	metricsCollector := metrics.NewCollector(db, logger)

	server := &Server{
		app:                app,
		config:             cfg,
		logger:             logger,
		db:                 db,
		cdcService:         cdcService,
		initialLoadService: initialLoadService,
		alertService:       alertService,
		metricsCollector:   metricsCollector,
	}

	// Setup middlewares
	server.setupMiddlewares()

	// Setup routes
	server.setupRoutes()

	// Start alert service
	if err := alertService.Start(context.Background()); err != nil {
		logger.Warn().Err(err).Msg("Failed to start alert service")
	} else {
		logger.Info().Msg("Alert service started")
	}

	// Start metrics collector
	go metricsCollector.Start(context.Background())
	logger.Info().Msg("Metrics collector started")

	// Restore health monitoring for running CDC jobs
	if err := cdcService.RestoreMonitoring(); err != nil {
		logger.Warn().Err(err).Msg("Failed to restore CDC health monitoring")
	} else {
		logger.Info().Msg("CDC health monitoring restored for running jobs")
	}

	return server, nil
}

// setupMiddlewares configures all middlewares.
func (s *Server) setupMiddlewares() {
	// Security headers middleware (first)
	s.app.Use(middleware.SecurityHeaders())

	// Recovery middleware (disable stack traces in production)
	enableStackTrace := s.config.Log.Level == "debug" || s.config.Log.Level == "info"
	s.app.Use(recover.New(recover.Config{
		EnableStackTrace: enableStackTrace,
	}))

	// Request ID middleware
	s.app.Use(requestid.New())

	// Logger middleware
	s.app.Use(middleware.Logger(s.logger))

	// CORS middleware - use configured origins or fallback to wildcard
	corsOrigins := "*"
	if len(s.config.CORS.AllowedOrigins) > 0 {
		corsOrigins = strings.Join(s.config.CORS.AllowedOrigins, ",")
	}
	s.app.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: s.config.CORS.AllowCredentials,
	}))

	// Compression middleware
	// Configure to avoid ERR_CONTENT_DECODING_FAILED when proxying
	// Use compression for responses
	s.app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// Metrics middleware (for API routes only)
	s.app.Use("/api/v1", middleware.Metrics())

	// Global rate limiting for API endpoints (100 req/min)
	// Note: More restrictive limits are applied to specific route groups (e.g., auth endpoints)
	s.app.Use("/api/v1", middleware.APIRateLimiter(s.config, s.logger))
}

// setupRoutes configures all API routes.
func (s *Server) setupRoutes() {
	// Health check (no auth required)
	s.app.Get("/health", handlers.HealthCheck)

	// Prometheus metrics endpoint (no auth required for scraping)
	routes.SetupMetricsRoute(s.app)

	// API v1 routes
	api := s.app.Group("/api/v1")

	// Setup route groups
	routes.SetupAuthRoutes(api, s.config, s.db)
	routes.SetupSourceRoutes(api, s.config, s.db)
	routes.SetupStreamRoutes(api, s.config, s.db)
	routes.SetupKafkaRoutes(api, s.config, s.db)
	routes.SetupInitialLoadRoutesWithService(api, s.config, s.db, s.initialLoadService)
	routes.SetupCDCRoutesWithService(api, s.config, s.db, s.cdcService)
	routes.SetupAuditLogRoutes(api, s.config, s.db)
	routes.SetupDashboardRoutes(api, s.config, s.db)
	routes.SetupMonitoringRoutes(api, s.config, s.db)
	routes.SetupAlertRoutes(api, s.config, s.db)

	// Swagger documentation
	// swagger.SetupSwagger(s.app)
}

// Start starts the server on the given address.
func (s *Server) Start(addr string) error {
	return s.app.Listen(addr)
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info().Msg("Shutting down server components")

	// Stop alert service
	if s.alertService != nil {
		s.alertService.Stop()
		s.logger.Info().Msg("Alert service stopped")
	}

	// Stop metrics collector
	if s.metricsCollector != nil {
		s.metricsCollector.Stop()
		s.logger.Info().Msg("Metrics collector stopped")
	}

	// Shutdown CDC service and health monitoring
	if s.cdcService != nil {
		s.cdcService.Shutdown()
		s.logger.Info().Msg("CDC health monitoring stopped")
	}

	// Shutdown Fiber app
	return s.app.ShutdownWithContext(ctx)
}
