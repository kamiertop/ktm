package gui

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jmoiron/sqlx"
	"github.com/kamiertop/ktm/component"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/kamiertop/ktm/internal/library"
)

type testTitleBarWindow struct{}

func (testTitleBarWindow) IsMaximized() bool { return false }
func (testTitleBarWindow) Minimize()         {}
func (testTitleBarWindow) ToggleMaximize()   {}
func (testTitleBarWindow) Close()            {}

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
		data := sample
		if path == track || path == live {
			var tag [128]byte
			copy(tag[:], "TAG")
			copy(tag[3:33], "Tagged Song Title")
			artist := "Example Artist"
			tag[126] = 2
			if path == track {
				artist = " example artist "
				tag[126] = 1
			}
			copy(tag[33:63], artist)
			copy(tag[63:93], "Example Album")
			data = append(slices.Clone(sample), tag[:]...)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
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
	artwork, err := os.ReadFile("../../assets/covers/01-basalt.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "folder.jpg"), artwork, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE library_songs (path TEXT PRIMARY KEY NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO library_songs (path) VALUES (?)`, track); err != nil {
		t.Fatal(err)
	}
	legacy, err := store.Songs()
	if err != nil || !slices.Equal(legacy.Paths, []string{track}) || len(legacy.Tags) != 0 || !legacy.NeedsMetadata {
		t.Fatalf("reloaded legacy library: %+v (%v)", legacy, err)
	}
	if _, err := conn.Exec(`INSERT INTO library_song_artists (path, artist) VALUES (?, ?)`, track, "Example Artist"); err != nil {
		t.Fatal(err)
	}
	legacy, err = store.Songs()
	if err != nil || legacy.Tags[track].Artist != "Example Artist" || !legacy.NeedsMetadata {
		t.Fatalf("existing artist metadata should remain visible while albums are pending: %+v (%v)", legacy, err)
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
	if err := store.ReplaceSongs(t.Context(), []string{track, track}, nil, nil); err == nil {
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
	scanned, err := (&db.DB{DB: reopened}).Songs()
	if err != nil {
		t.Fatal(err)
	}
	songs, tags := scanned.Paths, scanned.Tags
	paths := []string{track, live}
	slices.Sort(paths)
	if !slices.Equal(songs, paths) {
		t.Fatalf("reloaded %q, want %q", songs, paths)
	}
	if scanned.NeedsMetadata || len(tags) != 2 || tags[live].Artist != "Example Artist" ||
		tags[track].Artist != "example artist" || tags[track].Album != "Example Album" ||
		tags[track].Title != "Tagged Song Title" {
		t.Fatalf("reloaded metadata: %+v", scanned)
	}
	app.songs = songs
	app.artists = library.GroupArtists(songs, tags)
	app.albums = library.GroupAlbums(songs, tags)
	app.groupThumbnails = scanned.Covers
	if len(scanned.Covers) != 2 || app.groupCover(routeArtists, app.artists[0].Key) == nil ||
		app.groupCover(routeAlbums, app.albums[0].Key) == nil {
		t.Fatal("artist and album thumbnails failed to reload from the scan")
	}
	app.scanDone = nil
	app.router.Push(routeArtists)
	artists := ui.NewTester(app.reactive(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			component.TitleBar(testTitleBarWindow{}, app.router, nil)
			app.router.View(func(r *ui.Route) { app.route(r) })
		})
	}), 800, 500)
	if len(app.artists) != 1 || !artists.HasText("Example Artist") ||
		artists.HasText("共 1 位") || artists.HasText("2 首") {
		t.Fatalf("artist overview should show one grouped artist without the old headings: %q", artists.Texts())
	}
	if err := artists.Click("网格视图"); err != nil || !artists.HasText("Example Artist") {
		t.Fatalf("could not show the artist grid: %v", err)
	}
	saved, err = config.Load()
	if err != nil || saved.ArtistsView != config.SongsViewGrid || saved.SongsView != config.SongsViewList {
		t.Fatalf("artist view preference did not persist independently: %+v (%v)", saved, err)
	}
	if err := artists.Click("Example Artist"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Example Artist", "试听", "演出", "播放全部"} {
		if !artists.HasText(label) {
			t.Errorf("artist detail does not show %q", label)
		}
	}
	if artists.HasText("共 2 首") {
		t.Fatal("artist detail still shows the song count")
	}
	if err := artists.Click("列表视图"); err != nil || app.cfg.ArtistsView != config.SongsViewList ||
		!artists.HasText("试听") || !artists.HasText("演出") || !artists.HasText("播放全部") {
		t.Fatalf("could not switch the artist detail to the song list: %v", err)
	}
	if err := artists.Click("返回"); err != nil || app.router.Location() != routeArtists || artists.HasText("试听") {
		t.Fatalf("could not return to the artists list: %v", err)
	}
	if err := artists.Click("前进"); err != nil || !artists.HasText("试听") {
		t.Fatalf("could not navigate forward to the artist detail: %v", err)
	}
	home = ui.NewTester(app.pageHome, 800, 500)
	home.Click("歌曲库")
	if app.router.Path() != routeSongs {
		t.Fatal("the home library shortcut did not open the songs page")
	}
	artists.Frame()
	if err := artists.Click("返回"); err != nil || app.router.Query("artist") != "example artist" {
		t.Fatalf("title bar could not navigate from songs to the artist detail: %v", err)
	}
	if err := artists.Click("前进"); err != nil || app.router.Path() != routeSongs {
		t.Fatalf("title bar could not navigate forward to songs: %v", err)
	}
	app.router.Push(routeAlbums)
	artists.Frame()
	if len(app.albums) != 1 || !slices.Equal(app.albums[0].Songs, []string{track, live}) {
		t.Fatalf("album songs should be ordered by track number: %v", app.albums)
	}
	if err := artists.Click("Example Album · Example Artist"); err != nil {
		t.Fatal(err)
	}
	if app.router.Query("album") == "" || !artists.HasText("试听") || !artists.HasText("演出") ||
		!artists.HasText("播放全部") {
		t.Fatal("album detail does not show the album tracks and playback button")
	}
	if err := artists.Click("返回"); err != nil || app.router.Location() != routeAlbums {
		t.Fatalf("could not navigate back to the album grid: %v", err)
	}
	tester := ui.NewTester(app.reactive(app.pageSongs), 800, 500)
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
	app.refresh()
	tester.Frame()
	if tester.HasText("扫描曲库") || tester.HasText("播放全部") {
		t.Fatal("songs empty state offers scanning or playback")
	}
}
