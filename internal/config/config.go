package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"

	"github.com/kamiertop/ktm/pkg/utils"
)

type Config struct {
	// CloseToTray 关闭窗口时是否最小化到托盘
	CloseToTray bool `toml:"close_to_tray"`
	// ReScanOnStartup 是否在启动时重新扫描音乐目录
	ReScanOnStartup bool `toml:"rescan_on_startup"`
	// AutoCheckUpdate 是否自动检查更新
	AutoCheckUpdate bool `toml:"auto_check_update"`
	// MusicDirs 音乐目录列表
	MusicDirs []string `toml:"music_dirs"`
	// Volume 音量大小
	Volume float32 `toml:"volume"`
	// Theme 主题
	Theme string `toml:"theme"`
}

func (c Config) SafeWrite(path string) error {
	data, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	// 先写入同目录下的临时文件，再通过 rename 原子替换目标文件，
	// 避免写入过程中崩溃导致 config.toml 损坏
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

func ReadConfig() (cfg *Config, err error) {
	path, err := utils.GetExeDir()
	if err != nil {
		return
	}
	file, err := os.Open(filepath.Join(path, "config.toml"))
	if err != nil {
		return
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()

	return cfg, toml.NewDecoder(file).Decode(&cfg)
}
