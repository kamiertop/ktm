package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"

	"github.com/kamiertop/ktm/pkg/utils"
)

const FileName = "config.toml"

type Config struct {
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
		CloseToTray: true,
		Volume:      0.5,
		Theme:       "auto",
		Accent:      "blue",
		LightStyle:  "standard",
		MusicDirs:   []string{},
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
	cfg := Default()

	path, err := Path()
	if err != nil {
		return nil, err
	}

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

	// 规范化，避免手写配置文件时出现空值
	if cfg.Theme == "" {
		cfg.Theme = "auto"
	}
	if cfg.Accent == "" {
		cfg.Accent = "blue"
	}
	if cfg.LightStyle == "" {
		cfg.LightStyle = "standard"
	}
	if cfg.MusicDirs == nil {
		cfg.MusicDirs = []string{}
	}
	return cfg, nil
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
