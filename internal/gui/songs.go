package gui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

func (a *App) pageSongs(c *ui.Context) {
	songs := a.songs
	a.pageFrame(c, "歌曲", fmt.Sprintf("共 %d 首", len(songs)), func() {
		if len(songs) > 0 {
			a.songsViewControl(c)
			components.Button(c, "", components.ButtonPrimary).Label("播放全部").
				Gap(6).Children(func() {
				components.Icon(c, lucide.Play).Size(15, 15)
				ui.Text(c, "播放全部")
			}).OnClick(func() {
				if queue := a.playbackOrder(); len(queue) > 0 {
					a.playSong(queue[0])
				}
			})
		}
	}, func() {
		if len(songs) == 0 {
			a.emptyLibrary(c, false)
			return
		}
		key := func(i int) any { return songs[i] }
		if a.cfg.SongsView == config.SongsViewGrid {
			a.songGrid.Key = key
			ui.GridView(c.Key("songs-grid"), &a.songGrid, len(songs), 148, 236, func(i int) {
				a.songTile(c, songs[i])
			}).Fill().MaxWidth(1560).AlignSelf(ui.Center).Padding(0, 28, 12, 28)
			return
		}
		a.songsList(c.Key("songs-list"), &a.songList, songs)
	})
}

func (a *App) songsViewControl(c *ui.Context) {
	t := c.Theme()
	ui.Row(c.Key("songs-view")).Gap(2).Padding(2).Radius(9).Background(t.Surface).Border(1, t.Border).
		Children(func() {
			for _, view := range []struct {
				id    string
				label string
				icon  func() *ui.SVG
			}{{config.SongsViewList, "列表视图", lucide.List}, {config.SongsViewGrid, "网格视图", lucide.LayoutGrid}} {
				active := a.cfg.SongsView == view.id
				button := ui.ButtonBase(c.Key(view.id)).Size(30, 30).Radius(7).
					Role(ui.RoleToggleButton).Checked(active).Label(view.label).Tooltip(view.label)
				color := t.TextMuted
				if active {
					button.Background(t.Accent.Alpha(.15))
					color = t.Accent
				} else if button.Hovered() {
					button.Background(t.SurfaceHover)
					color = t.Text
				}
				button.Children(func() {
					components.Icon(c, view.icon).Size(16, 16).TextColor(color)
				})
				button.OnClick(func() {
					if a.cfg.SongsView != view.id {
						a.cfg.SongsView = view.id
						a.saveCfg()
					}
				})
			}
		})
}

func songTitle(path string) string {
	name := filepath.Base(path)
	title := strings.TrimSuffix(name, filepath.Ext(name))
	if title == "" {
		return name
	}
	return title
}

func (a *App) songsList(c *ui.Context, state *ui.ListState, songs []string) {
	ui.List(c, state, len(songs)).Fill().Padding(0, 28, 12, 28).
		ItemKey(func(i int) any { return songs[i] }).Rows(func(row ui.ListRow) {
		a.songRow(row.Context, songs[row.Index])
	})
}

func (a *App) songRow(c *ui.Context, path string) {
	t := c.Theme()
	title := songTitle(path)
	details := a.detailsForSong(path)
	row := ui.Row(c.Key(path)).FillWidth().Height(56).PaddingX(8).
		Gap(9).Radius(9).AlignItems(ui.Center)
	if a.track == path {
		row.Background(t.Accent.Alpha(.12))
	} else if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		ui.ButtonBase(c.Key("song")).Grow(1).MinWidth(0).Gap(12).AlignItems(ui.Center).Justify(ui.Start).
			Label(title).Tooltip(title).Children(func() {
			ui.Box(c).Size(40, 40).Shrink(0).Radius(7).Clip().Background(t.Surface).
				Center().Children(func() { songThumbnail(c, details.cover, 18) })
			ui.Text(c, title).Grow(1).MinWidth(0).SingleLine().FontSize(14).FontWeight(600)
		}).OnClick(func() { a.playOrToggleSong(path) })
		ui.Text(c, songTime(details.duration)).Width(50).Shrink(0).TextAlign(ui.End).
			FontSize(12).TextColor(t.TextMuted)
		a.songActions(c, path, 31)
	})
}

func (a *App) songTile(c *ui.Context, path string) {
	t := c.Theme()
	title := songTitle(path)
	details := a.detailsForSong(path)
	tile := ui.Column(c.Key(path)).Fill().Padding(7).Gap(6).Radius(13)
	active := a.track == path
	switch {
	case active:
		tile.Background(t.Accent.Alpha(.10)).Border(1, t.Accent.Alpha(.55))
	case tile.Hovered():
		tile.Background(t.SurfaceHover).Border(1, t.Border)
	default:
		tile.Background(t.Surface).Border(1, t.Border)
	}
	tile.Children(func() {
		ui.ButtonBase(c.Key("song")).FillWidth().Grow(1).MinHeight(0).Radius(9).Clip().
			Background(t.Background.Mix(t.Accent, .08)).Label(title).Tooltip(title).
			Children(func() { songThumbnail(c, details.cover, 35) }).
			OnClick(func() { a.playOrToggleSong(path) })
		ui.Row(c).FillWidth().Shrink(0).PaddingX(2).Gap(5).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).Grow(1).MinWidth(0).SingleLine().FontSize(13.5).FontWeight(650)
			ui.Text(c, songTime(details.duration)).Shrink(0).FontSize(11).TextColor(t.TextMuted)
		})
		a.songActions(c, path, 26)
	})
}

func songThumbnail(c *ui.Context, cover *ui.Bitmap, iconSize float32) {
	if cover != nil {
		ui.Image(c, cover).Fill().Fit(ui.Cover)
		return
	}
	components.Icon(c, lucide.Music).Size(iconSize, iconSize).TextColor(c.Theme().TextMuted)
}

func songTime(duration time.Duration) string {
	if duration <= 0 {
		return "—"
	}
	return playerTime(duration)
}

func (a *App) playOrToggleSong(path string) {
	if a.track == path && a.session != nil {
		a.togglePlayback()
		return
	}
	a.playSong(path)
}

func (a *App) songActions(c *ui.Context, path string, size float32) {
	t := c.Theme()
	ui.Row(c).Shrink(0).Gap(3).AlignItems(ui.Center).Children(func() {
		liked := a.favorites[path]
		heartLabel := "喜欢"
		if liked {
			heartLabel = "取消喜欢"
		}
		songActionButton(c, "like", heartLabel, lucide.Heart, size, ui.Hex("#E44265"), liked).
			Role(ui.RoleToggleButton).Checked(liked).OnClick(func() { a.toggleFavorite(path) })

		icon, label := lucide.Play, "播放"
		playing := a.track == path && a.ready && !a.paused
		if playing {
			icon, label = lucide.Pause, "暂停"
		}
		songActionButton(c, "play", label, icon, size, t.Accent, playing).
			OnClick(func() { a.playOrToggleSong(path) })

		queued := len(a.upNext) > 0 && a.upNext[0] == path
		songActionButton(c, "play-next", "下一首播放", lucide.ListStart, size, t.Text, queued).
			OnClick(func() { a.queueNextTrack(path) })
		songActionButton(c, "add-to-playlist", "添加到歌单", lucide.ListPlus, size, t.Text, false).
			OnClick(func() { a.openPlaylistDialog(path) })
	})
}

func songActionButton(c *ui.Context, key, label string, icon func() *ui.SVG, size float32, color ui.Color, active bool) ui.Element {
	t := c.Theme()
	button := ui.ButtonBase(c.Key(key)).Size(size, size).Shrink(0).Radius(7).Label(label).Tooltip(label)
	if active {
		button.Background(color.Alpha(.15))
	} else if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	button.Children(func() {
		components.Icon(c, icon).Size(16, 16).TextColor(color)
	})
	return button
}
