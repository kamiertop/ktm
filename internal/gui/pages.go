package gui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
)

// pageHeader 页面顶栏：标题、副标题和右侧操作区。
func (a *App) pageHeader(title, subtitle string, actions func()) {
	ui.Column().
		Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(24, 28, 12, 28), s.Gap(4)).
		Children(func() {
			ui.Row().
				Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).
				Children(func() {
					ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(22), s.FontWeight(700))
					if actions != nil {
						actions()
					}
				})
			if subtitle != "" {
				ui.Text(subtitle).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			}
		})
}

// emptyState 居中的空状态提示，可选一个操作按钮。
func emptyState(icon func() *ui.SVG, title, desc string, action string, onAction func()) {
	ui.Box().Key("empty").
		Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() {
			ui.Column().
				Style(s.Align(s.Center), s.Gap(6)).
				Children(func() {
					ui.Icon(icon).Style(s.Width(44), s.Height(44)).Style(s.TextColor(s.Palette.TextMuted)).Style(s.Opacity(0.55))
					ui.Text(title).Style(s.FontSize(15), s.FontWeight(600))
					if desc != "" {
						ui.Text(desc).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
					}
					if action != "" {
						ui.Box().Style(s.Height(8))
						ui.Button(action).OnClick(onAction)
					}
				})
		})
}

// pageFrame 页面的整体骨架：顶栏 + 内容区。
func (a *App) pageFrame(title, subtitle string, actions func(), body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		a.pageHeader(title, subtitle, actions)
		ui.Box().Key("body").Style(s.Grow(1), s.Shrink(1), s.Width(s.Fill)).Children(body)
	})
}

// pageHome 显示曲库引导或快捷入口。
func (a *App) pageHome() {
	if len(a.songs) == 0 {
		a.emptyLibrary(true)
		return
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24, 28)).Children(func() {
		ui.Column().Style(s.Gap(24), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				a.entryCard(lucide.AudioLines, "歌曲库", fmt.Sprintf("查看 %d 首歌曲", len(a.songs)), routeSongs)
				a.entryCard(lucide.ListMusic, "歌单", "浏览与整理", routePlaylists)
				a.entryCard(lucide.Heart, "我喜欢", "已收藏的歌曲", routeFavorites)
			})
			if len(a.homeTracks) > 0 {
				a.homeCoverCollage()
			}
		})
	})
}

func (a *App) emptyLibrary(allowRescan bool) {
	if a.scanDone != nil {
		emptyState(lucide.AudioLines, "正在扫描音乐目录", "", "", nil)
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

	ui.Box().Key("empty-library").Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(440), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(64), s.Height(64), s.Radius(18), s.Background(s.Palette.Accent.Alpha(0.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(lucide.FolderOpen).Style(s.Width(28), s.Height(28)).Style(s.TextColor(s.Palette.Accent))
			})
			ui.Text(title).Style(s.FontSize(32), s.FontWeight(750), s.TextAlign(s.Center))
			ui.Text(description).Style(s.Width(s.Fill), s.TextAlign(s.Center), s.FontSize(17), s.FontWeight(500), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Gap(8), s.Padding(6, 0, 0, 0)).Children(func() {
				a.addMusicDirButton("选择音乐目录", ui.PrimaryButton[string]).
					Style(s.FontSize(16), s.FontWeight(650), s.MinHeight(42))
				if hasDirs && allowRescan {
					a.scanLibraryButton()
				}
			})
		})
	})
}

// entryCard 首页的快捷入口卡片。
func (a *App) entryCard(icon func() *ui.SVG, title, desc, path string) {
	b := ui.ButtonBase().Key(title).
		Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Height(76), s.Padding(0, 12, 0, 12), s.Gap(10), s.Radius(12), s.Align(s.Center)).
		FocusRing(false).
		Label(title)

	bg := s.Palette.Surface

	b.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))

	b.Style(s.Background(bg))

	b.Children(func() {
		ui.Box().
			Style(s.Width(36), s.Height(36), s.NoShrink(true), s.Radius(9), s.Background(s.Palette.Accent.Alpha(0.12)), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				ui.Icon(icon).Style(s.Width(18), s.Height(18)).Style(s.TextColor(s.Palette.Accent))
			})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3), s.Align(s.Start)).Children(func() {
			ui.Text(title).Style(s.FontSize(15), s.FontWeight(650), s.SingleLine(true))
			ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})

	b.OnClick(func() {
		defer a.refresh()
		a.router.Push(path)
	})
}

// goSettings 是空状态里“去设置”的动作。
func (a *App) goSettings() func() {
	return func() { a.router.Push(routeSettings) }
}
