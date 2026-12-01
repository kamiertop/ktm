package gui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/sound"
)

func TestDeviceChoices(t *testing.T) {
	opts := deviceChoices([]sound.Device{{ID: "a", Name: "USB Audio"}, {ID: "b", Name: "USB Audio"}})
	if len(opts) != 3 || opts[0].value != systemOutput || opts[1].label != "USB Audio" || opts[2].label != "USB Audio (2)" || opts[2].value != "native/b" {
		t.Fatalf("%+v", opts)
	}
}

func TestDeviceChoicesReserveExistingLabels(t *testing.T) {
	opts := deviceChoices([]sound.Device{
		{ID: "a", Name: "USB Audio"},
		{ID: "b", Name: "USB Audio"},
		{ID: "c", Name: "USB Audio (2)"},
		{ID: "d", Name: systemOutputLabel},
		{ID: "e", Name: offlineOutputLabel},
	})
	seen := map[string]bool{offlineOutputLabel: true}
	for _, opt := range opts {
		if seen[opt.label] {
			t.Fatalf("duplicate output label %q", opt.label)
		}
		seen[opt.label] = true
	}
	if got := opts.find("native/c").label; got != "USB Audio (2)" {
		t.Fatalf("original device label changed to %q", got)
	}
}

func TestPlaybackRequestsWhileOpening(t *testing.T) {
	a := &App{cfg: config.Default(), opening: true}
	a.playSong("another.wav")
	a.selectOutput("native/usb")
	if !a.opening || a.cfg.OutputDevice != systemOutput {
		t.Fatalf("an overlapping request changed playback state: opening=%t, output=%q", a.opening, a.cfg.OutputDevice)
	}
}

func TestPlaybackSkipsMissingAndInvalidTracks(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.mp3")
	corrupt := filepath.Join(dir, "corrupt.mp3")
	if err := os.WriteFile(corrupt, []byte("not an MP3"), 0600); err != nil {
		t.Fatal(err)
	}
	a := &App{
		cfg: config.Default(), track: "first",
		playbackSource: []string{"first", corrupt, "valid"},
		upNext:         []string{missing, corrupt},
	}
	paths := a.followingTracks(true)
	if !slices.Equal(paths, []string{missing, corrupt, "valid"}) {
		t.Fatalf("fallback playback order = %q", paths)
	}
	valid := &sound.Player{}
	var tried []string
	open := func(path string) (*sound.Player, error) {
		tried = append(tried, path)
		if path == "valid" {
			return valid, nil
		}
		return sound.OpenAt(path, systemOutput, 0, 0)
	}
	path, player, skipped, err := openFirstTrack(paths, open)
	if err != nil || path != "valid" || player != valid || skipped != 2 || !slices.Equal(tried, paths) {
		t.Fatalf("resolved %q after %d skips, attempted %q (%v)", path, skipped, tried, err)
	}
	if _, player, skipped, err := openFirstTrack(paths[:2], open); err == nil || player != nil || skipped != 2 {
		t.Fatalf("all-invalid queue: skipped %d, error %v", skipped, err)
	}
}

func TestOutputStatus(t *testing.T) {
	a := &App{cfg: config.Default()}
	a.cfg.OutputDevice = "native/usb"
	// The list has not been read yet: do not claim the output is offline.
	if got := a.outputStatus(); got != "" {
		t.Fatalf("status before refresh = %q, want empty", got)
	}
	a.devices = deviceChoices(nil) // only 跟随系统
	if got := a.outputStatus(); got != "所选设备未连接，播放时使用系统默认输出" {
		t.Fatalf("status for offline output = %q", got)
	}
	a.devices = deviceChoices([]sound.Device{{ID: "usb", Name: "USB Audio"}})
	if got := a.outputStatus(); got != "" {
		t.Fatalf("status for connected output = %q, want empty", got)
	}
	a.cfg.OutputDevice = systemOutput
	a.devices = deviceChoices(nil)
	if got := a.outputStatus(); got != "" {
		t.Fatalf("status for system output = %q, want empty", got)
	}
	a.cfg.OutputDevice = "native/usb"
	a.deviceStatus = "无法读取设备列表，可使用系统默认输出"
	if got := a.outputStatus(); got != a.deviceStatus {
		t.Fatalf("list error must take precedence: %q", got)
	}
}

func TestReportOutput(t *testing.T) {
	a := &App{cfg: config.Default()}
	a.reportOutput(true, "usb")
	if a.toast != "无法使用所选输出设备，正在使用系统默认输出" || a.fallbackNotified != "usb" {
		t.Fatalf("first fallback not reported: %q / %q", a.toast, a.fallbackNotified)
	}
	a.toast = ""
	a.reportOutput(true, "usb")
	if a.toast != "" {
		t.Fatal("repeated fallback should not notify again")
	}
	a.reportOutput(false, "usb")
	if a.fallbackNotified != "" {
		t.Fatal("returning to the preferred output must reset the notice")
	}
	a.reportOutput(true, "usb")
	if a.toast == "" {
		t.Fatal("fallback after reset should notify again")
	}
}

func TestDesktopDeviceDropdown(t *testing.T) {
	if os.Getenv("KTM_TEST_DESKTOP_AUDIO") == "" {
		t.Skip("needs desktop audio session")
	}
	devices, err := sound.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 {
		t.Fatal("no desktop audio outputs found")
	}
	a := &App{cfg: config.Default(), devices: deviceChoices(devices)}
	tester := ui.NewTester(a.outputDeviceControl, 720, 500)
	tester.Advance(0)
	tester.Click("跟随系统")
	for _, opt := range a.devices {
		if !tester.HasText(opt.label) {
			t.Errorf("missing option %q", opt.label)
		}
		t.Log(opt.label)
	}
}
