package gui

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/style"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
)

// TestShotThemes 渲染各主题的实际效果到 /tmp/shots（需要时手动跑）。
func TestShotThemes(t *testing.T) {
	if os.Getenv("KTM_SHOTS") == "" {
		t.Skip("set KTM_SHOTS=1")
	}
	for _, tc := range []struct {
		name, mode, style string
		dark              bool
	}{
		{"light-standard", "light", "standard", false},
		{"light-soft", "light", "soft", false},
		{"dark", "dark", "standard", true},
	} {
		cfg := &config.Config{Theme: tc.mode, Accent: "blue", LightStyle: tc.style, CloseToTray: true, Volume: 0.5}
		a := &App{cfg: cfg, router: ui.NewRouter(routeSettings), settings: "general"}
		tester := ui.NewTester(func(c *ui.Context) {
			t := *c.Theme()
			if p := style.FindAccent(cfg.Accent); p != nil {
				p.Apply(&t)
			}
			if cfg.LightStyle == "soft" {
				style.ApplySoftLight(&t)
			}
			c.SetTheme(&t)
			// 与真实 view 一致：侧边栏贯穿全高，右侧为标题栏 + 页面 + 播放栏
			ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
				a.sidebar(c)
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					ui.Row(c).Height(44).Shrink(0).Padding(0, 6, 0, 14).Children(func() {
						ui.Box(c).Grow(1).DragWindow()
						a.themeSwitch(c)
						for _, ic := range []func() *ui.SVG{lucide.Minus, lucide.Square, lucide.X} {
							ui.ButtonBase(c).Size(32, 32).Radius(6).Center().Children(func() {
								components.Icon(c, ic).Size(14, 14)
							})
						}
					})
					ui.Box(c).Grow(1).Shrink(1).Children(func() { a.pageSettings(c) })
					a.playerBar(c)
				})
			})
		}, 1100, 720)
		tester.SetDark(tc.dark)
		tester.Frame()
		f, _ := os.Create("/tmp/shots/" + tc.name + ".png")
		png.Encode(f, tester.Image())
		f.Close()
	}
}
