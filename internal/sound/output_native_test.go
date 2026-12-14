package sound

import (
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
)

func TestSystemOutputUsesMyGo(t *testing.T) {
	path := silentWave(t)
	for _, device := range []string{"auto", "", "ktm-missing-output"} {
		t.Run(device, func(t *testing.T) {
			const start = 150 * time.Millisecond
			p, err := OpenAt(path, device, .5, start)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			native, ok := p.playback.(*nativePlayback)
			if !ok || p.Device() != "" {
				t.Fatalf("got %T on %q, want MyGo system output", p.playback, p.Device())
			}
			if !native.player.Primary() || native.player.Playing() {
				t.Fatal("expected paused primary stream")
			}
			if pos, ok := p.Position(); !ok || pos != start {
				t.Fatalf("position = %v, want %v", pos, start)
			}
		})
	}
}

type brokenDecoder struct{ audio.Decoder }

func (brokenDecoder) Read([]float32) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestNativeEndEvents(t *testing.T) {
	for _, test := range []struct {
		name      string
		broken    bool
		outputErr error
		want      Event
	}{
		{"clean", false, nil, Ended},
		{"decoder error", true, nil, Failed},
		{"output unavailable", false, errors.New("no output"), Failed},
	} {
		t.Run(test.name, func(t *testing.T) {
			d, err := openDecoder(silentWave(t))
			if err != nil {
				t.Fatal(err)
			}
			if test.broken {
				d.Decoder = brokenDecoder{d.Decoder}
			}
			var got []Event
			p := newNativePlayback(d, func(event Event) { got = append(got, event) })
			defer p.Close()
			p.outputError = func() error { return test.outputErr }
			if test.broken {
				deadline := time.Now().Add(time.Second)
				for p.player.Err() == nil && time.Now().Before(deadline) {
					time.Sleep(time.Millisecond)
				}
			}
			// Exercise the completion callback without opening the host audio device.
			p.onEnd()
			if len(got) != 1 || got[0] != test.want {
				t.Fatalf("events = %v, want [%v]", got, test.want)
			}
		})
	}
}

func TestDesktopSystemOutput(t *testing.T) {
	if os.Getenv("KTM_TEST_DESKTOP_AUDIO") == "" {
		t.Skip("needs desktop audio session")
	}
	t.Run("auto", func(t *testing.T) { verifyPlayback(t, silentWave(t), "auto", false) })
	t.Run("offline output", testOfflineOutput)
}
