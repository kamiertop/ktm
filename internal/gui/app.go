package gui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/ktm/assets"
	"github.com/kamiertop/ktm/component"
	"github.com/kamiertop/ktm/internal/config"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/kamiertop/ktm/internal/library"
	"github.com/kamiertop/ktm/internal/sound"
	"github.com/kamiertop/ktm/style"
)

const appName = "KTM"

// App 是应用的全部状态。所有字段只在主线程读写：
// 视图直接访问，其他 goroutine 通过 post 提交修改。
type App struct {
	track                   string
	trackTitle, trackArtist string
	trackCover              *ui.Bitmap
	position, duration      time.Duration
	nextProgress            time.Time
	modeBeforeRepeat        string
	shuffledSongs           []string
	playbackSource          []string
	resumeAfterTrack        string
	upNext                  []string
	playQueueOpen           bool
	session                 *sound.Player
	sessionFinished         bool
	transportBusy           bool
	ready, paused, opening  bool
	devices                 choices
	deviceStatus            string
	loadingDevices          bool
	fallbackNotified        string // 已提示过「未连接、已回退」的输出 ID，空表示未回退
	window                  *mygo.Window
	router                  *ui.Router
	tray                    *mygo.Tray
	cfg                     *config.Config
	db                      *db.DB
	volume                  float32 // 当前会话的音量
	settings                string  // 设置页当前选中的分类 ID
	songs                   []string
	searchTracks            []searchTrack
	search                  searchState
	songList                ui.ListState
	songGrid                ui.GridState
	songDetails             *songDetailsCache
	artists                 []library.Artist
	albums                  []library.Album
	albumGrid               ui.GridState
	groupCovers             *groupCoverCache
	groupThumbnails         map[db.GroupCoverKey][]byte
	artistList              ui.ListState
	artistGrid              ui.GridState
	favorites               map[string]bool
	playlists               []db.Playlist
	playlistsExpanded       bool
	playlistDialog          bool
	editingPlaylist         int64
	deletingPlaylist        int64
	playlistDeleteDialog    bool
	playlistName            string
	playlistSong            string
	playlistError           string
	scanContext             context.Context
	scanDone                chan struct{}
	scanStatus              string
	choosingMusicDirs       bool
	homeTracks              []homeTrack
	homeSlide               uint64
	cancelHomeCovers        context.CancelFunc

	// quitting 为 true 表示正在真正退出（区别于最小化到托盘）
	quitting bool
	// toast 是待显示的一次性提示
	toast string
	// themeOpen 标题栏主题下拉是否展开
	themeOpen bool
}

func Run() (err error) {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("加载配置: %w", err)
	}
	tursoDB, err := db.OpenDB()
	if err != nil {
		return fmt.Errorf("打开数据库: %w", err)
	}
	defer func() { err = errors.Join(err, tursoDB.Close()) }()
	scanned, err := tursoDB.Songs()
	if err != nil {
		return fmt.Errorf("读取曲库: %w", err)
	}
	favorites, playlists, err := tursoDB.Collections()
	if err != nil {
		return fmt.Errorf("读取收藏和歌单: %w", err)
	}
	scanContext, cancelScan := context.WithCancel(context.Background())

	a := &App{
		cfg: cfg, track: cfg.LastTrack,
		trackTitle:      cfg.LastTrackTitle,
		trackArtist:     cfg.LastTrackArtist,
		volume:          cfg.InitialVolume(),
		db:              tursoDB,
		router:          ui.NewRouter(cfg.StartPage),
		settings:        "general",
		songs:           scanned.Paths,
		searchTracks:    indexSearchTracks(scanned.Paths, scanned.Tags),
		artists:         library.GroupArtists(scanned.Paths, scanned.Tags),
		albums:          library.GroupAlbums(scanned.Paths, scanned.Tags),
		groupThumbnails: scanned.Covers,
		favorites:       favorites,
		playlists:       playlists,
		scanContext:     scanContext,
	}
	a.refreshPlaybackQueue()
	a.applyTheme()

	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{
			Title:             appName,
			Width:             1200,
			Height:            880,
			MinWidth:          760,
			MinHeight:         600,
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			Transparent:       true,
			Content:           ui.View(a.view),
			StateKey:          "main",
			URL:               "/",
		})
		a.window.OnMaximize(a.window.Invalidate)
		a.window.OnUnmaximize(a.window.Invalidate)
		a.window.OnClose(a.onClose)

		// GNOME(Wayland)依赖 .desktop 文件中的图标来显示窗口图标
		if err := a.window.SetIcon(assets.AppIconPNG); err != nil {
			slog.Error("set window icon failed", "error", err)
		}
		mygo.App.OnBeforeQuit(a.beforeQuit)
		a.refreshHomeTracks(false)
		a.loadPlayerCover(a.track)

		if err := a.setTray(); err != nil {
			slog.Error("create system tray failed", "error", err)
		}
		if a.cfg.ReScanOnStartup && a.canScanLibrary() {
			a.startLibraryScan()
		} else if scanned.NeedsMetadata || len(scanned.Covers) < len(a.artists)+len(a.albums) {
			a.updateLibrary(func() ([]string, error) { return scanned.Paths, nil })
		}
	})

	defer func() {
		cancelScan()
		if a.scanDone != nil {
			<-a.scanDone
		}
		a.stopPlayback()
	}()
	return mygo.App.Run()
}

// applyTheme 根据配置设置应用外观，需要在窗口创建前调用。
// 注意：不要在视图构建（渲染过程中）调用，SetSource 会同步执行
// native 主题切换，在渲染回调中重入 GTK 导致 panic。
func (a *App) applyTheme() {
	mygo.Theme.SetSource(themeSource(a.cfg.Theme))
}

// themeSource 把配置里的明暗模式映射到 mygo 的外观源。
// auto 对应 ThemeSystem：由 mygo 跟随桌面设置，我们不干预。
func themeSource(mode string) mygo.ThemeSource {
	switch mode {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

// applyThemeAsync 应用并保存用户刚改的主题设置。调用方在主线程。
//
// SetSource 会同步执行 native 主题切换，在视图构建过程中调用会重入 GTK，
// 所以放到 goroutine 里：onMain 会把它投递到主循环的空闲时机执行。
// 配置保存在当前（主）线程完成，cfg 不会被其他 goroutine 碰到。
func (a *App) applyThemeAsync() {
	if a.window == nil {
		return // 测试壳：没有窗口也没有真实副作用
	}
	source := themeSource(a.cfg.Theme)
	a.saveCfg()
	go mygo.Theme.SetSource(source)
	// 主题色的变化不经过 SetSource，需要主动重绘
	a.post(func() {})
}

// post 将 fn 切到主线程执行并触发重绘。
func (a *App) post(fn func()) {
	if a.window == nil {
		return
	}
	a.window.Update(func() {
		fn()
		a.window.Invalidate()
	})
}

// notify 显示一条提示。
func (a *App) notify(msg string) {
	a.toast = msg
}

// saveCfg 持久化配置并处理错误。
func (a *App) saveCfg() bool {
	if err := a.cfg.Save(); err != nil {
		slog.Error("save config failed", "error", err)
		a.notify("设置保存失败，请检查配置目录的写入权限")
		return false
	}
	return true
}

// quit 真正退出应用（托盘菜单使用；点窗口关闭按钮走托盘逻辑）。
func (a *App) quit() {
	mygo.App.Quit()
}

// beforeQuit 在退出流程开始时标记 quitting。
// 它在窗口关闭之前触发，这样 OnClose 就能区分“用户点关闭按钮”和“正在退出”：
// 前者可以转为隐藏到托盘，后者必须放行。
// 注意不要在这里 PreventDefault：Ctrl+C / SIGTERM 也走 Quit，拦截它们会让
// 终端需要按两次 Ctrl+C 才能退出。
func (a *App) beforeQuit(e *mygo.QuitEvent) {
	a.quitting = true
}

// onClose 处理窗口关闭按钮：配置了关闭到托盘时隐藏窗口而非退出。
func (a *App) onClose(e *mygo.CloseEvent) {
	if a.quitting || !a.cfg.CloseToTray || a.tray == nil {
		return
	}
	e.PreventDefault()
	a.window.Hide()
}

// themeFor 由当前帧的基础主题（mygo 已按跟随系统/浅色/深色解析）算出实际使用的主题：
// 套上用户选的主题色，浅色时再按需叠加柔和风格。
// 它是纯函数，可以直接单测。
func (a *App) themeFor(c *ui.Context) *ui.Theme {
	theme := *c.Theme()
	if p := style.FindAccent(a.cfg.Accent); p != nil {
		p.Apply(&theme)
	}
	if a.cfg.LightStyle == "soft" {
		style.ApplySoftLight(&theme)
	}
	return &theme
}

func (a *App) view(c *ui.Context) {
	a.settingsShortcut(c)
	c.SetTheme(a.themeFor(c))
	t := c.Theme()

	radius := style.RadiusWindow
	borderWidth := style.BorderAppWidth
	if a.window.IsMaximized() {
		radius = 0
		borderWidth = 0
	}
	c.Root().
		Background(t.Background).
		Radius(radius).
		Clip().
		Border(borderWidth, t.Border)

	ui.Row(c).
		Fill().
		AlignItems(ui.Stretch).
		Children(func() {
			// 左侧菜单贯穿整个窗口高度
			a.sidebar(c)

			// 右侧：标题栏 + 页面 + 底部播放栏
			ui.Column(c.Key("main")).
				Grow(1).
				Shrink(1).
				MinWidth(0).
				Children(func() {
					component.TitleBar(c, a.window, a.router, a.searchBar, a.themeSwitch)

					ui.Box(c.Key("content")).
						Grow(1).
						Shrink(1).
						MinWidth(0).
						Children(func() {
							a.router.View(c, func(r *ui.Route) {
								a.route(c, r)
							})
						})

					a.playerBar(c)
				})
		})

	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.playlistDialogView(c)
	a.playlistDeleteView(c)
}

func (a *App) settingsShortcut(c *ui.Context) {
	if !a.playlistDialog && !a.playlistDeleteDialog && c.Shortcut(ui.Ctrl, ui.KeyP) {
		a.search.open = false
		a.themeOpen = false
		a.playQueueOpen = false
		a.router.Push(routeSettings)
	}
}

// route 根据路径分发页面。
func (a *App) route(c *ui.Context, r *ui.Route) {
	switch {
	case r.Match(routeHome):
		r.Title("首页")
		a.pageHome(c)
	case r.Match(routeSongs):
		r.Title("歌曲")
		a.pageSongs(c)
	case r.Match(routeArtists):
		r.Title("歌手")
		a.pageArtists(c, r.Query("artist"))
	case r.Match(routeAlbums):
		r.Title("专辑")
		a.pageAlbums(c, r.Query("album"))
	case r.Match(routePlaylists):
		r.Title("歌单")
		a.pagePlaylists(c, r.Query("id"))
	case r.Match(routeFavorites):
		r.Title("我喜欢")
		a.pageFavorites(c)
	case r.Match(routeSettings):
		r.Title("设置")
		a.pageSettings(c)
	default:
		r.Title("首页")
		a.pageHome(c)
	}
}
