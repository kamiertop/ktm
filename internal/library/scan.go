package library

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kamiertop/ktm/internal/sound"
)

type ScanOptions struct {
	Subdirs bool
	Hidden  bool
}

// Scan returns the absolute paths of audio files in the configured directories.
// Discover files by extension so scanning does not require an audio backend.
func Scan(ctx context.Context, dirs []string, opts ScanOptions) ([]string, error) {
	extensions := sound.FileExtensions()
	roots := make(map[string]bool, len(dirs))
	found := make(map[string]bool)
	var paths []string
	for _, dir := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if strings.TrimSpace(dir) == "" {
			return nil, fmt.Errorf("音乐目录为空")
		}
		root, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		root, err = filepath.EvalSymlinks(root)
		if err != nil {
			return nil, err
		}
		if roots[root] {
			continue
		}
		roots[root] = true
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if path == root {
				if !entry.IsDir() {
					return &os.PathError{Op: "scan", Path: root, Err: fmt.Errorf("不是目录")}
				}
				return nil
			}
			if !opts.Hidden {
				hidden, err := isHidden(path, entry.Name())
				if err != nil {
					return err
				}
				if hidden {
					if entry.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
			}
			if entry.IsDir() && !opts.Subdirs {
				return filepath.SkipDir
			}
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
			if entry.Type().IsRegular() && slices.Contains(extensions, ext) && !found[path] {
				found[path] = true
				paths = append(paths, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(paths)
	return paths, ctx.Err()
}
