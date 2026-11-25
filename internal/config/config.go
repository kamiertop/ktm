package config

import (
	"errors"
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
}

func (c Config) SafeWrite(path string) error {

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
