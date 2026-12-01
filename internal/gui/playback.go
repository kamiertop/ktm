package gui

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/kamiertop/ktm/internal/sound"
)

const systemOutput = "auto"

const (
	systemOutputLabel  = "跟随系统"
	offlineOutputLabel = "已保存的设备（未连接）"
)

func (a *App) openSong() {
	if a.opening || a.quitting {
		return
	}
	a.opening = true
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.window, Title: "打开音乐文件",
			Filters: []mygo.FileFilter{{Name: "音频文件", Extensions: []string{"mp3", "flac", "wav", "m4a", "aac", "ogg", "opus", "aiff", "wma"}}}})
		a.post(func() {
			a.opening = false
			if a.quitting {
				return
			}
			if err != nil {
				a.notify("无法打开文件选择器")
				return
			}
			if len(paths) > 0 {
				a.playSong(paths[0])
			}
		})
	}()
}

func (a *App) playSong(path string) {
	a.openStream(path, a.cfg.OutputDevice, false)
}

func (a *App) selectOutput(device string) {
	if a.opening || a.quitting || device == a.cfg.OutputDevice {
		return
	}
	if a.session == nil {
		a.cfg.OutputDevice = device
		a.saveCfg()
		return
	}
	a.openStream(a.track, device, true)
}

func (a *App) openStream(path, device string, switching bool) {
	if a.opening || a.quitting {
		return
	}
	a.opening = true
	old := a.session
	gain := a.volume
	// Read the old stream before the output changes underneath it: switching
	// a card profile retires the old sink, and the server may then fail the
	// old stream, which would make a later Position() read meaningless.
	var pos time.Duration
	paused := false
	if switching && old != nil {
		pos, paused = old.Position(), a.paused
	}
	id := strings.TrimPrefix(device, "native/")
	go func() {
		p, err := sound.Open(path, id, gain)
		a.post(func() {
			a.opening = false
			if a.quitting {
				if p != nil {
					p.Close()
				}
				return
			}
			if err != nil {
				a.notify(err.Error())
				return
			}
			// The preferred output was offline, so the stream follows the system default.
			fallback := id != systemOutput && p.Device() == ""
			// An explicit switch must land on the chosen output or fail loudly,
			// keeping the current stream; a fresh play may fall back.
			if switching && (fallback || !p.Seek(pos)) {
				p.Close()
				a.notify("切换设备失败，请重试")
				return
			}
			p.Volume(a.volume)
			if !paused && !p.Pause(false) {
				p.Close()
				a.notify("无法开始播放")
				return
			}
			a.stopPlayback()
			a.session, a.paused, a.ready = p, paused, paused
			if switching {
				a.cfg.OutputDevice = device
				a.saveCfg()
			}
			a.reportOutput(fallback, id)
			p.Watch(func(e sound.Event) {
				a.post(func() {
					if a.session != p {
						return
					}
					switch e {
					case sound.Started:
						a.track, a.ready = path, true
						if a.cfg.RememberTrack && a.cfg.LastTrack != path {
							a.cfg.LastTrack = path
							a.saveCfg()
						}
					case sound.Ended, sound.Failed:
						a.stopPlayback()
						if e == sound.Failed {
							a.notify("播放失败，请检查文件或输出设备")
						}
					}
				})
			})
		})
	}()
}

// reportOutput tells the user when a stream could not use the preferred
// output. Each output is reported once until playback returns to it.
func (a *App) reportOutput(fallback bool, device string) {
	if !fallback {
		a.fallbackNotified = ""
		return
	}
	if a.fallbackNotified != device {
		a.fallbackNotified = device
		a.notify("无法使用所选输出设备，正在使用系统默认输出")
	}
}

func (a *App) stopPlayback() {
	if a.session != nil {
		a.session.Close()
		a.session = nil
	}
	a.paused, a.ready = false, false
}

func (a *App) togglePlayback() {
	if a.opening {
		return
	}
	if a.session != nil {
		if a.session.Pause(!a.paused) {
			a.paused = !a.paused
		} else {
			a.notify("播放控制失败")
		}
	} else if a.track != "" {
		a.playSong(a.track)
	} else {
		a.openSong()
	}
}

func deviceChoices(devices []sound.Device) choices {
	options := choices{{systemOutput, systemOutputLabel, nil}}
	used := map[string]bool{systemOutputLabel: true, offlineOutputLabel: true}
	original := make(map[string]bool, len(devices))
	for _, d := range devices {
		original[d.Name] = true
	}
	for _, d := range devices {
		label := d.Name
		if used[label] {
			for n := 2; ; n++ {
				label = fmt.Sprintf("%s (%d)", d.Name, n)
				if !used[label] && !original[label] {
					break
				}
			}
		}
		used[label] = true
		options = append(options, choice{"native/" + d.ID, label, nil})
	}
	return options
}

func (a *App) refreshDevices() {
	if a.loadingDevices {
		return
	}
	a.loadingDevices = true
	go func() {
		devices, err := sound.Devices()
		opts := deviceChoices(devices)
		a.post(func() {
			a.loadingDevices = false
			a.devices = opts
			a.deviceStatus = ""
			if err != nil {
				slog.Debug("list audio devices", "error", err)
				a.deviceStatus = "无法读取设备列表，可使用系统默认输出"
			} else if len(opts) == 1 {
				a.deviceStatus = "当前仅可选择系统默认输出"
			}
		})
	}()
}

// outputStatus explains why the saved output is not offered in the selector.
// It reads the device list, so it is empty until the first refresh completes.
func (a *App) outputStatus() string {
	if a.deviceStatus != "" {
		return a.deviceStatus
	}
	if len(a.devices) > 0 && a.cfg.OutputDevice != systemOutput && a.devices.find(a.cfg.OutputDevice).value != a.cfg.OutputDevice {
		return "所选设备未连接，播放时使用系统默认输出"
	}
	return ""
}
