package gui

import (
	"bytes"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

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
	if cover := decodeCover(embedded, maxSide); cover != nil {
		return cover
	}
	dir, file := filepath.Split(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, name := range []string{strings.TrimSuffix(file, filepath.Ext(file)), "cover", "folder", "front", "album", "artwork"} {
		for _, entry := range entries {
			ext := filepath.Ext(entry.Name())
			switch strings.ToLower(ext) {
			case ".jpg", ".jpeg", ".png", ".webp":
			default:
				continue
			}
			if entry.Type().IsRegular() && strings.EqualFold(strings.TrimSuffix(entry.Name(), ext), name) {
				if cover := decodeCover(readCoverFile(filepath.Join(dir, entry.Name())), maxSide); cover != nil {
					return cover
				}
			}
		}
	}
	return nil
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
