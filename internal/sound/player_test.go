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
	t.Run("WAV", func(t *testing.T) {
		verifyPlayback(t, silentWave(t), "auto", true)
	})
	t.Run("MP3", func(t *testing.T) {
		verifyPlayback(t, filepath.Join("testdata", "tone.mp3"), "auto", true)
	})
	t.Run("library duration", func(t *testing.T) {
		if duration := TrackDuration(silentWave(t)); duration != 500*time.Millisecond {
			t.Fatalf("duration = %s, want 500ms", duration)
		}
		if duration := TrackDuration(filepath.Join(t.TempDir(), "missing.mp3")); duration != 0 {
			t.Fatalf("duration for a missing song = %s", duration)
		}
	})
	t.Run("open at a paused position", func(t *testing.T) {
		p, err := openAt(silentWave(t), "auto", 0, 150*time.Millisecond, true)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		if position, ok := p.Position(); !ok || position != 150*time.Millisecond {
			t.Fatalf("position = %s, want 150ms while paused", position)
		}
		events := make(chan Event, 8)
		p.Watch(func(e Event) { events <- e })
		if !p.Pause(false) {
			t.Fatal("could not resume prepared audio")
		}
		awaitPlayerEvent(t, events, Started)
		if !p.Pause(true) {
			t.Fatal("could not pause audio")
		}
		before, _ := p.Position()
		time.Sleep(25 * time.Millisecond)
		if after, _ := p.Position(); before != after {
			t.Fatalf("paused position advanced from %s to %s", before, after)
		}
	})
	t.Run("metadata", func(t *testing.T) {
		path := silentWave(t)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		info := []byte("INFO")
		for _, tag := range []struct{ key, value string }{{"INAM", "Track title"}, {"IART", "Track artist"}} {
			info = append(info, tag.key...)
			info = binary.LittleEndian.AppendUint32(info, uint32(len(tag.value)+1))
			info = append(info, tag.value...)
			info = append(info, make([]byte, 1+(len(tag.value)+1)%2)...)
		}
		chunk := binary.LittleEndian.AppendUint32([]byte("LIST"), uint32(len(info)))
		chunk = append(chunk, info...)
		data = append(append(append([]byte(nil), data[:36]...), chunk...), data[36:]...)
		binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		p, err := open(path, "auto", 0, true)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		tags := p.TakeTags()
		if tags.Title != "Track title" || tags.Artist != "Track artist" {
			t.Fatalf("tags = %+v", tags)
		}
	})
}

type stalledOutput struct {
	silentOutput
	started chan struct{}
	release chan struct{}
}

func (s stalledOutput) Write(_ []float32) error {
	select {
	case s.started <- struct{}{}:
	default:
	}
	<-s.release
	return nil
}

func TestProgressAndCloseStayResponsiveWhenOutputStalls(t *testing.T) {
	d, err := openDecoder(silentWave(t))
	if err != nil {
		t.Fatal(err)
	}
	out := stalledOutput{
		silentOutput: silentOutput{rate: d.SampleRate(), channels: d.Channels()},
		started:      make(chan struct{}, 1), release: make(chan struct{}),
	}
	defer close(out.release)
	p := &Player{done: make(chan struct{}), events: make(chan Event, 8)}
	p.playback = newPCMPlayback(d, out, 0, p.emit)
	if !p.Pause(false) {
		t.Fatal("could not start stream")
	}
	select {
	case <-out.started:
	case <-time.After(time.Second):
		t.Fatal("the audio write never started")
	}
	done := make(chan struct{})
	go func() {
		p.Position()
		p.Volume(.25)
		p.CloseAsync()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("progress, volume or close waited for the blocked device")
	}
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
	events := make(chan Event, 8)
	p.Watch(func(e Event) { events <- e })
	if !p.Pause(false) {
		t.Fatal("cannot start playback on the fallback output")
	}
	awaitPlayerEvent(t, events, Started)
	awaitPlayerEvent(t, events, Ended)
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
	if p.Duration() <= 0 {
		t.Fatal("duration is unavailable after preroll")
	}
	p.Volume(.2)
	if !p.Seek(time.Millisecond*100) || !p.Pause(false) {
		t.Fatal("cannot seek or start")
	}
	awaitPlayerEvent(t, events, Started)
	awaitPlayerEvent(t, events, Ended)
	if fake {
		if !p.Seek(0) {
			t.Fatal("cannot restart the current stream at end of song")
		}
		awaitPlayerEvent(t, events, Ended)
	}
}

func awaitPlayerEvent(t *testing.T, events <-chan Event, want Event) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case got := <-events:
			if got == want {
				return
			}
			if got == Failed {
				t.Fatalf("playback failed waiting for event %v", want)
			}
		case <-timeout:
			t.Fatalf("timeout waiting for event %v", want)
		}
	}
}

// silentWave writes half a second of 8 kHz mono silence, enough to drive a
// PCM stream through Started and Ended without being heard.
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
