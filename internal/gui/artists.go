package gui

import (
	"net/url"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/library"
)

func (a *App) pageArtists(key string) {
	i := slices.IndexFunc(a.artists, func(artist library.Artist) bool { return artist.Key == key })
	var artist library.Artist
	if i >= 0 {
		artist = a.artists[i]
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Key("artists-toolbar").Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(16, 28, 12, 28), s.Gap(12), s.Align(s.Center)).Children(func() {
			if artist.Name != "" {
				a.artistAvatar(artist, 42, 20)
				ui.Text(artist.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(22), s.FontWeight(700))
			} else {
				ui.Spacer()
			}
			if len(a.artists) > 0 {
				a.viewModeControl(&a.cfg.ArtistsView)
			}
			if len(artist.Songs) > 0 {
				a.playAllButton(artist.Songs)
			}
		})
		ui.Box().Key("body").Style(s.Grow(1), s.Shrink(1), s.Width(s.Fill)).Children(func() {
			switch {
			case artist.Name != "":
				play := func(path string) { a.selectSong(path, artist.Songs) }
				if a.cfg.ArtistsView == config.SongsViewGrid {
					a.songsGrid(artist.Songs, play)
				} else {
					a.songListWithActions(artist.Songs, play, nil)
				}
			case len(a.artists) == 0:
				a.emptyArtists()
			case a.cfg.ArtistsView == config.SongsViewGrid:

				ui.GridView(a.artists, func(v library.Artist) string { return v.Key }, func(item library.Artist, row ui.ListRow) {
					a.artistEntry(item, true)
				}).CellSize(132, 120).Key("artists-grid").
					Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 28, 12, 28))
			default:

				ui.List(a.artists, func(v library.Artist) string { return v.Key }, func(item library.Artist, row ui.ListRow) { a.artistEntry(item, false) }).Key("artists-list").Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 28, 12, 28))
			}
		})
	})
}

func (a *App) emptyArtists() {
	switch {
	case a.scanDone != nil:
		emptyState(lucide.UsersRound, "正在读取歌手信息", "", "", nil)
	case len(a.songs) == 0:
		a.emptyLibrary(true)
	default:
		emptyState(lucide.UsersRound, "还没有歌手信息", "扫描时从歌曲的歌手标签读取信息", "去设置", a.goSettings())
	}
}

func (a *App) artistEntry(artist library.Artist, grid bool) {
	button := ui.ButtonBase().Style(s.Width(s.Fill), s.Radius(10), s.Padding(0, 10, 0, 10), s.Gap(10), s.Align(s.Center)).Label(artist.Name).Tooltip(artist.Name)
	size, iconSize := float32(36), float32(17)
	if grid {
		button.Style(s.Height(s.Fill)).Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		size, iconSize = 58, 26
	} else {
		button.Style(s.Height(54), s.Justify(s.Start))
	}

	button.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	content := func() {
		a.artistAvatar(artist, size, iconSize)
		name := ui.Text(artist.Name).Style(s.MinWidth(0), s.SingleLine(true), s.FontSize(14), s.FontWeight(650))
		if grid {
			name.Style(s.Width(s.Fill), s.TextAlign(s.Center))
		} else {
			name.Style(s.Grow(1))
			ui.Icon(lucide.ChevronRight).Style(s.Width(16), s.Height(16)).Style(s.Shrink(0)).Style(s.TextColor(s.Palette.TextMuted))
		}
	}
	button.Children(func() {
		if grid {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(content)
			return
		}
		content()
	})
	button.OnClick(func() { defer a.refresh(); a.router.Push(routeArtists + "?artist=" + url.QueryEscape(artist.Key)) })
}

func (a *App) artistAvatar(artist library.Artist, size, iconSize float32) {
	cover := a.groupCover(routeArtists, artist.Key)

	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(size/2), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		groupArtwork(cover, lucide.UserRound, iconSize)
	})
}
