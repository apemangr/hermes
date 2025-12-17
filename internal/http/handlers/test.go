package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"hermes/internal/device/smrx3"
	"hermes/internal/services"
)

func RegisterTestRoutes(r *gin.RouterGroup, board *services.BoardReaderWriter) {
	r.POST("/SGPacket", func(c *gin.Context) {
		qty, _ := strconv.Atoi(c.DefaultQuery("qty", "1"))
		dual := c.DefaultQuery("dual", "false") == "true"
		prob, _ := strconv.Atoi(c.DefaultQuery("probability", "20"))
		packets := board.TestPackets(qty, dual, prob)
		c.JSON(http.StatusOK, packets)
	})

	r.POST("/Packet", func(c *gin.Context) {
		var req smrx3.PacketData
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Defaults for missing fields
		if req.Date.IsZero() {
			req.Date = time.Now()
		}
		if req.GwID == 0 {
			req.GwID = 1
		}
		if req.RxID == 0 {
			req.RxID = 1
		}
		if req.RxFW == "" {
			req.RxFW = "0.0.1"
		}
		if req.FW == "" {
			req.FW = "1.0.0"
		}
			if req.State == "" {
				req.State = "single"
		}
		board.InjectPacket(req)
		c.JSON(http.StatusOK, req)
	})

	// Send a fixed sample to flow through Analyzer -> IoT Hub
	r.POST("/IotSample", func(c *gin.Context) {
		sample := smrx3.PacketData{
			GwID:    3,
			RxID:    1,
			RxAntID: 0,
			RxFW:    "3.006",
			Mac:     "EE-1A-22-E2-67-EB",
			Serv:    2,
			Rssi:    -85,
			FW:      "5.011",
			Seq:     135,
			Date:    time.Date(2025, 9, 23, 12, 0, 15, 0, time.UTC),
			State:   "single",
			Error:   0,
			Batt:    3.6,
			Temp:    37,
			AX:      floatPtr(0.3),
			AY:      floatPtr(-1.1),
			AZ:      floatPtr(0.1),
			G:       floatPtr(1.14),
			GX:      floatPtr(0),
			GY:      floatPtr(0),
			GZ:      floatPtr(0),
			A:       floatPtr(0),
			Peak:    0,
		}
		board.InjectPacket(sample)
		c.JSON(http.StatusOK, sample)
	})
}

func floatPtr(v float64) *float64 { return &v }
