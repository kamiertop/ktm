package gui

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

const playQueueRowHeight = 34

func (a *App) playQueueButton(c *ui.Context) {
	t := c.Theme()
	button := ui.ButtonBase(c.Key("play-queue")).Size(34, 34).Shrink(0).Radius(17).
		Center().Label("播放列表").Tooltip("播放列表").Expanded(a.playQueueOpen)
	color := t.Text
	if a.playQueueOpen {
		button.Background(t.Accent.Alpha(.16))
		color = t.Accent
	} else if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	button.Children(func() {
		components.Icon(c, lucide.ListMusic).Size(17, 17).TextColor(color)
	})
	if button.Clicked() {
		a.playQueueOpen = !a.playQueueOpen
	}
	ui.PopoverBase(c, button, &a.playQueueOpen, func(panel ui.Element) {
		panel.AttachTo(button, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, 8, 0).
			Width(326).Padding(12).Gap(8).Radius(13).Background(t.Surface).Border(1, t.Border).
			Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, .20))
		a.playQueuePanel(c)
	})
}

func (a *App) playQueuePanel(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Text(c, "播放列表").FontSize(16).FontWeight(700)
		ui.Spacer(c)
		songActionButton(c, "close-queue", "关闭播放列表", lucide.X, 28, t.TextMuted, false).
			OnClick(func() { a.playQueueOpen = false })
	})
	if a.track != "" {
		title := a.trackTitle
		if title == "" {
			title = songTitle(a.track)
		}
		ui.Row(c.Key("current-track")).FillWidth().MinHeight(40).Padding(5, 8).Gap(8).
			AlignItems(ui.Center).Radius(8).Background(t.Accent.Alpha(.12)).Children(func() {
			components.Icon(c, lucide.AudioLines).Size(16, 16).Shrink(0).TextColor(t.Accent)
			ui.Text(c, title).Grow(1).MinWidth(0).SingleLine().FontSize(13).FontWeight(640).Tooltip(title)
			ui.Text(c, "当前歌曲").Shrink(0).FontSize(11).TextColor(t.Accent)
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
		ui.Text(c, label).Padding(8).FontSize(12).TextColor(t.TextMuted)
		return
	}
	ui.Text(c, "接下来播放").PaddingX(8).FontSize(12).TextColor(t.TextMuted)
	ui.List(c.Key("upcoming-tracks"), nil, count).FillWidth().Height(float32(min(count, 7) * playQueueRowHeight)).
		Rows(func(row ui.ListRow) {
			manual := row.Index < len(queued)
			var path string
			if manual {
				path = queued[row.Index]
			} else {
				path = next[row.Index-len(queued)]
			}
			title := songTitle(path)
			ui.Row(row.Context).FillWidth().Height(playQueueRowHeight).PaddingX(8).Gap(8).
				AlignItems(ui.Center).Children(func() {
				icon := lucide.Music
				if manual {
					icon = lucide.ListStart
				}
				components.Icon(row.Context, icon).Size(15, 15).Shrink(0).TextColor(t.TextMuted)
				ui.Text(row.Context, title).Grow(1).MinWidth(0).SingleLine().FontSize(13).Tooltip(title)
			})
		})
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
