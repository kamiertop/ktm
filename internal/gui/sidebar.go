package gui

import (
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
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
func (a *App) sidebar(c *ui.Context) {
	t := c.Theme()

	ui.Column(c).
		Width(sidebarWidth).
		FillHeight().
		Shrink(0).
		Background(t.Background.Mix(t.Text, 0.03)).
		// 只画右侧一条分割线；四边都画会和窗口外框叠成 2px
		BorderWidth(0, 1, 0, 0).
		BorderColor(t.Border).
		Children(func() {
			a.sidebarHeader(c)
			a.sidebarNav(c)
			a.sidebarFooter(c)
		})
}

// sidebarHeader 顶部的应用标识，高度与右侧标题栏对齐，空白区域可拖动窗口。
func (a *App) sidebarHeader(c *ui.Context) {
	ui.Row(c).
		Height(44).
		Shrink(0).
		Padding(0, 8, 0, 16).
		AlignItems(ui.Center).
		Gap(8).
		DragWindow().
		Children(func() {
			ui.Image(c, sidebarAppIcon()).Size(30, 30).Shrink(0).Fit(ui.Contain)
			ui.Text(c, appName).FontSize(14).FontWeight(700)
		})
}

// sidebarNav 中部导航菜单，选中项跟随路由。
func (a *App) sidebarNav(c *ui.Context) {
	ui.Scroll(c).
		Grow(1).
		Shrink(1).
		MinHeight(0).
		Padding(6, 8, 6, 8).
		Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for _, item := range navItems {
					a.navButton(c, item.path, item.label, item.icon, a.router.Path() == item.path, func() {
						a.router.Push(item.path)
					})
				}
				a.sidebarPlaylists(c)
			})
		})
}

func (a *App) sidebarPlaylists(c *ui.Context) {
	onPlaylists := a.router.Path() == routePlaylists
	t := c.Theme()
	ui.Row(c.Key("playlist-nav")).FillWidth().Gap(2).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Grow(1).MinWidth(0).Children(func() {
			a.navButton(c, routePlaylists, "歌单", lucide.ListMusic, onPlaylists && a.router.Query("id") == "", func() {
				a.playlistsExpanded = true
				a.router.Push(routePlaylists)
			})
		})
		icon, label := lucide.ChevronRight, "展开歌单"
		if a.playlistsExpanded {
			icon, label = lucide.ChevronDown, "收起歌单"
		}
		button := ui.ButtonBase(c.Key("playlist-disclosure")).Size(30, 32).Shrink(0).
			Radius(7).Center().Label(label).Tooltip(label).Expanded(a.playlistsExpanded)
		if button.Hovered() {
			button.Background(t.SurfaceHover)
		}
		button.Children(func() {
			components.Icon(c, icon).Size(16, 16).TextColor(t.TextMuted)
		})
		button.OnClick(func() { a.playlistsExpanded = !a.playlistsExpanded })
	})
	if a.playlistsExpanded && len(a.playlists) > 0 {
		ui.Column(c).FillWidth().Padding(0, 0, 0, 14).Gap(2).Children(func() {
			for _, playlist := range a.playlists {
				id := strconv.FormatInt(playlist.ID, 10)
				a.navButton(c, "playlist-"+id, playlist.Name, lucide.ListMusic,
					onPlaylists && a.router.Query("id") == id, func() { a.openPlaylist(playlist.ID) })
			}
		})
	}
}

// sidebarFooter 底部固定的设置入口，上下留出与顶部标题栏相当的呼吸空间。
func (a *App) sidebarFooter(c *ui.Context) {
	ui.Column(c).
		Shrink(0).
		Padding(8, 8, 12, 8).
		Children(func() {
			a.navButton(c, routeSettings, "设置", lucide.Settings, a.router.Path() == routeSettings, func() {
				a.router.Push(routeSettings)
			})
		})
}

// navButton 一个导航项：选中时主色淡背景 + 主色文字，悬浮时更明显的中灰背景。
func (a *App) navButton(c *ui.Context, key, label string, icon func() *ui.SVG, selected bool, onClick func()) {
	t := c.Theme()

	b := ui.ButtonBase(c.Key("nav-" + key)).
		Height(38).
		FillWidth().
		PaddingX(12).
		Gap(12).
		Radius(8).
		AlignItems(ui.Center).
		Justify(ui.Start).
		FocusRing(false).
		Label(label)
	if key == routeSettings {
		b.Tooltip("设置 · Ctrl+P")
	}

	bg := ui.Transparent
	switch {
	case selected:
		bg = t.Accent.Alpha(0.14)
	case b.Hovered():
		bg = t.Text.Alpha(0.09)
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))

	color := t.Text
	if selected {
		color = t.Accent
	}
	b.Children(func() {
		components.Icon(c, icon).Size(18, 18).Shrink(0).TextColor(color)
		ui.Text(c, label).Grow(1).MinWidth(0).SingleLine().FontSize(14).FontWeight(500).TextColor(color)
	})

	b.OnClick(onClick)
}
