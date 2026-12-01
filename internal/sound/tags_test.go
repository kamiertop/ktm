package sound

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestReadArtistFromWAV(t *testing.T) {
	chunk := func(name string, data []byte) []byte {
		result := binary.LittleEndian.AppendUint32([]byte(name), uint32(len(data)))
		result = append(result, data...)
		if len(data)%2 != 0 {
			result = append(result, 0)
		}
		return result
	}
	info := chunk("LIST", append([]byte("INFO"), chunk("IART", []byte("G.E.M.\xb5\xcb\xd7\xcf\xc6\xe5\x00"))...))
	const artist = "G.E.M.邓紫棋"
	payload := append([]byte{3}, artist...)
	frame := binary.BigEndian.AppendUint32([]byte("TPE1"), uint32(len(payload)))
	frame = append(frame, 0, 0)
	frame = append(frame, payload...)
	id3 := append([]byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, byte(len(frame))}, frame...)

	for _, tc := range []struct {
		name   string
		chunks []byte
		want   string
	}{
		{"embedded ID3 takes precedence", append(chunk("id3 ", id3), info...), artist},
		{"invalid INFO remains valid UTF-8", info, "G.E.M.�"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "track.wav")
			wav := chunk("RIFF", append([]byte("WAVE"), tc.chunks...))
			if err := os.WriteFile(path, wav, 0600); err != nil {
				t.Fatal(err)
			}
			if got := ReadMetadata(path).Artist; got != tc.want {
				t.Errorf("artist = %q, want %q", got, tc.want)
			}
		})
	}
}
