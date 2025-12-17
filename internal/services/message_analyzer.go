package services

import (
	"context"
	"log/slog"
	"time"

	"hermes/internal/device/smrx3"
)

// MessageAnalyzer moves packets from the temporary queue into the fan-out queue.
type MessageAnalyzer struct {
	queue   *ObjectMessageQueue[smrx3.PacketData]
	temp    *BeaconMessageTemporaryQueue
	stats   *PacketStatistics
	logger  *slog.Logger
	interval time.Duration
}

func NewMessageAnalyzer(queue *ObjectMessageQueue[smrx3.PacketData], temp *BeaconMessageTemporaryQueue, logger *slog.Logger) *MessageAnalyzer {
	return &MessageAnalyzer{
		queue:   queue,
		temp:    temp,
		stats:   NewPacketStatistics(120),
		logger:  logger,
		interval: 200 * time.Millisecond,
	}
}

func (m *MessageAnalyzer) Run(ctx context.Context) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	m.logger.Info("message analyzer started")
	for {
		select {
		case <-ctx.Done():
			m.logger.Info("message analyzer stopped")
			return
		case <-ticker.C:
			msgs := m.temp.GetMessages()
			for _, pkt := range msgs {
				func() {
					defer func() {
						if r := recover(); r != nil {
							m.stats.AddUnknownError()
						}
					}()
					m.queue.Enqueue(pkt.Data())
					m.stats.AddSuccessful()
				}()
			}
		}
	}
}

func (m *MessageAnalyzer) Period(totalMinutes int) PacketStatistic {
	return m.stats.ByPeriod(totalMinutes)
}

func (m *MessageAnalyzer) Series(totalMinutes int) map[time.Time]PacketStatistic {
	return m.stats.ByMinute(totalMinutes)
}
