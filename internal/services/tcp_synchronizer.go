package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"time"

	"hermes/internal/config"
	"hermes/internal/device/smrx3"
)

// TcpSynchronizer streams packets to a TCP endpoint when enabled.
type TcpSynchronizer struct {
	queue  *ObjectMessageQueue[smrx3.PacketData]
	cfg    *config.Manager
	logger *slog.Logger
	stats  *PacketStatistics
}

func NewTcpSynchronizer(queue *ObjectMessageQueue[smrx3.PacketData], cfg *config.Manager, logger *slog.Logger) *TcpSynchronizer {
	return &TcpSynchronizer{
		queue:  queue,
		cfg:    cfg,
		logger: logger,
		stats:  NewPacketStatistics(120),
	}
}

func (t *TcpSynchronizer) Run(ctx context.Context) {
	key := "TCP"
	ch := t.queue.Subscribe(key)
	for {
		select {
		case <-ctx.Done():
			t.logger.Info("tcp synchronizer stopped")
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			channels, err := t.cfg.GetCommChannels()
			if err != nil || !channels.TCP.Enabled {
				continue
			}
			addr := fmt.Sprintf("%s:%d", channels.TCP.Address, channels.TCP.Port)
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				t.logger.Warn("tcp dial failed", "addr", addr, "err", err)
				t.stats.AddUnknownError()
				continue
			}
			payload, _ := json.Marshal(msg)
			_, err = conn.Write(payload)
			_ = conn.Close()
			if err != nil {
				t.logger.Warn("tcp send failed", "addr", addr, "err", err)
				t.stats.AddUnknownError()
				continue
			}
			t.stats.AddSuccessful()
		}
	}
}

func (t *TcpSynchronizer) Period(totalMinutes int) PacketStatistic {
	return t.stats.ByPeriod(totalMinutes)
}

func (t *TcpSynchronizer) Series(totalMinutes int) map[time.Time]PacketStatistic {
	return t.stats.ByMinute(totalMinutes)
}
