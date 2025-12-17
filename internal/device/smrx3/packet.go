package smrx3

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// PacketData is the public shape exposed through the HTTP API.
type PacketData struct {
	GwID    uint16    `json:"gwId"`
	RxID    byte      `json:"rxId"`
	RxAntID byte      `json:"rxAntId"`
	RxFW    string    `json:"rxFw"`
	Mac     string    `json:"mac"`
	Serv    byte      `json:"serv"`
	Rssi    int8      `json:"rssi"`
	FW      string    `json:"fw"`
	Seq     byte      `json:"seq"`
	Date    time.Time `json:"date"`
	State   string    `json:"state"`
	Error   byte      `json:"error"`
	Batt    float64   `json:"batt"`
	Temp    int8      `json:"temp"`
	AX      *float64  `json:"ax,omitempty"`
	AY      *float64  `json:"ay,omitempty"`
	AZ      *float64  `json:"az,omitempty"`
	G       *float64  `json:"g,omitempty"`
	GX      *float64  `json:"gx,omitempty"`
	GY      *float64  `json:"gy,omitempty"`
	GZ      *float64  `json:"gz,omitempty"`
	A       *float64  `json:"a,omitempty"`
	Len     *byte     `json:"len,omitempty"`
	Peak    byte      `json:"peak"`
}

// Packet approximates the behaviour of the legacy SMPacket.
type Packet struct {
	data PacketData
}

func (p Packet) Mac() string       { return p.data.Mac }
func (p Packet) Rssi() int8        { return p.data.Rssi }
func (p Packet) BoardID() byte     { return p.data.RxID }
func (p Packet) Timestamp() time.Time { return p.data.Date }
func (p Packet) State() string     { return p.data.State }
func (p Packet) Seq() byte         { return p.data.Seq }
func (p Packet) Data() PacketData  { return p.data }

// NewPacketFromData wraps PacketData into a Packet for downstream processing.
func NewPacketFromData(data PacketData) Packet {
	return Packet{data: data}
}

// NewSyntheticPacket creates a packet useful for testing and simulation.
func NewSyntheticPacket(gwID uint16, rxID byte, seq byte, useUTC bool) Packet {
	now := time.Now()
	if useUTC {
		now = now.UTC()
	}
	mac := randomMAC()
	rssi := int8(rand.Intn(30) - 100)
	ax := randomFloat(0, 200, 1)
	ay := randomFloat(0, 200, 1)
	az := randomFloat(0, 200, 1)
	gx := randomFloat(0, 10, 2)
	gy := randomFloat(0, 10, 2)
	gz := randomFloat(0, 10, 2)
	len := byte(rand.Intn(6) + 10)
	peak := byte(rand.Intn(2))
	state := "1"
	return Packet{
		data: PacketData{
			GwID:    gwID,
			RxID:    rxID,
			RxAntID: byte(rand.Intn(3) + 1),
			RxFW:    "0.0.1",
			Mac:     mac,
			Serv:    1,
			Rssi:    rssi,
			FW:      "1.0.0",
			Seq:     seq,
			Date:    now,
			State:   state,
			Error:   0,
			Batt:    randomFloat(3, 3.8, 2),
			Temp:    int8(rand.Intn(10) + 20),
			AX:      &ax,
			AY:      &ay,
			AZ:      &az,
			G:       ptrFloat(math.Sqrt(ax*ax+ay*ay+az*az), 2),
			GX:      &gx,
			GY:      &gy,
			GZ:      &gz,
			A:       ptrFloat(math.Sqrt(gx*gx+gy*gy+gz*gz), 2),
			Len:     &len,
			Peak:    peak,
		},
	}
}

func randomMAC() string {
	b := make([]byte, 6)
	rand.Read(b)
	return fmtMAC(b)
}

func fmtMAC(b []byte) string {
	return fmt.Sprintf("%02X-%02X-%02X-%02X-%02X-%02X", b[0], b[1], b[2], b[3], b[4], b[5])
}

func randomFloat(min, max float64, decimals int) float64 {
	v := min + rand.Float64()*(max-min)
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

func ptrFloat(v float64, decimals int) *float64 {
	p := math.Pow(10, float64(decimals))
	val := math.Round(v*p) / p
	return &val
}
