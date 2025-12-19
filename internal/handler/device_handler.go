package handler

import (
	"net/http"
	"strconv"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type DeviceHandler struct {
	service service.DeviceService
}

func NewDeviceHandler(service service.DeviceService) *DeviceHandler {
	return &DeviceHandler{
		service: service,
	}
}

func (h *DeviceHandler) Create(c *gin.Context) {
	var req models.DeviceCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("failed to bind request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	device, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		log.Error().Err(err).Msg("failed to create device")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create device",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Device created successfully",
		"data":    device,
	})
}

func (h *DeviceHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid device ID",
			"message": "ID must be a valid number",
		})
		return
	}

	device, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to get device")
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Device not found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    device,
	})
}

func (h *DeviceHandler) GetByDeviceID(c *gin.Context) {
	deviceUUID := c.Param("uuid")

	device, err := h.service.GetByDeviceID(c.Request.Context(), deviceUUID)
	if err != nil {
		log.Error().Err(err).Str("uuid", deviceUUID).Msg("failed to get device by UUID")
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Device not found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    device,
	})
}

func (h *DeviceHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	devices, total, err := h.service.GetAll(c.Request.Context(), page, limit, search)
	if err != nil {
		log.Error().Err(err).Msg("failed to get devices")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get devices",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    devices,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *DeviceHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid device ID",
			"message": "ID must be a valid number",
		})
		return
	}

	var req models.DeviceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("failed to bind request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"message": err.Error(),
		})
		return
	}

	if err := h.service.Update(c.Request.Context(), id, &req); err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to update device")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update device",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Device updated successfully",
	})
}

func (h *DeviceHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid device ID",
			"message": "ID must be a valid number",
		})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		log.Error().Err(err).Uint64("id", id).Msg("failed to delete device")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to delete device",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Device deleted successfully",
	})
}
