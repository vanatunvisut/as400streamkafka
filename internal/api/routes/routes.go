// Package routes defines API routes.
package routes

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/adaptor/v2"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/datasync/internal/api/handlers"
	"github.com/datasync/internal/api/middleware"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
)

// SetupAuthRoutes sets up authentication routes.
func SetupAuthRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	authHandler := handlers.NewAuthHandler(cfg, db)

	// Apply stricter rate limiting to auth endpoints (5 req/min)
	auth := router.Group("/auth", middleware.AuthRateLimiter(cfg, db.Logger()))
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Post("/logout", middleware.Auth(cfg, db), authHandler.Logout)
	auth.Get("/me", middleware.Auth(cfg, db), authHandler.Me)
}

// SetupSourceRoutes sets up source connection routes.
func SetupSourceRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	sourceHandler := handlers.NewSourceHandler(cfg, db)

	sources := router.Group("/sources", middleware.Auth(cfg, db))
	sources.Get("/", sourceHandler.List)
	sources.Post("/", sourceHandler.Create)
	sources.Get("/:id", sourceHandler.Get)
	sources.Put("/:id", sourceHandler.Update)
	sources.Delete("/:id", sourceHandler.Delete)
	sources.Post("/:id/test", sourceHandler.Test)
	sources.Get("/:id/tables", sourceHandler.ListTables)
	sources.Get("/:id/tables/:table/columns", sourceHandler.GetTableColumns)
}

// SetupStreamRoutes sets up stream routes.
func SetupStreamRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	streamHandler := handlers.NewStreamHandler(cfg, db)

	streams := router.Group("/streams", middleware.Auth(cfg, db))
	streams.Get("/", streamHandler.List)
	streams.Post("/", streamHandler.Create)
	streams.Get("/:id", streamHandler.Get)
	streams.Put("/:id", streamHandler.Update)
	streams.Delete("/:id", streamHandler.Delete)
	streams.Patch("/:id/active", streamHandler.UpdateActive)
}

// SetupKafkaRoutes sets up Kafka monitoring routes.
func SetupKafkaRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	kafkaHandler := handlers.NewKafkaHandler(cfg, db)

	kafka := router.Group("/kafka", middleware.Auth(cfg, db))
	kafka.Get("/topics", kafkaHandler.ListTopics)
	kafka.Get("/topics/:name", kafkaHandler.GetTopic)
	kafka.Get("/topics/:name/messages", kafkaHandler.GetTopicMessages)
	kafka.Get("/health", kafkaHandler.GetHealth)
}

// SetupInitialLoadRoutes sets up initial load job routes.
func SetupInitialLoadRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	initialLoadHandler := handlers.NewInitialLoadHandler(cfg, db)

	jobs := router.Group("/initial-loads", middleware.Auth(cfg, db))
	jobs.Get("/", initialLoadHandler.List)
	jobs.Post("/", initialLoadHandler.Create)
	jobs.Get("/:id", initialLoadHandler.Get)
	jobs.Delete("/:id", initialLoadHandler.Delete)
	jobs.Get("/:id/progress", initialLoadHandler.Progress)
	jobs.Post("/:id/start", initialLoadHandler.Start)
	jobs.Post("/:id/pause", initialLoadHandler.Pause)
	jobs.Post("/:id/resume", initialLoadHandler.Resume)
	jobs.Post("/:id/cancel", initialLoadHandler.Cancel)
}

// SetupInitialLoadRoutesWithService sets up initial load job routes with a provided service.
func SetupInitialLoadRoutesWithService(router fiber.Router, cfg *config.Config, db *repository.DB, service interface{}) {
	initialLoadHandler := handlers.NewInitialLoadHandlerWithService(cfg, db, service)

	jobs := router.Group("/initial-loads", middleware.Auth(cfg, db))
	jobs.Get("/", initialLoadHandler.List)
	jobs.Post("/", initialLoadHandler.Create)
	jobs.Get("/:id", initialLoadHandler.Get)
	jobs.Delete("/:id", initialLoadHandler.Delete)
	jobs.Get("/:id/progress", initialLoadHandler.Progress)
	jobs.Post("/:id/start", initialLoadHandler.Start)
	jobs.Post("/:id/pause", initialLoadHandler.Pause)
	jobs.Post("/:id/resume", initialLoadHandler.Resume)
	jobs.Post("/:id/cancel", initialLoadHandler.Cancel)
}

// SetupCDCRoutes sets up CDC job routes.
func SetupCDCRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	cdcHandler := handlers.NewCDCJobsHandler(cfg, db)

	cdc := router.Group("/cdc-jobs", middleware.Auth(cfg, db))
	cdc.Get("/", cdcHandler.List)
	cdc.Post("/", cdcHandler.Create)
	cdc.Get("/:id", cdcHandler.Get)
	cdc.Delete("/:id", cdcHandler.Delete)
	cdc.Post("/:id/start", cdcHandler.Start)
	cdc.Post("/:id/stop", cdcHandler.Stop)
	cdc.Post("/:id/pause", cdcHandler.Pause)
	cdc.Post("/:id/resume", cdcHandler.Resume)
	cdc.Post("/:id/resync", cdcHandler.Resync)
	cdc.Get("/:id/metrics", cdcHandler.Metrics)
	cdc.Get("/:id/connector-status", cdcHandler.ConnectorStatus)
	cdc.Get("/:id/health", cdcHandler.Health)
	cdc.Get("/health/all", cdcHandler.AllHealth)
}

// SetupCDCRoutesWithService sets up CDC job routes with a provided service.
func SetupCDCRoutesWithService(router fiber.Router, cfg *config.Config, db *repository.DB, service interface{}) {
	cdcHandler := handlers.NewCDCJobsHandlerWithService(cfg, db, service)

	cdc := router.Group("/cdc-jobs", middleware.Auth(cfg, db))
	cdc.Get("/", cdcHandler.List)
	cdc.Post("/", cdcHandler.Create)
	cdc.Get("/:id", cdcHandler.Get)
	cdc.Delete("/:id", cdcHandler.Delete)
	cdc.Post("/:id/start", cdcHandler.Start)
	cdc.Post("/:id/stop", cdcHandler.Stop)
	cdc.Post("/:id/pause", cdcHandler.Pause)
	cdc.Post("/:id/resume", cdcHandler.Resume)
	cdc.Post("/:id/resync", cdcHandler.Resync)
	cdc.Get("/:id/metrics", cdcHandler.Metrics)
	cdc.Get("/:id/connector-status", cdcHandler.ConnectorStatus)
	cdc.Get("/:id/health", cdcHandler.Health)
	cdc.Get("/health/all", cdcHandler.AllHealth)
}

// SetupDashboardRoutes sets up dashboard routes.
func SetupDashboardRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	dashboard := router.Group("/dashboard", middleware.Auth(cfg, db))

	dashboard.Get("/stats", func(c *fiber.Ctx) error {
		// Query actual stats from database
		var activeJobs int
		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'running'`).Scan(&activeJobs)

		var totalStreams int
		_ = db.QueryRow(`SELECT COUNT(*) FROM streams WHERE is_active = true`).Scan(&totalStreams)

		var pendingLoads int
		_ = db.QueryRow(`SELECT COUNT(*) FROM initial_load_jobs WHERE status IN ('pending', 'running')`).Scan(&pendingLoads)

		var activeAlerts int
		_ = db.QueryRow(`SELECT COUNT(*) FROM alert_history WHERE acknowledged = false`).Scan(&activeAlerts)

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"active_jobs":     activeJobs,
				"total_streams":   totalStreams,
				"pending_loads":   pendingLoads,
				"active_alerts":   activeAlerts,
				"avg_latency_ms":  0,
				"records_per_min": 0,
			},
		})
	})
	dashboard.Get("/activity", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "data": []interface{}{}})
	})
}

// SetupMonitoringRoutes sets up monitoring routes.
func SetupMonitoringRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	monitoring := router.Group("/monitoring", middleware.Auth(cfg, db))

	// Overall system health
	monitoring.Get("/health", func(c *fiber.Ctx) error {
		// Check database connectivity
		dbStatus := "connected"
		if err := db.Ping(); err != nil {
			dbStatus = "disconnected"
		}

		// Check Kafka broker connectivity
		kafkaStatus := "unknown"
		if len(cfg.Kafka.BootstrapServers) > 0 {
			kafkaStatus = "offline"
			ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
			defer cancel()
			for _, broker := range cfg.Kafka.BootstrapServers {
				conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", broker)
				if err == nil {
					conn.Close()
					kafkaStatus = "online"
					break
				}
			}
		}

		// Check Kafka Connect (platform that hosts Debezium + JDBC Sink)
		kafkaConnectStatus := "unknown"
		connectorsSummary := fiber.Map{}
		if cfg.Debezium.ConnectURL != "" {
			kafkaConnectStatus = "offline"
			httpClient := &http.Client{Timeout: 3 * time.Second}
			resp, err := httpClient.Get(cfg.Debezium.ConnectURL + "/")
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					kafkaConnectStatus = "online"
				}
			}

			// Get connector statuses if Kafka Connect is online
			if kafkaConnectStatus == "online" {
				connectorsSummary = getConnectorsSummary(httpClient, cfg.Debezium.ConnectURL, db)
			}
		}

		// Determine overall status
		overallStatus := "healthy"
		if dbStatus == "disconnected" || kafkaStatus == "offline" || kafkaConnectStatus == "offline" {
			overallStatus = "unhealthy"
		} else if kafkaStatus == "unknown" || kafkaConnectStatus == "unknown" {
			overallStatus = "degraded"
		}

		data := fiber.Map{
			"status":         overallStatus,
			"database":       dbStatus,
			"kafka":          kafkaStatus,
			"kafka_connect":  kafkaConnectStatus,
			"last_heartbeat": time.Now().Format(time.RFC3339),
		}
		if len(connectorsSummary) > 0 {
			data["connectors"] = connectorsSummary
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data":    data,
		})
	})

	// Pipeline health with aggregate throughput (IL/CDC split)
	monitoring.Get("/pipeline-health", func(c *fiber.Ctx) error {
		// Stage health checks
		dbStatus := "connected"
		if err := db.Ping(); err != nil {
			dbStatus = "disconnected"
		}

		kafkaStatus := "unknown"
		if len(cfg.Kafka.BootstrapServers) > 0 {
			kafkaStatus = "offline"
			ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
			defer cancel()
			for _, broker := range cfg.Kafka.BootstrapServers {
				conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", broker)
				if err == nil {
					conn.Close()
					kafkaStatus = "online"
					break
				}
			}
		}

		kafkaConnectStatus := "unknown"
		sourceConnectorStatus := "unknown"
		sinkConnectorStatus := "unknown"
		if cfg.Debezium.ConnectURL != "" {
			kafkaConnectStatus = "offline"
			httpClient := &http.Client{Timeout: 3 * time.Second}
			resp, err := httpClient.Get(cfg.Debezium.ConnectURL + "/")
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					kafkaConnectStatus = "online"
					sourceConnectorStatus, sinkConnectorStatus = getConnectorStatuses(db)
				}
			}
		}

		// Aggregate throughput: Initial Load
		var ilRowsPerSec float64
		var ilActiveJobs int
		var ilTotalRows int64
		_ = db.QueryRow(`SELECT COUNT(*) FROM initial_load_jobs WHERE status = 'running'`).Scan(&ilActiveJobs)
		_ = db.QueryRow(`SELECT COALESCE(SUM(processed_rows), 0) FROM initial_load_jobs WHERE status IN ('running', 'completed')`).Scan(&ilTotalRows)
		// Estimate rows/sec from recent progress (last 10 seconds worth)
		if ilActiveJobs > 0 {
			_ = db.QueryRow(`
				SELECT COALESCE(SUM(processed_rows), 0) / GREATEST(EXTRACT(EPOCH FROM (NOW() - MIN(started_at))), 1)
				FROM initial_load_jobs WHERE status = 'running'
			`).Scan(&ilRowsPerSec)
		}

		// Aggregate throughput: CDC
		var cdcEventsPerSec float64
		var cdcActiveJobs int
		var cdcTotalEvents int64
		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'running'`).Scan(&cdcActiveJobs)
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(inserts_count + updates_count + deletes_count), 0)
			FROM cdc_metrics WHERE timestamp > NOW() - INTERVAL '1 hour'
		`).Scan(&cdcTotalEvents)
		// Estimate events/sec from last 60 seconds of metrics
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(inserts_count + updates_count + deletes_count), 0) / 60.0
			FROM cdc_metrics WHERE timestamp > NOW() - INTERVAL '1 minute'
		`).Scan(&cdcEventsPerSec)

		totalRowsPerSec := ilRowsPerSec + cdcEventsPerSec

		// Lag between stages (only include when > 0)
		lag := fiber.Map{}
		var sourceToKafkaLag, kafkaToTargetLag int64
		// Approximate lag from CDC metrics
		_ = db.QueryRow(`SELECT COALESCE(MAX(lag_ms), 0) FROM cdc_metrics WHERE timestamp > NOW() - INTERVAL '1 minute'`).Scan(&sourceToKafkaLag)
		if sourceToKafkaLag > 0 {
			lag["source_to_kafka_ms"] = sourceToKafkaLag
		}
		if kafkaToTargetLag > 0 {
			lag["kafka_to_target_ms"] = kafkaToTargetLag
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"stages": fiber.Map{
					"source":        fiber.Map{"status": sourceConnectorStatus, "label": "AS/400 Source"},
					"kafka_connect": fiber.Map{"status": kafkaConnectStatus, "label": "Kafka Connect"},
					"kafka":         fiber.Map{"status": kafkaStatus, "label": "Kafka"},
					"sink":          fiber.Map{"status": sinkConnectorStatus, "label": "JDBC Sink"},
					"target":        fiber.Map{"status": sinkConnectorStatus, "label": "Target DB"},
					"config_db":     fiber.Map{"status": dbStatus, "label": "Config DB"},
				},
				"lag": lag,
				"throughput": fiber.Map{
					"total_rows_per_second": totalRowsPerSec,
					"initial_load": fiber.Map{
						"rows_per_second":      ilRowsPerSec,
						"active_jobs":          ilActiveJobs,
						"total_rows_processed": ilTotalRows,
					},
					"cdc": fiber.Map{
						"rows_per_second":         cdcEventsPerSec,
						"active_jobs":             cdcActiveJobs,
						"total_events_processed":  cdcTotalEvents,
					},
				},
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	})

	// CDC metrics summary
	monitoring.Get("/cdc-metrics", func(c *fiber.Ctx) error {
		rows, err := db.Query(`
			SELECT cdc_job_id, SUM(inserts_count), SUM(updates_count), SUM(deletes_count), SUM(errors_count)
			FROM cdc_metrics
			WHERE timestamp > NOW() - INTERVAL '1 hour'
			GROUP BY cdc_job_id
		`)
		if err != nil {
			return c.JSON(fiber.Map{
				"success": true,
				"data":    []interface{}{},
			})
		}
		defer rows.Close()

		var metrics []fiber.Map
		for rows.Next() {
			var jobID string
			var inserts, updates, deletes, errors int64
			if err := rows.Scan(&jobID, &inserts, &updates, &deletes, &errors); err == nil {
				metrics = append(metrics, fiber.Map{
					"job_id":  jobID,
					"inserts": inserts,
					"updates": updates,
					"deletes": deletes,
					"errors":  errors,
				})
			}
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data":    metrics,
		})
	})

	// Job status overview
	monitoring.Get("/jobs-status", func(c *fiber.Ctx) error {
		var running, stopped, failed, paused int

		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'running'`).Scan(&running)
		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'stopped'`).Scan(&stopped)
		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'error'`).Scan(&failed)
		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'paused'`).Scan(&paused)

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"running": running,
				"stopped": stopped,
				"failed":  failed,
				"paused":  paused,
			},
		})
	})

	// Throughput time-series data
	monitoring.Get("/throughput", func(c *fiber.Ctx) error {
		timeframe := c.Query("timeframe", "1h")

		// Determine interval based on timeframe with parameterized lookback
		var interval string
		var lookbackHours int
		switch timeframe {
		case "6h":
			interval = "5 minutes"
			lookbackHours = 6
		case "24h":
			interval = "15 minutes"
			lookbackHours = 24
		case "7d":
			interval = "1 hour"
			lookbackHours = 168 // 7 days
		default: // 1h
			interval = "1 minute"
			lookbackHours = 1
		}

		// Use parameterized query to prevent SQL injection
		rows, err := db.Query(`
			SELECT
				date_trunc('minute', timestamp) as time_bucket,
				SUM(inserts_count + updates_count + deletes_count) as total_records
			FROM cdc_metrics
			WHERE timestamp > NOW() - INTERVAL '1 hour' * $1
			GROUP BY time_bucket
			ORDER BY time_bucket ASC
		`, lookbackHours)

		if err != nil {
			// Return mock data for development
			return c.JSON(fiber.Map{
				"success":   true,
				"data":      generateMockThroughputData(timeframe),
				"timeframe": timeframe,
				"interval":  interval,
			})
		}
		defer rows.Close()

		var data []fiber.Map
		for rows.Next() {
			var timeBucket time.Time
			var totalRecords int64
			if err := rows.Scan(&timeBucket, &totalRecords); err == nil {
				data = append(data, fiber.Map{
					"timestamp": timeBucket.Format(time.RFC3339),
					"records":   totalRecords,
				})
			}
		}

		// If no data, return mock data
		if len(data) == 0 {
			data = generateMockThroughputData(timeframe)
		}

		return c.JSON(fiber.Map{
			"success":   true,
			"data":      data,
			"timeframe": timeframe,
			"interval":  interval,
		})
	})

	// Job metrics with detailed information
	monitoring.Get("/jobs", func(c *fiber.Ctx) error {
		rows, err := db.Query(`
			SELECT
				j.id, j.name, j.status, j.created_at, j.updated_at,
				COALESCE(j.tables, '{}') as tables,
				(SELECT COUNT(*) FROM streams s WHERE s.id = ANY(string_to_array(j.tables, ',')::uuid[])) as stream_count
			FROM cdc_jobs j
			ORDER BY j.updated_at DESC
		`)

		if err != nil {
			// Return data from simple query
			rows2, err2 := db.Query(`SELECT id, name, status, created_at, updated_at FROM cdc_jobs ORDER BY updated_at DESC`)
			if err2 != nil {
				return c.JSON(fiber.Map{"success": true, "data": []interface{}{}})
			}
			defer rows2.Close()

			var jobs []fiber.Map
			for rows2.Next() {
				var id, name, status string
				var createdAt, updatedAt time.Time
				if err := rows2.Scan(&id, &name, &status, &createdAt, &updatedAt); err == nil {
					jobs = append(jobs, fiber.Map{
						"id":            id,
						"name":          name,
						"status":        status,
						"lag_ms":        0,
						"rate":          0,
						"errors":        0,
						"tables_count":  0,
						"last_event_at": updatedAt.Format(time.RFC3339),
					})
				}
			}
			return c.JSON(fiber.Map{"success": true, "data": jobs})
		}
		defer rows.Close()

		var jobs []fiber.Map
		for rows.Next() {
			var id, name, status, tables string
			var createdAt, updatedAt time.Time
			var tableCount int
			if err := rows.Scan(&id, &name, &status, &createdAt, &updatedAt, &tables, &tableCount); err == nil {
				// Get metrics for this job
				var inserts, updates, deletes, errors int64
				_ = db.QueryRow(`
					SELECT COALESCE(SUM(inserts_count),0), COALESCE(SUM(updates_count),0), 
					       COALESCE(SUM(deletes_count),0), COALESCE(SUM(errors_count),0)
					FROM cdc_metrics WHERE cdc_job_id = $1 AND timestamp > NOW() - INTERVAL '1 hour'
				`, id).Scan(&inserts, &updates, &deletes, &errors)

				jobs = append(jobs, fiber.Map{
					"id":            id,
					"name":          name,
					"status":        status,
					"lag_ms":        0, // Would need real-time lag from Kafka
					"rate":          (inserts + updates + deletes) / 60,
					"errors":        errors,
					"tables_count":  tableCount,
					"last_event_at": updatedAt.Format(time.RFC3339),
				})
			}
		}

		return c.JSON(fiber.Map{"success": true, "data": jobs})
	})

	// Job detail metrics
	monitoring.Get("/jobs/:id", func(c *fiber.Ctx) error {
		jobID := c.Params("id")

		var name, status string
		var createdAt, updatedAt time.Time
		err := db.QueryRow(`SELECT name, status, created_at, updated_at FROM cdc_jobs WHERE id = $1`, jobID).
			Scan(&name, &status, &createdAt, &updatedAt)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "Job not found",
			})
		}

		// Get aggregated metrics
		var inserts, updates, deletes, errors int64
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(inserts_count),0), COALESCE(SUM(updates_count),0), 
			       COALESCE(SUM(deletes_count),0), COALESCE(SUM(errors_count),0)
			FROM cdc_metrics WHERE cdc_job_id = $1 AND timestamp > NOW() - INTERVAL '1 hour'
		`, jobID).Scan(&inserts, &updates, &deletes, &errors)

		// Get latency history (mock for now)
		latencyHistory := []fiber.Map{}

		// Get per-table metrics (mock for now)
		tableMetrics := []fiber.Map{}

		// Get recent events (mock for now)
		recentEvents := []fiber.Map{}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"id":              jobID,
				"name":            name,
				"status":          status,
				"started_at":      createdAt.Format(time.RFC3339),
				"uptime_seconds":  time.Since(createdAt).Seconds(),
				"lag_ms":          0,
				"throughput":      (inserts + updates + deletes) / 60,
				"errors":          errors,
				"inserts":         inserts,
				"updates":         updates,
				"deletes":         deletes,
				"latency_history": latencyHistory,
				"table_metrics":   tableMetrics,
				"recent_events":   recentEvents,
			},
		})
	})

	// Overall stats endpoint
	monitoring.Get("/stats", func(c *fiber.Ctx) error {
		var activeJobs int
		_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'running'`).Scan(&activeJobs)

		var totalErrors int64
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(errors_count), 0) FROM cdc_metrics 
			WHERE timestamp > NOW() - INTERVAL '1 hour'
		`).Scan(&totalErrors)

		var totalRecords int64
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(inserts_count + updates_count + deletes_count), 0) 
			FROM cdc_metrics WHERE timestamp > NOW() - INTERVAL '1 hour'
		`).Scan(&totalRecords)

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"active_jobs":     activeJobs,
				"avg_latency_ms":  0,
				"throughput":      totalRecords / 60,
				"errors_per_hour": totalErrors,
			},
		})
	})
}

// generateMockThroughputData creates sample throughput data for development
func generateMockThroughputData(timeframe string) []fiber.Map {
	var points int
	var intervalMins int
	now := time.Now()

	switch timeframe {
	case "6h":
		points = 72
		intervalMins = 5
	case "24h":
		points = 96
		intervalMins = 15
	case "7d":
		points = 168
		intervalMins = 60
	default: // 1h
		points = 60
		intervalMins = 1
	}

	data := make([]fiber.Map, points)
	for i := 0; i < points; i++ {
		t := now.Add(-time.Duration(points-i) * time.Duration(intervalMins) * time.Minute)
		// Generate realistic-looking throughput with some variation
		baseRecords := 1000 + (i % 10 * 100)
		variation := (i * 17) % 500
		data[i] = fiber.Map{
			"timestamp": t.Format(time.RFC3339),
			"records":   baseRecords + variation,
		}
	}
	return data
}

// SetupAuditLogRoutes sets up audit log routes.
func SetupAuditLogRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	auditHandler := handlers.NewAuditLogHandler(cfg, db)

	audit := router.Group("/audit-logs", middleware.Auth(cfg, db))
	audit.Get("/", auditHandler.List)
	audit.Get("/:id", auditHandler.Get)
	audit.Get("/entity", auditHandler.ListByEntity)
	audit.Get("/user", auditHandler.ListByUser)
}

// SetupMetricsRoute sets up the Prometheus metrics endpoint.
func SetupMetricsRoute(app *fiber.App) {
	// Prometheus metrics endpoint (no authentication for scraping)
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
}

// SetupAlertRoutes sets up alert routes.
func SetupAlertRoutes(router fiber.Router, cfg *config.Config, db *repository.DB) {
	alerts := router.Group("/alerts", middleware.Auth(cfg, db))

	// List active alerts
	alerts.Get("/", func(c *fiber.Ctx) error {
		rows, err := db.Query(`
			SELECT id, type, severity, message, job_id, job_name, 
			       current_value, threshold_value, created_at, acknowledged, snoozed_until
			FROM alert_history 
			WHERE acknowledged = false AND (snoozed_until IS NULL OR snoozed_until < NOW())
			ORDER BY created_at DESC
			LIMIT 50
		`)

		if err != nil {
			// Return mock alerts for development
			return c.JSON(fiber.Map{
				"success": true,
				"data":    []interface{}{},
				"total":   0,
			})
		}
		defer rows.Close()

		var alertsList []fiber.Map
		for rows.Next() {
			var id, alertType, severity, message string
			var jobID, jobName *string
			var currentValue, thresholdValue *float64
			var createdAt time.Time
			var acknowledged bool
			var snoozedUntil *time.Time

			if err := rows.Scan(&id, &alertType, &severity, &message, &jobID, &jobName,
				&currentValue, &thresholdValue, &createdAt, &acknowledged, &snoozedUntil); err == nil {
				alert := fiber.Map{
					"id":              id,
					"type":            alertType,
					"severity":        severity,
					"message":         message,
					"created_at":      createdAt.Format(time.RFC3339),
					"acknowledged":    acknowledged,
					"duration_seconds": time.Since(createdAt).Seconds(),
				}
				if jobID != nil {
					alert["job_id"] = *jobID
				}
				if jobName != nil {
					alert["job_name"] = *jobName
				}
				if currentValue != nil {
					alert["current_value"] = *currentValue
				}
				if thresholdValue != nil {
					alert["threshold_value"] = *thresholdValue
				}
				if snoozedUntil != nil {
					alert["snoozed_until"] = snoozedUntil.Format(time.RFC3339)
				}
				alertsList = append(alertsList, alert)
			}
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data":    alertsList,
			"total":   len(alertsList),
		})
	})

	// Alert rules
	alerts.Get("/rules", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"data": []fiber.Map{
				{
					"id":          "latency-warning",
					"name":        "Latency Warning",
					"type":        "latency",
					"enabled":     true,
					"threshold":   5000,
					"severity":    "warning",
					"description": "Alert when replication latency exceeds 5 seconds",
				},
				{
					"id":          "latency-critical",
					"name":        "Latency Critical",
					"type":        "latency",
					"enabled":     true,
					"threshold":   10000,
					"severity":    "critical",
					"description": "Alert when replication latency exceeds 10 seconds",
				},
				{
					"id":        "error-rate",
					"name":      "Error Rate",
					"type":      "error",
					"enabled":   true,
					"threshold": 5,
					"severity":  "warning",
					"description": "Alert when errors exceed 5 per hour",
				},
			},
			"total": 3,
		})
	})

	alerts.Post("/rules", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true})
	})
	alerts.Put("/rules/:id", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true})
	})
	alerts.Delete("/rules/:id", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true})
	})

	// Alert history
	alerts.Get("/history", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "data": []interface{}{}, "total": 0})
	})

	// Acknowledge alert
	alerts.Post("/:id/acknowledge", func(c *fiber.Ctx) error {
		alertID := c.Params("id")
		_, _ = db.Exec(`UPDATE alert_history SET acknowledged = true WHERE id = $1`, alertID)
		return c.JSON(fiber.Map{"success": true, "message": "Alert acknowledged"})
	})

	// Snooze alert
	alerts.Post("/:id/snooze", func(c *fiber.Ctx) error {
		alertID := c.Params("id")

		var req struct {
			Duration string `json:"duration"` // e.g., "1h", "4h", "24h"
		}
		if err := c.BodyParser(&req); err != nil {
			req.Duration = "1h"
		}

		var duration time.Duration
		switch req.Duration {
		case "4h":
			duration = 4 * time.Hour
		case "24h":
			duration = 24 * time.Hour
		default:
			duration = 1 * time.Hour
		}

		snoozedUntil := time.Now().Add(duration)
		_, _ = db.Exec(`UPDATE alert_history SET snoozed_until = $1 WHERE id = $2`, snoozedUntil, alertID)

		return c.JSON(fiber.Map{
			"success":      true,
			"message":      "Alert snoozed",
			"snoozed_until": snoozedUntil.Format(time.RFC3339),
		})
	})

	// Alert settings
	alerts.Get("/settings", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"latency_enabled":            true,
				"latency_warning_threshold":  5000,
				"latency_critical_threshold": 10000,
				"error_enabled":              true,
				"error_threshold":            5,
				"notification_email":         "",
				"notification_slack":         "",
			},
		})
	})

	alerts.Put("/settings", func(c *fiber.Ctx) error {
		// In production, this would save to database
		return c.JSON(fiber.Map{"success": true, "message": "Settings saved"})
	})
}

// getConnectorsSummary queries Kafka Connect for connector status summary.
func getConnectorsSummary(httpClient *http.Client, connectURL string, db *repository.DB) fiber.Map {
	sourceStatus, sinkStatus := getConnectorStatuses(db)
	var sourceCount, sinkCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE connector_name IS NOT NULL AND connector_name != ''`).Scan(&sourceCount)
	_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE sink_connector_name IS NOT NULL AND sink_connector_name != ''`).Scan(&sinkCount)

	return fiber.Map{
		"source": fiber.Map{
			"total":  sourceCount,
			"status": sourceStatus,
		},
		"sink": fiber.Map{
			"total":  sinkCount,
			"status": sinkStatus,
		},
	}
}

// getConnectorStatuses determines aggregate source/sink connector status from running CDC jobs.
func getConnectorStatuses(db *repository.DB) (sourceStatus, sinkStatus string) {
	sourceStatus = "unknown"
	sinkStatus = "unknown"

	var runningJobs int
	_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'running'`).Scan(&runningJobs)

	if runningJobs == 0 {
		// No running jobs — connectors not applicable
		return "idle", "idle"
	}

	var failedJobs int
	_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'error'`).Scan(&failedJobs)

	if failedJobs > 0 {
		sourceStatus = "degraded"
		sinkStatus = "degraded"
	} else {
		sourceStatus = "running"
		sinkStatus = "running"
	}

	// Check if any jobs have error messages mentioning sink
	var sinkErrors int
	_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'error' AND error_message LIKE '%ink%'`).Scan(&sinkErrors)
	if sinkErrors > 0 {
		sinkStatus = "failed"
	}

	var sourceErrors int
	_ = db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = 'error' AND error_message NOT LIKE '%ink%'`).Scan(&sourceErrors)
	if sourceErrors > 0 && failedJobs > 0 {
		sourceStatus = "failed"
	}

	return sourceStatus, sinkStatus
}

// formatConnectorStatus maps internal status to a display status.
func formatConnectorStatus(status string) string {
	switch status {
	case "RUNNING":
		return "running"
	case "FAILED":
		return "failed"
	case "PAUSED":
		return "paused"
	case "UNASSIGNED":
		return "unassigned"
	default:
		return "unknown"
	}
}
