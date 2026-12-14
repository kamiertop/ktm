package gui

import (
	"fmt"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/sound"
)

const (
	playerBarHeight        = 104
	playerProgressInterval = 250 * time.Millisecond
)

func (a *App) playerBar() {
	c := ui.Current()

	ui.Row().Key("playerbar").
		Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(playerBarHeight), mygostyle.NoShrink(true), mygostyle.Padding(9, 16), mygostyle.Gap(12), mygostyle.Align(mygostyle.Center), mygostyle.Background(func() mygostyle.Color { t := c.Theme(); return t.Background.Mix(t.Accent, .025) }), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.BorderWidth(1, 0, 0, 0)).
		Children(func() {
			a.playerTrackInfo()
			ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(1), mygostyle.Align(mygostyle.Center)).Children(func() {
				a.playerControls()

				update := playerProgress(a.position, a.duration,
					a.session != nil && a.ready, a.seekTo)
				a.pollPlayerProgress(update)
			})
			a.playerVolume()
		})
}

func (a *App) playerTrackInfo() {
	ui.Row().Style(mygostyle.Width(mygostyle.Percent(27)), mygostyle.MinWidth(115), mygostyle.MaxWidth(255), mygostyle.MinHeight(56), mygostyle.Gap(11), mygostyle.Align(mygostyle.Center)).
		Children(func() {
			cover := a.trackCover
			if cover == nil && a.track != "" {
				if covers := fallbackCovers(); len(covers) > 0 {
					cover = covers[0]
				}
			}

			if cover != nil {
				ui.Image(cover).Fit(ui.Cover).Style(mygostyle.Width(56), mygostyle.Height(56), mygostyle.NoShrink(true), mygostyle.Radius(11), mygostyle.Overflow(mygostyle.Clip)).Label("歌曲封面")
			} else {
				ui.Box().Style(mygostyle.Width(56), mygostyle.Height(56), mygostyle.NoShrink(true), mygostyle.Radius(11), mygostyle.Background(mygostyle.Palette.Surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
					ui.Icon(lucide.Music).Style(mygostyle.Width(22), mygostyle.Height(22)).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
				})
			}
			title, subtitle := a.trackTitle, a.trackArtist
			if a.track == "" {
				title, subtitle = "未在播放", "从曲库选择歌曲"
			} else {
				if title == "" {
					title = "未知曲名"
				}
				if subtitle == "" {
					subtitle = "未知歌手"
				}
			}
			ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(4)).Children(func() {
				ui.Text(title).Style(mygostyle.SingleLine(true), mygostyle.FontSize(15), mygostyle.FontWeight(700)).Tooltip(title)
				ui.Text(subtitle).Style(mygostyle.SingleLine(true), mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.TextMuted)).Tooltip(subtitle)
			})
		})
}

func (a *App) playerControls() {
	ui.Row().Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
		prev, next := a.adjacentTrack(-1), a.adjacentTrack(1)
		a.playerButton("previous", lucide.SkipBack, "上一首", playerQuiet, prev == "", func() { a.playSong(prev) })
		icon, label := lucide.Play, "播放"
		if a.ready && !a.paused {
			icon, label = lucide.Pause, "暂停"
		}
		a.playerButton("play", icon, label, playerPrimary, a.track == "" && len(a.songs) == 0, a.togglePlayback)
		a.playerButton("next", lucide.SkipForward, "下一首", playerQuiet, next == "", func() { a.playFollowing(false) })
		ui.Row().Style(mygostyle.Gap(1), mygostyle.Padding(2), mygostyle.Radius(20), mygostyle.Background(mygostyle.Palette.Surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.Align(mygostyle.Center)).Children(func() {
			empty := len(a.songs) == 0
			a.playModeButton("shuffle", lucide.Shuffle, "随机播放", empty, func() { a.setPlayMode("shuffle") })
			a.playModeButton("repeat_all", lucide.Repeat, "列表循环", empty, func() { a.setPlayMode("repeat_all") })
			repeatLabel := "开启单曲循环"
			if a.cfg.PlayMode == "repeat_one" {
				repeatLabel = "关闭单曲循环"
			}
			a.playModeButton("repeat_one", lucide.Repeat1, repeatLabel, false, a.toggleRepeatOne)
		})
	})
}

type playerButtonStyle int

const (
	playerQuiet playerButtonStyle = iota
	playerPrimary
	playerSelected
)

func (a *App) playModeButton(mode string, icon func() *ui.SVG, label string, disabled bool, action func()) {
	selected := !disabled && a.cfg.PlayMode == mode
	style := playerQuiet
	if selected {
		style = playerSelected
	}
	a.playerButton(mode, icon, label, style, disabled, action).Role(ui.RoleToggleButton).Checked(selected)
}

func (a *App) playerButton(key string, icon func() *ui.SVG, label string, style playerButtonStyle, disabled bool, action func()) ui.Element {
	dim, size := float32(34), float32(17)
	if style == playerPrimary {
		dim, size = 44, 22
	}
	b := ui.ButtonBase().Key(key).Style(mygostyle.Width(dim), mygostyle.Height(dim), mygostyle.NoShrink(true), mygostyle.Radius(dim/2), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Disabled(disabled).Label(label).Tooltip(label)
	color := mygostyle.Palette.Text

	switch style {
	case playerPrimary:
		b.Style(mygostyle.Background(mygostyle.Palette.Accent), mygostyle.Hover(mygostyle.Background(mygostyle.Palette.AccentHover)), mygostyle.Pressed(mygostyle.Background(mygostyle.Palette.AccentPressed)))
		color = mygostyle.Palette.AccentText
	case playerSelected:
		b.Style(mygostyle.Background(mygostyle.Palette.Accent.Alpha(.16)), mygostyle.Pressed(mygostyle.Background(mygostyle.Palette.Accent.Alpha(.26))))
		color = mygostyle.Palette.Accent
	default:
		b.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)), mygostyle.Pressed(mygostyle.Background(mygostyle.Palette.SurfacePressed)))
	}
	if disabled {
		b.Style(mygostyle.Opacity(.46))
	}
	b.Children(func() {
		ui.Icon(icon).Style(mygostyle.Width(size), mygostyle.Height(size)).Style(mygostyle.TextColor(color))
	})
	return b.OnClick(func() {
		defer a.refresh()
		if !a.opening {
			action()
		}
	})
}

func playerProgress(position, duration time.Duration, enabled bool, seek func(time.Duration)) func(time.Duration) {
	value := ui.NewSignal(position.Seconds())
	dragging := false
	row := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(480), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center))
	row.Children(func() {
		ui.Text(func() string { return playerTime(time.Duration(value.Get() * float64(time.Second))) }).Style(mygostyle.Width(42), mygostyle.NoShrink(true), mygostyle.TextAlign(mygostyle.End), mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		enabled = enabled && duration > 0
		limit := duration.Seconds()
		if limit <= 0 {
			limit = 1
		}

		slider := ui.Slider(value, 0, limit).Key("seek-slider").
			Style(mygostyle.Width(0), mygostyle.Grow(1), mygostyle.MinWidth(20)).Disabled(!enabled).Label("播放进度")

		commit := func() {
			if enabled {
				seek(time.Duration(value.Get() * float64(time.Second)))
			}
		}
		slider.OnPointer(func(e ui.PointerEvent) {
			switch e.Kind {
			case ui.PointerPress:
				dragging = true
			case ui.PointerRelease:
				if dragging {
					dragging = false
					commit()
				}
			case ui.PointerCancel:
				dragging = false
			}
		}).OnChange(func() {
			if !dragging {
				commit()
			}
		})
		ui.Text(playerTime(duration)).Style(mygostyle.Width(42), mygostyle.NoShrink(true), mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Palette.TextMuted))
	})
	return func(at time.Duration) {
		if !dragging {
			value.Set(at.Seconds())
		}
	}
}

func playerTime(duration time.Duration) string {
	s := max(0, int(duration/time.Second))
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func (a *App) pollPlayerProgress(update func(time.Duration)) {
	c := ui.Current()
	playing := func() bool {
		return a.session != nil && a.ready && !a.paused && !a.opening && !a.transportBusy
	}
	if !playing() {
		return
	}
	ui.Watch(c.WindowHidden().Get, func(hidden, _ bool) {
		if hidden {
			return
		}
		var cancel func()
		var poll func()
		poll = func() {
			if !playing() {
				return
			}
			now := c.Now()
			if !now.Before(a.nextProgress) {
				if a.duration == 0 {
					a.duration = a.session.Duration()
					if a.duration > 0 {
						a.refresh()
						return
					}
				}
				if position, ok := a.session.Position(); ok {
					a.position = position
					update(position)
				}
				a.nextProgress = now.Add(playerProgressInterval)
			}
			cancel = c.After(a.nextProgress.Sub(now), poll)
		}
		poll()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

func (a *App) seekTo(position time.Duration) {
	if a.session == nil || !a.ready || a.opening || a.transportBusy || a.duration <= 0 {
		return
	}
	position = max(0, min(position, a.duration))
	previous := a.position
	a.position = position
	a.runTransport(func(p *sound.Player) bool { return p.Seek(position) }, func(ok bool) {
		if !ok {
			a.position = previous
			a.notify("无法跳转到该播放位置")
		}
		a.nextProgress = time.Now().Add(playerProgressInterval)
	})
}

func (a *App) playerVolume() {
	ui.Row().Style(mygostyle.Width(mygostyle.Percent(18)), mygostyle.MinWidth(90), mygostyle.MaxWidth(145), mygostyle.NoShrink(true), mygostyle.Justify(mygostyle.End), mygostyle.Gap(7), mygostyle.Align(mygostyle.Center)).Children(func() {
		ui.Icon(lucide.Volume2).Style(mygostyle.Width(16), mygostyle.Height(16)).Style(mygostyle.Shrink(0)).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		vol := a.volumeSignal()

		s := ui.Slider(vol, 0, 1).Key("bar-volume").Style(mygostyle.Width(0), mygostyle.Grow(1), mygostyle.MinWidth(25)).Label("音量")

		s.OnChange(func() { a.setVolume(float32(vol.Get())) })
		a.playQueueButton()
	})
}

func (a *App) volumeSignal() *ui.Signal[float64] {
	if a.volumeValue == nil {
		a.volumeValue = ui.NewSignal(float64(a.volume))
	}
	return a.volumeValue
}
func (a *App) setVolume(volume float32) {
	a.volume = volume
	if a.session != nil {
		a.session.Volume(volume)
	}
	if a.cfg.RememberVolume {
		a.cfg.Volume = volume
		a.saveCfg()
	}
}
