package gui

import (
	"math"
	"testing"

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
	tester := ui.NewTester(func(c *ui.Context) {
		a.settingsShortcut(c)
		ui.Column(c).Fill().Children(func() {
			component.TitleBar(c, testTitleBarWindow{}, a.router, a.searchBar, func(c *ui.Context) {
				ui.Box(c).Size(32, 32)
			})
			ui.Text(c, "当前页面")
		})
	}, 540, 520)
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
		t.Fatalf("keyboard selection did not open the album: %q", a.router.Location())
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
}
