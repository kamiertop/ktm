package gui

import (
	"net/url"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/library"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

func (a *App) pageArtists(c *ui.Context, key string) {
	i := slices.IndexFunc(a.artists, func(artist library.Artist) bool { return artist.Key == key })
	var artist library.Artist
	if i >= 0 {
		artist = a.artists[i]
	}

	ui.Column(c).Fill().Children(func() {
		ui.Row(c.Key("artists-toolbar")).FillWidth().Shrink(0).Padding(16, 28, 12, 28).
			Gap(12).AlignItems(ui.Center).Children(func() {
			if artist.Name != "" {
				a.artistAvatar(c, artist, 42, 20)
				ui.Text(c, artist.Name).Grow(1).MinWidth(0).SingleLine().FontSize(22).FontWeight(700)
			} else {
				ui.Spacer(c)
			}
			if len(a.artists) > 0 {
				a.viewModeControl(c, &a.cfg.ArtistsView)
			}
			if len(artist.Songs) > 0 {
				a.playAllButton(c, artist.Songs)
			}
		})
		ui.Box(c.Key("body")).Grow(1).Shrink(1).FillWidth().Children(func() {
			switch {
			case artist.Name != "":
				play := func(path string) { a.selectSong(path, artist.Songs) }
				if a.cfg.ArtistsView == config.SongsViewGrid {
					a.songsGrid(c.Key(artist.Key), nil, artist.Songs, play)
				} else {
					a.songListWithActions(c.Key(artist.Key), nil, artist.Songs, play, nil)
				}
			case len(a.artists) == 0:
				a.emptyArtists(c)
			case a.cfg.ArtistsView == config.SongsViewGrid:
				a.artistGrid.Key = func(i int) any { return a.artists[i].Key }
				ui.GridView(c.Key("artists-grid"), &a.artistGrid, len(a.artists), 132, 120, func(i int) {
					a.artistEntry(c, a.artists[i], true)
				}).Fill().Padding(0, 28, 12, 28)
			default:
				ui.List(c.Key("artists-list"), &a.artistList, len(a.artists)).Fill().Padding(0, 28, 12, 28).
					ItemKey(func(i int) any { return a.artists[i].Key }).
					Rows(func(row ui.ListRow) {
						a.artistEntry(row.Context, a.artists[row.Index], false)
					})
			}
		})
	})
}

func (a *App) emptyArtists(c *ui.Context) {
	switch {
	case a.scanDone != nil:
		emptyState(c, lucide.UsersRound, "正在读取歌手信息", "", "", nil)
	case len(a.songs) == 0:
		a.emptyLibrary(c, true)
	default:
		emptyState(c, lucide.UsersRound, "还没有歌手信息", "扫描时从歌曲的歌手标签读取信息", "去设置", a.goSettings())
	}
}

func (a *App) artistEntry(c *ui.Context, artist library.Artist, grid bool) {
	t := c.Theme()
	button := ui.ButtonBase(c).FillWidth().Radius(10).PaddingX(10).
		Gap(10).AlignItems(ui.Center).Label(artist.Name).Tooltip(artist.Name)
	size, iconSize := float32(36), float32(17)
	if grid {
		button.FillHeight().Background(t.Surface).Border(1, t.Border)
		size, iconSize = 58, 26
	} else {
		button.Height(54).Justify(ui.Start)
	}
	if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	content := func() {
		a.artistAvatar(c, artist, size, iconSize)
		name := ui.Text(c, artist.Name).MinWidth(0).SingleLine().FontSize(14).FontWeight(650)
		if grid {
			name.FillWidth().TextAlign(ui.Center)
		} else {
			name.Grow(1)
			components.Icon(c, lucide.ChevronRight).Size(16, 16).Shrink(0).TextColor(t.TextMuted)
		}
	}
	button.Children(func() {
		if grid {
			ui.Column(c).Fill().Gap(10).Center().Children(content)
			return
		}
		content()
	})
	button.OnClick(func() { a.router.Push(routeArtists + "?artist=" + url.QueryEscape(artist.Key)) })
}

func (a *App) artistAvatar(c *ui.Context, artist library.Artist, size, iconSize float32) {
	cover := a.groupCover(routeArtists, artist.Key)
	ui.Box(c).Size(size, size).Shrink(0).Radius(size / 2).Clip().Background(c.Theme().Accent.Alpha(.12)).
		Center().Children(func() {
		groupArtwork(c, cover, lucide.UserRound, iconSize)
	})
}
