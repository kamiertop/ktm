package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/style"
)

// choice 是一个带图标和文案的选项，配置里存 value。
type choice struct {
	value, label string
	icon         func() *ui.SVG
}

// choices 是一组互斥选项，配置里存 value。
type choices []choice

// find 返回 value 对应的选项；没有则回退到第一个（配置里是非法值时）。
func (cs choices) find(value string) choice {
	for _, c := range cs {
		if c.value == value {
			return c
		}
	}
	return cs[0]
}

func (cs choices) labels() []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.label
	}
	return out
}

var (
	// modeOptions 明暗模式的三个选项。
	modeOptions = choices{
		{"auto", "跟随系统", lucide.Monitor},
		{"light", "浅色模式", lucide.Sun},
		{"dark", "深色模式", lucide.Moon},
	}
	// lightStyleOptions 浅色风格的两个选项。
	lightStyleOptions = choices{
		{"standard", "标准浅色", lucide.SunMedium},
		{"soft", "柔和浅色", lucide.SunDim},
	}
)

// themeSwitch 标题栏右侧的主题按钮：点击弹出下拉，依次选明暗模式、浅色风格、主题色。
func (a *App) themeSwitch() {
	c := ui.Current()
	// reactive 已订阅明暗模式和主题配置，菜单使用本次构建的主题。
	t := ui.Untrack(c.Theme)

	open := bound(&a.themeOpen)

	// 触发器：与窗口按钮一致的图标按钮，显示当前明暗模式的图标
	b := ui.ButtonBase().Key("theme-switch").
		Style(
			s.Width(32), s.Height(32), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.When(open, s.Background(s.Palette.SurfaceHover)),
		).
		FocusRing(false).
		Label("主题")
	b.Children(func() {
		ui.Icon(modeOptions.find(a.cfg.Theme).icon).Style(s.Width(14), s.Height(14))
	})

	b.OnClick(func() {
		open.Set(!open.Peek())
	})

	ui.PopoverBase(b, open, func(panel ui.Element) {
		panel.Style(s.MinWidth(156), s.Padding(4), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.Color{A: 48}}))

		for _, o := range modeOptions {
			a.themeMenuItem(themeItem{label: o.label, icon: o.icon, selected: a.cfg.Theme == o.value}).OnClick(func() {
				defer a.refresh()
				a.cfg.Theme = o.value
				a.themeOpen = false
				a.applyThemeAsync()
			})
		}

		// 浅色风格：仅在浅色（或跟随系统）时有意义，深色模式下置灰
		divider(t)
		for _, o := range lightStyleOptions {
			item := themeItem{label: o.label, icon: o.icon, selected: a.cfg.LightStyle == o.value, disabled: a.cfg.Theme == "dark"}

			a.themeMenuItem(item).OnClick(func() {
				defer a.refresh()
				a.cfg.LightStyle = o.value
				a.themeOpen = false
				a.applyThemeAsync()
			})
		}

		divider(t)
		for _, p := range style.AccentPresets() {
			swatch := p.Color
			if t.Dark {
				swatch = p.Dark
			}
			item := themeItem{label: p.Label, swatch: swatch, selected: a.cfg.Accent == p.ID}

			a.themeMenuItem(item).OnClick(func() {
				defer a.refresh()
				a.cfg.Accent = p.ID
				a.themeOpen = false
				a.applyThemeAsync()
			})
		}
	})
}

func divider(t *ui.Theme) {
	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Margin(4, 0), s.Background(t.Border))
}

// themeItem 下拉项的内容与状态。
type themeItem struct {
	label    string
	icon     func() *ui.SVG
	swatch   s.Color // 非零时显示色块
	selected bool
	disabled bool
}

// themeMenuItem 构建一条下拉项：可选图标或色块 + 文案，选中时以主色淡背景高亮。
func (a *App) themeMenuItem(it themeItem) ui.Element {
	row := ui.ButtonBase().Key("theme-item-"+it.label).
		Style(s.Height(32), s.Width(s.Fill), s.Padding(0, 10, 0, 10), s.Gap(10), s.Radius(7), s.Align(s.Center)).
		FocusRing(false).
		Label(it.label).
		Disabled(it.disabled)

	bg := s.Transparent

	switch {
	case it.selected:
		bg = s.Palette.Accent.Alpha(0.12)
	case !it.disabled:
		row.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	}

	row.Style(s.Background(bg))

	color := s.Palette.Text
	switch {
	case it.disabled:
		color = s.Palette.TextMuted.Alpha(0.5)
	case it.selected:
		color = s.Palette.Accent
	}
	row.Children(func() {
		if it.icon != nil {
			ui.Icon(it.icon).Style(s.Width(15), s.Height(15)).Style(s.TextColor(color))
		}
		if it.swatch != (s.Color{}) {
			ui.Box().
				Style(s.Width(14), s.Height(14), s.Radius(7), s.Background(it.swatch), s.BorderWidth(1), s.BorderColor(s.Color{A: 30}.Over(it.swatch)))
		}
		ui.Text(it.label).Style(s.FontSize(13), s.TextColor(color))
	})

	return row
}

// choiceControl 在选择改变后调用 change。
func choiceControl(key string, options choices, value *string, disabled bool, change func()) {
	selected := options.find(*value).label

	signal := ui.NewSignal(selected)
	ui.Select(signal, options.labels()).Key(key).Style(s.Width(150)).Disabled(disabled).OnChange(func() {
		selected = signal.Get()
		for _, o := range options {
			if o.label == selected && *value != o.value {
				*value = o.value
				change()
				return
			}
		}
	})
}
