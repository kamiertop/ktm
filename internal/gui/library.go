package gui

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/library"
	"github.com/oneo-me/onevra/source/components"
)

func (a *App) canScanLibrary() bool {
	return a.scanDone == nil && !a.choosingMusicDirs && (len(a.cfg.MusicDirs) > 0 || len(a.songs) > 0)
}

func (a *App) addMusicDirButton(c *ui.Context, label string, variant components.ButtonVariant) ui.Element {
	return components.Button(c, label, variant).
		Disabled(a.choosingMusicDirs || a.scanDone != nil).
		OnClick(a.chooseMusicDirs)
}

func (a *App) chooseMusicDirs() {
	if a.choosingMusicDirs || a.scanDone != nil || a.quitting {
		return
	}
	a.choosingMusicDirs = true
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "选择音乐目录",
			Directory: true,
			Multiple:  true,
			Parent:    a.window,
		})
		a.post(func() {
			a.choosingMusicDirs = false
			if a.quitting {
				return
			}
			if err != nil {
				slog.Error("open music directory picker", "error", err)
				a.notify("无法打开目录选择器")
				return
			}
			a.addMusicDirs(paths)
		})
	}()
}

func (a *App) addMusicDirs(paths []string) {
	if len(paths) == 0 {
		return
	}
	previous := a.cfg.MusicDirs
	dirs := slices.Clone(previous)
	for _, path := range paths {
		if path != "" && !slices.Contains(dirs, path) {
			dirs = append(dirs, path)
		}
	}
	if len(dirs) == len(previous) {
		a.notify("所选目录已在音乐库中")
		return
	}
	a.cfg.MusicDirs = dirs
	if !a.saveCfg() {
		a.cfg.MusicDirs = previous
		return
	}
	a.startLibraryScan()
}

func (a *App) startLibraryScan() {
	if a.quitting || !a.canScanLibrary() {
		return
	}
	dirs := slices.Clone(a.cfg.MusicDirs)
	opts := library.ScanOptions{Subdirs: a.cfg.ScanSubdirs, Hidden: a.cfg.ScanHidden}
	done := make(chan struct{})
	a.scanDone = done
	a.scanStatus = ""
	go func() {
		defer close(done)
		paths, err := library.Scan(a.scanContext, dirs, opts)
		var status string
		if err != nil {
			slog.Error("scan music directories", "error", err)
			status = "无法读取音乐目录，已保留上次结果"
			var pathErr *os.PathError
			if errors.As(err, &pathErr) {
				status = fmt.Sprintf("无法读取 %s，已保留上次结果", pathErr.Path)
			}
		} else if err = a.db.ReplaceSongs(a.scanContext, paths); err != nil {
			slog.Error("save music library", "error", err)
			status = "无法保存曲库，已保留上次结果"
		} else if len(paths) == 0 {
			status = "未找到支持的音频文件"
		} else {
			status = fmt.Sprintf("扫描完成，共 %d 首歌曲", len(paths))
		}
		a.post(func() {
			a.scanDone = nil
			if a.quitting {
				return
			}
			if err == nil {
				a.songs = paths
				a.songDetails = nil
				available := make(map[string]bool, len(paths))
				for _, path := range paths {
					available[path] = true
				}
				a.upNext = slices.DeleteFunc(a.upNext, func(path string) bool { return !available[path] })
				a.refreshPlaybackQueue()
				a.refreshHomeTracks(false)
			}
			a.scanStatus = status
			a.notify(status)
		})
	}()
}

func (a *App) scanLibraryButton(c *ui.Context) {
	label := "扫描曲库"
	if a.scanDone != nil {
		label = "正在扫描…"
	}
	components.Button(c, label, components.ButtonSecondary).
		Disabled(!a.canScanLibrary()).
		OnClick(a.startLibraryScan)
}
