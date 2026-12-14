package gui

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/style"
)

// TestThemeSourceMapping 配置的明暗模式到 mygo 外观源的映射。
// auto 必须映射到 ThemeSystem，交给 mygo 跟随桌面；未知值也应回退到跟随系统。
func TestThemeSourceMapping(t *testing.T) {
	cases := map[string]mygo.ThemeSource{
		"auto":  mygo.ThemeSystem,
		"light": mygo.ThemeLight,
		"dark":  mygo.ThemeDark,
		"":      mygo.ThemeSystem,
		"bogus": mygo.ThemeSystem,
		"DARK":  mygo.ThemeSystem, // 大小写敏感，非法值回退
	}
	for mode, want := range cases {
		if got := themeSource(mode); got != want {
			t.Errorf("themeSource(%q) = %v, want %v", mode, got, want)
		}
	}
}

// themeProbe 把每帧算出的主题快照下来，供断言。
type themeProbe struct {
	app    *App
	frames []ui.Theme
}

func (p *themeProbe) view() {
	c := ui.Current()
	c.SetThemes(p.app.themeFor(ui.LightTheme()), p.app.themeFor(ui.DarkTheme()))
	ui.Effect(func() { p.frames = append(p.frames, *c.Theme()) })
	// 画几个代表性控件，确认它们确实取到了算出的主题

	ui.Row().Style(s.Gap(8), s.Padding(8)).Children(func() {
		ui.ButtonBase().Style(s.Width(40), s.Height(24), s.Background(s.Palette.Accent))
		ui.Box().Style(s.Width(40), s.Height(24), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		ui.Box().Style(s.Width(40), s.Height(24), s.Background(s.Palette.Surface))
	})
}

func newThemeProbe(mode, style, accent string) *themeProbe {
	return &themeProbe{app: &App{cfg: &config.Config{Theme: mode, LightStyle: style, Accent: accent}}}
}

func (p *themeProbe) last() ui.Theme { return p.frames[len(p.frames)-1] }

// TestFollowSystem 模拟桌面在浅色/深色之间切换，验证"跟随系统"下：
//   - 界面主题随系统变化（背景、文字色翻转）
//   - 配置里的 mode 保持 auto 不变，不会误写配置
//   - 主题色在两种系统外观下都正确应用（深色用亮变体）
//   - 配置里的 theme/light_style/accent 全程不变
func TestFollowSystem(t *testing.T) {
	p := newThemeProbe("auto", "standard", "blue")
	tester := ui.NewTester(p.view, 300, 200)

	// 系统为深色
	tester.SetDark(true)
	th := p.last()
	if !th.Dark || th.Background != ui.DarkTheme().Background {
		t.Fatalf("dark system: Dark=%v bg=%v", th.Dark, th.Background)
	}
	if th.Accent != style.FindAccent("blue").Dark {
		t.Fatalf("dark system: accent %v, want the dark variant %v", th.Accent, style.FindAccent("blue").Dark)
	}

	// 系统切到浅色
	tester.SetDark(false)
	th = p.last()
	if th.Dark || th.Background != ui.LightTheme().Background {
		t.Fatalf("light system: Dark=%v bg=%v", th.Dark, th.Background)
	}
	if th.Accent != style.FindAccent("blue").Color {
		t.Fatalf("light system: accent %v, want %v", th.Accent, style.FindAccent("blue").Color)
	}

	// 再切回深色
	tester.SetDark(true)
	th = p.last()
	if !th.Dark {
		t.Fatal("back to dark: theme should be dark")
	}

	// 全程配置不变：系统切换不是用户操作
	if p.app.cfg.Theme != "auto" || p.app.cfg.Accent != "blue" || p.app.cfg.LightStyle != "standard" {
		t.Fatalf("config mutated by system change: %+v", *p.app.cfg)
	}
}

// TestFollowSystemSoftLight 跟随系统 + 柔和浅色：
// 系统浅色时背景是柔和米灰，系统深色时风格不生效。
func TestFollowSystemSoftLight(t *testing.T) {
	p := newThemeProbe("auto", "soft", "green")
	tester := ui.NewTester(p.view, 300, 200)

	tester.SetDark(false)
	th := p.last()
	if th.Background == ui.LightTheme().Background {
		t.Fatal("soft light under light system should not be pure white")
	}
	if th.Accent != style.FindAccent("green").Color {
		t.Fatalf("accent should still apply under soft light: %v", th.Accent)
	}
	softBg := th.Background

	tester.SetDark(true)
	th = p.last()
	if th.Background != ui.DarkTheme().Background {
		t.Fatalf("soft light must not affect dark: bg=%v", th.Background)
	}
	if th.Accent != style.FindAccent("green").Dark {
		t.Fatalf("accent should be the dark variant: %v", th.Accent)
	}

	// 切回浅色，柔和背景恢复
	tester.SetDark(false)
	if p.last().Background != softBg {
		t.Fatal("soft light background should come back with the light system")
	}
}

// TestExplicitModeRequestsExplicitSource 显式指定浅色/深色时，向 mygo 请求的是
// 明确的外观源而不是 ThemeSystem，这样桌面切换不会影响界面。
//
// 边界说明：真正"强制深色"是 mygo.Theme.SetSource 在 GTK 层完成的，
// ui.Tester 的 SetDark 只改基础主题、走不到那条路径，所以这里只验证
// 我们这层发出的请求是正确的；GTK 层的行为属于 mygo 的测试范围。
func TestExplicitModeRequestsExplicitSource(t *testing.T) {
	for _, mode := range []string{"light", "dark"} {
		if src := themeSource(mode); src == mygo.ThemeSystem {
			t.Errorf("explicit %q must not follow the system", mode)
		}
	}
	if src := themeSource("auto"); src != mygo.ThemeSystem {
		t.Errorf("auto must follow the system, got %v", src)
	}
}

// TestUnknownAccentFallsBack 未知主题色 ID 不崩溃，退回默认主题色。
func TestUnknownAccentFallsBack(t *testing.T) {
	p := newThemeProbe("light", "standard", "no-such-accent")
	tester := ui.NewTester(p.view, 300, 200)
	tester.SetDark(false)
	th := p.last()
	if th.Accent != ui.LightTheme().Accent {
		t.Fatalf("unknown accent should leave the base accent, got %v", th.Accent)
	}
}
