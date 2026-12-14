package gui

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/sound"
)

func TestViewSignalDependencies(t *testing.T) {
	a := &App{cfg: config.Default(), router: ui.NewRouter(routeHome), songs: []string{"one.mp3", "two.mp3"}}
	a.refreshHomeTracks(false)
	tester := ui.NewTester(a.reactive(func() {
		a.themeSwitch()
		a.router.View(a.route)
		a.playerBar()
	}), 900, 640)
	tester.Resize(1100, 720)
	for _, location := range []string{routeArtists, routeArtists + "?artist=test", routeAlbums + "?album=test", routePlaylists + "?id=1"} {
		a.router.Push(location)
		tester.Frame()
	}
	tester.SetDark(true)
	if writes := tester.OwnedWrites(); len(writes) > 0 {
		t.Errorf("signal writes during construction: %v", writes)
	}
	if reads := tester.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if effects := tester.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}

func TestToastOutsideViewConstruction(t *testing.T) {
	a := &App{}
	a.notify("启动提示")
	tester := ui.NewTester(a.reactive(func() {
		ui.Button("提示").OnClick(func() { a.notify("播放提示") })
	}), 640, 480)
	if !tester.HasText("启动提示") {
		t.Fatalf("missing initial toast: %v", tester.Texts())
	}
	if err := tester.Click("提示"); err != nil {
		t.Fatal(err)
	}
	if a.toast != "" {
		t.Fatal("displayed notification was left pending")
	}
	if !tester.HasText("播放提示") {
		t.Fatalf("missing event toast: %v", tester.Texts())
	}
	if writes := tester.OwnedWrites(); len(writes) > 0 {
		t.Errorf("signal writes during construction: %v", writes)
	}
}

func TestPlayerProgressPollReactivity(t *testing.T) {
	tone := filepath.Join("..", "sound", "testdata", "tone.mp3")
	t.Run("updates position", func(t *testing.T) {
		session, err := sound.OpenAt(tone, systemOutput, 0, 200*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		defer session.Close()

		a := &App{
			cfg:      config.Default(),
			songs:    []string{"tone.mp3"},
			track:    "tone.mp3",
			session:  session,
			ready:    true,
			duration: time.Minute,
		}
		tester := ui.NewTester(a.reactive(a.playerBar), 650, playerBarHeight)
		if a.position == 0 {
			t.Fatal("initial progress poll did not read session position")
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
	})

	t.Run("refreshes discovered duration", func(t *testing.T) {
		session, err := sound.OpenAt(tone, systemOutput, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer session.Close()

		a := &App{
			cfg:     config.Default(),
			songs:   []string{"tone.mp3"},
			track:   "tone.mp3",
			session: session,
			ready:   true,
		}
		tester := ui.NewTester(a.reactive(a.playerBar), 650, playerBarHeight)
		if a.duration <= 0 {
			t.Fatalf("initial progress poll did not discover session duration: %v", a.duration)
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
	})
}
