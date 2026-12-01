package gui

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"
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
	a.editingPlaylist = 0
	a.playlistSong, a.playlistName, a.playlistError = path, "", ""
	a.playlistDialog = true
}

func (a *App) openPlaylist(id int64) {
	a.playlistsExpanded = true
	a.router.Push(routePlaylists + "?id=" + strconv.FormatInt(id, 10))
}

func (a *App) playlistIndex(id int64) int {
	return slices.IndexFunc(a.playlists, func(p db.Playlist) bool { return p.ID == id })
}

func (a *App) addSongToPlaylist(id int64) {
	i := a.playlistIndex(id)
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

func (a *App) savePlaylist() {
	name := strings.TrimSpace(a.playlistName)
	if name == "" {
		return
	}
	for _, playlist := range a.playlists {
		if playlist.ID != a.editingPlaylist && strings.EqualFold(playlist.Name, name) {
			a.playlistError = "已经有同名歌单"
			return
		}
	}
	if a.editingPlaylist != 0 {
		i := a.playlistIndex(a.editingPlaylist)
		if i < 0 {
			a.playlistDialog = false
			return
		}
		if err := a.db.RenamePlaylist(a.editingPlaylist, name); err != nil {
			slog.Error("rename playlist", "error", err)
			a.playlistError = "无法保存歌单名称"
			return
		}
		a.playlists[i].Name = name
		a.search.stale = true
		a.playlistDialog = false
		return
	}
	playlist, err := a.db.CreatePlaylist(name, a.playlistSong)
	if err != nil {
		slog.Error("create playlist", "error", err)
		a.playlistError = "无法创建歌单"
		return
	}
	a.playlists = append(a.playlists, playlist)
	a.search.stale = true
	a.playlistDialog = false
	a.playlistsExpanded = true
	if a.playlistSong != "" {
		a.notify(fmt.Sprintf("已添加到「%s」", playlist.Name))
	} else {
		a.openPlaylist(playlist.ID)
	}
}

func (a *App) removePlaylistSong(id int64, path string) {
	i := a.playlistIndex(id)
	if i < 0 {
		return
	}
	if err := a.db.RemovePlaylistSong(id, path); err != nil {
		slog.Error("remove song from playlist", "error", err)
		a.notify("无法从歌单移除歌曲")
		return
	}
	a.playlists[i].Songs = slices.DeleteFunc(slices.Clone(a.playlists[i].Songs), func(song string) bool { return song == path })
}

func (a *App) playlistDeleteView(c *ui.Context) {
	if !a.playlistDeleteDialog {
		return
	}
	i := a.playlistIndex(a.deletingPlaylist)
	if i < 0 {
		a.playlistDeleteDialog = false
		return
	}
	playlist := a.playlists[i]
	title := fmt.Sprintf("删除「%s」？", playlist.Name)
	if ui.AlertDialog(c.Key("playlist-delete"), &a.playlistDeleteDialog, title,
		"歌曲文件和喜欢状态会保留。", "取消", "确认删除") != 1 {
		return
	}
	if err := a.db.DeletePlaylist(playlist.ID); err != nil {
		slog.Error("delete playlist", "error", err)
		a.notify("无法删除歌单")
		return
	}
	a.playlists = slices.Delete(a.playlists, i, i+1)
	a.search.stale = true
	a.router.Replace(routePlaylists)
}

func (a *App) playlistDialogView(c *ui.Context) {
	t := c.Theme()
	ui.DialogBase(c.Key("playlist-dialog"), &a.playlistDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .32))
		panel.Width(420).Padding(22).Gap(12).Radius(16).Background(t.Surface).
			Border(1, t.Border).Shadow(0, 14, 40, 0, ui.RGBA(0, 0, 0, .20))
		title, create := "新建歌单", "创建歌单"
		if a.editingPlaylist != 0 {
			title, create = "重命名歌单", "保存名称"
		}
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
			Placeholder("输入新歌单名称").AutoFocus().OnSubmit(a.savePlaylist)
		if a.playlistError != "" {
			ui.Text(c, a.playlistError).FontSize(12).TextColor(ui.Hex("#D64560"))
		}
		ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
			components.Button(c, "取消", components.ButtonSecondary).OnClick(func() { a.playlistDialog = false })
			components.Button(c, create, components.ButtonPrimary).
				Disabled(strings.TrimSpace(a.playlistName) == "").OnClick(a.savePlaylist)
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
	a.pageFrame(c, "我喜欢", fmt.Sprintf("共 %d 首", len(songs)), func() {
		if len(songs) > 0 {
			a.playAllButton(c, songs)
		}
	}, func() {
		if len(songs) == 0 {
			emptyState(c, lucide.Heart, "还没有喜欢的歌曲", "点击歌曲旁的爱心即可收藏", "浏览歌曲",
				func() { a.router.Push(routeSongs) })
			return
		}
		a.songListWithActions(c.Key("favorite-songs"), nil, songs, func(path string) {
			a.selectSong(path, songs)
		}, nil)
	})
}

func (a *App) pagePlaylists(c *ui.Context, key string) {
	id, _ := strconv.ParseInt(key, 10, 64)
	if i := a.playlistIndex(id); i >= 0 {
		playlist := a.playlists[i]
		a.pageFrame(c, playlist.Name, fmt.Sprintf("共 %d 首", len(playlist.Songs)), func() {
			if len(playlist.Songs) > 0 {
				a.playAllButton(c, playlist.Songs)
			}
			t := c.Theme()
			songActionButton(c, "rename-playlist", "重命名歌单", lucide.Pencil, 34, t.Text, false).
				OnClick(func() {
					a.openPlaylistDialog("")
					a.editingPlaylist, a.playlistName = playlist.ID, playlist.Name
				})
			songActionButton(c, "delete-playlist", "删除歌单", lucide.Trash, 34, t.Text, false).
				OnClick(func() { a.deletingPlaylist, a.playlistDeleteDialog = playlist.ID, true })
		}, func() {
			if len(playlist.Songs) == 0 {
				emptyState(c, lucide.ListMusic, "歌单还是空的", "可以从歌曲页添加歌曲", "浏览歌曲",
					func() { a.router.Push(routeSongs) })
				return
			}
			a.songListWithActions(c.Key(playlist.ID), nil, playlist.Songs, func(path string) {
				a.selectSong(path, playlist.Songs)
			}, func(c *ui.Context, path string) {
				songActionButton(c, "remove-from-playlist", "从歌单移除", lucide.ListMinus, 31, c.Theme().TextMuted, false).
					OnClick(func() { a.removePlaylistSong(playlist.ID, path) })
			})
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
				a.openPlaylist(playlist.ID)
			})
		})
	})
}
