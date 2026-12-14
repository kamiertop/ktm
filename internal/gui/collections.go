package gui

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/db"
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

func (a *App) playlistDeleteView() {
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

	ui.AlertDialog(bound(&a.playlistDeleteDialog), title, "歌曲文件和喜欢状态会保留。", ui.AlertButton{Label: "取消"}, ui.AlertButton{Label: "确认删除", Destructive: true, OnClick: func() {
		defer a.refresh()
		a.playlistDeleteDialog = false
		if err := a.db.DeletePlaylist(playlist.ID); err != nil {
			slog.Error("delete playlist", "error", err)
			a.notify("无法删除歌单")
			return
		}
		a.playlists = slices.Delete(a.playlists, i, i+1)
		a.search.stale = true
		a.router.Replace(routePlaylists)
	}})
}

func (a *App) playlistDialogView() {
	ui.DialogBase(bound(&a.playlistDialog), func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, .32)))

		panel.Style(s.Width(420), s.Padding(22), s.Gap(12), s.Radius(16), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 14, Blur: 40, Color: s.RGBA(0, 0, 0, .2)}))
		title, create := "新建歌单", "创建歌单"
		if a.editingPlaylist != 0 {
			title, create = "重命名歌单", "保存名称"
		}
		if a.playlistSong != "" {
			title, create = "添加到歌单", "新建并添加"
		}
		ui.Text(title).Style(s.FontSize(21), s.FontWeight(700))

		if a.playlistSong != "" {
			ui.Text(songTitle(a.playlistSong)).Style(s.SingleLine(true), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			if len(a.playlists) > 0 {
				ui.List(a.playlists, func(v db.Playlist) int64 { return v.ID }, func(item db.Playlist, row ui.ListRow) {
					playlist := item
					added := slices.Contains(playlist.Songs, a.playlistSong)
					detail := fmt.Sprintf("%d 首", len(playlist.Songs))
					if added {
						detail = "已添加"
					}

					collectionRow(playlist.Name, detail, added, func() {
						a.addSongToPlaylist(playlist.ID)
						a.refresh()
					})
				}).Key("playlist-options").Style(s.Width(s.Fill), s.Height(float32(min(5, len(a.playlists)))*38))
			}
		}

		name := bound(&a.playlistName)
		ui.TextInput(name).
			Placeholder("输入新歌单名称").OnSubmit(a.action(a.savePlaylist)).Key("playlist-name").Style(s.Width(s.Fill)).Label("歌单名称").
			AutoFocus()

		if a.playlistError != "" {
			ui.Text(a.playlistError).Style(s.FontSize(12), s.TextColor(s.Hex("#D64560")))
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("取消").OnClick(func() { defer a.refresh(); a.playlistDialog = false })
			ui.PrimaryButton(create).
				Disabled(func() bool { return strings.TrimSpace(name.Get()) == "" }).OnClick(a.action(a.savePlaylist))
		})
	})
}

func collectionRow(name, detail string, disabled bool, action func()) {
	row := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(38), s.Padding(0, 8, 0, 8), s.Radius(7), s.Gap(8), s.Align(s.Center), s.Justify(s.Start)).Label(name).Disabled(disabled)
	if !disabled {
		row.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	row.Children(func() {
		ui.Icon(lucide.ListMusic).Style(s.Width(16), s.Height(16)).Style(s.Shrink(0)).Style(s.TextColor(s.Palette.Accent))
		ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13.5), s.FontWeight(600))
		ui.Text(detail).Style(s.NoShrink(true), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
	})
	row.OnClick(action)
}

func (a *App) pageFavorites() {
	var songs []string
	for _, path := range a.songs {
		if a.favorites[path] {
			songs = append(songs, path)
		}
	}
	a.pageFrame("我喜欢", fmt.Sprintf("共 %d 首", len(songs)), func() {
		if len(songs) > 0 {
			a.playAllButton(songs)
		}
	}, func() {
		if len(songs) == 0 {
			emptyState(lucide.Heart, "还没有喜欢的歌曲", "点击歌曲旁的爱心即可收藏", "浏览歌曲",
				func() { a.router.Push(routeSongs) })
			return
		}

		a.songListWithActions(songs, func(path string) {
			a.selectSong(path, songs)
		}, nil)
	})
}

func (a *App) pagePlaylists(key string) {
	id, _ := strconv.ParseInt(key, 10, 64)
	if i := a.playlistIndex(id); i >= 0 {
		playlist := a.playlists[i]
		a.pageFrame(playlist.Name, fmt.Sprintf("共 %d 首", len(playlist.Songs)), func() {
			if len(playlist.Songs) > 0 {
				a.playAllButton(playlist.Songs)
			}

			songActionButton("rename-playlist", "重命名歌单", lucide.Pencil, 34, s.Palette.Text, false).
				OnClick(func() {
					defer a.refresh()
					a.openPlaylistDialog("")
					a.editingPlaylist, a.playlistName = playlist.ID, playlist.Name
				})
			songActionButton("delete-playlist", "删除歌单", lucide.Trash, 34, s.Palette.Text, false).
				OnClick(func() { defer a.refresh(); a.deletingPlaylist, a.playlistDeleteDialog = playlist.ID, true })
		}, func() {
			if len(playlist.Songs) == 0 {
				emptyState(lucide.ListMusic, "歌单还是空的", "可以从歌曲页添加歌曲", "浏览歌曲",
					func() { a.router.Push(routeSongs) })
				return
			}

			a.songListWithActions(playlist.Songs, func(path string) {
				a.selectSong(path, playlist.Songs)
			}, func(path string) {
				songActionButton("remove-from-playlist", "从歌单移除", lucide.ListMinus, 31, s.Palette.TextMuted, false).
					OnClick(func() { defer a.refresh(); a.removePlaylistSong(playlist.ID, path) })
			})
		})
		return
	}
	a.pageFrame("歌单", fmt.Sprintf("共 %d 个", len(a.playlists)), func() {
		ui.PrimaryButton("新建歌单").OnClick(func() { defer a.refresh(); a.openPlaylistDialog("") })
	}, func() {
		if len(a.playlists) == 0 {
			emptyState(lucide.ListMusic, "还没有歌单", "", "", nil)
			return
		}

		ui.List(a.playlists, func(v db.Playlist) int64 { return v.ID }, func(item db.Playlist, row ui.ListRow) {
			playlist := item

			collectionRow(playlist.Name, fmt.Sprintf("%d 首", len(playlist.Songs)), false, func() {
				a.openPlaylist(playlist.ID)
			})
		}).Key("playlists").Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 28, 12, 28))
	})
}
