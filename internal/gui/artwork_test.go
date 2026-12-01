package gui

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/db"
	"github.com/kamiertop/ktm/internal/library"
)

func TestTrackCoverPrefersEmbeddedArt(t *testing.T) {
	dir := t.TempDir()
	track := filepath.Join(dir, "track.mp3")
	cover := filepath.Join(dir, "FOLDER.PNG")
	var folderArt, embeddedArt bytes.Buffer
	for _, art := range []struct {
		buffer *bytes.Buffer
		width  int
	}{{&folderArt, 12}, {&embeddedArt, 24}} {
		if err := png.Encode(art.buffer, image.NewRGBA(image.Rect(0, 0, art.width, 16))); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(cover, folderArt.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	sample, err := os.ReadFile("../sound/testdata/tone.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(track, sample, 0600); err != nil {
		t.Fatal(err)
	}
	if width, _ := ui.ImageSize(loadTrackCover(track)); width != 12 {
		t.Fatalf("folder cover width = %v, want 12", width)
	}

	picture := append([]byte("\x00image/png\x00\x03\x00"), embeddedArt.Bytes()...)
	frame := append([]byte("APIC"), binary.BigEndian.AppendUint32(nil, uint32(len(picture)))...)
	frame = append(frame, 0, 0)
	frame = append(frame, picture...)
	n := len(frame)
	header := []byte{'I', 'D', '3', 3, 0, 0, byte(n >> 21 & 127), byte(n >> 14 & 127), byte(n >> 7 & 127), byte(n & 127)}
	if err := os.WriteFile(track, bytes.Join([][]byte{header, frame, sample}, nil), 0600); err != nil {
		t.Fatal(err)
	}
	if width, _ := ui.ImageSize(loadTrackCover(track)); width != 24 {
		t.Fatalf("embedded cover width = %v, want 24", width)
	}
	withoutCover := filepath.Join(t.TempDir(), "first.mp3")
	if err := os.WriteFile(withoutCover, sample, 0600); err != nil {
		t.Fatal(err)
	}
	covers, err := scanGroupCovers(t.Context(), []library.Artist{{Key: "artist", Songs: []string{withoutCover, track}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	thumbnail := covers[db.GroupCoverKey{Page: routeArtists, Group: "artist"}]
	if width, _ := ui.ImageSize(decodeCover(thumbnail, groupCoverSize)); width != 24 {
		t.Fatalf("group cover width = %v, want the second track's embedded cover", width)
	}
}

func TestArtworkDirectoryIndexCachesMisses(t *testing.T) {
	dir := t.TempDir()
	index := make(artworkIndex)
	index.visit(filepath.Join(dir, "first.mp3"), nil, func([]byte) bool {
		t.Fatal("unexpected artwork in an empty directory")
		return false
	})
	if err := os.WriteFile(filepath.Join(dir, "Σ.PNG"), []byte("example image"), 0600); err != nil {
		t.Fatal(err)
	}
	track := filepath.Join(dir, "ς.mp3")
	index.visit(track, nil, func([]byte) bool {
		t.Fatal("the directory index re-read a cached directory")
		return false
	})
	var found bool
	make(artworkIndex).visit(track, nil, func([]byte) bool {
		found = true
		return true
	})
	if !found {
		t.Fatal("a fresh scan did not find the case-insensitive sidecar")
	}
}
