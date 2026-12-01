package gui

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

func (a *App) toggleFavorite(path string) {
	liked := !a.favorites[path]
	if err := a.db.SetFavorite(path, liked); err != nil {
		slog.Error("save favorite", "error", err)
		a.notify("无法保存喜欢的歌曲")
		return
	}
	if liked {
		if a.favorites == nil {
			a.favorites = make(map[string]bool)
		}
		a.favorites[path] = true
	} else {
		delete(a.favorites, path)
	}
}

func (a *App) openPlaylistDialog(path string) {
	a.playlistSong, a.playlistName, a.playlistError = path, "", ""
	a.playlistDialog = true
}

func (a *App) addSongToPlaylist(id int64) {
	i := slices.IndexFunc(a.playlists, func(p db.Playlist) bool { return p.ID == id })
	path := a.playlistSong
	if i < 0 || path == "" || slices.Contains(a.playlists[i].Songs, path) {
		return
	}
	if err := a.db.AddPlaylistSong(id, path); err != nil {
		slog.Error("add song to playlist", "error", err)
		a.playlistError = "无法把歌曲添加到歌单"
		return
	}
	a.playlists[i].Songs = append(a.playlists[i].Songs, path)
	a.playlistDialog = false
	a.notify(fmt.Sprintf("已添加到「%s」", a.playlists[i].Name))
}

func (a *App) createPlaylist() {
	name := strings.TrimSpace(a.playlistName)
	if name == "" {
		return
	}
	for _, playlist := range a.playlists {
		if strings.EqualFold(playlist.Name, name) {
			a.playlistError = "已经有同名歌单"
			return
		}
	}
	playlist, err := a.db.CreatePlaylist(name, a.playlistSong)
	if err != nil {
		slog.Error("create playlist", "error", err)
		a.playlistError = "无法创建歌单"
		return
	}
	a.playlists = append(a.playlists, playlist)
	a.playlistDialog = false
	if a.playlistSong != "" {
		a.notify(fmt.Sprintf("已添加到「%s」", playlist.Name))
	}
}

func (a *App) playlistDialogView(c *ui.Context) {
	t := c.Theme()
	ui.DialogBase(c.Key("playlist-dialog"), &a.playlistDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .32))
		panel.Width(420).Padding(22).Gap(12).Radius(16).Background(t.Surface).
			Border(1, t.Border).Shadow(0, 14, 40, 0, ui.RGBA(0, 0, 0, .20))
		title, create := "新建歌单", "创建歌单"
		if a.playlistSong != "" {
			title, create = "添加到歌单", "新建并添加"
		}
		ui.Text(c, title).FontSize(21).FontWeight(700)
		if a.playlistSong != "" {
			ui.Text(c, songTitle(a.playlistSong)).SingleLine().FontSize(13).TextColor(t.TextMuted)
			if len(a.playlists) > 0 {
				ui.List(c.Key("playlist-options"), nil, len(a.playlists)).
					FillWidth().Height(float32(min(5, len(a.playlists))) * 38).
					ItemKey(func(i int) any { return a.playlists[i].ID }).
					Rows(func(row ui.ListRow) {
						playlist := a.playlists[row.Index]
						added := slices.Contains(playlist.Songs, a.playlistSong)
						detail := fmt.Sprintf("%d 首", len(playlist.Songs))
						if added {
							detail = "已添加"
						}
						collectionRow(row.Context, playlist.Name, detail, added, func() {
							a.addSongToPlaylist(playlist.ID)
						})
					})
			}
		}
		ui.TextInput(c.Key("playlist-name"), &a.playlistName).FillWidth().Label("歌单名称").
			Placeholder("输入新歌单名称").AutoFocus().OnSubmit(a.createPlaylist)
		if a.playlistError != "" {
			ui.Text(c, a.playlistError).FontSize(12).TextColor(ui.Hex("#D64560"))
		}
		ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
			components.Button(c, "取消", components.ButtonSecondary).OnClick(func() { a.playlistDialog = false })
			components.Button(c, create, components.ButtonPrimary).
				Disabled(strings.TrimSpace(a.playlistName) == "").OnClick(a.createPlaylist)
		})
	})
}

func collectionRow(c *ui.Context, name, detail string, disabled bool, action func()) {
	t := c.Theme()
	row := ui.ButtonBase(c).FillWidth().Height(38).PaddingX(8).Radius(7).
		Gap(8).AlignItems(ui.Center).Justify(ui.Start).Label(name).Disabled(disabled)
	if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		components.Icon(c, lucide.ListMusic).Size(16, 16).Shrink(0).TextColor(t.Accent)
		ui.Text(c, name).Grow(1).MinWidth(0).SingleLine().FontSize(13.5).FontWeight(600)
		ui.Text(c, detail).Shrink(0).FontSize(11.5).TextColor(t.TextMuted)
	})
	row.OnClick(action)
}

func (a *App) pageFavorites(c *ui.Context) {
	var songs []string
	for _, path := range a.songs {
		if a.favorites[path] {
			songs = append(songs, path)
		}
	}
	a.pageFrame(c, "我喜欢", fmt.Sprintf("共 %d 首", len(songs)), nil, func() {
		if len(songs) == 0 {
			emptyState(c, lucide.Heart, "还没有喜欢的歌曲", "在歌曲页点击红心即可收藏", "", nil)
			return
		}
		a.songsList(c.Key("favorite-songs"), nil, songs)
	})
}

func (a *App) pagePlaylists(c *ui.Context) {
	if i := slices.IndexFunc(a.playlists, func(p db.Playlist) bool { return p.ID == a.activePlaylist }); i >= 0 {
		playlist := a.playlists[i]
		a.pageFrame(c, playlist.Name, fmt.Sprintf("共 %d 首", len(playlist.Songs)), func() {
			components.Button(c, "全部歌单", components.ButtonSecondary).OnClick(func() { a.activePlaylist = 0 })
		}, func() {
			if len(playlist.Songs) == 0 {
				emptyState(c, lucide.ListMusic, "歌单还是空的", "可以从歌曲页添加歌曲", "", nil)
				return
			}
			a.songsList(c.Key(playlist.ID), nil, playlist.Songs)
		})
		return
	}
	a.pageFrame(c, "歌单", fmt.Sprintf("共 %d 个", len(a.playlists)), func() {
		components.Button(c, "新建歌单", components.ButtonPrimary).OnClick(func() { a.openPlaylistDialog("") })
	}, func() {
		if len(a.playlists) == 0 {
			emptyState(c, lucide.ListMusic, "还没有歌单", "", "", nil)
			return
		}
		ui.List(c.Key("playlists"), nil, len(a.playlists)).Fill().Padding(0, 28, 12, 28).
			ItemKey(func(i int) any { return a.playlists[i].ID }).Rows(func(row ui.ListRow) {
			playlist := a.playlists[row.Index]
			collectionRow(row.Context, playlist.Name, fmt.Sprintf("%d 首", len(playlist.Songs)), false, func() {
				a.activePlaylist = playlist.ID
			})
		})
	})
}
