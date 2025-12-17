package services

import (
	"sync"
	"time"
)

type PacketStatistic struct {
	Successfuls   int       `json:"successfuls"`
	CrcErrors     int       `json:"crcErrors"`
	UnknownErrors int       `json:"unknownErrors"`
	LastSuccessful   *time.Time `json:"lastSuccessful,omitempty"`
	LastCrcError     *time.Time `json:"lastCrcError,omitempty"`
	LastUnknownError *time.Time `json:"lastUnknownError,omitempty"`
}

// PacketStatistics keeps per-minute stats similar to the C# version.
type PacketStatistics struct {
	mu        sync.Mutex
	minutes   map[time.Time]*PacketStatistic
	lastKey   time.Time
	windowMin int
	lastSuccessful   *time.Time
	lastCrcError     *time.Time
	lastUnknownError *time.Time
}

func NewPacketStatistics(windowMinutes int) *PacketStatistics {
	if windowMinutes <= 0 {
		windowMinutes = 120
	}
	now := time.Now().UTC().Truncate(time.Minute).Add(-time.Minute)
	return &PacketStatistics{
		minutes:   map[time.Time]*PacketStatistic{},
		lastKey:   now,
		windowMin: windowMinutes,
	}
}

func (p *PacketStatistics) syncKey(t time.Time) {
	key := t.UTC().Truncate(time.Minute)
	if len(p.minutes) > p.windowMin {
		cutoff := key.Add(-time.Duration(p.windowMin-5) * time.Minute)
		for ts := range p.minutes {
			if ts.Before(cutoff) {
				delete(p.minutes, ts)
			}
		}
	}

	if _, ok := p.minutes[key]; !ok {
		for ts := p.lastKey; ts.Before(key) || ts.Equal(key); ts = ts.Add(time.Minute) {
			if _, exists := p.minutes[ts]; !exists {
				p.minutes[ts] = &PacketStatistic{}
			}
		}
	}
	p.lastKey = key
}

func (p *PacketStatistics) AddSuccessful() {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now().UTC()
	p.syncKey(now)
	p.minutes[p.lastKey].Successfuls++
	p.lastSuccessful = ptrTime(now)
	p.minutes[p.lastKey].LastSuccessful = ptrTime(now)
}

func (p *PacketStatistics) AddCrcError() {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now().UTC()
	p.syncKey(now)
	p.minutes[p.lastKey].CrcErrors++
	p.lastCrcError = ptrTime(now)
	p.minutes[p.lastKey].LastCrcError = ptrTime(now)
}

func (p *PacketStatistics) AddUnknownError() {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now().UTC()
	p.syncKey(now)
	p.minutes[p.lastKey].UnknownErrors++
	p.lastUnknownError = ptrTime(now)
	p.minutes[p.lastKey].LastUnknownError = ptrTime(now)
}

func (p *PacketStatistics) ByPeriod(minutes int) PacketStatistic {
	p.mu.Lock()
	defer p.mu.Unlock()
	start := time.Now().UTC().Truncate(time.Minute).Add(-time.Duration(minutes) * time.Minute)
	var agg PacketStatistic
	for ts, s := range p.minutes {
		if ts.After(start) {
			agg.Successfuls += s.Successfuls
			agg.CrcErrors += s.CrcErrors
			agg.UnknownErrors += s.UnknownErrors
		}
	}
	agg.LastSuccessful = p.lastSuccessful
	agg.LastCrcError = p.lastCrcError
	agg.LastUnknownError = p.lastUnknownError
	return agg
}

func (p *PacketStatistics) ByMinute(minutes int) map[time.Time]PacketStatistic {
	p.mu.Lock()
	defer p.mu.Unlock()
	start := time.Now().UTC().Truncate(time.Minute).Add(-time.Duration(minutes) * time.Minute)
	out := make(map[time.Time]PacketStatistic)
	for ts, s := range p.minutes {
		if ts.After(start) {
			out[ts] = *s
		}
	}
	return out
}

func ptrTime(t time.Time) *time.Time { return &t }
