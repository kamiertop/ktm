package gui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
)

const playQueueRowHeight = 34

func (a *App) playQueueButton() {
	open := bound(&a.playQueueOpen)
	button := ui.ButtonBase().Key("play-queue").Style(
		s.Width(34), s.Height(34), s.NoShrink(true), s.Radius(17),
		s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.When(open, s.Background(s.Palette.Accent.Alpha(.16)), s.TextColor(s.Palette.Accent), s.Hover()),
	).Label("播放列表").Tooltip("播放列表")
	button.Children(func() {
		ui.Icon(lucide.ListMusic).Style(s.Width(17), s.Height(17))
	})
	button.OnClick(func() {
		open.Set(!open.Peek())
	})

	ui.PopoverBase(button, open, func(panel ui.Element) {
		panel.Style(
			s.Attach(s.AnchorTopEnd, s.AnchorBottomEnd), s.Margin(0, 0, 8, 0),
			s.Width(326), s.Padding(12), s.Gap(8), s.Radius(13),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, .20)}),
		)
		a.playQueuePanel(open)
	})
}

func (a *App) playQueuePanel(open *ui.Signal[bool]) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text("播放列表").Style(s.FontSize(16), s.FontWeight(700))
		ui.Spacer()
		songActionButton("close-queue", "关闭播放列表", lucide.X, 28, s.Palette.TextMuted, false).
			OnClick(func() { open.Set(false) })
	})

	if a.track != "" {
		title := a.trackTitle
		if title == "" {
			title = songTitle(a.track)
		}

		ui.Row().Key("current-track").Style(s.Width(s.Fill), s.MinHeight(40), s.Padding(5, 8), s.Gap(8), s.Align(s.Center), s.Radius(8), s.Background(s.Palette.Accent.Alpha(.12))).Children(func() {
			ui.Icon(lucide.AudioLines).Style(s.Width(16), s.Height(16)).Style(s.Shrink(0)).Style(s.TextColor(s.Palette.Accent))
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13), s.FontWeight(640)).Tooltip(title)
			ui.Text("当前歌曲").Style(s.NoShrink(true), s.FontSize(11), s.TextColor(s.Palette.Accent))
		})
	}

	next := a.automaticQueueTail()
	queued := a.upNext
	count := len(queued) + len(next)

	if count == 0 {
		label := "暂无待播放歌曲"
		if a.track != "" && a.cfg.PlayMode == "repeat_one" {
			label = "单曲循环"
		}
		ui.Text(label).Style(s.Padding(8), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		return
	}
	ui.Text("接下来播放").Style(s.Padding(0, 8, 0, 8), s.FontSize(12), s.TextColor(s.Palette.TextMuted))

	ui.List(queueIndices(count), func(i int) int { return i }, func(i int, row ui.ListRow) {
		manual := i < len(queued)
		var path string
		if manual {
			path = queued[i]
		} else {
			path = next[i-len(queued)]
		}
		title := songTitle(path)
		ui.Row().Style(s.Width(s.Fill), s.Height(playQueueRowHeight), s.Padding(0, 8, 0, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
			icon := lucide.Music
			if manual {
				icon = lucide.ListStart
			}
			ui.Icon(icon).Style(s.Width(15), s.Height(15)).Style(s.Shrink(0)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13)).Tooltip(title)
		})
	}).Key("upcoming-tracks").Style(s.Width(s.Fill), s.Height(float32(min(count, 7)*playQueueRowHeight)))
}

// Queued tracks from the source can advance its cursor. Tracks outside the
// source leave that cursor alone.
func (a *App) automaticQueueTail() []string {
	if (a.track != "" || len(a.upNext) > 0) && a.cfg.PlayMode == "repeat_one" {
		return nil
	}
	cursor := a.playbackCursor()
	for i := len(a.upNext) - 1; i >= 0; i-- {
		if slices.Contains(a.playbackOrder(), a.upNext[i]) {
			cursor = a.upNext[i]
			break
		}
	}
	return a.tracksAfter(cursor, false)
}

func queueIndices(count int) []int {
	ids := make([]int, count)
	for i := range ids {
		ids[i] = i
	}
	return ids
}
