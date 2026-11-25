package utils

import (
	"flag"
	"os"
	"path/filepath"
)

func GetExeDir() (string, error) {
	// 自定义路径
	var appDir = flag.String("dir", "", "the path of: config.toml and turso-ktm.db")
	flag.Parse()
	if *appDir != "" {
		return filepath.Abs("./")
	}
	// 默认
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}

	return filepath.Dir(executable), nil
}
