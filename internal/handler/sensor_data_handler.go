package handler

import (
	"net/http"
	"strconv"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/queue"
	"github.com/doffy007/iot-monitoring/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type SensorDataHandler struct {
	service service.SensorDataService
}

func NewSensorDataHandler(service service.SensorDataService) *SensorDataHandler {
	return &SensorDataHandler{
		service: service,
	}
}

func (h *SensorDataHandler) Create(c *gin.Context) {
	var req models.SensorDataCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("failed to bind request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	// Create sensor data
	sensorData, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		log.Error().Err(err).Msg("failed to create sensor data")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create sensor data",
			"message": err.Error(),
		})
		return
	}

	// Publish to queue using global Service
	job, err := queue.NewSendDataJob(
		sensorData.ID,
		sensorData.SensorID,
		sensorData.Value,
		sensorData.Timestamp,
		sensorData.ClientURL,
	)
	if err != nil {
		log.Error().Err(err).Msg("failed to create job")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create job",
			"message": err.Error(),
		})
		return
	}

	// Publish to Redis queue
	if err := queue.Service.Publish(queue.SensorDataQueue, job); err != nil {
		log.Error().Err(err).Msg("failed to publish job to queue")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to queue sensor data",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.UpdateStatus(c.Request.Context(), sensorData.ID, "queued"); err != nil {
		log.Error().Err(err).Msg("failed to update status to queued")
		// Non-blocking error, continue
	}

	log.Info().
		Uint64("sensor_data_id", sensorData.ID).
		Uint64("sensor_id", sensorData.SensorID).
		Uint64("job_id", job.ID).
		Msg("Sensor data created and published to queue")

	c.JSON(http.StatusCreated, gin.H{
		"message": "Sensor data created and queued successfully",
		"data":    sensorData,
		"job_id":  strconv.FormatUint(job.ID, 10),
	})
}

func (h *SensorDataHandler) GetBySensorID(c *gin.Context) {
	idStr := c.Param("id")
	sensorID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid sensor ID",
			"message": "ID must be a valid number",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	data, total, err := h.service.GetBySensorID(c.Request.Context(), sensorID, page, limit)
	if err != nil {
		log.Error().Err(err).Uint64("sensor_id", sensorID).Msg("failed to get sensor data")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get sensor data",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    data,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *SensorDataHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid sensor data ID",
			"message": "ID must be a valid number",
		})
		return
	}

	sensorData, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to get sensor data")
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Sensor data not found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    sensorData,
	})
}

func (h *SensorDataHandler) GetStats(c *gin.Context) {
	dbStats, err := h.service.GetStats(c.Request.Context())
	if err != nil {
		log.Error().Err(err).Msg("failed to get database stats")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get stats",
			"message": err.Error(),
		})
		return
	}

	queueStats, err := queue.Service.GetAllQueues()
	if err != nil {
		log.Error().Err(err).Msg("failed to get queue stats")
		queueStats = map[string]uint64{}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data": gin.H{
			"database": dbStats,
			"queue":    queueStats,
		},
	})
}

func (h *SensorDataHandler) GetPendingData(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	data, err := h.service.GetPendingData(c.Request.Context(), limit)
	if err != nil {
		log.Error().Err(err).Msg("failed to get pending data")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get pending data",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    data,
		"count":   len(data),
	})
}

func (h *SensorDataHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid sensor data ID",
			"message": "ID must be a valid number",
		})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to delete sensor data")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to delete sensor data",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sensor data deleted successfully",
	})
}
