package gui

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/component"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/kamiertop/ktm/internal/library"
	"github.com/kamiertop/ktm/internal/sound"
)

func TestTitleBarSearch(t *testing.T) {
	a := &App{
		router:    ui.NewRouter(routeSongs),
		artists:   []library.Artist{{Key: "夜色", Name: "夜色"}},
		albums:    []library.Album{{Key: "夜色\x00月光", Name: "夜色", Artist: "月光"}},
		playlists: []db.Playlist{{ID: 1, Name: "通勤"}},
		searchTracks: indexSearchTracks([]string{"/music/001 moon.flac"}, map[string]sound.TrackMetadata{
			"/music/001 moon.flac": {Title: "月亮", Artist: "夜色", Album: "夜色"},
		}),
	}
	tester := ui.NewTester(a.reactive(func() {
		a.settingsShortcut()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			component.TitleBar(testTitleBarWindow{}, a.router, a.searchBar, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
			ui.Text("当前页面")
		})
	}), 540, 520)
	tester.Key(ui.Ctrl, ui.KeyF)
	if active, _ := tester.TextInputActive(); !active || a.search.open {
		t.Fatal("Ctrl+F should focus an empty search without opening the popup")
	}
	input, ok := tester.Find("搜索曲库")
	// The search icon and its gap occupy 21 px to the left of the input.
	searchCenter := input.X + (input.W-21)/2
	if !ok || math.Abs(float64(searchCenter-270)) > 1 {
		t.Fatalf("search center = %v, want title bar center at 270", searchCenter)
	}
	tester.Type("夜色")
	if len(a.search.results) != 3 || a.search.results[0].kind != searchArtist || !tester.HasText("月亮") {
		t.Fatalf("unexpected search matches: %+v", a.search.results)
	}
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	if a.router.Path() != routeAlbums || a.router.Query("album") != "夜色\x00月光" || a.search.open {
		t.Fatalf("keyboard selection did not open the album: %q open=%t query=%q", a.router.Location(), a.search.open, a.router.Query("album"))
	}

	tester.Key(ui.Ctrl, ui.KeyF)
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("通勤")
	if err := tester.Click("通勤"); err != nil {
		t.Fatal(err)
	}
	if a.router.Path() != routePlaylists || a.router.Query("id") != "1" || !a.playlistsExpanded || a.search.open {
		t.Fatalf("clicking the playlist did not open it: %q", a.router.Location())
	}

	tester.Key(ui.Ctrl, ui.KeyF)
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("MOON 夜色")
	if len(a.search.results) != 1 || a.search.results[0].target != "/music/001 moon.flac" {
		t.Fatalf("filename and metadata search returned %+v", a.search.results)
	}
	tester.Key(0, ui.KeyEscape)
	if a.search.open {
		t.Fatal("Escape did not dismiss title-bar search")
	}
	if err := tester.Click("搜索曲库"); err != nil || !a.search.open {
		t.Fatalf("clicking the input did not reopen search: %v", err)
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("no matching music")
	if !tester.HasText("没有找到匹配的结果") {
		t.Fatal("a non-empty query with no matches should show feedback")
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	if a.search.open || tester.HasText("没有找到匹配的结果") {
		t.Fatal("clearing the query should close the results popup")
	}
	tester.Type("通勤")
	tester.Key(ui.Ctrl, ui.KeyP)
	if a.router.Path() != routeSettings || a.search.open {
		t.Fatal("Ctrl+P should open settings and dismiss search")
	}
	if err := tester.Click("返回"); err != nil || a.router.Path() != routePlaylists {
		t.Fatalf("settings shortcut did not preserve navigation history: %v", err)
	}
	if writes := tester.OwnedWrites(); len(writes) > 0 {
		t.Errorf("signal writes during construction: %v", writes)
	}
	if reads := tester.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if effects := tester.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
	if memos := tester.DisposedMemos(); len(memos) > 0 {
		t.Errorf("disposed memo reads: %v", memos)
	}
}

func TestSearchKeyboardNavigationAndScrolling(t *testing.T) {
	artists := make([]library.Artist, 10)
	for i := range artists {
		name := "夜色-" + string(rune('A'+i))
		artists[i] = library.Artist{Key: name, Name: name}
	}
	a := &App{
		router:  ui.NewRouter(routeSongs),
		artists: artists,
	}
	tester := ui.NewTester(a.reactive(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			component.TitleBar(testTitleBarWindow{}, a.router, a.searchBar)
			ui.Text("当前页面")
		})
	}), 540, 520)

	tester.Key(ui.Ctrl, ui.KeyF)
	tester.Type("夜色")
	first, ok0 := tester.Find("夜色-A")
	second, ok1 := tester.Find("夜色-B")
	if !ok0 || !ok1 {
		t.Fatalf("missing initial search rows: %v", tester.Texts())
	}
	sample := func(r ui.Rect) any { return tester.Image().At(int(r.X+r.W-4), int(r.Y+r.H/2)) }
	selectedColor, unselectedColor := sample(first), sample(second)
	if selectedColor == unselectedColor {
		t.Fatal("selected first row should differ visually from unselected second row")
	}

	tester.Key(0, ui.KeyDown)
	if sample(first) != unselectedColor || sample(second) != selectedColor {
		t.Fatal("moving selection down should highlight the second row and clear the first")
	}
	for range 8 {
		tester.Key(0, ui.KeyDown)
	}
	if a.search.selected != 9 || !tester.HasText("夜色-J") {
		t.Fatalf("scrolling down did not reveal the last result: selected=%d texts=%v", a.search.selected, tester.Texts())
	}
	for range 9 {
		tester.Key(0, ui.KeyUp)
	}
	if a.search.selected != 0 || !tester.HasText("夜色-A") {
		t.Fatalf("scrolling up did not reveal the first result: selected=%d texts=%v", a.search.selected, tester.Texts())
	}
	if writes := tester.OwnedWrites(); len(writes) > 0 {
		t.Errorf("signal writes during construction: %v", writes)
	}
	if reads := tester.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if effects := tester.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
	if memos := tester.DisposedMemos(); len(memos) > 0 {
		t.Errorf("disposed memo reads: %v", memos)
	}
}
