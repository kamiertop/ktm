package gui

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/style"
)

// settingsCategory 设置页的一个分类页。build 在主线程构建该分类的内容。
type settingsCategory struct {
	id    string
	title string
	icon  func() *ui.SVG
	build func()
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
func (a *App) pageSettings() {
	categories := a.settingsCategories()

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// 左侧分类导航，与主导航同一套样式
		ui.Column().
			Style(s.Width(200), s.NoShrink(true), s.Height(s.Fill), s.Padding(24, 8, 8, 8), s.Gap(2)).
			Children(func() {
				ui.Text("设置").Style(s.FontSize(14), s.FontWeight(700), s.Padding(0, 0, 10, 12))
				for _, cat := range categories {
					a.navButton("settings-"+cat.id, cat.title, cat.icon, a.settings == cat.id, func() {
						a.settings = cat.id
						if cat.id == "playback" {
							a.refreshDevices()
						}
					})
				}
			})

		// 分割线
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Border))

		// 右侧内容
		ui.ScrollView().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24, 28, 32, 28), s.Gap(16)).Children(func() {
				for _, cat := range categories {
					if cat.id == a.settings {
						ui.Text(cat.title).Style(s.FontSize(22), s.FontWeight(700))
						cat.build()
					}
				}
			})
		})
	})
}

// settingsGroup 一个分组：标题 + 一张带分割线的卡片，rows 构建各行。
func settingsGroup(title string, rows func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted), s.Padding(0, 4, 0, 4))
		}
		ui.Column().
			Style(s.Width(s.Fill), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
			Dividers(s.Rule{Width: 1, Color: s.Palette.Border}).
			Children(rows)
	})
}

// settingsRow 一个设置行：左侧标题 + 说明，右侧控件。
func settingsRow(title, desc string, control func()) {
	ui.Row().
		Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(16), s.Align(s.Center), s.MinHeight(56)).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(500))
				if desc != "" {
					ui.Text(desc).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
				}
			})
			if control != nil {
				control()
			}
		})
}

// settingsStackedRow 控件在文字下方铺满一行的设置行。
func settingsStackedRow(title, desc string, control func()) {
	ui.Column().
		Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(12)).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(500))
				if desc != "" {
					ui.Text(desc).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
				}
			})
			if control != nil {
				control()
			}
		})
}

// ---------- 通用 ----------

func (a *App) settingsGeneral() {
	settingsGroup("外观", func() {
		settingsRow("明暗模式", "浅色、深色或跟随系统外观", a.themeControl)
		settingsRow("浅色风格", "浅色模式下使用纯白还是柔和的灰白背景", a.lightStyleControl)
		settingsStackedRow("主题色", "强调色，用于按钮、选中项和焦点环", a.accentControl)
	})
	settingsGroup("行为", func() {
		settingsRow("启动页面", "打开播放器时显示的页面", func() {
			var pages choices
			for _, item := range navItems {
				pages = append(pages, choice{item.path, item.label, item.icon})
			}
			choiceControl("start-page", pages, &a.cfg.StartPage, false, func() {
				a.saveCfg()
			})
		})
		settingsRow("关闭时最小化到托盘", "点击窗口关闭按钮时隐藏到系统托盘，而不是退出", func() {
			value := ui.NewSignal(a.cfg.CloseToTray)
			ui.Switch(value, "").Key("close-to-tray").OnChange(func() {
				a.cfg.CloseToTray = value.Get()
				a.saveCfg()
			})
		})
		settingsRow("自动检查更新", "更新器接入后，启动时检查新版本", func() {
			value := ui.NewSignal(a.cfg.AutoCheckUpdate)
			ui.Switch(value, "").Key("auto-update").OnChange(func() {
				a.cfg.AutoCheckUpdate = value.Get()
				a.saveCfg()
			})
		})
	})
}

// ---------- 音乐库 ----------

func (a *App) settingsLibrary() {
	settingsGroup("扫描目录", func() {
		settingsStackedRow("音乐目录", "添加目录后自动扫描", a.musicDirsControl)
		settingsRow("包含子目录", "同时查找子目录中的歌曲", func() {
			value := ui.NewSignal(a.cfg.ScanSubdirs)
			ui.Switch(value, "").Key("scan-subdirs").OnChange(func() {
				a.cfg.ScanSubdirs = value.Get()
				a.saveCfg()
			})
		})
		settingsRow("包含隐藏文件", "扫描隐藏的音频文件和隐藏目录", func() {
			value := ui.NewSignal(a.cfg.ScanHidden)
			ui.Switch(value, "").Key("scan-hidden").OnChange(func() {
				a.cfg.ScanHidden = value.Get()
				a.saveCfg()
			})
		})
		settingsRow("启动时重新扫描", "每次启动自动扫描音乐目录", func() {
			value := ui.NewSignal(a.cfg.ReScanOnStartup)
			ui.Switch(value, "").Key("rescan-startup").OnChange(func() {
				a.cfg.ReScanOnStartup = value.Get()
				a.saveCfg()
			})
		})
		status := a.scanStatus
		if status == "" {
			status = "扫描后可在歌曲页查看结果"
		}
		settingsRow("更新歌曲列表", status, a.scanLibraryButton)
	})
}

// ---------- 播放 ----------

func (a *App) settingsPlayback() {
	settingsGroup("播放队列", func() {
		settingsRow("记住上次播放的音乐", "下次启动时在播放栏显示上次的曲目，点击后从头播放", func() {
			value := ui.NewSignal(a.cfg.RememberTrack)
			ui.Switch(value, "").Key("remember-track").OnChange(func() {
				a.cfg.RememberTrack = value.Get()
				a.cfg.LastTrack, a.cfg.LastTrackTitle, a.cfg.LastTrackArtist = "", "", ""
				if a.cfg.RememberTrack {
					a.cfg.LastTrack = a.track
					a.cfg.LastTrackTitle, a.cfg.LastTrackArtist = a.trackTitle, a.trackArtist
				}
				a.saveCfg()
			})
		})
		settingsRow("播放顺序", "选择曲库的播放方式", func() {
			modes := choices{{"sequence", "顺序播放", nil}, {"repeat_all", "列表循环", nil}, {"repeat_one", "单曲循环", nil}, {"shuffle", "随机播放", nil}}
			mode := a.cfg.PlayMode
			choiceControl("play-mode", modes, &mode, false, func() {
				a.setPlayMode(mode)
				a.refresh()
			})
		})
	})
	settingsGroup("音频输出", func() {
		settingsStackedRow("输出设备", "选择当前播放器使用的耳机、音箱或声卡", func() {
			a.outputDeviceControl()
			label := "刷新设备"
			if a.loadingDevices {
				label = "正在读取设备…"
			}
			ui.Button(label).Disabled(a.loadingDevices).OnClick(a.action(a.refreshDevices))

			if status := a.outputStatus(); status != "" {
				ui.Text(status).Style(s.FontSize(12.5))
			}
		})
	})
	settingsGroup("音量", func() {
		settingsStackedRow("当前音量", "与底部播放栏同步", func() {
			volumeControl("current-volume", a.volumeSignal(), a.setVolume)
		})
		settingsRow("记住音量", "下次启动时恢复上次使用的音量", func() {
			value := ui.NewSignal(a.cfg.RememberVolume)
			ui.Switch(value, "").Key("remember-volume").OnChange(func() {
				a.cfg.RememberVolume = value.Get()
				defer a.refresh()
				if a.cfg.RememberVolume {
					a.cfg.Volume = a.volume
				}
				a.saveCfg()
			})
		})
		if !a.cfg.RememberVolume {
			settingsStackedRow("启动音量", "从下次启动起使用", func() {
				volumeControl("startup-volume", ui.NewSignal(float64(a.cfg.StartupVolume)), func(v float32) {
					a.cfg.StartupVolume = v
					a.saveCfg()
				})
			})
		}
	})
}

// ---------- 关于 ----------

func (a *App) settingsAbout() {
	settingsGroup("", func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Box().
				Style(s.Width(48), s.Height(48), s.Radius(12), s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					ui.Icon(lucide.Music).Style(s.Width(24), s.Height(24)).Style(s.TextColor(s.Palette.AccentText))
				})
			ui.Column().Style(s.Gap(3)).Children(func() {
				ui.Text(appName).Style(s.FontSize(15), s.FontWeight(700))
				ui.Text("基于 Go 和 MyGo 的本地音乐播放器").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

// themeControl 明暗模式选择。
func (a *App) themeControl() {
	choiceControl("theme", modeOptions, &a.cfg.Theme, false, func() {
		defer a.refresh()
		a.applyThemeAsync()
	})
}

// lightStyleControl 浅色风格选择；深色模式下风格无意义，禁用。
func (a *App) lightStyleControl() {
	choiceControl("light-style", lightStyleOptions, &a.cfg.LightStyle, a.cfg.Theme == "dark", func() {
		defer a.refresh()
		a.applyThemeAsync()
	})
}

// accentSwatch 色块的直径。
const accentSwatch = 20

// accentControl 主题色选择：一排色块，点击选中。
func (a *App) accentControl() {
	ui.Row().Style(s.Gap(10)).Children(func() {
		for _, p := range style.AccentPresets() {
			color := p.Color
			selected := a.cfg.Accent == p.ID

			// 固定尺寸的圆形按钮，内部用固定尺寸的色块，不依赖 grow/shrink
			b := ui.ButtonBase().Key("accent-"+p.ID).
				Style(s.Width(accentSwatch+8), s.Height(accentSwatch+8), s.Radius((accentSwatch+8)/2), s.Align(s.Center), s.Justify(s.Center)).
				FocusRing(false).
				Label(p.Label)

			// 外环：选中时实心主色，悬浮时主色淡环，其余透明
			ring := s.Transparent

			switch {
			case selected:
				ring = color
			default:
				b.Style(s.Hover(s.Background(color.Alpha(0.45))))
			}

			b.Style(s.Background(ring))

			b.Children(func() {
				// 环与色块之间留一圈背景色，形成“圆环”效果
				ui.Box().
					Style(s.Width(accentSwatch+4), s.Height(accentSwatch+4), s.Radius((accentSwatch+4)/2), s.Background(s.Palette.Background), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						ui.Box().
							Style(s.Width(accentSwatch), s.Height(accentSwatch), s.Radius(accentSwatch/2), s.Background(color))
					})
			})

			// 悬浮时色块略微放大，给出更明显的反馈

			if !selected {
				b.Style(s.Hover(s.Scale(1.12)))
			}

			b.OnClick(func() {
				defer a.refresh()
				a.cfg.Accent = p.ID
				a.applyThemeAsync()
			})
		}
	})
}

// musicDirsControl 音乐目录列表：展示、添加、删除。
func (a *App) musicDirsControl() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		if len(a.cfg.MusicDirs) == 0 {
			ui.Text("尚未添加音乐目录，点击下方按钮添加").
				Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
		}
		for _, dir := range slices.Clone(a.cfg.MusicDirs) {
			a.musicDirRow(dir)
		}

		a.addMusicDirButton("添加目录", ui.Button[string])
	})
}

// musicDirRow 单个目录行：图标 + 路径 + 删除按钮。
func (a *App) musicDirRow(dir string) {
	ui.Row().
		Style(s.Width(s.Fill), s.Height(38), s.Padding(0, 10, 0, 10), s.Gap(10), s.Radius(8), s.Align(s.Center), s.Background(s.Palette.Surface)).
		Children(func() {
			ui.Icon(lucide.FolderOpen).Style(s.Width(15), s.Height(15)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(dir).
				Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(12.5))
			a.iconButton("remove-"+dir, lucide.Trash, "移除目录", func() {
				a.removeMusicDir(dir)
			}).Disabled(a.choosingMusicDirs || a.scanDone != nil)
		})
}

// iconButton 小图标按钮。
func (a *App) iconButton(key string, icon func() *ui.SVG, label string, action func()) ui.Element {
	b := ui.ButtonBase().Key(key).
		Style(s.Width(28), s.Height(28), s.Radius(7), s.Align(s.Center), s.Justify(s.Center)).
		FocusRing(false).
		Label(label)

	b.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(14), s.Height(14)).Style(s.TextColor(s.Palette.TextMuted))
	})
	return b.OnClick(a.action(action))
}

// volumeControl 使用百分比展示并编辑音量。
func volumeControl(key string, value *ui.Signal[float64], change func(float32)) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Slider(value, 0, 1).Key(key).Style(s.Grow(1), s.MaxWidth(360)).OnChange(func() {
			change(float32(value.Get()))
		})
		ui.Text(func() string { return fmt.Sprintf("%.0f%%", value.Get()*100) }).Style(s.Width(42))
	})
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

func (a *App) outputDeviceControl() {
	opts := a.devices
	if len(opts) == 0 {
		opts = choices{{systemOutput, systemOutputLabel, nil}}
	}
	if opts.find(a.cfg.OutputDevice).value != a.cfg.OutputDevice {
		opts = append(opts, choice{a.cfg.OutputDevice, offlineOutputLabel, nil})
	}
	selected := opts.find(a.cfg.OutputDevice).label

	value := ui.NewSignal(selected)
	ui.Select(value, opts.labels()).Key("output-device").Style(s.Width(s.Fill)).Disabled(a.opening || (a.session != nil && !a.ready)).OnChange(func() {
		defer a.refresh()
		selected = value.Get()
		for _, opt := range opts {
			if opt.label == selected {
				a.selectOutput(opt.value)
				break
			}
		}
	})
}
