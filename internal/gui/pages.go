package gui

import (
	"fmt"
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

// pageHome 显示曲库引导或快捷入口。
func (a *App) pageHome(c *ui.Context) {
	if len(a.songs) == 0 {
		a.emptyLibrary(c, true)
		return
	}
	ui.Scroll(c).Fill().Padding(24, 28).Children(func() {
		ui.Column(c).Gap(24).FillWidth().Children(func() {
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				a.entryCard(c, lucide.AudioLines, "歌曲库", fmt.Sprintf("查看 %d 首歌曲", len(a.songs)), routeSongs)
				a.entryCard(c, lucide.ListMusic, "歌单", "浏览与整理", routePlaylists)
				a.entryCard(c, lucide.Heart, "我喜欢", "已收藏的歌曲", routeFavorites)
			})
			if len(a.homeTracks) > 0 {
				a.homeCoverCollage(c)
			}
		})
	})
}

func (a *App) emptyLibrary(c *ui.Context, allowRescan bool) {
	if a.scanDone != nil {
		emptyState(c, lucide.AudioLines, "正在扫描音乐目录", "", "", nil)
		return
	}

	hasDirs := len(a.cfg.MusicDirs) > 0
	title := "添加本地音乐"
	description := "选择存放歌曲的目录，KTM 会自动扫描。"
	if hasDirs {
		title = "曲库还是空的"
		description = a.scanStatus
		if description == "" {
			description = "扫描已添加的目录，或选择新的音乐目录。"
			if !allowRescan {
				description = "选择新的音乐目录，或在音乐库设置中重新扫描。"
			}
		}
	}
	t := c.Theme()
	ui.Box(c.Key("empty-library")).Fill().Padding(24).Center().Children(func() {
		ui.Column(c).FillWidth().MaxWidth(440).Gap(14).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(64, 64).Radius(18).Background(t.Accent.Alpha(0.12)).Center().Children(func() {
				components.Icon(c, lucide.FolderOpen).Size(28, 28).TextColor(t.Accent)
			})
			ui.Text(c, title).FontSize(32).FontWeight(750).TextAlign(ui.Center)
			ui.Text(c, description).FillWidth().TextAlign(ui.Center).
				FontSize(17).FontWeight(500).LineHeight(1.45).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Padding(6, 0, 0, 0).Children(func() {
				a.addMusicDirButton(c, "选择音乐目录", components.ButtonPrimary).
					FontSize(16).FontWeight(650).MinHeight(42)
				if hasDirs && allowRescan {
					a.scanLibraryButton(c)
				}
			})
		})
	})
}

// entryCard 首页的快捷入口卡片。
func (a *App) entryCard(c *ui.Context, icon func() *ui.SVG, title, desc, path string) {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(title)).
		Width(0).
		Grow(1).
		MinWidth(0).
		Height(76).
		PaddingX(12).
		Gap(10).
		Radius(12).
		AlignItems(ui.Center).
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
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).AlignItems(ui.Start).Children(func() {
			ui.Text(c, title).FontSize(15).FontWeight(650).SingleLine()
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
