package gui

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"

	"github.com/kamiertop/ktm/style"
)

// settingsCategory 设置页的一个分类页。build 在主线程构建该分类的内容。
type settingsCategory struct {
	id    string
	title string
	icon  func() *ui.SVG
	build func(c *ui.Context)
}

// settingsCategories 返回设置页的分类，顺序即左侧导航顺序。
func (a *App) settingsCategories() []settingsCategory {
	return []settingsCategory{
		{"general", "通用", lucide.Settings, a.settingsGeneral},
		{"library", "音乐库", lucide.Library, a.settingsLibrary},
		{"playback", "播放", lucide.Play, a.settingsPlayback},
		{"about", "关于", lucide.Info, a.settingsAbout},
	}
}

// pageSettings 设置页面：左侧分类导航 + 右侧当前分类的内容。
func (a *App) pageSettings(c *ui.Context) {
	t := c.Theme()
	categories := a.settingsCategories()

	ui.Row(c).Fill().Children(func() {
		// 左侧分类导航，与主导航同一套样式
		ui.Column(c).
			Width(200).
			Shrink(0).
			FillHeight().
			Padding(24, 8, 8, 8).
			Gap(2).
			Children(func() {
				ui.Text(c, "设置").FontSize(14).FontWeight(700).Padding(0, 0, 10, 12)
				for _, cat := range categories {
					a.navButton(c, "settings-"+cat.id, cat.title, cat.icon, a.settings == cat.id, func() {
						a.settings = cat.id
					})
				}
			})

		// 分割线
		ui.Box(c).Width(1).FillHeight().Shrink(0).Background(t.Border)

		// 右侧内容
		ui.Scroll(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Column(c).FillWidth().Padding(24, 28, 32, 28).Gap(16).Children(func() {
				for _, cat := range categories {
					if cat.id == a.settings {
						ui.Text(c, cat.title).FontSize(22).FontWeight(700)
						cat.build(c)
					}
				}
			})
		})
	})
}

// settingsGroup 一个分组：标题 + 一张带分割线的卡片，rows 构建各行。
func settingsGroup(c *ui.Context, title string, rows func()) {
	t := c.Theme()
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(12.5).FontWeight(600).TextColor(t.TextMuted).Padding(0, 4, 0, 4)
		}
		ui.Column(c).
			FillWidth().
			Radius(12).
			Background(t.Surface).
			Border(1, t.Border).
			Dividers(1, t.Border).
			Children(rows)
	})
}

// settingsRow 一个设置行：左侧标题 + 说明，右侧控件。
func settingsRow(c *ui.Context, title, desc string, control func(c *ui.Context)) {
	t := c.Theme()
	ui.Row(c).
		FillWidth().
		Padding(12, 16).
		Gap(16).
		AlignItems(ui.Center).
		MinHeight(56).
		Children(func() {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, title).FontSize(14).FontWeight(500)
				if desc != "" {
					ui.Text(c, desc).FontSize(12.5).TextColor(t.TextMuted).LineHeight(1.4)
				}
			})
			if control != nil {
				control(c)
			}
		})
}

// settingsStackedRow 控件在文字下方铺满一行的设置行。
func settingsStackedRow(c *ui.Context, title, desc string, control func(c *ui.Context)) {
	t := c.Theme()
	ui.Column(c).
		FillWidth().
		Padding(12, 16).
		Gap(12).
		Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				ui.Text(c, title).FontSize(14).FontWeight(500)
				if desc != "" {
					ui.Text(c, desc).FontSize(12.5).TextColor(t.TextMuted).LineHeight(1.4)
				}
			})
			if control != nil {
				control(c)
			}
		})
}

// ---------- 通用 ----------

func (a *App) settingsGeneral(c *ui.Context) {
	settingsGroup(c, "外观", func() {
		settingsRow(c, "明暗模式", "浅色、深色或跟随系统外观", a.themeControl)
		settingsRow(c, "浅色风格", "浅色模式下使用纯白还是柔和的灰白背景", a.lightStyleControl)
		settingsStackedRow(c, "主题色", "强调色，用于按钮、选中项和焦点环", a.accentControl)
	})
	settingsGroup(c, "行为", func() {
		settingsRow(c, "关闭时最小化到托盘", "点击窗口关闭按钮时隐藏到系统托盘，而不是退出", func(c *ui.Context) {
			if ui.Switch(c.Key("close-to-tray"), &a.cfg.CloseToTray).Changed() {
				a.saveCfg()
			}
		})
		settingsRow(c, "自动检查更新", "启动时检查新版本", func(c *ui.Context) {
			if ui.Switch(c.Key("auto-update"), &a.cfg.AutoCheckUpdate).Changed() {
				a.saveCfg()
			}
		})
	})
}

// ---------- 音乐库 ----------

func (a *App) settingsLibrary(c *ui.Context) {
	settingsGroup(c, "扫描目录", func() {
		settingsStackedRow(c, "音乐目录", "扫描这些目录中的音频文件", a.musicDirsControl)
		settingsRow(c, "启动时重新扫描", "每次启动自动扫描音乐目录", func(c *ui.Context) {
			if ui.Switch(c.Key("rescan-startup"), &a.cfg.ReScanOnStartup).Changed() {
				a.saveCfg()
			}
		})
		settingsRow(c, "扫描曲库", "立即扫描全部音乐目录", a.rescanNowControl)
	})
}

// ---------- 播放 ----------

func (a *App) settingsPlayback(c *ui.Context) {
	settingsGroup(c, "音量", func() {
		settingsStackedRow(c, "默认音量", "播放器启动时的音量", a.volumeControl)
	})
}

// ---------- 关于 ----------

func (a *App) settingsAbout(c *ui.Context) {
	t := c.Theme()
	settingsGroup(c, "", func() {
		ui.Row(c).FillWidth().Padding(16).Gap(14).AlignItems(ui.Center).Children(func() {
			ui.Box(c).
				Size(48, 48).
				Radius(12).
				Background(t.Accent).
				Center().
				Children(func() {
					components.Icon(c, lucide.Music).Size(24, 24).TextColor(t.AccentText)
				})
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, appName).FontSize(15).FontWeight(700)
				ui.Text(c, "基于 Go 和 MyGo 的本地音乐播放器").FontSize(12.5).TextColor(t.TextMuted)
			})
		})
	})
}

// themeControl 明暗模式选择。
func (a *App) themeControl(c *ui.Context) {
	a.choiceControl(c, "theme", modeOptions, &a.cfg.Theme, false)
}

// lightStyleControl 浅色风格选择；深色模式下风格无意义，禁用。
func (a *App) lightStyleControl(c *ui.Context) {
	a.choiceControl(c, "light-style", lightStyleOptions, &a.cfg.LightStyle, a.cfg.Theme == "dark")
}

// accentSwatch 色块的直径。
const accentSwatch = 20

// accentControl 主题色选择：一排色块，点击选中。
func (a *App) accentControl(c *ui.Context) {
	ui.Row(c).Gap(10).Children(func() {
		for _, p := range style.AccentPresets() {
			color := p.Color
			selected := a.cfg.Accent == p.ID

			// 固定尺寸的圆形按钮，内部用固定尺寸的色块，不依赖 grow/shrink
			b := ui.ButtonBase(c.Key("accent-"+p.ID)).
				Size(accentSwatch+8, accentSwatch+8).
				Radius((accentSwatch + 8) / 2).
				Center().
				FocusRing(false).
				Label(p.Label)

			// 外环：选中时实心主色，悬浮时主色淡环，其余透明
			ring := ui.Transparent
			switch {
			case selected:
				ring = color
			case b.Hovered():
				ring = color.Alpha(0.45)
			}
			b.Background(ring)

			b.Children(func() {
				// 环与色块之间留一圈背景色，形成“圆环”效果
				ui.Box(c).
					Size(accentSwatch+4, accentSwatch+4).
					Radius((accentSwatch + 4) / 2).
					Background(c.Theme().Background).
					Center().
					Children(func() {
						ui.Box(c).
							Size(accentSwatch, accentSwatch).
							Radius(accentSwatch / 2).
							Background(color)
					})
			})

			// 悬浮时色块略微放大，给出更明显的反馈
			if !selected && b.Hovered() {
				b.Scale(1.12, 1.12)
			}

			if b.Clicked() {
				a.cfg.Accent = p.ID
				a.applyThemeAsync()
			}
		}
	})
}

// musicDirsControl 音乐目录列表：展示、添加、删除。
func (a *App) musicDirsControl(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		if len(a.cfg.MusicDirs) == 0 {
			ui.Text(c, "尚未添加音乐目录，点击下方按钮添加").
				FontSize(12.5).
				TextColor(t.TextMuted)
		}
		for _, dir := range slices.Clone(a.cfg.MusicDirs) {
			a.musicDirRow(c, dir)
		}

		add := components.Button(c, "添加目录", components.ButtonSecondary)
		if add.Clicked() {
			a.addMusicDir()
		}
	})
}

// musicDirRow 单个目录行：图标 + 路径 + 删除按钮。
func (a *App) musicDirRow(c *ui.Context, dir string) {
	t := c.Theme()
	ui.Row(c).
		FillWidth().
		Height(38).
		PaddingX(10).
		Gap(10).
		Radius(8).
		AlignItems(ui.Center).
		Background(t.Surface).
		Children(func() {
			components.Icon(c, lucide.FolderOpen).Size(15, 15).TextColor(t.TextMuted)
			ui.Text(c, dir).
				Grow(1).
				Shrink(1).
				MinWidth(0).
				SingleLine().
				FontSize(12.5)
			a.iconButton(c, "remove-"+dir, lucide.Trash, "移除目录", func() {
				a.removeMusicDir(dir)
			})
		})
}

// iconButton 小图标按钮。
func (a *App) iconButton(c *ui.Context, key string, icon func() *ui.SVG, label string, action func()) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(key)).
		Size(28, 28).
		Radius(7).
		Center().
		FocusRing(false).
		Label(label)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		components.Icon(c, icon).Size(14, 14).TextColor(t.TextMuted)
	})
	return b.OnClick(action)
}

// rescanNowControl 立即扫描按钮（扫描功能下一阶段接入）。
func (a *App) rescanNowControl(c *ui.Context) {
	scan := components.Button(c, "立即扫描", components.ButtonPrimary)
	if scan.Clicked() {
		if len(a.cfg.MusicDirs) == 0 {
			a.notify("请先添加音乐目录")
			return
		}
		a.notify("扫描功能即将接入")
	}
}

// volumeControl 音量滑条。
func (a *App) volumeControl(c *ui.Context) {
	vol := float64(a.cfg.Volume)
	s := ui.Slider(c.Key("volume"), &vol, 0, 1).FillWidth().MaxWidth(360)
	if s.Changed() {
		a.cfg.Volume = float32(vol)
		a.saveCfg()
	}
}

// addMusicDir 通过系统对话框选择目录并加入配置。
// 对话框会阻塞等待用户操作，因此放在 goroutine 中运行。
func (a *App) addMusicDir() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "选择音乐目录",
			Directory: true,
			Multiple:  true,
			Parent:    a.window,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() {
			added := 0
			for _, p := range paths {
				if p == "" || slices.Contains(a.cfg.MusicDirs, p) {
					continue
				}
				a.cfg.MusicDirs = append(a.cfg.MusicDirs, p)
				added++
			}
			if added > 0 {
				a.saveCfg()
				a.notify("已添加音乐目录")
			} else {
				a.notify("目录已在列表中")
			}
		})
	}()
}

// removeMusicDir 从配置中移除目录。
func (a *App) removeMusicDir(dir string) {
	dirs := make([]string, 0, len(a.cfg.MusicDirs))
	for _, d := range a.cfg.MusicDirs {
		if d != dir {
			dirs = append(dirs, d)
		}
	}
	a.cfg.MusicDirs = dirs
	a.saveCfg()
}
