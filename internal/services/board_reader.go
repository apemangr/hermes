package services

import (
	"context"
	"errors"
	"log/slog"
	"math/rand"
	"time"

	"hermes/internal/device/smrx3"
)

// BoardReaderWriter pulls packets from receivers and feeds the temporary queue.
type BoardReaderWriter struct {
	temp       *BeaconMessageTemporaryQueue
	receivers  []smrx3.Receiver
	stats      *PacketStatistics
	perRxStats []*PacketStatistics
	logger     *slog.Logger
}

func NewBoardReaderWriter(temp *BeaconMessageTemporaryQueue, receivers []smrx3.Receiver, logger *slog.Logger) *BoardReaderWriter {
	perRx := make([]*PacketStatistics, len(receivers))
	for i := range perRx {
		perRx[i] = NewPacketStatistics(120)
	}
	return &BoardReaderWriter{
		temp:       temp,
		receivers:  receivers,
		stats:      NewPacketStatistics(120),
		perRxStats: perRx,
		logger:     logger,
	}
}

func (b *BoardReaderWriter) Run(ctx context.Context) {
	b.logger.Info("board reader started", "rxCount", len(b.receivers))
	for {
		select {
		case <-ctx.Done():
			b.logger.Info("board reader stopped")
			return
		default:
		}

		for idx, rx := range b.receivers {
			pkt, err := rx.ReadPacket(ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return
				}
				b.stats.AddUnknownError()
				b.perRxStats[idx].AddUnknownError()
				continue
			}
			if pkt == nil {
				continue
			}
			b.temp.Update(*pkt)
			b.stats.AddSuccessful()
			b.perRxStats[idx].AddSuccessful()
		}

		time.Sleep(1 * time.Millisecond)
	}
}

func (b *BoardReaderWriter) RxsCount() int { return len(b.receivers) }

func (b *BoardReaderWriter) SetRssi(rxID int, value int8) bool {
	if rxID < 0 || rxID >= len(b.receivers) {
		return false
	}
	return b.receivers[rxID].SetRssi(value) == nil
}

func (b *BoardReaderWriter) GetRssi(rxID int) *int {
	if rxID < 0 || rxID >= len(b.receivers) {
		return nil
	}
	cfg := b.receivers[rxID].Config()
	v := int(cfg.Rssi)
	return &v
}

func (b *BoardReaderWriter) SetAdvType(rxID int, value byte) bool {
	if rxID < 0 || rxID >= len(b.receivers) {
		return false
	}
	return b.receivers[rxID].SetAdvType(value) == nil
}

func (b *BoardReaderWriter) GetAdvType(rxID int) *int {
	if rxID < 0 || rxID >= len(b.receivers) {
		return nil
	}
	cfg := b.receivers[rxID].Config()
	v := int(cfg.AdvType)
	return &v
}

func (b *BoardReaderWriter) SetSelectedAntenna(rxID int, value byte) bool {
	if rxID < 0 || rxID >= len(b.receivers) {
		return false
	}
	return b.receivers[rxID].SetSelectedAntenna(value) == nil
}

func (b *BoardReaderWriter) GetSelectedAntenna(rxID int) *int {
	if rxID < 0 || rxID >= len(b.receivers) {
		return nil
	}
	cfg := b.receivers[rxID].Config()
	v := int(cfg.SelectedAntenna)
	return &v
}

func (b *BoardReaderWriter) SetServiceID(rxID int, value byte) bool {
	if rxID < 0 || rxID >= len(b.receivers) {
		return false
	}
	return b.receivers[rxID].SetServiceID(value) == nil
}

func (b *BoardReaderWriter) GetServiceID(rxID int) *int {
	if rxID < 0 || rxID >= len(b.receivers) {
		return nil
	}
	cfg := b.receivers[rxID].Config()
	v := int(cfg.ServiceID)
	return &v
}

func (b *BoardReaderWriter) GetConfig(rxID int) (*smrx3.Config, bool) {
	if rxID < 0 || rxID >= len(b.receivers) {
		return nil, false
	}
	cfg := b.receivers[rxID].Config()
	return &cfg, true
}

func (b *BoardReaderWriter) SetConfig(rxID int, cfg smrx3.Config) bool {
	if rxID < 0 || rxID >= len(b.receivers) {
		return false
	}
	return b.receivers[rxID].SetConfig(cfg) == nil
}

func (b *BoardReaderWriter) PeriodStatistics(minutes int) PacketStatistic {
	return b.stats.ByPeriod(minutes)
}

func (b *BoardReaderWriter) SeriesStatistics(minutes int) map[time.Time]PacketStatistic {
	return b.stats.ByMinute(minutes)
}

func (b *BoardReaderWriter) PeriodStatisticsRx(rxID int, minutes int) *PacketStatistic {
	if rxID < 0 || rxID >= len(b.perRxStats) {
		return nil
	}
	ps := b.perRxStats[rxID].ByPeriod(minutes)
	return &ps
}

func (b *BoardReaderWriter) SeriesStatisticsRx(rxID int, minutes int) map[time.Time]PacketStatistic {
	if rxID < 0 || rxID >= len(b.perRxStats) {
		return nil
	}
	return b.perRxStats[rxID].ByMinute(minutes)
}

func (b *BoardReaderWriter) TemporaryQueueStatistics() TemporaryQueueStatistics {
	return b.temp.Statistics()
}

func (b *BoardReaderWriter) Samples() []smrx3.PacketData {
	return b.temp.Samples()
}

// InjectPacket allows pushing a synthetic packet into the pipeline (temp queue -> analyzer -> fan-out).
func (b *BoardReaderWriter) InjectPacket(pkt smrx3.PacketData) {
	// Normalize rxID for per-RX stats (expected 1-based in synthetic packets).
	rxIdx := int(pkt.RxID)
	if rxIdx > 0 {
		rxIdx--
	}
	wrapped := smrx3.NewPacketFromData(pkt)
	b.temp.Update(wrapped)
	b.stats.AddSuccessful()
	if rxIdx >= 0 && rxIdx < len(b.perRxStats) {
		b.perRxStats[rxIdx].AddSuccessful()
	}
}

func (b *BoardReaderWriter) ResetTemporaryQueueStatistics() int {
	return b.temp.ResetStatistics()
}

func (b *BoardReaderWriter) TestPackets(qty int, dual bool, dualProbability int) []smrx3.PacketData {
	if qty <= 0 {
		return nil
	}
	d := make([]smrx3.PacketData, 0, qty)
	for i := 0; i < qty; i++ {
		seq := byte(i % 255)
		rx := byte((i % len(b.receivers)) + 1)
		pkt := smrx3.NewSyntheticPacket(1, rx, seq, false)
		d = append(d, pkt.Data())
		if dual && len(b.receivers) > 1 {
			if rand.Intn(100) < dualProbability {
				other := smrx3.NewSyntheticPacket(1, byte((i+1)%len(b.receivers)+1), seq, false)
				d = append(d, other.Data())
			}
		}
	}
	return d
}
