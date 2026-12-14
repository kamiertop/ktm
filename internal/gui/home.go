package gui

import (
	"context"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets"
	"github.com/kamiertop/ktm/assets/lucide"
)

const (
	homeTrackCount = 4
	homeSlideDelay = 4 * time.Second
)

type homeTrack struct {
	path        string
	cover       *ui.Bitmap
	coverLoaded bool
}

func (a *App) refreshHomeTracks(advance bool) {
	if a.cancelHomeCovers != nil {
		a.cancelHomeCovers()
		a.cancelHomeCovers = nil
	}
	picks := make([]homeTrack, 0, min(homeTrackCount, len(a.songs)))
	previous := make(map[string]homeTrack, len(a.homeTracks))
	if advance {
		for _, track := range a.homeTracks {
			previous[track.path] = track
		}
	}
	newCount := min(cap(picks), len(a.songs)-len(previous))
	selected := make(map[int]bool, cap(picks))
	for len(picks) < cap(picks) {
		i := rand.IntN(len(a.songs))
		path := a.songs[i]
		track, wasShown := previous[path]
		if selected[i] || (wasShown && len(picks) < newCount) {
			continue
		}
		selected[i] = true
		track.path = path
		picks = append(picks, track)
	}
	if len(picks) > 1 && slices.EqualFunc(picks, a.homeTracks, func(x, y homeTrack) bool { return x.path == y.path }) {
		picks[0], picks[1] = picks[1], picks[0]
	}
	a.homeTracks = picks
	a.homeSlide++
	if len(picks) == 0 || a.window == nil {
		return
	}

	ctx, cancel := context.WithCancel(a.scanContext)
	a.cancelHomeCovers = cancel
	go func() {
		loaded := slices.Clone(picks)
		for i := range loaded {
			if ctx.Err() != nil {
				return
			}
			if !loaded[i].coverLoaded {
				loaded[i].cover = loadTrackCover(loaded[i].path)
				loaded[i].coverLoaded = true
			}
		}
		a.window.Update(func() {
			if ctx.Err() == nil {
				a.homeTracks = loaded
				if a.homeCovers != nil {
					a.homeCovers.Set(a.homeSlide)
				}
			}
		})
	}()
}

var fallbackCovers = sync.OnceValue(func() []*ui.Bitmap {
	files, _ := assets.HomeCovers.ReadDir("covers")
	covers := make([]*ui.Bitmap, 0, len(files))
	for _, file := range files {
		data, _ := assets.HomeCovers.ReadFile("covers/" + file.Name())
		if cover := decodeCover(data, 640); cover != nil {
			covers = append(covers, cover)
		}
	}
	return covers
})

type coverPlacement struct {
	left, top, width, height, angle float32
	layer                           int
}

var coverLayouts = [homeTrackCount][]coverPlacement{
	{{17, 12, 66, 75, -3, 1}},
	{{8, 12, 53, 75, -4, 2}, {58, 26, 33, 57, 8, 1}},
	{{7, 12, 48, 76, -4, 3}, {60, 10, 31, 47, 7, 1}, {54, 56, 35, 34, -6, 2}},
	{{6, 12, 47, 76, -4, 4}, {55, 11, 26, 47, 6, 1}, {79, 26, 16, 52, 12, 2}, {55, 60, 26, 30, -6, 3}},
}

var homeSlideTransition = ui.Animation{Duration: 620 * time.Millisecond, Ease: ui.EaseInOut}

func (a *App) homeCoverCollage() {
	c := ui.Current()

	if a.homeCovers == nil {
		a.homeCovers = ui.NewSignal(uint64(0))
	}
	width := func() float32 { return c.Size().Get().Width }
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Text("随便听听").Style(s.FontSize(22), s.FontWeight(700))

		stage := ui.Box().Key("home-cover-collage").Style(s.Width(s.Fill), s.Height(func() float32 { return min(500, max(300, width()*0.39)) }), s.Radius(24), s.Overflow(s.Clip), ui.GradientFill(ui.LinearGradient{From: s.Hex("#171329"), To: s.Hex("#0E1528"), Angle: 122}))

		slide := ui.NewSignal(a.homeSlide)
		paused := ui.NewSignal(false)
		hovered := ui.NewSignal(false)
		stage.OnHover(hovered.Set)
		pauseOnKeyboardFocus := func(el ui.Element) {
			el.OnFocus(func(in bool) { paused.Set(in && el.FocusVisible()) })
		}
		advance := func() { a.refreshHomeTracks(true); slide.Set(a.homeSlide) }
		stage.Children(func() {
			background := ui.ButtonBase().Key("next-home-slide").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Radius(24), ui.GradientFill(ui.RadialGradient{
				Center: ui.Point{X: .65, Y: .53},
				Stops:  []ui.GradientStop{{Color: s.Hex("#483366"), At: 0}, {Color: s.Transparent, At: 1}},
			})).Label("下一组歌曲").Disabled(len(a.songs) < 2)
			if len(a.songs) > 1 {
				background.Style(s.Cursor(s.CursorPointer)).OnClick(advance)
				pauseOnKeyboardFocus(background)
			}

			ui.DynamicOn(slide.Get, func(id uint64) {
				// 进出场样式只接受常量，每次切换时取一次窗口宽度。
				distance := ui.Untrack(width)
				ui.Box().Key(id).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill), s.Enter(s.X(distance)), s.Exit(s.X(-distance)), ui.Animate(&ui.Transition{Animation: homeSlideTransition})).PassThrough(true).Children(func() {
					for i, track := range a.homeTracks {
						pauseOnKeyboardFocus(a.homeCoverCard(track, coverLayouts[len(a.homeTracks)-1][i], i))
					}
				})
			})
		})
		visible := stage.InView(ui.InViewOptions{})
		ui.Effect(func() {
			slide.Get()
			if len(a.songs) > 1 && !paused.Get() && !hovered.Get() && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get() && !a.opening {
				ui.OnCleanup(c.After(homeSlideDelay, advance))
			}
		})
	})
}

func (a *App) homeCoverCard(track homeTrack, pos coverPlacement, index int) ui.Element {
	title := songTitle(track.path)
	slide := a.homeSlide
	card := ui.ButtonBase().Key(track.path).Style(s.Position(s.Absolute), s.Left(s.Percent(pos.left)), s.Top(s.Percent(pos.top)), s.Width(s.Percent(pos.width)), s.Height(s.Percent(pos.height)), s.ZIndex(pos.layer), s.Radius(16), s.Overflow(s.Clip), s.Background(s.Hex("#27213D")), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, .26)), s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, .5)})).
		Label(title).Tooltip(title)
	angle := pos.angle

	card.Style(s.Rotate(angle), s.Hover(s.Rotate(angle*.45)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Pose: true}))
	card.Children(func() {
		white := s.Hex("#FFFFFF")
		ui.Dynamic(func() {
			cover := track.cover
			if a.homeCovers.Get() == slide && index < len(a.homeTracks) {
				cover = a.homeTracks[index].cover
			}
			if cover == nil {
				if defaults := fallbackCovers(); len(defaults) > 0 {
					cover = defaults[index%len(defaults)]
				}
			}

			if cover != nil {
				ui.Image(cover).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill))
			}
		})
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), ui.GradientFill(ui.LinearGradient{
			From: s.Transparent, To: s.RGBA(0, 0, 0, .9), Angle: 180, Start: .38, End: 1,
		}))

		ui.Box().Style(s.Position(s.Absolute), s.Top(9), s.Right(9), s.Width(26), s.Height(26), s.Radius(13), s.Background(s.RGBA(0, 0, 0, .48)), s.BorderWidth(1), s.BorderColor(white.Alpha(.24)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(lucide.Play).Style(s.Width(13), s.Height(13)).Style(s.TextColor(white))
		})
		size := float32(14)
		if index == 0 {
			size = 23
		}
		caption := ui.Text(title).Style(s.Position(s.Absolute), s.Left(10), s.Right(10), s.Bottom(10), s.SingleLine(true), s.FontSize(size), s.FontWeight(730), s.TextColor(white))
		if len(a.homeTracks) == 4 && index == 2 {
			caption.Style(s.TextAlign(s.End))
		}
	})
	return card.OnClick(func() { defer a.refresh(); a.playFromSource(track.path, nil) })
}
