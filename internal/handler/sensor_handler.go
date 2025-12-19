package handler

import (
	"net/http"
	"strconv"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type SensorHandler struct {
	service service.SensorService
}

func NewSensorHandler(service service.SensorService) *SensorHandler {
	return &SensorHandler{
		service: service,
	}
}

func (h *SensorHandler) Create(c *gin.Context) {
	var req models.SensorCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("failed to bind request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	sensor, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		log.Error().Err(err).Msg("failed to create sensor")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create sensor",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Sensor created successfully",
		"data":    sensor,
	})
}

func (h *SensorHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid sensor ID",
			"message": "ID must be a valid number",
		})
		return
	}

	sensor, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to get sensor")
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Sensor not found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    sensor,
	})
}

func (h *SensorHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	var deviceID *uint64
	if deviceIDStr := c.Query("device_id"); deviceIDStr != "" {
		id, err := strconv.ParseUint(deviceIDStr, 10, 64)
		if err == nil {
			deviceID = &id
		}
	}

	sensors, total, err := h.service.GetAll(c.Request.Context(), page, limit, deviceID, search)
	if err != nil {
		log.Error().Err(err).Msg("failed to get sensors")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get sensors",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    sensors,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *SensorHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid sensor ID",
			"message": "ID must be a valid number",
		})
		return
	}

	var req models.SensorUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("failed to bind request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.Update(c.Request.Context(), id, &req); err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to update sensor")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update sensor",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sensor updated successfully",
	})
}

func (h *SensorHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid sensor ID",
			"message": "ID must be a valid number",
		})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to delete sensor")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to delete sensor",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sensor deleted successfully",
	})
}
