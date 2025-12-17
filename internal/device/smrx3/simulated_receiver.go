package smrx3

import (
	"context"
	"math/rand"
	"time"
)

// Receiver captures the minimal surface used by the board service.
type Receiver interface {
	ID() byte
	ReadPacket(ctx context.Context) (*Packet, error)
	Config() Config
	SetConfig(Config) error
	SetRssi(int8) error
	SetAdvType(byte) error
	SetSelectedAntenna(byte) error
	SetServiceID(byte) error
}

// SimulatedReceiver produces synthetic packets and stores in-memory configuration.
type SimulatedReceiver struct {
	id     byte
	gwID   uint16
	cfg    Config
	rng    *rand.Rand
	useUTC bool
	seq    uint64
}

func NewSimulatedReceiver(id byte, gwID int, useUTC bool) *SimulatedReceiver {
	return &SimulatedReceiver{
		id:     id,
		gwID:   uint16(gwID),
		cfg:    Config{Rssi: -90, ServiceID: 0, AdvType: 0xFF, SelectedAntenna: 0},
		rng:    rand.New(rand.NewSource(time.Now().UnixNano() + int64(id))),
		useUTC: useUTC,
	}
}

func (s *SimulatedReceiver) ID() byte              { return s.id }
func (s *SimulatedReceiver) Config() Config        { return s.cfg }
func (s *SimulatedReceiver) SetConfig(c Config) error { s.cfg = c; return nil }
func (s *SimulatedReceiver) SetRssi(v int8) error       { s.cfg.Rssi = v; return nil }
func (s *SimulatedReceiver) SetAdvType(v byte) error    { s.cfg.AdvType = v; return nil }
func (s *SimulatedReceiver) SetSelectedAntenna(v byte) error { s.cfg.SelectedAntenna = v; return nil }
func (s *SimulatedReceiver) SetServiceID(v byte) error  { s.cfg.ServiceID = v; return nil }

func (s *SimulatedReceiver) ReadPacket(ctx context.Context) (*Packet, error) {
	delay := time.Duration(s.rng.Intn(30)+20) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	seq := byte(s.seq % 255)
	s.seq++
	pkt := NewSyntheticPacket(s.gwID, s.id+1, seq, s.useUTC)
	data := pkt.Data()
	data.Rssi = s.cfg.Rssi
	data.Serv = s.cfg.ServiceID
	data.Date = time.Now()
	pkt = Packet{data: data}
	return &pkt, nil
}
