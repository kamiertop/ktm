package gui

import (
	"flag"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/sound"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

func TestPlayerBarDoesNotFlashWhileChangingTracks(t *testing.T) {
	a := &App{
		cfg: config.Default(), songs: []string{"a", "b", "c"},
		track: "b", trackTitle: "当前歌曲", trackArtist: "测试歌手",
		session: &sound.Player{}, ready: true,
		position: 30 * time.Second, duration: time.Minute,
		nextProgress: time.Now().Add(time.Hour),
	}
	tester := ui.NewTesterWith(a.playerBar, 650, playerBarHeight, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	before := slices.Clone(tester.Image().Pix)
	a.opening = true
	tester.Frame()
	if !slices.Equal(before, tester.Image().Pix) {
		t.Fatal("the player bar changed appearance while opening a track")
	}
	a.finishPlayback()
	tester.Frame()
	if !slices.Equal(before, tester.Image().Pix) {
		t.Fatal("the old track disappeared before the next one was ready")
	}
}

func TestPlayerButtonSpaceShowsPressAndClicksOnRelease(t *testing.T) {
	a := &App{}
	clicks := 0
	tester := ui.NewTester(func(c *ui.Context) {
		a.playerButton(c, "play", lucide.Play, "播放", playerPrimary, false, func() { clicks++ })
	}, 100, 60)
	tester.Key(0, ui.KeyTab)
	button, ok := tester.Find("播放")
	if !ok || !tester.Focused("播放") {
		t.Fatal("Tab should focus the play button")
	}
	x, y := int(button.X)+8, int(button.Y+button.H/2)
	before := tester.Image().At(x, y)
	tester.KeyDown(ui.KeySpace)
	tester.KeyRepeat(0, ui.KeySpace)
	if clicks != 0 || tester.Image().At(x, y) == before {
		t.Fatal("holding Space should show the pressed color without clicking")
	}
	tester.KeyUp(ui.KeySpace)
	if clicks != 1 || tester.Image().At(x, y) != before {
		t.Fatal("releasing Space should click once and restore the button color")
	}
}

func TestPlayerProgressSeeksOnRelease(t *testing.T) {
	var seeks []time.Duration
	position := 10 * time.Second
	tester := ui.NewTester(func(c *ui.Context) {
		playerProgress(c, position, time.Minute, true, func(to time.Duration) {
			seeks = append(seeks, to)
			position = to
		})
	}, 440, 54)
	slider, ok := tester.Find("播放进度")
	if !ok {
		t.Fatal("missing progress slider")
	}
	y := slider.Y + slider.H/2
	tester.Press(slider.X+slider.W*.25, y)
	tester.Move(slider.X+slider.W*.75, y)
	if len(seeks) != 0 {
		t.Fatal("progress drag sought before release")
	}
	tester.Release(slider.X+slider.W*.75, y)
	if len(seeks) != 1 || seeks[0] < 42*time.Second || seeks[0] > 48*time.Second {
		t.Fatalf("seeks = %v, want one seek at roughly 45 seconds", seeks)
	}
	tester.Key(0, ui.KeyHome)
	if len(seeks) != 2 || seeks[1] != 0 {
		t.Fatalf("seeks = %v, keyboard Home should seek to the beginning", seeks)
	}
}

func TestPlayerTrackNavigation(t *testing.T) {
	a := &App{cfg: config.Default(), songs: []string{"a", "b", "c"}, track: "b"}
	a.cfg.PlayMode = "repeat_one"
	if a.adjacentTrack(-1) != "a" || a.adjacentTrack(1) != "c" {
		t.Fatal("manual navigation should still reach neighbours while repeat-one is active")
	}
	a.track = "c"
	if a.adjacentTrack(1) != "" {
		t.Fatal("the last track should not wrap in the default order")
	}
	a.cfg.PlayMode = "repeat_all"
	if a.adjacentTrack(1) != "a" {
		t.Fatal("repeat-all should wrap after the last track")
	}
}

func TestPlayNextOverridesQueueAndAvoidsDuplicates(t *testing.T) {
	a := &App{cfg: config.Default(), songs: []string{"a", "b", "c"}, track: "a"}
	a.queueNextTrack("c")
	a.queueNextTrack("b")
	a.queueNextTrack("c")
	if !slices.Equal(a.upNext, []string{"c", "b"}) || a.adjacentTrack(1) != "c" {
		t.Fatalf("up next = %v", a.upNext)
	}
	a.removeQueuedTrack("c")
	if a.adjacentTrack(1) != "b" {
		t.Fatal("consuming the first request did not advance the queued songs")
	}
}

func TestPlayerQueueShowsUpcomingTracks(t *testing.T) {
	a := &App{
		cfg: config.Default(), songs: []string{"outside.mp3"},
		playbackSource: []string{"previous.mp3", "now.mp3", "later.mp3"},
		track:          "now.mp3", trackTitle: "当前曲目",
		upNext: []string{"manual.mp3"},
	}
	tester := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Spacer(c)
			a.playerBar(c)
		})
	}, 540, 600)
	if err := tester.Click("播放列表"); err != nil {
		t.Fatal(err)
	}
	manual, hasManual := tester.Find("manual")
	later, hasLater := tester.Find("later")
	button, hasButton := tester.Find("播放列表")
	if !hasManual || !hasLater || !hasButton || manual.Y >= later.Y || later.Y >= button.Y ||
		!tester.HasText("当前歌曲") || tester.HasText("outside") || tester.HasText("previous") {
		t.Fatalf("unexpected queue panel: %q", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	if a.playQueueOpen || tester.HasText("接下来播放") {
		t.Fatal("Escape did not dismiss the playback list")
	}
	a.track = ""
	a.upNext, a.playbackSource, a.songs = nil, nil, nil
	tester.Frame()
	if err := tester.Click("播放列表"); err != nil || !tester.HasText("暂无待播放歌曲") {
		t.Fatalf("missing empty playback list: %v", err)
	}
}

func TestPlaybackResumesAfterTracksOutsideSource(t *testing.T) {
	a := &App{
		cfg: config.Default(), track: "album-2",
		playbackSource: []string{"album-1", "album-2", "album-3"},
		upNext:         []string{"manual-1", "manual-2"},
	}
	if got := a.automaticQueueTail(); !slices.Equal(got, []string{"album-3"}) {
		t.Fatalf("upcoming album tracks = %q, want album-3", got)
	}
	for _, path := range []string{"manual-1", "manual-2"} {
		if next := a.adjacentTrack(1); next != path {
			t.Fatalf("next manual track = %q, want %q", next, path)
		}
		a.removeQueuedTrack(path)
		a.notePlayedTrack(path)
	}
	if next := a.adjacentTrack(1); next != "album-3" {
		t.Fatalf("next after manual tracks = %q, want album-3", next)
	}
	if previous := a.adjacentTrack(-1); previous != "album-2" {
		t.Fatalf("previous after a manual track = %q, want album-2", previous)
	}
	a.notePlayedTrack("album-3")
	if next := a.adjacentTrack(1); next != "" || a.resumeAfterTrack != "" {
		t.Fatal("the album should finish once its last track plays")
	}
}

func TestAutomaticQueueTailUsesPlaybackOrder(t *testing.T) {
	a := &App{
		cfg: config.Default(), songs: []string{"a", "b", "c", "d"},
		track: "a", upNext: []string{"c"},
	}
	if got := a.automaticQueueTail(); !slices.Equal(got, []string{"d"}) {
		t.Fatalf("queue after manual track = %q", got)
	}
	a.cfg.PlayMode = "shuffle"
	a.shuffledSongs = []string{"b", "d", "a", "c"}
	if got := a.automaticQueueTail(); !slices.Equal(got, []string{"b", "d", "a"}) {
		t.Fatalf("wrapped shuffle queue = %q", got)
	}
	a.cfg.PlayMode = "repeat_one"
	if got := a.automaticQueueTail(); len(got) != 0 {
		t.Fatalf("repeat-one shows automatic successors: %q", got)
	}
}

func TestPlayerModeButtonsUseTheCurrentQueue(t *testing.T) {
	dir := flag.Lookup("dir").Value
	previousDir := dir.String()
	if err := dir.Set(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dir.Set(previousDir) })

	a := &App{cfg: config.Default()}
	tester := ui.NewTester(a.playerControls, 260, 55)
	button, ok := tester.Find("随机播放")
	if !ok {
		t.Fatal("missing shuffle button")
	}
	tester.ClickAt(button.X+button.W/2, button.Y+button.H/2)
	if a.cfg.PlayMode != "sequence" {
		t.Fatal("shuffle should be disabled when the queue is empty")
	}

	a.songs = []string{"a", "b", "c", "d"}
	a.track = "b"
	tester.Frame()
	if err := tester.Click("随机播放"); err != nil {
		t.Fatal(err)
	}
	if a.cfg.PlayMode != "shuffle" || len(a.shuffledSongs) != len(a.songs) || a.shuffledSongs[0] != "b" {
		t.Fatalf("unexpected shuffle queue %v in %q mode", a.shuffledSongs, a.cfg.PlayMode)
	}
	var visited []string
	for range len(a.songs) {
		previous := a.track
		visited = append(visited, previous)
		a.track = a.adjacentTrack(1)
		if a.adjacentTrack(-1) != previous {
			t.Fatal("previous should reverse the shuffle queue")
		}
	}
	slices.Sort(visited)
	if !slices.Equal(visited, a.songs) {
		t.Fatalf("shuffled playback visited %v, want %v", visited, a.songs)
	}
	if err := tester.Click("列表循环"); err != nil {
		t.Fatal(err)
	}
	a.track = "d"
	if a.cfg.PlayMode != "repeat_all" || a.adjacentTrack(1) != "a" {
		t.Fatal("list repeat should follow the library order and wrap to the first song")
	}
	cfg, err := config.Load()
	if err != nil || cfg.PlayMode != "repeat_all" {
		t.Fatalf("list repeat setting was not saved: %v (error: %v)", cfg, err)
	}
}
