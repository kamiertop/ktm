package gui

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jmoiron/sqlx"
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
	tester := ui.NewTester(func(c *ui.Context) {
		a.pageSongs(c)
		a.playlistDialogView(c)
	}, 760, 550)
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
}
