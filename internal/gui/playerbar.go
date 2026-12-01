package gui

import (
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

// playerBarHeight 底部播放栏的高度。
const playerBarHeight = 76

// playerBar 底部播放栏：当前曲目、播放控制、音量。

func (a *App) playerBar(c *ui.Context) {
	t := c.Theme()

	ui.Box(c.Key("playerbar")).
		Height(playerBarHeight).
		Shrink(0).
		Background(t.Background).
		BorderWidth(1, 0, 0, 0).
		BorderColor(t.Border).
		Children(func() {
			ui.Row(c).
				Fill().
				Padding(0, 20).
				AlignItems(ui.Center).
				Children(func() {
					a.playerTrackInfo(c)
					a.playerControls(c)
					a.playerVolume(c)
				})
		})
}

// playerTrackInfo 左侧：当前播放曲目占位。
func (a *App) playerTrackInfo(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).
		Width(280).
		Shrink(1).
		MinWidth(120).
		Gap(10).
		AlignItems(ui.Center).
		Children(func() {
			ui.Box(c).
				Size(44, 44).
				Radius(9).
				Background(t.Surface).
				Border(1, t.Border).
				Center().
				Children(func() {
					components.Icon(c, lucide.Music).Size(18, 18).TextColor(t.TextMuted)
				})
			ui.Column(c).
				Grow(1).
				Shrink(1).
				MinWidth(0).
				Gap(2).
				Children(func() {
					title := "未在播放"
					if a.track != "" {
						title = filepath.Base(a.track)
					}
					ui.Text(c, title).FontSize(12.5).FontWeight(600).SingleLine()
					status := "打开本地音乐"
					if a.session != nil {
						status = "正在打开"
						if a.ready {
							status = "正在播放"
						}
						if a.paused {
							status = "已暂停"
						}
					} else if a.track != "" {
						status = "点击播放"
					}
					ui.Text(c, status).FontSize(11.5).TextColor(t.TextMuted).SingleLine()
				})
		})
}

// playerControls 中部：播放控制按钮。
func (a *App) playerControls(c *ui.Context) {
	ui.Box(c).
		Grow(1).
		Center().
		Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				a.playerButton(c, "open-file", lucide.FolderOpen, 16, "打开音乐文件", false, a.openSong)
				icon, label := lucide.Play, "播放"
				if a.ready && !a.paused {
					icon, label = lucide.Pause, "暂停"
				}
				a.playerButton(c, "play", icon, 20, label, true, a.togglePlayback)
			})
		})
}

// playerVolume 右侧：音量控制。
func (a *App) playerVolume(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).
		Width(280).
		Shrink(0).
		Justify(ui.End).
		Gap(8).
		AlignItems(ui.Center).
		Children(func() {
			components.Icon(c, lucide.Volume2).Size(15, 15).TextColor(t.TextMuted)
			vol := float64(a.volume)
			s := ui.Slider(c.Key("bar-volume"), &vol, 0, 1).Width(120)
			if s.Changed() {
				a.setVolume(float32(vol))
			}
		})
}

// playerButton 播放控制图标按钮；primary 为播放键（强调色填充）。
func (a *App) playerButton(c *ui.Context, key string, icon func() *ui.SVG, size float32, label string, primary bool, action func()) {
	t := c.Theme()

	dim := size + 20
	if primary {
		dim = size + 28
	}

	b := ui.ButtonBase(c.Key(key)).
		Size(dim, dim).
		Radius(dim / 2).
		Center().
		Disabled(a.opening).
		FocusRing(false).
		Label(label)

	color := t.Text
	if primary {
		b.Background(t.Accent)
		color = t.AccentText
	} else if b.Hovered() {
		b.Background(b.AnimateColor("bg", t.SurfaceHover, ui.Animation{Duration: 120 * time.Millisecond}))
	}

	b.Children(func() {
		components.Icon(c, icon).Size(size, size).TextColor(color)
	})

	b.OnClick(action)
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
