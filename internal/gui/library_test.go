package gui

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jmoiron/sqlx"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/kamiertop/ktm/internal/library"
)

func TestScanAndDisplaySongs(t *testing.T) {
	t.Setenv("TURSO_GO_CACHE_DIR", t.TempDir())
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "live")
	hidden := filepath.Join(root, ".hidden")
	for _, dir := range []string{nested, hidden} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	sample, err := os.ReadFile("../sound/testdata/tone.mp3")
	if err != nil {
		t.Fatal(err)
	}
	track := filepath.Join(root, "试听.MP3")
	live := filepath.Join(nested, "演出.mp3")
	private := filepath.Join(hidden, "隐藏.mp3")
	for _, path := range []string{track, live, private, filepath.Join(root, "cover.jpg")} {
		if err := os.WriteFile(path, sample, 0600); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		dirs []string
		opts library.ScanOptions
		want []string
	}{
		{"top level", []string{root}, library.ScanOptions{}, []string{track}},
		{"recursive and overlapping", []string{root, nested}, library.ScanOptions{Subdirs: true}, []string{track, live}},
		{"include hidden", []string{root}, library.ScanOptions{Subdirs: true, Hidden: true}, []string{track, live, private}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			paths, err := library.Scan(t.Context(), tc.dirs, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			slices.Sort(tc.want)
			if !slices.Equal(paths, tc.want) {
				t.Fatalf("scanned %q, want %q", paths, tc.want)
			}
		})
	}

	dbPath := filepath.Join(t.TempDir(), "library.db")
	conn, err := sqlx.Open("turso", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := &db.DB{DB: conn}
	if _, err := store.Songs(); err != nil {
		t.Fatal(err)
	}
	dirFlag := flag.Lookup("dir").Value
	previousDir := dirFlag.String()
	if err := dirFlag.Set(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dirFlag.Set(previousDir) })

	app := &App{cfg: config.Default(), db: store, scanContext: t.Context(), router: ui.NewRouter(routeHome)}
	home := ui.NewTester(app.pageHome, 800, 500)
	if !home.HasText("选择音乐目录") {
		t.Fatal("home has no entry to choose the first music directory")
	}
	app.addMusicDirs(nil)
	if len(app.cfg.MusicDirs) != 0 || app.scanDone != nil {
		t.Fatal("canceling the chooser changed the library")
	}
	app.addMusicDirs([]string{root, root})
	if app.scanDone == nil {
		t.Fatal("adding a directory did not start a scan")
	}
	<-app.scanDone
	saved, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(saved.MusicDirs, []string{root}) {
		t.Fatalf("saved directories = %q, want only %q", saved.MusicDirs, root)
	}
	if err := store.ReplaceSongs(t.Context(), []string{track, track}); err == nil {
		t.Fatal("duplicate paths should fail the replacement")
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := sqlx.Open("turso", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	songs, err := (&db.DB{DB: reopened}).Songs()
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{track, live}
	slices.Sort(paths)
	if !slices.Equal(songs, paths) {
		t.Fatalf("reloaded %q, want %q", songs, paths)
	}
	app.songs = songs
	app.scanDone = nil
	home.Frame()
	home.Click("歌曲库")
	if app.router.Path() != routeSongs {
		t.Fatal("the home library shortcut did not open the songs page")
	}
	tester := ui.NewTester(app.pageSongs, 800, 500)
	for _, label := range []string{"共 2 首", "试听", "演出", "播放全部"} {
		if !tester.HasText(label) {
			t.Errorf("songs page does not show %q", label)
		}
	}
	if err := tester.Click("网格视图"); err != nil {
		t.Fatal(err)
	}
	if app.cfg.SongsView != config.SongsViewGrid || !tester.HasText("试听") || !tester.HasText("演出") {
		t.Fatal("switching to the grid lost the songs")
	}
	saved, err = config.Load()
	if err != nil || saved.SongsView != config.SongsViewGrid {
		t.Fatalf("grid preference did not persist: %+v (%v)", saved, err)
	}
	if err := tester.Click("列表视图"); err != nil {
		t.Fatal(err)
	}
	if app.cfg.SongsView != config.SongsViewList {
		t.Fatal("could not switch back to the list")
	}
	if tester.HasText("扫描曲库") {
		t.Fatal("songs toolbar still offers a scan")
	}
	app.songs = nil
	tester.Frame()
	if tester.HasText("扫描曲库") || tester.HasText("播放全部") {
		t.Fatal("songs empty state offers scanning or playback")
	}
}
