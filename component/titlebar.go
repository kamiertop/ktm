package component

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/ktm/assets/lucide"
)

type titleBarWindow interface {
	IsMaximized() bool
	Minimize()
	ToggleMaximize()
	Close()
}

const titleBarButtonSize = 32
const titleBarGap = 4

func TitleBar(window titleBarWindow, router *ui.Router, center func(), before ...func()) {
	maximizeIcon, maximizeLabel := lucide.Square, "最大化"
	if window.IsMaximized() {
		maximizeIcon, maximizeLabel = lucide.Copy, "还原窗口"
	}
	sideWidth := float32((3+len(before))*(titleBarButtonSize+titleBarGap) - titleBarGap)

	ui.Row().
		Style(s.Height(44), s.NoShrink(true), s.Align(s.Center), s.Padding(0, 10, 0, 10)).
		Children(func() {
			ui.Row().Key("titlebar-history").Style(s.Width(sideWidth), s.Height(44), s.NoShrink(true), s.Gap(titleBarGap), s.Align(s.Center)).Children(func() {
				historyButton("返回", lucide.ArrowLeft, router.CanGoBack, router.Back)

				historyButton("前进", lucide.ArrowRight, router.CanGoForward, router.Forward)
				ui.Box().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()
			})
			ui.Row().Key("titlebar-center").Style(s.Grow(1), s.MinWidth(0), s.Height(44), s.Padding(0, 8, 0, 8), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(0), s.Grow(1), s.Height(s.Fill)).DragWindow()
				if center != nil {
					center()
				}
				ui.Box().Style(s.Width(0), s.Grow(1), s.Height(s.Fill)).DragWindow()
			})

			ui.Row().Key("titlebar-window-controls").Style(s.Width(sideWidth), s.NoShrink(true), s.Gap(titleBarGap), s.Align(s.Center)).Children(func() {
				for _, fn := range before {
					fn()
				}

				titleBarButton("最小化", lucide.Minus, window.Minimize)

				titleBarButton(maximizeLabel, maximizeIcon, window.ToggleMaximize).MaximizeButton()

				titleBarButton("关闭窗口", lucide.X, window.Close)
			})
		})
}

func historyButton(label string, icon Icon, enabled func() bool, action func()) {
	titleBarButton(label, icon, action).Disabled(func() bool { return !enabled() })
}

type Icon = func() *ui.SVG

func titleBarButton(label string, icon Icon, action func()) ui.Element {
	button := ui.ButtonBase().Style(s.Width(titleBarButtonSize), s.Height(titleBarButtonSize), s.Radius(6), s.Align(s.Center), s.Justify(s.Center)).Label(label).Tooltip(label)

	button.Style(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	button.Style(s.Disabled(s.Opacity(.4)))
	button.Children(func() {
		ui.Icon(icon).Style(s.Width(14), s.Height(14))
	})

	return button.OnClick(action)
}
