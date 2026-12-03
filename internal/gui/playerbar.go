package gui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/sound"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

const (
	playerBarHeight        = 104
	playerProgressInterval = 250 * time.Millisecond
)

func (a *App) playerBar(c *ui.Context) {
	a.pollPlayerProgress(c)
	t := c.Theme()
	ui.Row(c.Key("playerbar")).
		FillWidth().Height(playerBarHeight).Shrink(0).Padding(9, 16).
		Gap(12).AlignItems(ui.Center).
		Background(t.Background.Mix(t.Accent, .025)).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
		Children(func() {
			a.playerTrackInfo(c)
			ui.Column(c).Grow(1).MinWidth(0).Gap(1).AlignItems(ui.Center).Children(func() {
				a.playerControls(c)
				playerProgress(c.Key(a.session), a.position, a.duration,
					a.session != nil && a.ready, a.seekTo)
			})
			a.playerVolume(c)
		})
}

func (a *App) playerTrackInfo(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).WidthPercent(27).MinWidth(115).MaxWidth(255).MinHeight(56).
		Gap(11).AlignItems(ui.Center).
		Children(func() {
			cover := a.trackCover
			if cover == nil && a.track != "" {
				if covers := fallbackCovers(); len(covers) > 0 {
					cover = covers[0]
				}
			}
			if cover != nil {
				ui.Image(c, cover).Size(56, 56).Shrink(0).Fit(ui.Cover).Radius(11).Clip().Label("歌曲封面")
			} else {
				ui.Box(c).Size(56, 56).Shrink(0).Radius(11).Background(t.Surface).Border(1, t.Border).
					Center().Children(func() {
					components.Icon(c, lucide.Music).Size(22, 22).TextColor(t.TextMuted)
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
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, title).SingleLine().FontSize(15).FontWeight(700).Tooltip(title)
				ui.Text(c, subtitle).SingleLine().FontSize(12).TextColor(t.TextMuted).Tooltip(subtitle)
			})
		})
}

func (a *App) playerControls(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		prev, next := a.adjacentTrack(-1), a.adjacentTrack(1)
		a.playerButton(c, "previous", lucide.SkipBack, "上一首", playerQuiet, prev == "", func() { a.playSong(prev) })
		icon, label := lucide.Play, "播放"
		if a.ready && !a.paused {
			icon, label = lucide.Pause, "暂停"
		}
		a.playerButton(c, "play", icon, label, playerPrimary, a.track == "" && len(a.songs) == 0, a.togglePlayback)
		a.playerButton(c, "next", lucide.SkipForward, "下一首", playerQuiet, next == "", func() { a.playFollowing(false) })
		ui.Row(c).Gap(1).Padding(2).Radius(20).Background(t.Surface).Border(1, t.Border).
			AlignItems(ui.Center).Children(func() {
			empty := len(a.songs) == 0
			a.playModeButton(c, "shuffle", lucide.Shuffle, "随机播放", empty, func() { a.setPlayMode("shuffle") })
			a.playModeButton(c, "repeat_all", lucide.Repeat, "列表循环", empty, func() { a.setPlayMode("repeat_all") })
			repeatLabel := "开启单曲循环"
			if a.cfg.PlayMode == "repeat_one" {
				repeatLabel = "关闭单曲循环"
			}
			a.playModeButton(c, "repeat_one", lucide.Repeat1, repeatLabel, false, a.toggleRepeatOne)
		})
	})
}

type playerButtonStyle int

const (
	playerQuiet playerButtonStyle = iota
	playerPrimary
	playerSelected
)

func (a *App) playModeButton(c *ui.Context, mode string, icon func() *ui.SVG, label string, disabled bool, action func()) {
	selected := !disabled && a.cfg.PlayMode == mode
	style := playerQuiet
	if selected {
		style = playerSelected
	}
	a.playerButton(c, mode, icon, label, style, disabled, action).Role(ui.RoleToggleButton).Checked(selected)
}

func (a *App) playerButton(c *ui.Context, key string, icon func() *ui.SVG, label string, style playerButtonStyle, disabled bool, action func()) ui.Element {
	t := c.Theme()
	dim, size := float32(34), float32(17)
	if style == playerPrimary {
		dim, size = 44, 22
	}
	b := ui.ButtonBase(c.Key(key)).Size(dim, dim).Shrink(0).Radius(dim / 2).
		Center().Disabled(disabled).Label(label).Tooltip(label)
	color := t.Text
	switch {
	case style == playerPrimary:
		bg := t.Accent
		switch {
		case b.Pressed():
			bg = t.AccentPressed
		case !disabled && b.Hovered():
			bg = t.AccentHover
		}
		b.Background(bg)
		color = t.AccentText
	case style == playerSelected:
		bg := t.Accent.Alpha(.16)
		if b.Pressed() {
			bg = t.Accent.Alpha(.26)
		}
		b.Background(bg)
		color = t.Accent
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case !disabled && b.Hovered():
		b.Background(t.SurfaceHover)
	}
	if disabled {
		b.Opacity(.46)
	}
	b.Children(func() {
		components.Icon(c, icon).Size(size, size).TextColor(color)
	})
	return b.OnClick(func() {
		if !a.opening {
			action()
		}
	})
}

type seekDrag struct {
	value    float64
	dragging bool
}

func playerProgress(c *ui.Context, position, duration time.Duration, enabled bool, seek func(time.Duration)) {
	t := c.Theme()
	row := ui.Row(c).FillWidth().MaxWidth(480).Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		state := ui.Local(row, "seek", func() seekDrag { return seekDrag{} })
		if !state.dragging {
			state.value = position.Seconds()
		}
		elapsed := position
		if state.dragging {
			elapsed = time.Duration(state.value * float64(time.Second))
		}
		ui.Text(c, playerTime(elapsed)).Width(42).Shrink(0).TextAlign(ui.End).FontSize(11).TextColor(t.TextMuted)
		enabled = enabled && duration > 0
		limit := duration.Seconds()
		if limit <= 0 {
			limit = 1
		}
		slider := ui.Slider(c.Key("seek-slider"), &state.value, 0, limit).
			Width(0).Grow(1).MinWidth(20).Disabled(!enabled).Label("播放进度")
		_, _, dragging := slider.Dragged()
		if enabled && !dragging && (state.dragging || slider.Changed()) {
			seek(time.Duration(state.value * float64(time.Second)))
		}
		state.dragging = enabled && dragging
		ui.Text(c, playerTime(duration)).Width(42).Shrink(0).FontSize(11).TextColor(t.TextMuted)
	})
}

func playerTime(duration time.Duration) string {
	s := max(0, int(duration/time.Second))
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func (a *App) pollPlayerProgress(c *ui.Context) {
	if a.session == nil || !a.ready || a.paused || a.opening || a.transportBusy || c.WindowHidden() {
		return
	}
	now := c.Now()
	if !now.Before(a.nextProgress) {
		if a.duration == 0 {
			a.duration = a.session.Duration()
		}
		if position, ok := a.session.Position(); ok {
			a.position = position
		}
		a.nextProgress = now.Add(playerProgressInterval)
	}
	c.After(a.nextProgress.Sub(now))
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

func (a *App) playerVolume(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).WidthPercent(18).MinWidth(90).MaxWidth(145).Shrink(0).
		Justify(ui.End).Gap(7).AlignItems(ui.Center).Children(func() {
		components.Icon(c, lucide.Volume2).Size(16, 16).Shrink(0).TextColor(t.TextMuted)
		vol := float64(a.volume)
		s := ui.Slider(c.Key("bar-volume"), &vol, 0, 1).Width(0).Grow(1).MinWidth(25).Label("音量")
		if s.Changed() {
			a.setVolume(float32(vol))
		}
		a.playQueueButton(c)
	})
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
