package gui

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
)

func TestHomeCollageAdvancesAndPausesOnHover(t *testing.T) {
	a := &App{cfg: config.Default(), router: ui.NewRouter(routeHome)}
	for i := range 8 {
		a.songs = append(a.songs, fmt.Sprintf("/music/song-%d.mp3", i))
	}
	a.refreshHomeTracks(false)
	first := slices.Clone(a.homeTracks)
	tester := ui.NewTesterWith(a.pageHome, 600, 440, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tester.SetWindowActive(false)
	tester.SetWindowActive(true)
	tester.Advance(homeSlideDelay - 50*time.Millisecond)
	if a.homeSlide != 1 {
		t.Fatal("collage advanced before the full interval")
	}
	tester.Advance(50 * time.Millisecond)
	if a.homeSlide != 2 {
		t.Fatalf("collage advanced to slide %d, want 2", a.homeSlide)
	}
	for _, pick := range a.homeTracks {
		if slices.Contains(first, pick) {
			t.Fatalf("song %q was repeated despite having enough other songs", pick.path)
		}
	}
	tester.Advance(homeSlideTransition.Duration)
	card, ok := tester.Find(songTitle(a.homeTracks[0].path))
	if !ok {
		t.Fatal("could not find the lead cover")
	}
	tester.MoveTo(ui.Point{X: card.X + card.W/2, Y: card.Y + card.H/2})
	tester.Advance(2 * homeSlideDelay)
	if a.homeSlide != 2 {
		t.Fatal("collage advanced while a cover was hovered")
	}
	tester.MoveTo(ui.Point{X: 1, Y: 1})
	tester.Advance(homeSlideDelay)
	if a.homeSlide != 3 {
		t.Fatalf("collage reached slide %d after leaving the covers, want 3", a.homeSlide)
	}

	tester.SetWindowActive(false)
	tester.Advance(2 * homeSlideDelay)
	if a.homeSlide != 3 {
		t.Fatal("collage advanced in an inactive window")
	}
}

func TestHomeCollageBackgroundClickAdvances(t *testing.T) {
	a := &App{
		cfg: config.Default(), router: ui.NewRouter(routeHome),
		songs: []string{"/music/first.mp3", "/music/second.mp3"},
	}
	a.refreshHomeTracks(false)
	tester := ui.NewTesterWith(a.pageHome, 600, 440, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	background, ok := tester.Find("下一组歌曲")
	if !ok {
		t.Fatal("missing carousel background button")
	}
	tester.ClickAt(ui.Point{X: background.X + 16, Y: background.Y + 16})
	if a.homeSlide != 2 {
		t.Fatal("clicking an empty part of the background did not advance")
	}
	tester.MoveTo(ui.Point{X: 1, Y: 1})
	tester.SetWindowActive(false)
	tester.SetWindowActive(true)
	tester.Advance(homeSlideDelay)
	if a.homeSlide != 3 {
		t.Fatalf("carousel stayed paused after a pointer click on the background: slide=%d", a.homeSlide)
	}
	lead := songTitle(a.homeTracks[0].path)
	a.quitting = true // Keep the click from opening the native audio backend.
	if err := tester.Click(lead); err != nil {
		t.Fatal(err)
	}
	if a.homeSlide != 3 {
		t.Fatal("clicking a cover also advanced the carousel")
	}
}
