package sound

import (
	"cmp"
	"runtime"
	"slices"
)

type Device struct{ ID, Name string }

// portPrefix marks a device ID that names a card port rather than a sink:
// port/<card name>/<port name>. The port's sink only exists while the card
// is on a profile that drives it, so opening such a device may switch the
// card profile first; see sinkFor. Sink IDs carry no prefix.
const portPrefix = "port/"

func Devices() ([]Device, error) {
	if runtime.GOOS == "linux" {
		return pulseDevices()
	}
	return gstreamerDevices()
}

// sinkFor returns the sink that plays on the stored device. IDs that already
// name a sink, including "auto", are returned as is; on Linux a port ID may
// switch its card's profile so that the port's sink exists.
func sinkFor(device string) (string, error) {
	if runtime.GOOS == "linux" {
		return pulseSinkFor(device)
	}
	return device, nil
}

// The selected device is stored by endpoint ID. Names can change or be
// shared by multiple outputs, so they are only used to display and sort.
func sortedDevices(devices []Device) []Device {
	seen := make(map[string]bool, len(devices))
	result := make([]Device, 0, len(devices))
	for _, device := range devices {
		if device.ID == "" || seen[device.ID] {
			continue
		}
		seen[device.ID] = true
		if device.Name == "" {
			device.Name = device.ID
		}
		result = append(result, device)
	}
	slices.SortFunc(result, func(a, b Device) int {
		if order := cmp.Compare(a.Name, b.Name); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}
