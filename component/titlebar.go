package component

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

type titleBarWindow interface {
	IsMaximized() bool
	Minimize()
	ToggleMaximize()
	Close()
}

const titleBarButtonSize = 32
const titleBarGap = 4

func TitleBar(c *ui.Context, window titleBarWindow, router *ui.Router, center func(*ui.Context), before ...func(*ui.Context)) {
	maximizeIcon, maximizeLabel := lucide.Square, "最大化"
	if window.IsMaximized() {
		maximizeIcon, maximizeLabel = lucide.Copy, "还原窗口"
	}
	sideWidth := float32((3+len(before))*(titleBarButtonSize+titleBarGap) - titleBarGap)

	ui.Row(c).
		Height(44).
		Shrink(0).
		AlignItems(ui.Center).
		PaddingX(10).
		Children(func() {
			ui.Row(c.Key("titlebar-history")).Width(sideWidth).Height(44).Shrink(0).
				Gap(titleBarGap).AlignItems(ui.Center).Children(func() {
				historyButton(c.Key("back"), "返回", lucide.ArrowLeft, router.CanGoBack(), router.Back)
				historyButton(c.Key("forward"), "前进", lucide.ArrowRight, router.CanGoForward(), router.Forward)
				ui.Box(c).Grow(1).FillHeight().DragWindow()
			})
			ui.Row(c.Key("titlebar-center")).Grow(1).MinWidth(0).Height(44).PaddingX(8).
				AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(0).Grow(1).FillHeight().DragWindow()
				if center != nil {
					center(c)
				}
				ui.Box(c).Width(0).Grow(1).FillHeight().DragWindow()
			})
			ui.Row(c.Key("titlebar-window-controls")).Width(sideWidth).Shrink(0).
				Gap(titleBarGap).AlignItems(ui.Center).Children(func() {
				for _, fn := range before {
					fn(c)
				}
				titleBarButton(c.Key("minimize"), "最小化", lucide.Minus, false, window.Minimize)
				titleBarButton(c.Key("maximize"), maximizeLabel, maximizeIcon, false, window.ToggleMaximize).MaximizeButton()
				titleBarButton(c.Key("close"), "关闭窗口", lucide.X, false, window.Close)
			})
		})
}

func historyButton(c *ui.Context, label string, icon Icon, enabled bool, action func()) {
	titleBarButton(c, label, icon, !enabled, action)
}

type Icon = func() *ui.SVG

func titleBarButton(c *ui.Context, label string, icon Icon, disabled bool, action func()) ui.Element {
	button := ui.ButtonBase(c).Size(titleBarButtonSize, titleBarButtonSize).Radius(6).
		Center().Label(label).Tooltip(label).Disabled(disabled)
	switch {
	case disabled:
		button.Opacity(.4)
	case button.Pressed():
		button.Background(c.Theme().SurfacePressed)
	case button.Hovered():
		button.Background(c.Theme().SurfaceHover)
	}
	button.Children(func() {
		components.Icon(c, icon).Size(14, 14)
	})

	return button.OnClick(action)
}
