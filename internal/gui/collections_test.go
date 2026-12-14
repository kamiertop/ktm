package gui

import (
	"path/filepath"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jmoiron/sqlx"
	"github.com/kamiertop/ktm/component"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/db"
)

func TestSongActionsSaveFavoritesAndPlaylists(t *testing.T) {
	t.Setenv("TURSO_GO_CACHE_DIR", t.TempDir())
	conn, err := sqlx.Open("turso", filepath.Join(t.TempDir(), "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := &db.DB{DB: conn}
	favorites, playlists, err := store.Collections()
	if err != nil {
		t.Fatal(err)
	}
	a := &App{cfg: config.Default(), db: store, favorites: favorites, playlists: playlists, songs: []string{"first.mp3"}}
	tester := ui.NewTester(a.reactive(func() {
		a.pageSongs()
		a.playlistDialogView()
	}), 760, 550)
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("喜欢")
	click("下一首播放")
	if next := a.adjacentTrack(1); next != "first.mp3" || !a.favorites["first.mp3"] {
		t.Fatalf("actions did not add a favorite or queue the song: %v %v", a.favorites, a.upNext)
	}
	click("添加到歌单")
	tester.Type("通勤")
	click("新建并添加")
	if a.playlistDialog || len(a.playlists) != 1 || !slices.Equal(a.playlists[0].Songs, []string{"first.mp3"}) {
		t.Fatalf("creating a playlist did not save the song: %+v, %s", a.playlists, a.playlistError)
	}
	a.songs = []string{"second.mp3"}
	a.refresh()
	tester.Frame()
	click("添加到歌单")
	click("通勤")

	favorites, playlists, err = store.Collections()
	if err != nil {
		t.Fatal(err)
	}
	if !favorites["first.mp3"] || len(playlists) != 1 || !slices.Equal(playlists[0].Songs, []string{"first.mp3", "second.mp3"}) {
		t.Fatalf("reloaded favorites %v and playlists %+v", favorites, playlists)
	}

	a.router = ui.NewRouter(routeSongs)
	a.songs = []string{"first.mp3", "second.mp3", "third.mp3"}
	a.playlistsExpanded = false
	tester = ui.NewTester(a.reactive(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.sidebar()
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				component.TitleBar(testTitleBarWindow{}, a.router, nil)
				a.router.View(func(r *ui.Route) { a.route(r) })
			})
		})
		a.playlistDialogView()
		a.playlistDeleteView()
	}), 900, 600)
	click("喜欢")
	if !tester.HasText("first") || tester.HasText("second") || !tester.HasText("播放全部") {
		t.Fatalf("favorites should show only liked tracks: %q", tester.Texts())
	}
	click("取消喜欢")
	if !tester.HasText("还没有喜欢的歌曲") {
		t.Fatal("unliking the last track should show the empty state")
	}
	if tester.HasText("通勤") {
		t.Fatal("playlist child should be hidden while collapsed")
	}
	click("展开歌单")
	click("通勤")
	if a.router.Query("id") == "" || !tester.HasText("first") || !tester.HasText("second") {
		t.Fatalf("playlist sidebar entry did not open the detail: %q", tester.Texts())
	}
	a.setPlaybackSource(a.playlists[0].Songs)
	a.track = "first.mp3"
	a.upNext = nil
	if next := a.adjacentTrack(1); next != "second.mp3" {
		t.Fatalf("playlist next track = %q", next)
	}
	a.track = "second.mp3"
	if next := a.adjacentTrack(1); next != "" {
		t.Fatalf("playlist leaked into the whole library: next = %q", next)
	}
	click("返回")
	if a.router.Path() != routeFavorites {
		t.Fatal("playlist detail was not recorded in history")
	}
	click("前进")
	click("从歌单移除")
	if !slices.Equal(a.playlists[0].Songs, []string{"second.mp3"}) {
		t.Fatalf("could not remove a track from the playlist: %v", a.playlists)
	}
	click("重命名歌单")
	a.playlistName = "夜间通勤"
	a.refresh()
	tester.Frame()
	click("保存名称")
	favorites, playlists, err = store.Collections()
	if err != nil || len(favorites) != 0 || len(playlists) != 1 || playlists[0].Name != "夜间通勤" ||
		!slices.Equal(playlists[0].Songs, []string{"second.mp3"}) {
		t.Fatalf("reloaded favorites %v and playlists %+v (%v)", favorites, playlists, err)
	}
	click("删除歌单")
	click("取消")
	if len(a.playlists) != 1 {
		t.Fatal("canceling the delete removed the playlist")
	}
	click("删除歌单")
	click("确认删除")
	_, playlists, err = store.Collections()
	if err != nil || len(playlists) != 0 || a.router.Location() != routePlaylists {
		t.Fatalf("playlist deletion did not persist: %+v (%v)", playlists, err)
	}
}
