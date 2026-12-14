//go:build !linux || android

package sound

func openDeviceOutput(_ string, _, _ int) sampleOutput { return nil }
