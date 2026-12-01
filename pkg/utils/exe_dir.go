package utils

import (
	"flag"
	"os"
	"path/filepath"
)

// dataDir 通过 -dir 参数指定数据目录（config.toml 和 turso-ktm.db 所在目录）。
var dataDir = flag.String("dir", "", "Data directory for: config.toml and turso-ktm.db")

// GetExeDir 返回数据目录：带 -dir 参数时为该目录，否则为可执行文件所在目录。
func GetExeDir() (string, error) {
	flag.Parse()
	if *dataDir != "" {
		return filepath.Abs(*dataDir)
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	// 解析符号链接，让通过 $PATH 里的链接启动时也落到真实二进制所在的目录
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(exe)
	// Linux packages install the executable in a root-owned directory.
	if dir == "/opt/ktm" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(base, "ktm")
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
	}
	return dir, nil
}
