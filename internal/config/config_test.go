package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLegacyVolumeAndPreferencesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("volume = 0.0\nmusic_dirs = ['/music']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InitialVolume() != 0 || !cfg.RememberVolume || !cfg.ScanSubdirs || cfg.StartPage != "/home" || cfg.PlayMode != "sequence" {
		t.Fatalf("unexpected migrated settings: %+v", cfg)
	}
	cfg.RememberVolume = false
	cfg.StartupVolume = 0.25
	cfg.ScanSubdirs = false
	cfg.ScanHidden = true
	cfg.StartPage = "/songs"
	cfg.PlayMode = "shuffle"
	cfg.LastTrack = "/music/track.flac"
	cfg.LastTrackTitle, cfg.LastTrackArtist = "曲名", "歌手"
	cfg.OutputDevice = "native/headphones"
	if err := cfg.SafeWrite(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, got) || got.InitialVolume() != 0.25 {
		t.Fatalf("unexpected reloaded settings: %+v", got)
	}
}

func TestDisabledTrackMemoryIgnoresSavedPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	cfg := Default()
	cfg.LastTrack = "/music/old.wav"
	cfg.LastTrackTitle, cfg.LastTrackArtist = "旧曲名", "旧歌手"
	cfg.RememberTrack = false
	if err := cfg.SafeWrite(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastTrack != "" || got.LastTrackTitle != "" || got.LastTrackArtist != "" {
		t.Fatal("restored a track with memory disabled")
	}
}

func TestInvalidPlaybackPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("volume = nan\nstartup_volume = 2.0\nstart_page = '/missing'\nplay_mode = 'missing'"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Volume != 0.5 || cfg.StartupVolume != 1 || cfg.StartPage != "/home" || cfg.PlayMode != "sequence" {
		t.Fatalf("unexpected fallback: %+v", cfg)
	}
}

func TestDistributedDefaults(t *testing.T) {
	cfg, err := loadFile("../../build/config.toml")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, Default()) {
		t.Fatalf("distributed config differs from defaults: %+v", cfg)
	}
}
