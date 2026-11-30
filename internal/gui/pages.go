package gui

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

// pageHeader 页面顶栏：标题、副标题和右侧操作区。
func (a *App) pageHeader(c *ui.Context, title, subtitle string, actions func()) {
	t := c.Theme()
	ui.Column(c).
		FillWidth().
		Shrink(0).
		Padding(24, 28, 12, 28).
		Gap(4).
		Children(func() {
			ui.Row(c).
				FillWidth().
				AlignItems(ui.Center).
				Gap(12).
				Children(func() {
					ui.Text(c, title).FontSize(22).FontWeight(700)
					ui.Spacer(c)
					if actions != nil {
						actions()
					}
				})
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(12.5).TextColor(t.TextMuted)
			}
		})
}

// emptyState 居中的空状态提示，可选一个操作按钮。
func emptyState(c *ui.Context, icon func() *ui.SVG, title, desc string, action string, onAction func()) {
	t := c.Theme()
	ui.Box(c.Key("empty")).
		Grow(1).
		Center().
		Children(func() {
			ui.Column(c).
				AlignItems(ui.Center).
				Gap(6).
				Children(func() {
					components.Icon(c, icon).Size(44, 44).TextColor(t.TextMuted).Opacity(0.55)
					ui.Text(c, title).FontSize(15).FontWeight(600)
					if desc != "" {
						ui.Text(c, desc).FontSize(12.5).TextColor(t.TextMuted).LineHeight(1.5)
					}
					if action != "" {
						ui.Box(c).Height(8)
						components.Button(c, action, components.ButtonSecondary).OnClick(onAction)
					}
				})
		})
}

// pageFrame 页面的整体骨架：顶栏 + 内容区。
func (a *App) pageFrame(c *ui.Context, title, subtitle string, actions func(), body func()) {
	ui.Column(c).Fill().Children(func() {
		a.pageHeader(c, title, subtitle, actions)
		ui.Box(c.Key("body")).Grow(1).Shrink(1).FillWidth().Children(body)
	})
}

// pageHome 首页：欢迎与快捷入口。
func (a *App) pageHome(c *ui.Context) {
	t := c.Theme()
	a.pageFrame(c, "首页", "", nil, func() {
		ui.Scroll(c).Fill().Padding(8, 28, 24, 28).Children(func() {
			ui.Column(c).Gap(20).FillWidth().Children(func() {
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, "欢迎回来").FontSize(24).FontWeight(700)
					ui.Text(c, "你的本地音乐，从这里开始").
						FontSize(13).
						TextColor(t.TextMuted)
				})

				// 快捷入口卡片
				ui.Row(c).Gap(12).Children(func() {
					a.entryCard(c, lucide.AudioLines, "歌曲库", "浏览全部歌曲", routeSongs)
					a.entryCard(c, lucide.ListMusic, "歌单", "整理你的音乐", routePlaylists)
					a.entryCard(c, lucide.Heart, "我喜欢", "收藏常听的歌曲", routeFavorites)
				})

				// 最近添加占位
				ui.Column(c).
					FillWidth().
					Radius(12).
					Border(1, t.Border).
					Padding(24).
					Gap(8).
					AlignItems(ui.Center).
					Children(func() {
						components.Icon(c, lucide.Clock).Size(28, 28).TextColor(t.TextMuted).Opacity(0.55)
						ui.Text(c, "最近添加").FontSize(14).FontWeight(600)
						ui.Text(c, "扫描音乐目录后，新添加的歌曲会显示在这里").
							FontSize(12).
							TextColor(t.TextMuted)
					})
			})
		})
	})
}

// entryCard 首页的快捷入口卡片。
func (a *App) entryCard(c *ui.Context, icon func() *ui.SVG, title, desc, path string) {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(title)).
		Width(170).
		Padding(16).
		Gap(10).
		Radius(12).
		AlignItems(ui.Start).
		FocusRing(false).
		Label(title)

	bg := t.Surface
	if b.Hovered() {
		bg = t.SurfaceHover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))

	b.Children(func() {
		ui.Box(c).
			Size(36, 36).
			Shrink(0).
			Radius(9).
			Background(t.Accent.Alpha(0.12)).
			Center().
			Children(func() {
				components.Icon(c, icon).Size(18, 18).TextColor(t.Accent)
			})
		ui.Column(c).Gap(2).AlignItems(ui.Start).Children(func() {
			ui.Text(c, title).FontSize(13.5).FontWeight(600)
			ui.Text(c, desc).FontSize(12).TextColor(t.TextMuted).SingleLine()
		})
	})

	b.OnClick(func() {
		a.router.Push(path)
	})
}

// goSettings 是空状态里“去设置”的动作。
func (a *App) goSettings() func() {
	return func() { a.router.Push(routeSettings) }
}

// pageSongs 歌曲页：架子阶段为空状态，扫描接入后显示曲目列表。
func (a *App) pageSongs(c *ui.Context) {
	a.pageFrame(c, "歌曲", "共 0 首", nil, func() {
		emptyState(c, lucide.AudioLines, "曲库还是空的",
			"在设置中添加音乐目录并扫描后，歌曲会出现在这里",
			"去设置", a.goSettings())
	})
}

// pageArtists 歌手页。
func (a *App) pageArtists(c *ui.Context) {
	a.pageFrame(c, "歌手", "共 0 位", nil, func() {
		emptyState(c, lucide.Mic, "还没有歌手信息",
			"扫描音乐目录后，按歌手浏览你的曲库",
			"去设置", a.goSettings())
	})
}

// pageAlbums 专辑页。
func (a *App) pageAlbums(c *ui.Context) {
	a.pageFrame(c, "专辑", "共 0 张", nil, func() {
		emptyState(c, lucide.Disc, "还没有专辑信息",
			"扫描音乐目录后，按专辑浏览你的曲库",
			"去设置", a.goSettings())
	})
}

// pagePlaylists 歌单页。
func (a *App) pagePlaylists(c *ui.Context) {
	a.pageFrame(c, "歌单", "共 0 个", func() {
		newPlaylist := components.Button(c, "新建歌单", components.ButtonPrimary)
		if newPlaylist.Clicked() {
			a.notify("歌单功能开发中")
		}
	}, func() {
		emptyState(c, lucide.ListMusic, "还没有歌单",
			"把喜欢的歌曲整理成自己的歌单",
			"", nil)
	})
}

// pageFavorites 我喜欢页。
func (a *App) pageFavorites(c *ui.Context) {
	a.pageFrame(c, "我喜欢", "共 0 首", nil, func() {
		emptyState(c, lucide.Heart, "还没有喜欢的歌曲",
			"播放时点亮红心，喜欢的歌曲会收集在这里",
			"", nil)
	})
}
