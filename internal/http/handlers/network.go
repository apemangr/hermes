package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hermes/internal/services"
)

func RegisterNetworkRoutes(r *gin.RouterGroup) {
	r.GET("/", func(c *gin.Context) {
		ifs, err := services.ListInterfaces()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, ifs)
	})

	r.GET("/:description", func(c *gin.Context) {
		desc := c.Param("description")
		info, err := services.GetInterface(desc)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if info == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "interface not found"})
			return
		}
		c.JSON(http.StatusOK, info)
	})

	r.POST("/:description", func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"error": "network mutation not supported in Go port"})
	})

	r.GET("/WifiList", func(c *gin.Context) {
		c.JSON(http.StatusOK, []any{})
	})
}
