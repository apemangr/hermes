package services

import (
	"sync"
	"time"

	"hermes/internal/device/smrx3"
)

type beaconMessage struct {
	ts  time.Time
	pkt smrx3.Packet
}

type beacon struct {
	msgs       []beaconMessage
	total      int
	unique     int
	boardWins  map[byte]int
	lastUpdate time.Time
}

func (b *beacon) update(pkt smrx3.Packet) {
	msg := beaconMessage{ts: time.Now(), pkt: pkt}
	b.lastUpdate = msg.ts
	b.total++
	idx := -1
	for i, existing := range b.msgs {
		sameSeq := existing.pkt.Seq() == pkt.Seq()
		sameState := existing.pkt.State() == pkt.State()
		delta := msg.ts.Sub(existing.ts)
		if sameSeq && sameState && delta < 10*time.Second {
			idx = i
			break
		}
	}

	if idx == -1 {
		b.msgs = append(b.msgs, msg)
		b.unique++
	} else {
		// Prefer stronger signal
		if pkt.Rssi()-b.msgs[idx].pkt.Rssi() > 3 {
			b.msgs[idx] = msg
		}
	}
}

func (b *beacon) drain(timeout time.Duration) ([]smrx3.Packet, int) {
	var out []smrx3.Packet
	now := time.Now()
	kept := make([]beaconMessage, 0, len(b.msgs))
	for _, m := range b.msgs {
		if m.ts.Add(timeout).Before(now) {
			out = append(out, m.pkt)
		} else {
			kept = append(kept, m)
		}
	}
	b.msgs = kept
	for _, pkt := range out {
		b.boardWins[pkt.BoardID()]++
	}
	return out, len(out)
}

// BeaconMessageTemporaryQueue groups packets by beacon MAC and holds them for a short window.
type BeaconMessageTemporaryQueue struct {
	mu         sync.Mutex
	timeout    time.Duration
	beacons    map[string]*beacon
	maxSamples int
	samples    []smrx3.PacketData
}

type TemporaryQueueStatistics struct {
	BeaconsCount int              `json:"beaconsCount"`
	TotalPackets int              `json:"totalPackets"`
	UniquePackets int             `json:"uniquePackets"`
	BoardWins    map[byte]int     `json:"boardWins"`
}

func NewBeaconMessageTemporaryQueue(timeout time.Duration) *BeaconMessageTemporaryQueue {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &BeaconMessageTemporaryQueue{
		timeout:    timeout,
		beacons:    map[string]*beacon{},
		maxSamples: 10,
		samples:    make([]smrx3.PacketData, 0, 10),
	}
}

func (q *BeaconMessageTemporaryQueue) Update(pkt smrx3.Packet) {
	q.mu.Lock()
	defer q.mu.Unlock()
	b, ok := q.beacons[pkt.Mac()]
	if !ok {
		b = &beacon{boardWins: map[byte]int{}}
		q.beacons[pkt.Mac()] = b
	}
	b.update(pkt)
}

func (q *BeaconMessageTemporaryQueue) GetMessages() []smrx3.Packet {
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []smrx3.Packet
	for mac, b := range q.beacons {
		msgs, drained := b.drain(q.timeout)
		if drained == 0 {
			continue
		}
		out = append(out, msgs...)
		if len(b.msgs) == 0 {
			delete(q.beacons, mac)
		}
	}

	if len(out) > 0 {
		for _, pkt := range out {
			if len(q.samples) >= q.maxSamples {
				q.samples = q.samples[1:]
			}
			q.samples = append(q.samples, pkt.Data())
		}
	}
	return out
}

func (q *BeaconMessageTemporaryQueue) Statistics() TemporaryQueueStatistics {
	q.mu.Lock()
	defer q.mu.Unlock()
	stats := TemporaryQueueStatistics{BoardWins: map[byte]int{}}
	stats.BeaconsCount = len(q.beacons)
	for _, b := range q.beacons {
		stats.TotalPackets += b.total
		stats.UniquePackets += b.unique
		for k, v := range b.boardWins {
			stats.BoardWins[k] += v
		}
	}
	return stats
}

func (q *BeaconMessageTemporaryQueue) ResetStatistics() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	removed := 0
	for mac, b := range q.beacons {
		if len(b.msgs) == 0 {
			delete(q.beacons, mac)
			removed++
			continue
		}
		b.total = 0
		b.unique = 0
		b.boardWins = map[byte]int{}
	}
	q.samples = q.samples[:0]
	return removed
}

func (q *BeaconMessageTemporaryQueue) Samples() []smrx3.PacketData {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]smrx3.PacketData, len(q.samples))
	copy(out, q.samples)
	return out
}

func (q *BeaconMessageTemporaryQueue) BeaconsCount() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.beacons)
}
