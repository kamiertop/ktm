package gui

import (
	"net/url"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/library"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

func (a *App) pageAlbums(c *ui.Context, key string) {
	if i := slices.IndexFunc(a.albums, func(album library.Album) bool { return album.Key == key }); i >= 0 {
		a.albumDetail(c, a.albums[i])
		return
	}
	if len(a.albums) == 0 {
		switch {
		case a.scanDone != nil:
			emptyState(c, lucide.Disc, "正在读取专辑信息", "", "", nil)
		case len(a.songs) == 0:
			a.emptyLibrary(c, true)
		default:
			emptyState(c, lucide.Disc, "还没有专辑信息", "扫描时从歌曲的专辑标签读取信息", "去设置", a.goSettings())
		}
		return
	}
	a.albumGrid.Key = func(i int) any { return a.albums[i].Key }
	ui.GridView(c.Key("albums-grid"), &a.albumGrid, len(a.albums), 148, 206, func(i int) {
		a.albumTile(c, a.albums[i])
	}).Fill().Padding(16, 28, 12, 28)
}

func (a *App) albumTile(c *ui.Context, album library.Album) {
	t := c.Theme()
	label := album.Name
	if album.Artist != "" {
		label += " · " + album.Artist
	}
	button := ui.ButtonBase(c).Fill().MinWidth(0).Radius(12).Padding(8).
		Background(t.Surface).Border(1, t.Border).Label(label).Tooltip(label)
	if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	button.Children(func() {
		ui.Column(c).Fill().Gap(7).Children(func() {
			ui.Box(c).FillWidth().Grow(1).MinHeight(0).Radius(8).Clip().Center().Background(t.Accent.Alpha(.10)).
				Children(func() { a.albumArtwork(c, album, 36) })
			a.albumLabels(c, album, 14)
		})
	})
	button.OnClick(func() { a.router.Push(routeAlbums + "?album=" + url.QueryEscape(album.Key)) })
}

func (a *App) albumDetail(c *ui.Context, album library.Album) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).FillWidth().Shrink(0).Padding(16, 28, 12, 28).Gap(14).AlignItems(ui.Center).
			Children(func() {
				ui.Box(c).Size(76, 76).Shrink(0).Radius(9).Clip().Center().Background(c.Theme().Accent.Alpha(.10)).
					Children(func() { a.albumArtwork(c, album, 30) })
				a.albumLabels(c, album, 22).Grow(1)
				if len(album.Songs) > 0 {
					a.playAllButton(c, album.Songs)
				}
			})
		ui.Box(c.Key("body")).Grow(1).Shrink(1).FillWidth().Children(func() {
			a.songListWithActions(c.Key(album.Key), nil, album.Songs, func(path string) {
				a.selectSong(path, album.Songs)
			}, nil)
		})
	})
}

func (a *App) albumLabels(c *ui.Context, album library.Album, titleSize float32) ui.Element {
	return ui.Column(c).MinWidth(0).Gap(3).Children(func() {
		ui.Text(c, album.Name).SingleLine().FontSize(titleSize).FontWeight(650)
		if album.Artist != "" {
			ui.Text(c, album.Artist).SingleLine().FontSize(12).TextColor(c.Theme().TextMuted)
		}
	})
}

func (a *App) albumArtwork(c *ui.Context, album library.Album, iconSize float32) {
	groupArtwork(c, a.groupCover(routeAlbums, album.Key), lucide.Disc, iconSize)
}
