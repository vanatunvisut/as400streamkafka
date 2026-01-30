package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/internal/services"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/validation"
)

// CDCJobsHandler handles CDC job related requests using CDCService.
type CDCJobsHandler struct {
	cdcService    *services.CDCService
	streamService *services.StreamService
	auditHelper   *AuditHelper
	config        *config.Config
}

// NewCDCJobsHandler creates a new CDC jobs handler.
func NewCDCJobsHandler(cfg *config.Config, db *repository.DB) *CDCJobsHandler {
	auditService := services.NewAuditService(db, db.Logger())
	return &CDCJobsHandler{
		cdcService:    services.NewCDCService(cfg, db, db.Logger()),
		streamService: services.NewStreamService(cfg, db, db.Logger()),
		auditHelper:   NewAuditHelper(auditService),
		config:        cfg,
	}
}

// NewCDCJobsHandlerWithService creates a new CDC jobs handler with a provided service.
func NewCDCJobsHandlerWithService(cfg *config.Config, db *repository.DB, service interface{}) *CDCJobsHandler {
	cdcSvc, ok := service.(*services.CDCService)
	if !ok {
		// Fallback to creating a new service
		cdcSvc = services.NewCDCService(cfg, db, db.Logger())
	}
	auditService := services.NewAuditService(db, db.Logger())
	return &CDCJobsHandler{
		cdcService:    cdcSvc,
		streamService: services.NewStreamService(cfg, db, db.Logger()),
		auditHelper:   NewAuditHelper(auditService),
		config:        cfg,
	}
}

// CDCJobResponse represents a CDC job in API responses.
type CDCJobResponse struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Status              string   `json:"status"`
	StreamID            *string  `json:"stream_id,omitempty"`
	SourceConnectionID  *string  `json:"source_connection_id,omitempty"`
	Tables              []string `json:"tables,omitempty"`
	SnapshotMode        string   `json:"snapshot_mode,omitempty"`
	ConnectorName       *string  `json:"connector_name,omitempty"`
	JournalName         string   `json:"journal_name"`
	JournalLibrary      string   `json:"journal_library"`
	LastJournalPosition *string  `json:"last_journal_position,omitempty"`
	StartedAt           *string  `json:"started_at,omitempty"`
	StoppedAt           *string  `json:"stopped_at,omitempty"`
	ErrorMessage        *string  `json:"error_message,omitempty"`
	CreatedAt           string   `json:"created_at"`
}

// jobToResponse converts a CDCJob model to API response
func jobToResponse(job *models.CDCJob) CDCJobResponse {
	resp := CDCJobResponse{
		ID:             job.ID.String(),
		Name:           job.Name,
		Status:         job.Status,
		JournalName:    job.JournalName,
		JournalLibrary: job.JournalLibrary,
		CreatedAt:      job.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if job.StreamID != nil {
		s := job.StreamID.String()
		resp.StreamID = &s
	}
	if job.SourceConnectionID != nil {
		s := job.SourceConnectionID.String()
		resp.SourceConnectionID = &s
	}
	if job.Tables != nil {
		// Parse JSON array of tables
		resp.Tables = parseTables(*job.Tables)
	}
	if job.SnapshotMode != nil {
		resp.SnapshotMode = *job.SnapshotMode
	}
	if job.ConnectorName != nil {
		resp.ConnectorName = job.ConnectorName
	}
	if job.LastJournalPosition != nil {
		resp.LastJournalPosition = job.LastJournalPosition
	}
	if job.StartedAt != nil {
		t := job.StartedAt.Format("2006-01-02T15:04:05Z")
		resp.StartedAt = &t
	}
	if job.StoppedAt != nil {
		t := job.StoppedAt.Format("2006-01-02T15:04:05Z")
		resp.StoppedAt = &t
	}
	if job.ErrorMessage != nil {
		resp.ErrorMessage = job.ErrorMessage
	}

	return resp
}

// parseTables parses a JSON array string to slice
func parseTables(tablesJSON string) []string {
	if tablesJSON == "" {
		return nil
	}
	// Simple parsing - could use json.Unmarshal for proper JSON
	tablesJSON = trimBrackets(tablesJSON)
	if tablesJSON == "" {
		return nil
	}
	var result []string
	for _, t := range splitTables(tablesJSON) {
		t = trimQuotes(t)
		if t != "" {
			result = append(result, t)
		}
	}
	return result
}

func trimBrackets(s string) string {
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1]
	}
	return s
}

func trimQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func splitTables(s string) []string {
	var result []string
	var current string
	inQuote := false
	for _, c := range s {
		if c == '"' {
			inQuote = !inQuote
			current += string(c)
		} else if c == ',' && !inQuote {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

// List returns all CDC jobs.
func (h *CDCJobsHandler) List(c *fiber.Ctx) error {
	limit := 100
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	jobs, total, err := h.cdcService.List(limit, offset)
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]CDCJobResponse, len(jobs))
	for i, job := range jobs {
		responses[i] = jobToResponse(job)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   total,
	})
}

// CreateCDCJobRequest represents the request to create a CDC job.
type CreateCDCJobRequest struct {
	Name               string   `json:"name"`
	StreamID           string   `json:"stream_id"`
	SourceConnectionID string   `json:"source_connection_id"`
	Tables             []string `json:"tables"`
	SnapshotMode       string   `json:"snapshot_mode"`
	JournalName        string   `json:"journal_name"`
	JournalLibrary     string   `json:"journal_library"`
}

// Validate validates the CreateCDCJobRequest
func (r *CreateCDCJobRequest) Validate() error {
	v := validation.New()

	v.JobName("name", r.Name)
	v.Required("stream_id", r.StreamID, "Stream ID")

	// Validate table names
	for i, table := range r.Tables {
		fieldName := "tables[" + strconv.Itoa(i) + "]"
		v.TableName(fieldName, table)
	}

	// Validate snapshot mode if provided
	if r.SnapshotMode != "" {
		v.SnapshotMode("snapshot_mode", r.SnapshotMode)
	}

	v.TableName("journal_name", r.JournalName)
	v.LibraryName("journal_library", r.JournalLibrary)

	if v.HasErrors() {
		return v.Errors()
	}
	return nil
}

// Create creates a new CDC job.
func (h *CDCJobsHandler) Create(c *fiber.Ctx) error {
	var req CreateCDCJobRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequest(c, "Invalid request body")
	}

	// Get user ID from context
	userIDStr := c.Locals("user_id")
	if userIDStr == nil {
		return Unauthorized(c, "User not found in context")
	}
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		return InternalError(c, "Invalid user ID")
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return ValidationError(c, err.Error())
	}

	streamID, err := uuid.Parse(req.StreamID)
	if err != nil {
		return BadRequest(c, "Invalid stream ID")
	}

	var sourceConnID uuid.UUID
	if req.SourceConnectionID != "" {
		sourceConnID, err = uuid.Parse(req.SourceConnectionID)
		if err != nil {
			return BadRequest(c, "Invalid source connection ID")
		}
	} else {
		// Get source connection from stream
		stream, err := h.streamService.Get(streamID)
		if err != nil || stream == nil {
			return BadRequest(c, "Stream not found")
		}
		sourceConnID = stream.SourceConnectionID
	}

	input := services.CreateJobInput{
		Name:               req.Name,
		StreamID:           streamID,
		SourceConnectionID: sourceConnID,
		Tables:             req.Tables,
		SnapshotMode:       req.SnapshotMode,
		JournalName:        req.JournalName,
		JournalLibrary:     req.JournalLibrary,
		CreatedBy:          userID,
	}

	job, err := h.cdcService.CreateJobAdvanced(input)
	if err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionCreate, services.EntityCDCJob, &job.ID, map[string]interface{}{
		"name":          job.Name,
		"stream_id":     streamID.String(),
		"snapshot_mode": job.SnapshotMode,
		"journal_name":  job.JournalName,
	})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    jobToResponse(job),
	})
}

// Get returns a specific CDC job.
func (h *CDCJobsHandler) Get(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID format")
	}

	job, err := h.cdcService.Get(id)
	if err != nil {
		return InternalError(c, err.Error())
	}
	if job == nil {
		return NotFound(c, "CDC job not found")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jobToResponse(job),
	})
}

// Start starts a CDC job.
func (h *CDCJobsHandler) Start(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	if err := h.cdcService.StartJob(id); err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionStart, services.EntityCDCJob, &id, map[string]interface{}{
		"status": "running",
	})

	// Return updated job
	job, _ := h.cdcService.Get(id)
	if job != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "CDC job started - streaming to Kafka",
			"data":    jobToResponse(job),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "CDC job started - streaming to Kafka",
	})
}

// Stop stops a CDC job.
func (h *CDCJobsHandler) Stop(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	if err := h.cdcService.StopJob(id); err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionStop, services.EntityCDCJob, &id, map[string]interface{}{
		"status": "stopped",
	})

	// Return updated job
	job, _ := h.cdcService.Get(id)
	if job != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "CDC job stopped",
			"data":    jobToResponse(job),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "CDC job stopped",
	})
}

// Pause pauses a CDC job.
func (h *CDCJobsHandler) Pause(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	if err := h.cdcService.PauseJob(id); err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionPause, services.EntityCDCJob, &id, map[string]interface{}{
		"status": "paused",
	})

	// Return updated job
	job, _ := h.cdcService.Get(id)
	if job != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "CDC job paused",
			"data":    jobToResponse(job),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "CDC job paused",
	})
}

// Resume resumes a paused CDC job.
func (h *CDCJobsHandler) Resume(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	if err := h.cdcService.ResumeJob(id); err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionResume, services.EntityCDCJob, &id, map[string]interface{}{
		"status": "running",
	})

	// Return updated job
	job, _ := h.cdcService.Get(id)
	if job != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "CDC job resumed",
			"data":    jobToResponse(job),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "CDC job resumed",
	})
}

// Delete deletes a CDC job.
func (h *CDCJobsHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	// Get job for audit log before deletion
	job, _ := h.cdcService.Get(id)

	if err := h.cdcService.DeleteJob(id); err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	details := map[string]interface{}{}
	if job != nil {
		details = map[string]interface{}{
			"name":   job.Name,
			"status": job.Status,
		}
	}
	h.auditHelper.LogAction(c, services.ActionDelete, services.EntityCDCJob, &id, details)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "CDC job deleted",
	})
}

// Resync re-syncs a CDC job by restarting with full snapshot.
func (h *CDCJobsHandler) Resync(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	if err := h.cdcService.ResyncJob(id); err != nil {
		return InternalError(c, err.Error())
	}

	// Log audit action
	h.auditHelper.LogAction(c, services.ActionResync, services.EntityCDCJob, &id, map[string]interface{}{
		"status": "resyncing",
	})

	// Return updated job
	job, _ := h.cdcService.Get(id)
	if job != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "CDC job resync started - fresh snapshot to Kafka",
			"data":    jobToResponse(job),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "CDC job resync started - fresh snapshot to Kafka",
	})
}

// Metrics returns metrics for a CDC job.
func (h *CDCJobsHandler) Metrics(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	// Get connector status if available
	connStatus, err := h.cdcService.GetConnectorStatus(id)
	if err == nil && connStatus != nil {
		runningTasks := 0
		failedTasks := 0
		for _, task := range connStatus.Tasks {
			if task.State == "RUNNING" {
				runningTasks++
			} else if task.State == "FAILED" {
				failedTasks++
			}
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"connector_name":  connStatus.Name,
				"connector_state": connStatus.Connector.State,
				"task_count":      len(connStatus.Tasks),
				"running_tasks":   runningTasks,
				"failed_tasks":    failedTasks,
				"lag_ms":          0,
				"inserts":         0,
				"updates":         0,
				"deletes":         0,
				"errors":          0,
			},
		})
	}

	// Return placeholder metrics
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"lag_ms":  0,
			"inserts": 0,
			"updates": 0,
			"deletes": 0,
			"errors":  0,
		},
	})
}

// ConnectorStatus returns the Debezium connector status for a CDC job.
func (h *CDCJobsHandler) ConnectorStatus(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	status, err := h.cdcService.GetConnectorStatus(id)
	if err != nil {
		return InternalError(c, err.Error())
	}

	runningTasks := 0
	failedTasks := 0
	var taskErrors []string
	for _, task := range status.Tasks {
		if task.State == "RUNNING" {
			runningTasks++
		} else if task.State == "FAILED" {
			failedTasks++
			if task.Trace != "" {
				taskErrors = append(taskErrors, task.Trace)
			}
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"name":          status.Name,
			"state":         status.Connector.State,
			"worker_id":     status.Connector.WorkerID,
			"type":          status.Type,
			"task_count":    len(status.Tasks),
			"running_tasks": runningTasks,
			"failed_tasks":  failedTasks,
			"task_errors":   taskErrors,
		},
	})
}

// Health returns the health status for a CDC job including connector health and metrics.
func (h *CDCJobsHandler) Health(c *fiber.Ctx) error {
	idStr := c.Params("id")
	if idStr == "" {
		return BadRequest(c, "CDC job ID is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return BadRequest(c, "Invalid CDC job ID")
	}

	health, err := h.cdcService.GetJobHealth(id)
	if err != nil {
		return InternalError(c, err.Error())
	}

	// Format response
	response := fiber.Map{
		"job_id":            health.JobID.String(),
		"is_healthy":        health.IsHealthy,
		"last_health_check": health.LastHealthCheck.Format("2006-01-02T15:04:05Z"),
		"failure_count":     health.FailureCount,
	}

	if health.LastError != "" {
		response["last_error"] = health.LastError
	}

	if health.ConnectorStatus != nil {
		runningTasks := 0
		failedTasks := 0
		for _, task := range health.ConnectorStatus.Tasks {
			if task.State == "RUNNING" {
				runningTasks++
			} else if task.State == "FAILED" {
				failedTasks++
			}
		}

		response["source_connector"] = fiber.Map{
			"name":          health.ConnectorStatus.Name,
			"state":         health.ConnectorStatus.Connector.State,
			"worker_id":     health.ConnectorStatus.Connector.WorkerID,
			"task_count":    len(health.ConnectorStatus.Tasks),
			"running_tasks": runningTasks,
			"failed_tasks":  failedTasks,
		}
	}

	if health.LatestMetrics != nil {
		response["metrics"] = fiber.Map{
			"timestamp":     health.LatestMetrics.Timestamp.Format("2006-01-02T15:04:05Z"),
			"lag_ms":        health.LatestMetrics.LagMs,
			"inserts_count": health.LatestMetrics.InsertsCount,
			"updates_count": health.LatestMetrics.UpdatesCount,
			"deletes_count": health.LatestMetrics.DeletesCount,
			"errors_count":  health.LatestMetrics.ErrorsCount,
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// AllHealth returns health status for all monitored CDC jobs.
func (h *CDCJobsHandler) AllHealth(c *fiber.Ctx) error {
	healthStatuses, err := h.cdcService.GetAllJobsHealth()
	if err != nil {
		return InternalError(c, err.Error())
	}

	responses := make([]fiber.Map, 0, len(healthStatuses))
	for _, health := range healthStatuses {
		response := fiber.Map{
			"job_id":            health.JobID.String(),
			"is_healthy":        health.IsHealthy,
			"last_health_check": health.LastHealthCheck.Format("2006-01-02T15:04:05Z"),
			"failure_count":     health.FailureCount,
		}

		if health.LastError != "" {
			response["last_error"] = health.LastError
		}

		if health.ConnectorStatus != nil {
			response["source_connector_state"] = health.ConnectorStatus.Connector.State
		}

		if health.LatestMetrics != nil {
			response["latest_metrics"] = fiber.Map{
				"lag_ms":       health.LatestMetrics.LagMs,
				"errors_count": health.LatestMetrics.ErrorsCount,
			}
		}

		responses = append(responses, response)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    responses,
		"total":   len(responses),
	})
}
