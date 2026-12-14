package gui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/style"
)

// themeHarness 是不依赖 mygo.App 的主题切换器测试壳，
// 与 themeSwitch 共用同一套构建函数。window 为 nil，applyThemeAsync 不产生副作用。
type themeHarness struct {
	app *App
}

func (h *themeHarness) view() {
	// 与真实标题栏一致：触发器靠右，窗口按钮位置放占位
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, 6, 0, 0)).Children(func() {
		ui.Box().Style(s.Grow(1))
		h.app.themeSwitch()
		ui.Box().Style(s.Width(32), s.Height(32))
		ui.Box().Style(s.Width(32), s.Height(32))
		ui.Box().Style(s.Width(32), s.Height(32))
	})
}

func newThemeHarness() *themeHarness {
	return &themeHarness{app: &App{cfg: &config.Config{Theme: "auto", Accent: "blue"}}}
}

func TestThemeSwitchPopoverFlow(t *testing.T) {
	h := newThemeHarness()
	tester := ui.NewTester(h.app.reactive(h.view), 400, 600)

	// 空闲帧：弹层关闭，不改配置
	tester.Advance(0)
	if h.app.cfg.Theme != "auto" || tester.HasText("深色模式") {
		t.Fatalf("idle frame: theme=%q popup=%v", h.app.cfg.Theme, tester.HasText("深色模式"))
	}

	trigger, ok := tester.Find("主题")
	if !ok {
		t.Fatal("trigger not found")
	}
	cx, cy := trigger.X+trigger.W/2, trigger.Y+trigger.H/2
	idleBg := tester.Image().At(int(trigger.X+3), int(trigger.Y+3))

	// 打开弹层：只切换 open，不改配置
	tester.ClickAt(ui.Point{X: cx, Y: cy})
	if !tester.HasText("深色模式") || !tester.HasText("樱花粉") {
		t.Fatalf("popup did not open")
	}
	if h.app.cfg.Theme != "auto" {
		t.Fatalf("opening changed theme to %q", h.app.cfg.Theme)
	}

	// 选明暗模式
	tester.Click("深色模式")
	if h.app.cfg.Theme != "dark" {
		t.Fatalf("theme = %q, want dark", h.app.cfg.Theme)
	}
	if tester.HasText("深色模式") {
		t.Fatal("popup should close after choosing")
	}

	// 再打开，选主题色
	tester.ClickAt(ui.Point{X: cx, Y: cy})
	tester.Click("樱花粉")
	if h.app.cfg.Accent != "pink" || h.app.cfg.Theme != "dark" {
		t.Fatalf("accent=%q theme=%q", h.app.cfg.Accent, h.app.cfg.Theme)
	}

	// 点击弹层外应关闭（弹层在右上角向下展开，点左下角空白处）
	tester.ClickAt(ui.Point{X: cx, Y: cy})
	if !tester.HasText("樱花粉") {
		t.Fatal("popup should reopen")
	}
	if r, ok := tester.Find("樱花粉"); ok {
		// 确认弹层确实在右侧，左侧空白处不会落在弹层内
		if r.X < 100 {
			t.Fatalf("popup unexpectedly at x=%v", r.X)
		}
	}
	tester.ClickAt(ui.Point{X: 20, Y: 580})
	if tester.HasText("樱花粉") {
		t.Fatal("clicking outside should close the popup")
	}
	if tester.Image().At(int(trigger.X+3), int(trigger.Y+3)) != idleBg {
		t.Fatal("dismissing the theme popup left the trigger highlighted")
	}
	if h.app.cfg.Accent != "pink" || h.app.cfg.Theme != "dark" {
		t.Fatalf("dismiss should not change config: accent=%q theme=%q", h.app.cfg.Accent, h.app.cfg.Theme)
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
}

func TestAccentPresetsComplete(t *testing.T) {
	for _, p := range style.AccentPresets() {
		if p.ID == "" || p.Label == "" || p.Color == (s.Color{}) || p.Dark == (s.Color{}) {
			t.Errorf("preset %+v incomplete", p)
		}
	}
	if style.FindAccent("blue") == nil || style.FindAccent("nope") != nil {
		t.Fatal("FindAccent broken")
	}
}

func TestAccentApplyContrast(t *testing.T) {
	black, white := s.Hex("#18181b"), s.Hex("#ffffff")

	// 浅色模式：蓝底白字是品牌惯例，保持白；柠檬黄这类亮色用深色字
	light := ui.LightTheme()
	style.FindAccent("blue").Apply(light)
	if light.AccentText != white {
		t.Errorf("light/blue: accent text should stay white, got %+v", light.AccentText)
	}
	style.FindAccent("yellow").Apply(light)
	if light.AccentText.R > 128 {
		t.Errorf("light/yellow: accent text should be dark, got %+v", light.AccentText)
	}

	// 深色模式：主色是亮变体，白字对比度不够，应该用深色字
	dark := ui.DarkTheme()
	style.FindAccent("blue").Apply(dark)
	if dark.AccentText != black {
		t.Errorf("dark/blue: accent text should be dark on the bright accent, got %+v", dark.AccentText)
	}

	// 所有预设、两种模式：强调色上的文字对比度至少 4.5:1（WCAG AA）
	for _, p := range style.AccentPresets() {
		for _, base := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
			th := *base
			p.Apply(&th)
			if c := style.Contrast(th.Accent, th.AccentText); c < 4.5 {
				t.Errorf("%s dark=%v: contrast %.2f between accent %v and text %v", p.ID, th.Dark, c, th.Accent, th.AccentText)
			}
		}
	}
}

// TestLightStyleDisabledInDark 深色模式下浅色风格项应被禁用：点击不改变配置。
func TestLightStyleDisabledInDark(t *testing.T) {
	h := newThemeHarness()
	h.app.cfg.Theme = "dark"
	h.app.cfg.LightStyle = "standard"
	h.app.themeOpen = true

	tester := ui.NewTester(h.app.reactive(h.view), 400, 700)
	tester.Advance(0)
	if !tester.HasText("柔和浅色") {
		t.Fatal("popup should be open")
	}
	tester.Click("柔和浅色")
	if h.app.cfg.LightStyle != "standard" {
		t.Fatalf("light style changed in dark mode: %q", h.app.cfg.LightStyle)
	}

	// 点禁用项不会关闭弹层，直接切回浅色
	if !tester.HasText("浅色模式") {
		t.Fatal("popup should still be open after clicking a disabled item")
	}
	tester.Click("浅色模式")
	if h.app.cfg.Theme != "light" {
		t.Fatalf("theme = %q", h.app.cfg.Theme)
	}
	// 弹层随选择关闭，重新打开后选柔和浅色
	trigger, _ := tester.Find("主题")
	tester.ClickAt(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
	if !tester.HasText("柔和浅色") {
		t.Fatal("popup should reopen")
	}
	tester.Click("柔和浅色")
	if h.app.cfg.LightStyle != "soft" {
		t.Fatalf("light style = %q, want soft", h.app.cfg.LightStyle)
	}
}

// TestApplySoftLightOnlyLight 柔和风格只改浅色主题，深色主题原样。
func TestApplySoftLightOnlyLight(t *testing.T) {
	light := ui.LightTheme()
	before := *light
	style.ApplySoftLight(light)
	if light.Background == before.Background {
		t.Fatal("soft light should change the light background")
	}
	dark := ui.DarkTheme()
	db := dark.Background
	style.ApplySoftLight(dark)
	if dark.Background != db {
		t.Fatal("soft light must not touch the dark theme")
	}
}
