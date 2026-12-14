package gui

import (
	"bytes"
	"container/list"
	"context"
	"image"
	"image/jpeg"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/kamiertop/ktm/internal/library"
	"github.com/kamiertop/ktm/internal/sound"

	"golang.org/x/image/draw"
)

const maxGroupCovers = 96
const groupCoverSize = 256

type groupCoverEntry struct {
	key    db.GroupCoverKey
	bitmap *ui.Bitmap
}

type groupCoverCache struct {
	items  map[db.GroupCoverKey]*list.Element
	recent list.List
}

func scanGroupCovers(ctx context.Context, artists []library.Artist, albums []library.Album) (map[db.GroupCoverKey][]byte, error) {
	covers := make(map[db.GroupCoverKey][]byte, len(artists)+len(albums))
	tried := make(map[string][]byte)
	artwork := make(artworkIndex)

	firstCover := func(songs []string) []byte {
		for _, path := range songs {
			if ctx.Err() != nil {
				break
			}
			thumbnail, exists := tried[path]
			if !exists {
				artwork.visit(path, sound.ReadTags(path).Cover, func(data []byte) bool {
					thumbnail = coverThumbnail(data)
					return thumbnail != nil
				})
				tried[path] = thumbnail
			}
			if thumbnail != nil {
				return thumbnail
			}
		}
		return nil
	}

	for _, artist := range artists {
		covers[db.GroupCoverKey{Page: routeArtists, Group: artist.Key}] = firstCover(artist.Songs)
	}
	for _, album := range albums {
		covers[db.GroupCoverKey{Page: routeAlbums, Group: album.Key}] = firstCover(album.Songs)
	}
	return covers, ctx.Err()
}

func coverThumbnail(data []byte) []byte {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return nil
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	var thumbnail bytes.Buffer
	if largest := max(cfg.Width, cfg.Height); largest > groupCoverSize {
		w := max(1, cfg.Width*groupCoverSize/largest)
		h := max(1, cfg.Height*groupCoverSize/largest)
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		src = dst
	}
	if err := jpeg.Encode(&thumbnail, src, &jpeg.Options{Quality: 85}); err != nil {
		return nil
	}
	return thumbnail.Bytes()
}

func (a *App) groupCover(page, group string) *ui.Bitmap {
	key := db.GroupCoverKey{Page: page, Group: group}
	data := a.groupThumbnails[key]
	if len(data) == 0 {
		return nil
	}
	if a.groupCovers == nil {
		a.groupCovers = &groupCoverCache{items: make(map[db.GroupCoverKey]*list.Element)}
	}
	cache := a.groupCovers
	if entry := cache.items[key]; entry != nil {
		cache.recent.MoveToFront(entry)
		return entry.Value.(groupCoverEntry).bitmap
	}
	bitmap := decodeCover(data, groupCoverSize)
	cache.items[key] = cache.recent.PushFront(groupCoverEntry{key, bitmap})
	if cache.recent.Len() > maxGroupCovers {
		oldest := cache.recent.Back()
		delete(cache.items, oldest.Value.(groupCoverEntry).key)
		cache.recent.Remove(oldest)
	}
	return bitmap
}

func groupArtwork(cover *ui.Bitmap, icon func() *ui.SVG, iconSize float32) {
	if cover != nil {
		ui.Image(cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		return
	}
	ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize)).Style(s.TextColor(s.Palette.Accent))
}
