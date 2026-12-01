package gui

import (
	"flag"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/sound"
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
