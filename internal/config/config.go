package config

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/kamiertop/ktm/pkg/utils"
)

const FileName = "config.toml"

const (
	SongsViewList = "list"
	SongsViewGrid = "grid"
)

type Config struct {
	RememberTrack   bool   `toml:"remember_track"`
	LastTrack       string `toml:"last_track,omitempty"`
	LastTrackTitle  string `toml:"last_track_title,omitempty"`
	LastTrackArtist string `toml:"last_track_artist,omitempty"`
	OutputDevice    string `toml:"output_device"`
	StartPage       string `toml:"start_page"`
	SongsView       string `toml:"songs_view"`
	ArtistsView     string `toml:"artists_view"`
	ScanSubdirs     bool   `toml:"scan_subdirs"`
	ScanHidden      bool   `toml:"scan_hidden"`
	PlayMode        string `toml:"play_mode"`
	RememberVolume  bool   `toml:"remember_volume"`
	// StartupVolume 在关闭音量记忆时使用，Volume 保存上次音量。
	StartupVolume float32 `toml:"startup_volume"`
	// CloseToTray 关闭窗口时是否最小化到托盘
	CloseToTray bool `toml:"close_to_tray"`
	// ReScanOnStartup 是否在启动时重新扫描音乐目录
	ReScanOnStartup bool `toml:"rescan_on_startup"`
	// AutoCheckUpdate 是否自动检查更新
	AutoCheckUpdate bool `toml:"auto_check_update"`
	// MusicDirs 音乐目录列表
	MusicDirs []string `toml:"music_dirs"`
	// Volume 音量大小，0 到 1
	Volume float32 `toml:"volume"`
	// Theme 明暗模式：auto、light 或 dark
	Theme string `toml:"theme"`
	// Accent 主题色预设 ID，见 style.AccentPresets
	Accent string `toml:"accent"`
	// LightStyle 浅色模式的风格：standard（纯白）或 soft（柔和）
	LightStyle string `toml:"light_style"`
}

// Default 返回默认配置。
func Default() *Config {
	return &Config{
		RememberTrack: true, OutputDevice: "auto",
		StartPage:      "/home",
		SongsView:      SongsViewList,
		ArtistsView:    SongsViewList,
		ScanSubdirs:    true,
		PlayMode:       "sequence",
		RememberVolume: true,
		StartupVolume:  0.5,
		CloseToTray:    true,
		Volume:         0.5,
		Theme:          "auto",
		Accent:         "blue",
		LightStyle:     "standard",
		MusicDirs:      []string{},
	}
}

// Path 返回配置文件的路径（与可执行文件同目录，可用 -dir 参数覆盖）。
func Path() (string, error) {
	dir, err := utils.GetExeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, FileName), nil
}

// Load 读取配置；文件不存在时返回默认值，不报错。
func Load() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	return loadFile(path)
}

func loadFile(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	if err = toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	if !cfg.RememberTrack {
		cfg.LastTrack = ""
	}
	if cfg.LastTrack == "" {
		cfg.LastTrackTitle, cfg.LastTrackArtist = "", ""
	}
	// Legacy mpv IDs for the desktop audio servers contain the native sink name.
	switch {
	case strings.HasPrefix(cfg.OutputDevice, "pulse/"), strings.HasPrefix(cfg.OutputDevice, "pipewire/"), strings.HasPrefix(cfg.OutputDevice, "wasapi/"):
		_, id, _ := strings.Cut(cfg.OutputDevice, "/")
		cfg.OutputDevice = "native/" + id
	case !strings.HasPrefix(cfg.OutputDevice, "native/"):
		cfg.OutputDevice = "auto"
	}
	cfg.StartPage = validChoice(cfg.StartPage, "/home", "/songs", "/favorites", "/albums", "/artists", "/playlists")
	cfg.SongsView = validChoice(cfg.SongsView, SongsViewList, SongsViewGrid)
	cfg.ArtistsView = validChoice(cfg.ArtistsView, SongsViewList, SongsViewGrid)
	cfg.PlayMode = validChoice(cfg.PlayMode, "sequence", "repeat_all", "repeat_one", "shuffle")
	cfg.Theme = validChoice(cfg.Theme, "auto", "light", "dark")
	cfg.LightStyle = validChoice(cfg.LightStyle, "standard", "soft")
	if cfg.Accent == "" {
		cfg.Accent = "blue"
	}
	cfg.Volume = validVolume(cfg.Volume)
	cfg.StartupVolume = validVolume(cfg.StartupVolume)
	if cfg.MusicDirs == nil {
		cfg.MusicDirs = []string{}
	}
	return cfg, nil
}

func validChoice(value string, allowed ...string) string {
	if slices.Contains(allowed, value) {
		return value
	}
	return allowed[0]
}

func validVolume(v float32) float32 {
	if math.IsNaN(float64(v)) {
		return 0.5
	}
	return min(1, max(0, v))
}

func (c *Config) InitialVolume() float32 {
	if c.RememberVolume {
		return c.Volume
	}
	return c.StartupVolume
}

// Save 将配置写回文件。
func (c *Config) Save() error {
	path, err := Path()
	if err != nil {
		return err
	}
	return c.SafeWrite(path)
}

// SafeWrite 先写入同目录下的临时文件，再通过 rename 原子替换目标文件，
// 避免写入过程中崩溃导致 config.toml 损坏。
func (c *Config) SafeWrite(path string) error {
	data, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()

	if _, err = tmp.Write(data); err != nil {
		err = errors.Join(err, tmp.Close(), os.Remove(tmpName))
		return fmt.Errorf("write config: %w", err)
	}
	// 刷盘，确保数据落盘后再替换目标文件
	if err = tmp.Sync(); err != nil {
		err = errors.Join(err, tmp.Close(), os.Remove(tmpName))
		return fmt.Errorf("write config: %w", err)
	}
	if err = tmp.Close(); err != nil {
		err = errors.Join(err, os.Remove(tmpName))
		return fmt.Errorf("write config: %w", err)
	}

	if err = os.Rename(tmpName, path); err != nil {
		err = errors.Join(err, os.Remove(tmpName))
		return fmt.Errorf("replace config: %w", err)
	}

	return nil
}
