package gui

import (
	"image/png"
	"os"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/config"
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
		tester := ui.NewTester(a.reactive(func() {
			// 与真实 view 一致：侧边栏贯穿全高，右侧为标题栏 + 页面 + 播放栏
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
				a.sidebar()
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
					ui.Row().Style(s.Height(44), s.NoShrink(true), s.Padding(0, 6, 0, 14)).Children(func() {
						ui.Box().Style(s.Grow(1)).DragWindow()
						a.themeSwitch()
						for _, ic := range []func() *ui.SVG{lucide.Minus, lucide.Square, lucide.X} {
							ui.ButtonBase().Style(s.Width(32), s.Height(32), s.Radius(6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								ui.Icon(ic).Style(s.Width(14), s.Height(14))
							})
						}
					})
					ui.Box().Style(s.Grow(1), s.Shrink(1)).Children(func() { a.pageSettings() })
					a.playerBar()
				})
			})
		}), 1100, 720)
		tester.SetDark(tc.dark)
		tester.Frame()
		f, _ := os.Create("/tmp/shots/" + tc.name + ".png")
		png.Encode(f, tester.Image())
		f.Close()
	}
}
