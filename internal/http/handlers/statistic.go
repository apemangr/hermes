package handlers

import (
	"net/http"
	"runtime"
	"strconv"

	"github.com/gin-gonic/gin"

	"hermes/internal/services"
)

func RegisterStatisticRoutes(r *gin.RouterGroup, board *services.BoardReaderWriter, analyzer *services.MessageAnalyzer, azure *services.AzureSynchronizer, tcp *services.TcpSynchronizer) {
	// Generic per-board stats
	r.GET("/Board/Period/:minutes", func(c *gin.Context) {
		minutes := parseMinutes(c.Param("minutes"))
		c.JSON(http.StatusOK, board.PeriodStatistics(minutes))
	})

	r.GET("/Board/:minutes", func(c *gin.Context) {
		minutes := parseMinutes(c.Param("minutes"))
		c.JSON(http.StatusOK, board.SeriesStatistics(minutes))
	})

	// Per-RX stats placed under /Board/rx/:rxId to avoid wildcard conflicts
	r.GET("/Board/rx/:rxId/Period/:minutes", func(c *gin.Context) {
		rxId, _ := strconv.Atoi(c.Param("rxId"))
		minutes := parseMinutes(c.Param("minutes"))
		res := board.PeriodStatisticsRx(rxId, minutes)
		if res == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "rx not found"})
			return
		}
		c.JSON(http.StatusOK, res)
	})

	r.GET("/Board/rx/:rxId/:minutes", func(c *gin.Context) {
		rxId, _ := strconv.Atoi(c.Param("rxId"))
		minutes := parseMinutes(c.Param("minutes"))
		res := board.SeriesStatisticsRx(rxId, minutes)
		if res == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "rx not found"})
			return
		}
		c.JSON(http.StatusOK, res)
	})

	r.GET("/Board/Analyzer", func(c *gin.Context) {
		c.JSON(http.StatusOK, board.TemporaryQueueStatistics())
	})

	r.GET("/Board/Analyzer/Samples", func(c *gin.Context) {
		c.JSON(http.StatusOK, board.Samples())
	})

	r.POST("/Board/Analyzer/Reset", func(c *gin.Context) {
		c.JSON(http.StatusOK, board.ResetTemporaryQueueStatistics())
	})

	r.GET("/Azure/Period/:minutes", func(c *gin.Context) {
		minutes := parseMinutes(c.Param("minutes"))
		c.JSON(http.StatusOK, azure.Period(minutes))
	})
	
	r.GET("/Azure/:minutes", func(c *gin.Context) {
		minutes := parseMinutes(c.Param("minutes"))
		c.JSON(http.StatusOK, azure.Series(minutes))
	})

	r.GET("/Tcp/Period/:minutes", func(c *gin.Context) {
		minutes := parseMinutes(c.Param("minutes"))
		c.JSON(http.StatusOK, tcp.Period(minutes))
	})

	r.GET("/Tcp/:minutes", func(c *gin.Context) {
		minutes := parseMinutes(c.Param("minutes"))
		c.JSON(http.StatusOK, tcp.Series(minutes))
	})

	r.GET("/Board/Analyzer/Stats", func(c *gin.Context) {
		c.JSON(http.StatusOK, analyzer.Period(60))
	})

	r.GET("/System", func(c *gin.Context) {
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		c.JSON(http.StatusOK, gin.H{
			"goVersion": runtime.Version(),
			"goroutines": runtime.NumGoroutine(),
			"allocBytes": mem.Alloc,
		})
	})
}

func parseMinutes(s string) int {
	m, err := strconv.Atoi(s)
	if err != nil || m <= 0 {
		return 60
	}
	return m
}
