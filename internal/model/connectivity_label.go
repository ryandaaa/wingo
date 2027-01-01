package model

import (
	"fmt"
	"strings"
)

func ConnectedBluetoothLabel(devices []BluetoothDevice) (bool, string) {
	var name string
	count := 0
	for _, d := range devices {
		if d.Connected {
			count++
			if name == "" {
				name = strings.TrimSpace(d.Name)
			}
		}
	}
	if count == 0 {
		return false, ""
	}
	if name == "" {
		return true, "Connected"
	}
	if count > 1 {
		return true, fmt.Sprintf("%s +%d", name, count-1)
	}
	return true, name
}
