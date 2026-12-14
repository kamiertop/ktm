package gui

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/config"
)

func (a *App) pageSongs() {
	songs := a.songs
	a.pageFrame("歌曲", fmt.Sprintf("共 %d 首", len(songs)), func() {
		if len(songs) > 0 {
			a.viewModeControl(&a.cfg.SongsView)
			a.playAllButton(nil)
		}
	}, func() {
		if len(songs) == 0 {
			a.emptyLibrary(false)
			return
		}
		if a.cfg.SongsView == config.SongsViewGrid {
			a.songsGrid(songs, a.playOrToggleSong)
			return
		}

		a.songsList(songs)
	})
}

func (a *App) playAllButton(songs []string) {
	ui.PrimaryButton("").Label("播放全部").
		Style(s.Shrink(0), s.Gap(6)).Children(func() {
		ui.Icon(lucide.Play).Style(s.Width(15), s.Height(15))
		ui.Text("播放全部")
	}).OnClick(func() {
		defer a.refresh()
		queue := songs
		if queue == nil {
			queue = a.songs
		}
		if len(queue) == 0 {
			return
		}
		if a.cfg.PlayMode == "shuffle" {
			switch {
			case slices.Equal(queue, a.sourceSongs()) && len(a.shuffledSongs) > 0:
				queue = a.shuffledSongs
			default:
				queue = slices.Clone(queue)
				rand.Shuffle(len(queue), func(i, j int) { queue[i], queue[j] = queue[j], queue[i] })
			}
		}
		a.playSourceTracks(queue, songs)
	})
}

func (a *App) viewModeControl(mode *string) {
	ui.Row().Key("view-mode").Style(s.NoShrink(true), s.Gap(2), s.Padding(2), s.Radius(9), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Children(func() {
			for _, view := range []struct {
				id    string
				label string
				icon  func() *ui.SVG
			}{{config.SongsViewList, "列表视图", lucide.List}, {config.SongsViewGrid, "网格视图", lucide.LayoutGrid}} {
				active := *mode == view.id
				button := ui.ButtonBase().Key(view.id).Style(s.Width(30), s.Height(30), s.Radius(7)).
					Role(ui.RoleToggleButton).Checked(active).Label(view.label).Tooltip(view.label)

				if active {
					button.Style(s.Background(s.Palette.Accent.Alpha(.15)), s.TextColor(s.Palette.Accent))
				} else {
					button.Style(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
				}
				button.Children(func() {
					ui.Icon(view.icon).Style(s.Width(16), s.Height(16))
				})
				button.OnClick(func() {
					defer a.refresh()
					if *mode != view.id {
						*mode = view.id
						a.saveCfg()
					}
				})
			}
		})
}

func (a *App) songsGrid(songs []string, play func(string)) {
	ui.GridView(songs, func(v string) string { return v }, func(item string, row ui.ListRow) {
		path := item
		a.songTile(path, func() { play(path) })
	}).CellSize(148, 236).Style(s.Width(s.Fill), s.Height(s.Fill), s.MaxWidth(1560), s.AlignSelf(s.Center), s.Padding(0, 28, 12, 28))
}

func songTitle(path string) string {
	name := filepath.Base(path)
	title := strings.TrimSuffix(name, filepath.Ext(name))
	if title == "" {
		return name
	}
	return title
}

func (a *App) songsList(songs []string) {
	a.songListWithActions(songs, a.playOrToggleSong, nil)
}

func (a *App) songListWithActions(songs []string, play func(string), extra func(string)) {
	ui.List(songs, func(v string) string { return v }, func(item string, row ui.ListRow) {
		path := item

		a.songRow(path, func() { play(path) }, extra)
	}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 28, 12, 28))
}

func (a *App) songRow(path string, play func(), extra func(string)) {
	title := songTitle(path)
	details := a.detailsForSong(path)
	row := ui.Row().Key(path).Style(s.Width(s.Fill), s.Height(56), s.Padding(0, 8, 0, 8), s.Gap(9), s.Radius(9), s.Align(s.Center))

	if a.track == path {
		row.Style(s.Background(s.Palette.Accent.Alpha(.12)))
	} else {
		row.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	row.Children(func() {
		ui.ButtonBase().Key("song").Style(s.Grow(1), s.MinWidth(0), s.Gap(12), s.Align(s.Center), s.Justify(s.Start)).
			Label(title).Tooltip(title).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(7), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Dynamic(func() { songThumbnail(details.Get().cover, 18) }) })
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(14), s.FontWeight(600))
		}).OnClick(a.action(play))
		ui.Text(func() string { return songTime(details.Get().duration) }).Style(s.Width(50), s.NoShrink(true), s.TextAlign(s.End), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		a.songActions(path, 31, play)
		if extra != nil {
			extra(path)
		}
	})
}

func (a *App) songTile(path string, play func()) {
	c := ui.Current()

	title := songTitle(path)
	details := a.detailsForSong(path)
	tile := ui.Column().Key(path).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(7), s.Gap(6), s.Radius(13))
	active := a.track == path

	switch {
	case active:

		tile.Style(s.Background(s.Palette.Accent.Alpha(.10))).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(.55)))
	default:
		tile.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))

		tile.Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	tile.Children(func() {
		ui.ButtonBase().Key("song").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Radius(9), s.Overflow(s.Clip), s.Background(func() s.Color { t := c.Theme(); return t.Background.Mix(t.Accent, .08) })).Label(title).Tooltip(title).
			Children(func() { ui.Dynamic(func() { songThumbnail(details.Get().cover, 35) }) }).
			OnClick(a.action(play))
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 2, 0, 2), s.Gap(5), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13.5), s.FontWeight(650))
			ui.Text(func() string { return songTime(details.Get().duration) }).Style(s.NoShrink(true), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		a.songActions(path, 26, play)
	})
}

func songThumbnail(cover *ui.Bitmap, iconSize float32) {
	if cover != nil {
		ui.Image(cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		return
	}
	ui.Icon(lucide.Music).Style(s.Width(iconSize), s.Height(iconSize)).Style(s.TextColor(s.Palette.TextMuted))
}

func songTime(duration time.Duration) string {
	if duration <= 0 {
		return "—"
	}
	return playerTime(duration)
}

func (a *App) playOrToggleSong(path string) {
	a.selectSong(path, nil)
}

func (a *App) selectSong(path string, songs []string) {
	if a.opening || a.quitting {
		return
	}
	if a.track == path && a.session != nil {
		a.setPlaybackSource(songs)
		a.togglePlayback()
		return
	}
	a.playFromSource(path, songs)
}

func (a *App) songActions(path string, size float32, play func()) {
	ui.Row().Style(s.NoShrink(true), s.Gap(3), s.Align(s.Center)).Children(func() {
		liked := a.favorites[path]
		heartLabel := "喜欢"
		if liked {
			heartLabel = "取消喜欢"
		}
		songActionButton("like", heartLabel, lucide.Heart, size, s.Hex("#E44265"), liked).
			Role(ui.RoleToggleButton).Checked(liked).OnClick(func() { defer a.refresh(); a.toggleFavorite(path) })

		icon, label := lucide.Play, "播放"
		playing := a.track == path && a.ready && !a.paused
		if playing {
			icon, label = lucide.Pause, "暂停"
		}
		songActionButton("play", label, icon, size, s.Palette.Accent, playing).
			OnClick(a.action(play))

		queued := len(a.upNext) > 0 && a.upNext[0] == path
		songActionButton("play-next", "下一首播放", lucide.ListStart, size, s.Palette.Text, queued).
			OnClick(func() { defer a.refresh(); a.queueNextTrack(path) })
		songActionButton("add-to-playlist", "添加到歌单", lucide.ListPlus, size, s.Palette.Text, false).
			OnClick(func() { defer a.refresh(); a.openPlaylistDialog(path) })
	})
}

func songActionButton(key, label string, icon func() *ui.SVG, size float32, color s.Color, active bool) ui.Element {
	button := ui.ButtonBase().Key(key).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(7)).Label(label).Tooltip(label)

	if active {
		button.Style(s.Background(color.Alpha(.15)))
	} else {
		button.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	button.Children(func() {
		ui.Icon(icon).Style(s.Width(16), s.Height(16)).Style(s.TextColor(color))
	})
	return button
}
