package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/services"
)

// DLQHandler handles DLQ-related HTTP requests.
type DLQHandler struct {
	dlqService *services.DLQService
	logger     zerolog.Logger
}

// NewDLQHandler creates a new DLQ handler.
func NewDLQHandler(dlqService *services.DLQService, logger zerolog.Logger) *DLQHandler {
	return &DLQHandler{
		dlqService: dlqService,
		logger:     logger.With().Str("component", "dlq_handler").Logger(),
	}
}

// ListDLQMessages retrieves DLQ messages for a CDC job.
// GET /cdc/jobs/:id/dlq
func (h *DLQHandler) ListDLQMessages(c *fiber.Ctx) error {
	jobID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid job ID",
		})
	}

	// Parse pagination
	limit := 50
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	messages, total, err := h.dlqService.ListDLQMessages(jobID, limit, offset)
	if err != nil {
		h.logger.Error().Err(err).Str("job_id", jobID.String()).Msg("Failed to list DLQ messages")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to list DLQ messages",
		})
	}

	return c.JSON(fiber.Map{
		"messages": messages,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// GetDLQMessage retrieves a specific DLQ message.
// GET /dlq/:id
func (h *DLQHandler) GetDLQMessage(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid DLQ message ID",
		})
	}

	message, err := h.dlqService.GetDLQMessage(id)
	if err != nil {
		h.logger.Error().Err(err).Int64("id", id).Msg("Failed to get DLQ message")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get DLQ message",
		})
	}

	if message == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "DLQ message not found",
		})
	}

	return c.JSON(message)
}

// RetryDLQMessage retries a specific DLQ message.
// POST /dlq/:id/retry
func (h *DLQHandler) RetryDLQMessage(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid DLQ message ID",
		})
	}

	if err := h.dlqService.RetryDLQMessage(id); err != nil {
		h.logger.Error().Err(err).Int64("id", id).Msg("Failed to retry DLQ message")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "DLQ message scheduled for retry",
	})
}

// ResolveDLQMessage marks a DLQ message as resolved.
// POST /dlq/:id/resolve
func (h *DLQHandler) ResolveDLQMessage(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid DLQ message ID",
		})
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	if err := h.dlqService.ResolveDLQMessage(id, userID); err != nil {
		h.logger.Error().Err(err).Int64("id", id).Msg("Failed to resolve DLQ message")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to resolve DLQ message",
		})
	}

	return c.JSON(fiber.Map{
		"message": "DLQ message marked as resolved",
	})
}

// DeleteDLQMessage deletes a DLQ message.
// DELETE /dlq/:id
func (h *DLQHandler) DeleteDLQMessage(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid DLQ message ID",
		})
	}

	if err := h.dlqService.DeleteDLQMessage(id); err != nil {
		h.logger.Error().Err(err).Int64("id", id).Msg("Failed to delete DLQ message")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete DLQ message",
		})
	}

	return c.JSON(fiber.Map{
		"message": "DLQ message deleted",
	})
}

// GetDLQSummary retrieves DLQ summary for a CDC job.
// GET /cdc/jobs/:id/dlq/summary
func (h *DLQHandler) GetDLQSummary(c *fiber.Ctx) error {
	jobID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid job ID",
		})
	}

	summary, err := h.dlqService.GetDLQSummary(jobID)
	if err != nil {
		h.logger.Error().Err(err).Str("job_id", jobID.String()).Msg("Failed to get DLQ summary")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get DLQ summary",
		})
	}

	return c.JSON(summary)
}

// GetDLQMetrics retrieves DLQ metrics for a CDC job.
// GET /cdc/jobs/:id/dlq/metrics
func (h *DLQHandler) GetDLQMetrics(c *fiber.Ctx) error {
	jobID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid job ID",
		})
	}

	metrics, err := h.dlqService.GetDLQMetrics(jobID)
	if err != nil {
		h.logger.Error().Err(err).Str("job_id", jobID.String()).Msg("Failed to get DLQ metrics")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get DLQ metrics",
		})
	}

	if metrics == nil {
		return c.JSON(fiber.Map{
			"message": "No metrics available",
		})
	}

	return c.JSON(metrics)
}
