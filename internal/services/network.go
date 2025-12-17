package services

import (
	"net"
)

type NetworkInfo struct {
	Name         string   `json:"description"`
	HardwareAddr string   `json:"physicalAddress"`
	IsUp         bool     `json:"isUp"`
	Addrs        []string `json:"addrs"`
}

func ListInterfaces() ([]NetworkInfo, error) {
	nics, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	infos := make([]NetworkInfo, 0, len(nics))
	for _, nic := range nics {
		addrs, _ := nic.Addrs()
		var addrStr []string
		for _, a := range addrs {
			addrStr = append(addrStr, a.String())
		}
		infos = append(infos, NetworkInfo{
			Name:         nic.Name,
			HardwareAddr: nic.HardwareAddr.String(),
			IsUp:         nic.Flags&net.FlagUp != 0,
			Addrs:        addrStr,
		})
	}
	return infos, nil
}

func GetInterface(name string) (*NetworkInfo, error) {
	ifs, err := ListInterfaces()
	if err != nil {
		return nil, err
	}
	for _, i := range ifs {
		if i.Name == name {
			return &i, nil
		}
	}
	return nil, nil
}
