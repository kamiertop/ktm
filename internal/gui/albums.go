package gui

import (
	"net/url"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/library"
)

func (a *App) pageAlbums(key string) {
	if i := slices.IndexFunc(a.albums, func(album library.Album) bool { return album.Key == key }); i >= 0 {
		a.albumDetail(a.albums[i])
		return
	}
	if len(a.albums) == 0 {
		switch {
		case a.scanDone != nil:
			emptyState(lucide.Disc, "正在读取专辑信息", "", "", nil)
		case len(a.songs) == 0:
			a.emptyLibrary(true)
		default:
			emptyState(lucide.Disc, "还没有专辑信息", "扫描时从歌曲的专辑标签读取信息", "去设置", a.goSettings())
		}
		return
	}

	ui.GridView(a.albums, func(v library.Album) string { return v.Key }, func(item library.Album, row ui.ListRow) {
		a.albumTile(item)
	}).CellSize(148, 206).Key("albums-grid").
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16, 28, 12, 28))
}

func (a *App) albumTile(album library.Album) {
	label := album.Name
	if album.Artist != "" {
		label += " · " + album.Artist
	}
	button := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Radius(12), s.Padding(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label).Tooltip(label)

	button.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	button.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(7)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Radius(8), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(.10))).
				Children(func() { a.albumArtwork(album, 36) })
			a.albumLabels(album, 14)
		})
	})
	button.OnClick(func() { defer a.refresh(); a.router.Push(routeAlbums + "?album=" + url.QueryEscape(album.Key)) })
}

func (a *App) albumDetail(album library.Album) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(16, 28, 12, 28), s.Gap(14), s.Align(s.Center)).
			Children(func() {
				ui.Box().Style(s.Width(76), s.Height(76), s.NoShrink(true), s.Radius(9), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(.10))).
					Children(func() { a.albumArtwork(album, 30) })
				a.albumLabels(album, 22).Style(s.Grow(1))
				if len(album.Songs) > 0 {
					a.playAllButton(album.Songs)
				}
			})
		ui.Box().Key("body").Style(s.Grow(1), s.Shrink(1), s.Width(s.Fill)).Children(func() {
			a.songListWithActions(album.Songs, func(path string) {
				a.selectSong(path, album.Songs)
			}, nil)
		})
	})
}

func (a *App) albumLabels(album library.Album, titleSize float32) ui.Element {
	return ui.Column().Style(s.MinWidth(0), s.Gap(3)).Children(func() {
		ui.Text(album.Name).Style(s.SingleLine(true), s.FontSize(titleSize), s.FontWeight(650))
		if album.Artist != "" {
			ui.Text(album.Artist).Style(s.SingleLine(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (a *App) albumArtwork(album library.Album, iconSize float32) {
	groupArtwork(a.groupCover(routeAlbums, album.Key), lucide.Disc, iconSize)
}
