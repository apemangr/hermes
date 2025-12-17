package smrx3

// Config mirrors the adjustable filters on the hardware board.
type Config struct {
	Rssi            int8  `json:"rssi"`
	ServiceID       byte  `json:"serviceId"`
	AdvType         byte  `json:"advType"`
	SelectedAntenna byte  `json:"selectedAntenna"`
}
