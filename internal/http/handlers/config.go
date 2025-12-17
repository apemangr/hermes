package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hermes/internal/config"
	"hermes/internal/device/smrx3"
	"hermes/internal/services"
)

func RegisterConfigRoutes(r *gin.RouterGroup, cfg *config.Manager, board *services.BoardReaderWriter) {
	r.GET("/Channels", func(c *gin.Context) {
		channels, err := cfg.GetCommChannels()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, channels)
	})

	r.POST("/Channels", func(c *gin.Context) {
		var channels config.CommChannels
		if err := c.ShouldBindJSON(&channels); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updated, err := cfg.UpdateCommChannels(func(cc *config.CommChannels) {
			*cc = channels
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, updated)
	})

	r.GET("/Channels/IotHub", func(c *gin.Context) {
		channels, err := cfg.GetCommChannels()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, channels.IotHub)
	})
	
	r.POST("/Channels/IotHub", func(c *gin.Context) {
		var hub config.IotHub
		if err := c.ShouldBindJSON(&hub); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updated, err := cfg.UpdateCommChannels(func(cc *config.CommChannels) {
			cc.IotHub = hub
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, updated.IotHub)
	})

	r.GET("/Channels/Rest", func(c *gin.Context) {
		channels, err := cfg.GetCommChannels()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, channels.Rest)
	})

	r.POST("/Channels/Rest", func(c *gin.Context) {
		var rest config.Rest
		if err := c.ShouldBindJSON(&rest); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updated, err := cfg.UpdateCommChannels(func(cc *config.CommChannels) {
			cc.Rest = rest
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, updated.Rest)
	})

	r.GET("/Channels/TCP", func(c *gin.Context) {
		channels, err := cfg.GetCommChannels()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, channels.TCP)
	})

	r.POST("/Channels/TCP", func(c *gin.Context) {
		var tcp config.TCPChan
		if err := c.ShouldBindJSON(&tcp); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		updated, err := cfg.UpdateCommChannels(func(cc *config.CommChannels) {
			cc.TCP = tcp
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, updated.TCP)
	})

	r.GET("/Rx/Count", func(c *gin.Context) {
		c.JSON(http.StatusOK, board.RxsCount())
	})

	r.GET("/Rx/Config", func(c *gin.Context) {
		var cfgs []smrx3.Config
		for i := 0; i < board.RxsCount(); i++ {
			if cfg, ok := board.GetConfig(i); ok {
				cfgs = append(cfgs, *cfg)
			}
		}
		c.JSON(http.StatusOK, cfgs)
	})

	r.GET("/Rx/:rxId/Config", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		cfg, ok := board.GetConfig(rxId)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "rx not found"})
			return
		}
		c.JSON(http.StatusOK, cfg)
	})

	r.POST("/Rx/:rxId/Config", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		var cfg smrx3.Config
		if err := c.ShouldBindJSON(&cfg); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !board.SetConfig(rxId, cfg) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unable to set config"})
			return
		}
		c.JSON(http.StatusOK, cfg)
	})

	filter := func(handler func(int, byte) bool, getter func(int) *int, payloadKey string) gin.HandlerFunc {
		return func(c *gin.Context) {
			rxId, err := strconv.Atoi(c.Param("rxId"))
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
				return
			}
			var body struct {
				Value byte `json:"value"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if !handler(rxId, body.Value) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "update failed"})
				return
			}
			c.JSON(http.StatusOK, gin.H{payloadKey: getter(rxId)})
		}
	}

	r.GET("/Rx/:rxId/Filter/Rssi", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"value": board.GetRssi(rxId)})
	})
	
	r.POST("/Rx/:rxId/Filter/Rssi", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		var body struct { Value int8 `json:"value"` }
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !board.SetRssi(rxId, body.Value) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "update failed"})
			return
		}
		if cfg, ok := board.GetConfig(rxId); ok {
			c.JSON(http.StatusOK, cfg)
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "rx not found"})
		}
	})

	r.GET("/Rx/:rxId/Filter/AdvType", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"value": board.GetAdvType(rxId)})
	})
	
	r.POST("/Rx/:rxId/Filter/AdvType", filter(board.SetAdvType, board.GetAdvType, "value"))
	
	r.GET("/Rx/:rxId/Filter/SelAnt", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"value": board.GetSelectedAntenna(rxId)})
	})
	r.POST("/Rx/:rxId/Filter/SelAnt", filter(board.SetSelectedAntenna, board.GetSelectedAntenna, "value"))

	r.GET("/Rx/:rxId/Filter/Service", func(c *gin.Context) {
		rxId, err := strconv.Atoi(c.Param("rxId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rxId"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"value": board.GetServiceID(rxId)})
	})
	
	r.POST("/Rx/:rxId/Filter/Service", filter(board.SetServiceID, board.GetServiceID, "value"))
}
