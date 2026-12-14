package style

import (
	"math"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccentPreset 一套预设主题色：一个主色派生出 hover / pressed / 选中 / 焦点等一组 token。
// 做法参考 Naive UI 的 primaryColor 派生与 Arco Design 的预设色板。
type AccentPreset struct {
	// ID 是配置文件里存的值，如 "blue"
	ID string
	// Label 是界面显示的名称
	Label string
	// Color 是主色（浅色模式下使用）
	Color mygostyle.Color
	// Dark 是深色模式下使用的主色；为零值时沿用 Color
	Dark mygostyle.Color
}

// accentPresets 预设主题色，顺序即下拉列表的顺序。
var accentPresets = []AccentPreset{
	{"blue", "极夜蓝", mygostyle.Hex("#2563eb"), mygostyle.Hex("#3b82f6")},
	{"purple", "梦幻紫", mygostyle.Hex("#7c3aed"), mygostyle.Hex("#a78bfa")},
	{"violet", "罗兰紫", mygostyle.Hex("#6d28d9"), mygostyle.Hex("#8b5cf6")},
	{"pink", "樱花粉", mygostyle.Hex("#db2777"), mygostyle.Hex("#f472b6")},
	{"rose", "玫瑰红", mygostyle.Hex("#e11d48"), mygostyle.Hex("#fb7185")},
	{"red", "赤焰红", mygostyle.Hex("#dc2626"), mygostyle.Hex("#f87171")},
	{"orange", "活力橙", mygostyle.Hex("#c2410c"), mygostyle.Hex("#fb923c")},
	{"amber", "琥珀金", mygostyle.Hex("#d97706"), mygostyle.Hex("#fbbf24")},
	{"yellow", "柠檬黄", mygostyle.Hex("#ca8a04"), mygostyle.Hex("#fde047")},
	{"green", "清新绿", mygostyle.Hex("#16a34a"), mygostyle.Hex("#4ade80")},
	{"teal", "青碧色", mygostyle.Hex("#0f766e"), mygostyle.Hex("#2dd4bf")},
	{"cyan", "天空青", mygostyle.Hex("#0e7490"), mygostyle.Hex("#22d3ee")},
}

// DefaultAccentID 默认主题色。
const DefaultAccentID = "blue"

// FindAccent 按 ID 查找预设，找不到返回 nil。
func FindAccent(id string) *AccentPreset {
	for i := range accentPresets {
		if accentPresets[i].ID == id {
			return &accentPresets[i]
		}
	}
	return nil
}

// AccentPresets 返回全部预设，顺序即展示顺序。
// 返回的是包内切片，调用方不要修改。
func AccentPresets() []AccentPreset { return accentPresets }

// color 返回当前明暗模式下应使用的主色。
func (p AccentPreset) color(dark bool) mygostyle.Color {
	if dark && p.Dark != (mygostyle.Color{}) {
		return p.Dark
	}
	return p.Color
}

// luminance 返回 WCAG 相对亮度，用于判断强调色上的文字应该用黑色还是白色。
func luminance(c mygostyle.Color) float32 {
	// 线性化 sRGB 分量
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow(s, 2.4)
	}
	return float32(0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B))
}

// Contrast 是 WCAG 对比度，1 到 21。
func Contrast(a, b mygostyle.Color) float32 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Apply 把预设的强调色派生并写入 t。
// 派生规则与 mygo 内置主题的保持一致：
// 浅色模式 hover/pressed 比主色更深，深色模式 hover 更浅、pressed 更深。
func (p AccentPreset) Apply(t *ui.Theme) {
	base := p.color(t.Dark)

	t.Accent = base
	if t.Dark {
		t.AccentHover = base.Mix(mygostyle.Hex("#ffffff"), 0.22)
		t.AccentPressed = base.Mix(mygostyle.Hex("#000000"), 0.18)
		t.Selection = base.Alpha(0.40)
		t.Focus = base.Alpha(0.60)
	} else {
		t.AccentHover = base.Mix(mygostyle.Hex("#000000"), 0.12)
		t.AccentPressed = base.Mix(mygostyle.Hex("#000000"), 0.28)
		t.Selection = base.Alpha(0.25)
		t.Focus = base.Alpha(0.55)
	}

	// 强调色上的文字/图标颜色按 WCAG 对比度自动选黑或白。
	//
	// 浅色模式：主色较深，白字对比度通常足够，也是蓝色系的品牌惯例；
	// 只在深色字明显更可读（1.5 倍）时才用深色，如柠檬黄、琥珀金。
	//
	// 深色模式：主色用的是亮变体（如 #3b82f6），白字在上面对比度不足，
	// 小图标尤其发虚；与 Ant Design 暗色主题一致，直接按对比度选，
	// 让亮色主色配深色文字。
	black, white := mygostyle.Hex("#18181b"), mygostyle.Hex("#ffffff")
	cb, cw := Contrast(base, black), Contrast(base, white)
	preferDark := cb >= cw
	if !t.Dark {
		preferDark = cb >= cw*1.5
	}
	if preferDark {
		t.AccentText = black
	} else {
		t.AccentText = white
	}
}

// ApplySoftLight 在浅色主题上叠加"柔和"风格：不是纯白，而是带一点暖调的灰白，
// 卡片与侧边栏再深一档，文字不用纯黑。参考 VS Code 的 Solarized Light 与 Arco 的浅色模式。
// 只对浅色主题生效，深色主题原样返回。
func ApplySoftLight(t *ui.Theme) {
	if t.Dark {
		return
	}
	t.Background = mygostyle.Hex("#f3f2ee") // 米灰，替代纯白
	t.Surface = mygostyle.Hex("#eae8e3")    // 卡片、按钮
	t.SurfaceHover = mygostyle.Hex("#e0ddd6")
	t.SurfacePressed = mygostyle.Hex("#d5d1c9")
	t.Border = mygostyle.Hex("#d6d3cb")
	t.Text = mygostyle.Hex("#2b2a27") // 柔和的深灰，而非纯黑
	t.TextMuted = mygostyle.Hex("#6f6c66")
	t.Scrollbar = mygostyle.RGBA(60, 56, 50, 0.30)
}
