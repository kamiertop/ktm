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
}
