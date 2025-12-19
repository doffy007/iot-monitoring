package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type JobLogHandler struct {
	service service.JobLogService
}

func NewJobLogHandler(service service.JobLogService) *JobLogHandler {
	return &JobLogHandler{service: service}
}

func (h *JobLogHandler) GetAll(c *gin.Context) {
	filter := &models.JobLogFilter{
		Page:  1,
		Limit: 50,
	}

	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil {
			filter.Page = p
		}
	}

	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			filter.Limit = l
		}
	}

	if jobID := c.Query("job_id"); jobID != "" {
		filter.JobID = &jobID
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if startDate := c.Query("start_date"); startDate != "" {
		if t, err := time.Parse(time.RFC3339, startDate); err == nil {
			filter.StartDate = &t
		}
	}

	if endDate := c.Query("end_date"); endDate != "" {
		if t, err := time.Parse(time.RFC3339, endDate); err == nil {
			filter.EndDate = &t
		}
	}

	logs, total, err := h.service.GetAll(c.Request.Context(), filter)
	if err != nil {
		log.Error().Err(err).Msg("failed to get job logs")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get job logs",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  logs,
		"total": total,
		"page":  filter.Page,
		"limit": filter.Limit,
	})
}
