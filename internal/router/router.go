package router

import (
	"github.com/doffy007/iot-monitoring/internal/handler"
	"github.com/gin-gonic/gin"
)

type Router struct {
	deviceHandler     *handler.DeviceHandler
	sensorHandler     *handler.SensorHandler
	sensorDataHandler *handler.SensorDataHandler
	jobsLogHandler    *handler.JobLogHandler
}

func NewRouter(
	deviceHandler *handler.DeviceHandler,
	sensorHandler *handler.SensorHandler,
	sensorDataHandler *handler.SensorDataHandler,
	jobsLogHandler *handler.JobLogHandler,
) *Router {
	return &Router{
		deviceHandler:     deviceHandler,
		sensorHandler:     sensorHandler,
		sensorDataHandler: sensorDataHandler,
		jobsLogHandler:    jobsLogHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.Default()

	// Health check
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Device routes
		devices := v1.Group("/devices")
		{
			devices.POST("", r.deviceHandler.Create)
			devices.GET("", r.deviceHandler.GetAll)
			devices.GET("/:id", r.deviceHandler.GetByID)
			devices.GET("/uuid/:uuid", r.deviceHandler.GetByDeviceID)
			devices.PUT("/:id", r.deviceHandler.Update)
			devices.DELETE("/:id", r.deviceHandler.Delete)
		}

		// Sensor routes
		sensors := v1.Group("/sensors")
		{
			sensors.POST("", r.sensorHandler.Create)
			sensors.GET("", r.sensorHandler.GetAll)
			sensors.GET("/:id", r.sensorHandler.GetByID)
			sensors.PUT("/:id", r.sensorHandler.Update)
			sensors.DELETE("/:id", r.sensorHandler.Delete)
		}

		// Sensor Data routes
		sensorData := v1.Group("/sensor-data")
		{
			sensorData.POST("", r.sensorDataHandler.Create)
			sensorData.GET("/:id", r.sensorDataHandler.GetByID)
			sensorData.GET("/sensor/:id", r.sensorDataHandler.GetBySensorID)
			sensorData.GET("/pending", r.sensorDataHandler.GetPendingData)
			sensorData.GET("/stats", r.sensorDataHandler.GetStats)
			sensorData.DELETE("/:id", r.sensorDataHandler.Delete)
		}

		jobsLog := v1.Group("/jobs-logs")
		{
			jobsLog.GET("", r.jobsLogHandler.GetAll)
		}
	}

	return router
}
