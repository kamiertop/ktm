package gui

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/sound"
)

const systemOutput = "auto"

const (
	systemOutputLabel  = "跟随系统"
	offlineOutputLabel = "已保存的设备（未连接）"
)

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
	keepCover := a.track == path && a.trackCover != nil
	// Read the old stream before the output changes underneath it: switching
	// a card profile retires the old sink, and the server may then fail the
	// old stream, which would make a later Position() read meaningless.
	var pos time.Duration
	paused := false
	if switching && old != nil {
		pos, paused = a.position, a.paused
		if current, ok := old.Position(); ok {
			pos = current
		}
	}
	id := strings.TrimPrefix(device, "native/")
	go func() {
		p, err := sound.OpenAt(path, id, gain, pos)
		var tags sound.TrackTags
		var cover *ui.Bitmap
		if p != nil {
			tags = p.TakeTags()
			if !keepCover {
				cover = loadCover(path, tags.Cover, 640)
			}
			tags.Cover = nil
		}
		a.post(func() {
			a.opening = false
			defer func() {
				if a.sessionFinished {
					a.stopPlayback()
				}
			}()
			if a.quitting {
				if p != nil {
					p.CloseAsync()
				}
				return
			}
			if err != nil {
				if !switching {
					a.removeQueuedTrack(path)
				}
				a.notify(err.Error())
				return
			}
			// The preferred output was offline, so the stream follows the system default.
			fallback := id != systemOutput && p.Device() == ""
			// An explicit switch must land on the chosen output or fail loudly,
			// keeping the current stream; a fresh play may fall back.
			if switching && fallback {
				p.CloseAsync()
				a.notify("切换设备失败，请重试")
				return
			}
			p.Volume(a.volume)
			if !paused && !p.Pause(false) {
				p.CloseAsync()
				if !switching {
					a.removeQueuedTrack(path)
				}
				a.notify("无法开始播放")
				return
			}
			a.stopPlayback()
			if !switching {
				a.removeQueuedTrack(path)
			}
			a.session, a.paused, a.ready = p, paused, true
			a.position, _ = p.Position()
			a.duration = p.Duration()
			if a.track != path || tags.Title != "" {
				a.trackTitle = tags.Title
			}
			if a.track != path || tags.Artist != "" {
				a.trackArtist = tags.Artist
			}
			if a.track != path || cover != nil {
				a.trackCover = cover
			}
			a.track = path
			a.rememberPlayerTrack()
			if switching {
				a.cfg.OutputDevice = device
				a.saveCfg()
			}
			a.reportOutput(fallback, id)
			p.Watch(func(e sound.Event) {
				if e == sound.Started {
					return
				}
				a.post(func() {
					if a.session != p {
						return
					}
					switch e {
					case sound.Ended:
						a.finishPlayback()
					case sound.Failed:
						if a.opening {
							a.sessionFinished = true
							return
						}
						a.stopPlayback()
						a.notify("播放失败，请检查文件或输出设备")
					}
				})
			})
		})
	}()
}

func (a *App) loadPlayerCover(path string) {
	if path == "" {
		return
	}
	go func() {
		if cover := loadTrackCover(path); cover != nil {
			a.post(func() {
				if a.track == path && a.trackCover == nil {
					a.trackCover = cover
				}
			})
		}
	}()
}

func (a *App) rememberPlayerTrack() {
	if !a.cfg.RememberTrack || (a.cfg.LastTrack == a.track &&
		a.cfg.LastTrackTitle == a.trackTitle && a.cfg.LastTrackArtist == a.trackArtist) {
		return
	}
	a.cfg.LastTrack, a.cfg.LastTrackTitle, a.cfg.LastTrackArtist = a.track, a.trackTitle, a.trackArtist
	a.saveCfg()
}

func (a *App) refreshPlaybackQueue() {
	a.shuffledSongs = nil
	if a.cfg.PlayMode != "shuffle" {
		return
	}
	a.shuffledSongs = slices.Clone(a.songs)
	rand.Shuffle(len(a.shuffledSongs), func(i, j int) {
		a.shuffledSongs[i], a.shuffledSongs[j] = a.shuffledSongs[j], a.shuffledSongs[i]
	})
	// Switching modes keeps the current song as the start of the new order.
	if index := slices.Index(a.shuffledSongs, a.track); index > 0 {
		a.shuffledSongs[0], a.shuffledSongs[index] = a.shuffledSongs[index], a.shuffledSongs[0]
	}
}

func (a *App) playbackOrder() []string {
	if a.cfg.PlayMode == "shuffle" {
		return a.shuffledSongs
	}
	return a.songs
}

func (a *App) adjacentTrack(direction int) string {
	if direction > 0 && len(a.upNext) > 0 {
		return a.upNext[0]
	}
	queue := a.playbackOrder()
	if len(queue) == 0 {
		return ""
	}
	index := slices.Index(queue, a.track)
	if index < 0 {
		if direction < 0 {
			return queue[len(queue)-1]
		}
		return queue[0]
	}
	next := index + direction
	if a.cfg.PlayMode == "repeat_all" || (a.cfg.PlayMode == "shuffle" && len(queue) > 1) {
		next = (next + len(queue)) % len(queue)
	}
	if next < 0 || next >= len(queue) {
		return ""
	}
	return queue[next]
}

func (a *App) finishPlayback() {
	advance := !a.opening && !a.paused && !a.quitting
	repeat := a.cfg.PlayMode == "repeat_one" && len(a.upNext) == 0
	if advance && repeat && !a.transportBusy {
		a.runTransport(func(p *sound.Player) bool { return p.Seek(0) }, func(ok bool) {
			if ok {
				a.position = 0
				return
			}
			a.sessionFinished = true
			if !a.opening {
				a.playSong(a.track)
			}
		})
		return
	}
	a.sessionFinished = true
	if a.opening {
		return
	}
	if advance {
		next := a.adjacentTrack(1)
		if repeat {
			next = a.track
		}
		if next != "" {
			a.playSong(next)
			return
		}
	}
	if a.duration > 0 {
		a.position = a.duration
	}
	a.stopPlayback()
}

func (a *App) queueNextTrack(path string) {
	a.removeQueuedTrack(path)
	a.upNext = slices.Insert(a.upNext, 0, path)
	a.notify("已设为下一首播放")
}

func (a *App) removeQueuedTrack(path string) {
	if index := slices.Index(a.upNext, path); index >= 0 {
		a.upNext = slices.Delete(a.upNext, index, index+1)
	}
}

func (a *App) setPlayMode(mode string) {
	if mode == a.cfg.PlayMode {
		return
	}
	if mode == "repeat_one" {
		a.modeBeforeRepeat = a.cfg.PlayMode
	}
	a.cfg.PlayMode = mode
	a.refreshPlaybackQueue()
	a.saveCfg()
}

func (a *App) toggleRepeatOne() {
	if a.cfg.PlayMode != "repeat_one" {
		a.setPlayMode("repeat_one")
		return
	}
	mode := a.modeBeforeRepeat
	if mode == "" {
		mode = "sequence"
	}
	a.setPlayMode(mode)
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
		a.session.CloseAsync()
		a.session = nil
	}
	a.paused, a.ready = false, false
	a.sessionFinished, a.transportBusy = false, false
	a.nextProgress = time.Time{}
}

func (a *App) runTransport(action func(*sound.Player) bool, completed func(bool)) {
	session := a.session
	a.transportBusy = true
	go func() {
		ok := action(session)
		a.post(func() {
			if a.session != session {
				return
			}
			a.transportBusy = false
			completed(ok)
		})
	}()
}

func (a *App) togglePlayback() {
	if a.opening || a.transportBusy {
		return
	}
	if a.session != nil {
		paused := !a.paused
		a.paused = paused
		a.runTransport(func(p *sound.Player) bool { return p.Pause(paused) }, func(ok bool) {
			if !ok {
				a.paused = !paused
				a.notify("播放控制失败")
			} else if paused {
				if position, ok := a.session.Position(); ok {
					a.position = position
				}
			}
			a.nextProgress = time.Time{}
		})
	} else if a.track != "" {
		a.playSong(a.track)
	} else if next := a.adjacentTrack(1); next != "" {
		a.playSong(next)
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
