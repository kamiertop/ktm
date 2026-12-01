package gui

import (
	"context"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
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
		a.post(func() {
			if ctx.Err() == nil {
				a.homeTracks = loaded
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

var homeSlideTransition = ui.ElementTransition{
	Duration: 620 * time.Millisecond,
	Ease:     ui.EaseInOut,
	Enter:    &ui.Motion{XPercent: 100, Opacity: 1},
	Exit:     &ui.Motion{XPercent: -100, Opacity: 1},
}

func (a *App) homeCoverCollage(c *ui.Context) {
	width, _ := c.Size()
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Text(c, "随便听听").FontSize(22).FontWeight(700)
		stage := ui.Box(c.Key("home-cover-collage")).FillWidth().Height(min(500, max(300, width*0.39))).
			Radius(24).Clip().Gradient(ui.Hex("#171329"), ui.Hex("#0E1528"), 122)
		next := ui.Local(stage, "next-slide", func() time.Time { return time.Time{} })
		keyboardFocus := false
		stage.Children(func() {
			background := ui.ButtonBase(c.Key("next-home-slide")).Absolute().Left(0).Top(0).Fill().Radius(24).
				RadialGradient(ui.RadialGradient{
					Center: ui.Point{X: .65, Y: .53},
					Stops:  []ui.GradientStop{{Color: ui.Hex("#483366"), At: 0}, {Color: ui.Transparent, At: 1}},
				}).Label("下一组歌曲").Disabled(len(a.songs) < 2)
			if len(a.songs) > 1 {
				background.Cursor(ui.CursorPointer).OnClick(func() {
					*next = time.Time{}
					a.refreshHomeTracks(true)
				})
				keyboardFocus = background.FocusVisible()
			}
			ui.Box(c.Key(a.homeSlide)).Absolute().Left(0).Top(0).Fill().PassThrough().Transition(homeSlideTransition).Children(func() {
				for i, track := range a.homeTracks {
					card := a.homeCoverCard(c, track, coverLayouts[len(a.homeTracks)-1][i], i)
					if card.FocusVisible() {
						keyboardFocus = true
					}
				}
			})
		})
		a.scheduleHomeSlide(c, stage, next, keyboardFocus)
	})
}

func (a *App) scheduleHomeSlide(c *ui.Context, stage ui.Element, next *time.Time, keyboardFocus bool) {
	hovered := stage.Hovered()
	if len(a.songs) < 2 || !stage.InView() || !c.WindowActive() || c.WindowHidden() || hovered || keyboardFocus || a.opening {
		*next = time.Time{}
		return
	}
	now := c.Now()
	if next.IsZero() {
		*next = now.Add(homeSlideDelay)
	} else if !now.Before(*next) {
		a.refreshHomeTracks(true)
		*next = now.Add(homeSlideDelay)
		c.Invalidate()
	}
	c.After(next.Sub(now))
}

func (a *App) homeCoverCard(c *ui.Context, track homeTrack, pos coverPlacement, index int) ui.Element {
	title := songTitle(track.path)
	cover := track.cover
	if cover == nil {
		if defaults := fallbackCovers(); len(defaults) > 0 {
			cover = defaults[index%len(defaults)]
		}
	}
	card := ui.ButtonBase(c.Key(track.path)).Absolute().
		LeftPercent(pos.left).TopPercent(pos.top).WidthPercent(pos.width).HeightPercent(pos.height).
		ZIndex(pos.layer).Radius(16).Clip().Background(ui.Hex("#27213D")).
		Border(1, ui.RGBA(255, 255, 255, .26)).Shadow(0, 12, 24, 0, ui.RGBA(0, 0, 0, .5)).
		Label(title).Tooltip(title)
	angle := pos.angle
	if card.Hovered() {
		angle *= .45
	}
	card.Rotate(card.Animate("rotation", angle, 160*time.Millisecond))
	card.Children(func() {
		white := ui.Hex("#FFFFFF")
		if cover != nil {
			ui.Image(c, cover).Absolute().Left(0).Top(0).Fill().Fit(ui.Cover)
		}
		ui.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).
			LinearGradient(ui.LinearGradient{
				From: ui.Transparent, To: ui.RGBA(0, 0, 0, .9), Angle: 180, Start: .38, End: 1,
			})
		ui.Box(c).Absolute().Top(9).Right(9).Size(26, 26).Radius(13).
			Background(ui.RGBA(0, 0, 0, .48)).Border(1, white.Alpha(.24)).Center().Children(func() {
			components.Icon(c, lucide.Play).Size(13, 13).TextColor(white)
		})
		size := float32(14)
		if index == 0 {
			size = 23
		}
		caption := ui.Text(c, title).Absolute().Left(10).Right(10).Bottom(10).
			SingleLine().FontSize(size).FontWeight(730).TextColor(white)
		if len(a.homeTracks) == 4 && index == 2 {
			caption.TextAlign(ui.End)
		}
	})
	return card.OnClick(func() { a.playFromSource(track.path, nil) })
}
