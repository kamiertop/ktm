package gui

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"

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
func (a *App) themeSwitch(c *ui.Context) {
	t := c.Theme()

	// 触发器：与窗口按钮一致的图标按钮，显示当前明暗模式的图标
	b := ui.ButtonBase(c.Key("theme-switch")).
		Size(32, 32).
		Radius(6).
		Center().
		FocusRing(false).
		Label("主题")
	if b.Hovered() || a.themeOpen {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		components.Icon(c, modeOptions.find(a.cfg.Theme).icon).Size(14, 14)
	})
	if b.Clicked() {
		a.themeOpen = !a.themeOpen
	}

	ui.PopoverBase(c, b, &a.themeOpen, func(panel ui.Element) {
		panel.
			MinWidth(156).
			Padding(4).
			Radius(10).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 4, 16, 0, ui.Color{A: 48})

		for _, o := range modeOptions {
			if a.themeMenuItem(c, themeItem{label: o.label, icon: o.icon, selected: a.cfg.Theme == o.value}).Clicked() {
				a.cfg.Theme = o.value
				a.themeOpen = false
				a.applyThemeAsync()
			}
		}

		// 浅色风格：仅在浅色（或跟随系统）时有意义，深色模式下置灰
		divider(c, t)
		for _, o := range lightStyleOptions {
			item := themeItem{label: o.label, icon: o.icon, selected: a.cfg.LightStyle == o.value, disabled: a.cfg.Theme == "dark"}
			if a.themeMenuItem(c, item).Clicked() {
				a.cfg.LightStyle = o.value
				a.themeOpen = false
				a.applyThemeAsync()
			}
		}

		divider(c, t)
		for _, p := range style.AccentPresets() {
			swatch := p.Color
			if t.Dark {
				swatch = p.Dark
			}
			item := themeItem{label: p.Label, swatch: swatch, selected: a.cfg.Accent == p.ID}
			if a.themeMenuItem(c, item).Clicked() {
				a.cfg.Accent = p.ID
				a.themeOpen = false
				a.applyThemeAsync()
			}
		}
	})
}

func divider(c *ui.Context, t *ui.Theme) {
	ui.Box(c).Height(1).FillWidth().Margin(4, 0).Background(t.Border)
}

// themeItem 下拉项的内容与状态。
type themeItem struct {
	label    string
	icon     func() *ui.SVG
	swatch   ui.Color // 非零时显示色块
	selected bool
	disabled bool
}

// themeMenuItem 构建一条下拉项：可选图标或色块 + 文案，选中时以主色淡背景高亮。
func (a *App) themeMenuItem(c *ui.Context, it themeItem) ui.Element {
	t := c.Theme()

	row := ui.ButtonBase(c.Key("theme-item-" + it.label)).
		Height(32).
		FillWidth().
		PaddingX(10).
		Gap(10).
		Radius(7).
		AlignItems(ui.Center).
		FocusRing(false).
		Label(it.label).
		Disabled(it.disabled)

	bg := ui.Transparent
	switch {
	case it.selected:
		bg = t.Accent.Alpha(0.12)
	case !it.disabled && row.Hovered():
		bg = t.SurfaceHover
	}
	row.Background(bg)

	color := t.Text
	switch {
	case it.disabled:
		color = t.TextMuted.Alpha(0.5)
	case it.selected:
		color = t.Accent
	}
	row.Children(func() {
		if it.icon != nil {
			components.Icon(c, it.icon).Size(15, 15).TextColor(color)
		}
		if it.swatch != (ui.Color{}) {
			ui.Box(c).
				Size(14, 14).
				Radius(7).
				Background(it.swatch).
				Border(1, ui.Color{A: 30}.Over(it.swatch))
		}
		ui.Text(c, it.label).FontSize(13).TextColor(color)
	})

	return row
}

// choiceControl 设置页里的选项下拉：选中后应用主题。disabled 时不可操作。
func (a *App) choiceControl(c *ui.Context, key string, options choices, value *string, disabled bool) {
	selected := options.find(*value).label
	if ui.Select(c.Key(key), &selected, options.labels()).Width(150).Disabled(disabled).Changed() {
		*value = func() string {
			for _, o := range options {
				if o.label == selected {
					return o.value
				}
			}
			return options[0].value
		}()
		a.applyThemeAsync()
	}
}
