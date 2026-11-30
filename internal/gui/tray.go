package gui

import (
	"github.com/egoist/mygo"

	"github.com/kamiertop/ktm/assets"
)

func (a *App) setTray() error {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示窗口", Click: a.menuFunc(a.window.Show)},
		{Label: "隐藏窗口", Click: a.menuFunc(a.window.Hide)},

		mygo.Separator(),

		{Label: "退出", Click: a.menuFunc(a.quit)},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:   appName,
		Icon: assets.TrayIconSVG,
		// 不用 template 模式：那是给单色图标准备的，系统会按面板深浅重新染色；
		// 我们的托盘图标是彩色的，在深浅面板上都应该保持原样。
		IconIsTemplate: false,
		Menu:           menu,
	})
	if err != nil {
		return err
	}
	// Linux: 双击唤出
	tray.OnClick(a.window.Show)

	a.tray = tray

	return nil
}

func (a *App) menuFunc(fn func()) func(*mygo.MenuItem, *mygo.Window) {
	return func(item *mygo.MenuItem, window *mygo.Window) {
		fn()
	}
}
