package sound

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDesktopDevices(t *testing.T) {
	if os.Getenv("KTM_TEST_DESKTOP_AUDIO") == "" {
		t.Skip("needs desktop audio session")
	}
	devices, err := Devices()
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 {
		t.Fatal("no desktop audio outputs found")
	}
	restorePulseProfiles(t)
	for _, d := range devices {
		t.Run(d.Name, func(t *testing.T) { verifyPlayback(t, silentWave(t), d.ID, false) })
	}
	t.Run("offline output", testOfflineOutput)
}

func TestPlaybackWithoutHardware(t *testing.T) {
	if os.Getenv("KTM_TEST_GSTREAMER") == "" {
		t.Skip("set KTM_TEST_GSTREAMER=1 to test GStreamer playback")
	}
	t.Run("WAV", func(t *testing.T) {
		verifyPlayback(t, silentWave(t), "auto", true)
	})
	t.Run("MP3", func(t *testing.T) {
		verifyPlayback(t, filepath.Join("testdata", "tone.mp3"), "auto", true)
	})
}

// A saved output that is no longer attached must not block playback: the
// stream opens on the system default and reports the fallback.
func testOfflineOutput(t *testing.T) {
	p, err := open(silentWave(t), "ktm-missing-output", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Device() != "" {
		t.Fatalf("Device() = %q, want the system default", p.Device())
	}
}

func verifyPlayback(t *testing.T, path, id string, fake bool) {
	t.Helper()
	p, err := open(path, id, 0, fake)
	if err != nil {
		t.Fatal(err)
	}
	want := id
	if fake || id == "auto" {
		want = ""
	}
	if p.Device() != want {
		t.Errorf("Device() = %q, want %q", p.Device(), want)
	}
	events := make(chan Event, 8)
	p.Watch(func(e Event) { events <- e })
	defer p.Close()
	p.Volume(.2)
	if !p.Seek(time.Millisecond*100) || !p.Pause(false) {
		t.Fatal("cannot seek or start")
	}
	for _, want := range []Event{Started, Ended} {
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("event %v, want %v", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("timeout")
		}
	}
}

// silentWave writes half a second of 8 kHz mono silence, enough to drive a
// pipeline through Started and Ended without being heard.
func silentWave(t *testing.T) string {
	t.Helper()
	data := make([]byte, 44+8000)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 8000)
	binary.LittleEndian.PutUint32(data[28:], 16000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(len(data)-44))
	path := filepath.Join(t.TempDir(), "声音 #1.wav")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
