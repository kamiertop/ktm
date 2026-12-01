//go:build !linux || android

package sound

func openPlatformOutput(_ string, _, _ int) (sampleOutput, string) { return nil, "" }
