package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hermes/internal/config"
	"hermes/internal/services"
)

func RegisterLogRoutes(r *gin.RouterGroup, store *services.LogStore, cfg *config.Manager) {
	r.GET("/", func(c *gin.Context) {
		if store == nil {
			c.JSON(http.StatusNotImplemented, gin.H{"error": "log store not configured"})
			return
		}
		logs, err := store.List(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, logs)
	})

	r.GET("/Config/LogLevel", func(c *gin.Context) {
		logging, err := cfg.GetLogging()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, logging.LogLevel)
	})

	r.POST("/Config/LogLevel", func(c *gin.Context) {
		var level config.LogLevel
		if err := c.ShouldBindJSON(&level); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updated, err := cfg.UpdateLogging(func(l *config.Logging) {
			l.LogLevel = level
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, updated.LogLevel)
	})
}
