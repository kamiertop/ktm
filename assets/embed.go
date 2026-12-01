package assets

import "embed"

var (
	//go:embed icon.png
	AppIconPNG []byte

	//go:embed tray.png
	TrayIconSVG []byte

	//go:embed covers/*.jpg
	HomeCovers embed.FS
)
