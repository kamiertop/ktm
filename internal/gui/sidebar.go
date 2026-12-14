package gui

import (
	"strconv"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets"
	"github.com/kamiertop/ktm/assets/lucide"
)

// 路由路径
const (
	routeHome      = "/home"
	routeSongs     = "/songs"
	routeArtists   = "/artists"
	routeAlbums    = "/albums"
	routePlaylists = "/playlists"
	routeFavorites = "/favorites"
	routeSettings  = "/settings"
)

const sidebarWidth = 220

var sidebarAppIcon = sync.OnceValue(func() *ui.Bitmap {
	return decodeCover(assets.AppIconPNG, 64)
})

// navItem 导航项定义。
type navItem struct {
	path  string
	label string
	icon  func() *ui.SVG
}

// navItems 侧边栏的导航列表。
var navItems = []navItem{
	{routeHome, "首页", lucide.House},
	{routeSongs, "歌曲", lucide.AudioLines},
	{routeArtists, "歌手", lucide.UsersRound},
	{routeAlbums, "专辑", lucide.Disc},
	{routeFavorites, "喜欢", lucide.Heart},
}

// sidebar 构建左侧菜单：顶部应用标识、中部导航、底部固定的设置入口。
func (a *App) sidebar() {
	c := ui.Current()

	ui.Column().
		Style(s.Width(sidebarWidth), s.Height(s.Fill), s.NoShrink(true), s.Background(func() s.Color { t := c.Theme(); return t.Background.Mix(t.Text, 0.03) }), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 1, 0, 0)).
		Children(func() {
			a.sidebarHeader()
			a.sidebarNav()
			a.sidebarFooter()
		})
}

// sidebarHeader 顶部的应用标识，高度与右侧标题栏对齐，空白区域可拖动窗口。
func (a *App) sidebarHeader() {
	ui.Row().
		Style(s.Height(44), s.NoShrink(true), s.Padding(0, 8, 0, 16), s.Align(s.Center), s.Gap(8)).
		DragWindow().
		Children(func() {
			ui.Image(sidebarAppIcon()).Fit(ui.Contain).Style(s.Width(30), s.Height(30), s.NoShrink(true))
			ui.Text(appName).Style(s.FontSize(14), s.FontWeight(700))
		})
}

// sidebarNav 中部导航菜单，选中项跟随路由。
func (a *App) sidebarNav() {
	ui.ScrollView().
		Style(s.Grow(1), s.Shrink(1), s.MinHeight(0), s.Padding(6, 8, 6, 8)).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for _, item := range navItems {
					a.navButton(item.path, item.label, item.icon, ui.Untrack(a.router.Path) == item.path, func() {
						a.router.Push(item.path)
					})
				}
				a.sidebarPlaylists()
			})
		})
}

func (a *App) sidebarPlaylists() {
	onPlaylists := ui.Untrack(a.router.Path) == routePlaylists

	ui.Row().Key("playlist-nav").Style(s.Width(s.Fill), s.Gap(2), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			a.navButton(routePlaylists, "歌单", lucide.ListMusic, onPlaylists && ui.Untrack(func() string { return a.router.Query("id") }) == "", func() {
				a.playlistsExpanded = true
				a.router.Push(routePlaylists)
			})
		})
		icon, label := lucide.ChevronRight, "展开歌单"
		if a.playlistsExpanded {
			icon, label = lucide.ChevronDown, "收起歌单"
		}
		button := ui.ButtonBase().Key("playlist-disclosure").Style(
			s.Width(30), s.Height(32), s.NoShrink(true), s.Radius(7),
			s.Align(s.Center), s.Justify(s.Center),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).Label(label).Tooltip(label).Expanded(a.playlistsExpanded)
		button.Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16)).Style(s.TextColor(s.Palette.TextMuted))
		})
		button.OnClick(func() { defer a.refresh(); a.playlistsExpanded = !a.playlistsExpanded })
	})

	if a.playlistsExpanded && len(a.playlists) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 0, 14), s.Gap(2)).Children(func() {
			for _, playlist := range a.playlists {
				id := strconv.FormatInt(playlist.ID, 10)
				a.navButton("playlist-"+id, playlist.Name, lucide.ListMusic,
					onPlaylists && ui.Untrack(func() string { return a.router.Query("id") }) == id, func() { a.openPlaylist(playlist.ID) })
			}
		})
	}
}

// sidebarFooter 底部固定的设置入口，上下留出与顶部标题栏相当的呼吸空间。
func (a *App) sidebarFooter() {
	ui.Column().
		Style(s.NoShrink(true), s.Padding(8, 8, 12, 8)).
		Children(func() {
			a.navButton(routeSettings, "设置", lucide.Settings, ui.Untrack(a.router.Path) == routeSettings, func() {
				a.router.Push(routeSettings)
			})
		})
}

// navButton 一个导航项：选中时主色淡背景 + 主色文字，悬浮时更明显的中灰背景。
func (a *App) navButton(key, label string, icon func() *ui.SVG, selected bool, onClick func()) {
	b := ui.ButtonBase().Key("nav-"+key).
		Style(s.Height(38), s.Width(s.Fill), s.Padding(0, 12, 0, 12), s.Gap(12), s.Radius(8), s.Align(s.Center), s.Justify(s.Start)).
		FocusRing(false).
		Label(label)
	if key == routeSettings {
		b.Tooltip("设置 · Ctrl+P")
	}

	bg := s.Transparent

	switch {
	case selected:
		bg = s.Palette.Accent.Alpha(0.14)
	default:
		b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.09))))
	}

	b.Style(s.Background(bg))

	color := s.Palette.Text
	if selected {
		color = s.Palette.Accent
	}
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(18), s.Height(18)).Style(s.Shrink(0)).Style(s.TextColor(color))
		ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(color))
	})

	b.OnClick(a.action(onClick))
}
