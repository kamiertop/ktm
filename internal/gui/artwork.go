package gui

import (
	"bytes"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/sound"
)

const maxArtworkBytes = 16 << 20

func loadTrackCover(path string) *ui.Bitmap {
	return loadTrackCoverScaled(path, 640)
}

func loadTrackCoverScaled(path string, maxSide int) *ui.Bitmap {
	return loadCover(path, sound.ReadTags(path).Cover, maxSide)
}

func loadCover(path string, embedded []byte, maxSide int) *ui.Bitmap {
	var cover *ui.Bitmap
	make(artworkIndex).visit(path, embedded, func(data []byte) bool {
		cover = decodeCover(data, maxSide)
		return cover != nil
	})
	return cover
}

// artworkIndex remembers the image filenames in each visited directory.
type artworkIndex map[string]map[string][]string

// visit offers embedded artwork first, followed by matching image files.
func (index artworkIndex) visit(path string, embedded []byte, accept func([]byte) bool) {
	if len(embedded) > 0 && accept(embedded) {
		return
	}
	dir, file := filepath.Dir(path), filepath.Base(path)
	images, cached := index[dir]
	if !cached {
		images = directoryArtwork(dir)
		index[dir] = images
	}
	for _, name := range []string{strings.TrimSuffix(file, filepath.Ext(file)), "cover", "folder", "front", "album", "artwork"} {
		for _, image := range images[artworkNameKey(name)] {
			if data := readCoverFile(image); len(data) > 0 && accept(data) {
				return
			}
		}
	}
}

func directoryArtwork(dir string) map[string][]string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	images := make(map[string][]string)
	for _, entry := range entries {
		ext := filepath.Ext(entry.Name())
		switch strings.ToLower(ext) {
		case ".jpg", ".jpeg", ".png", ".webp":
			if entry.Type().IsRegular() {
				name := artworkNameKey(strings.TrimSuffix(entry.Name(), ext))
				images[name] = append(images[name], filepath.Join(dir, entry.Name()))
			}
		}
	}
	return images
}

func artworkNameKey(name string) string {
	return strings.Map(func(r rune) rune {
		key := r
		for folded := unicode.SimpleFold(r); folded != r; folded = unicode.SimpleFold(folded) {
			key = min(key, folded)
		}
		return key
	}, name)
}

func readCoverFile(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxArtworkBytes {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, maxArtworkBytes+1))
	if err != nil || len(data) > maxArtworkBytes {
		return nil
	}
	return data
}

func decodeCover(data []byte, maxSide int) *ui.Bitmap {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 4096 || cfg.Height > 4096 {
		return nil
	}
	bitmap, _ := ui.DecodeBitmapScaled(data, maxSide)
	return bitmap
}
