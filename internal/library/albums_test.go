package library

import (
	"slices"
	"testing"

	"github.com/kamiertop/ktm/internal/sound"
)

func TestGroupAlbumsWithGuestCredits(t *testing.T) {
	paths := []string{"guest", "solo", "unrelated", "compilation-a", "compilation-b"}
	tags := map[string]sound.TrackMetadata{
		"guest":         {Album: "Same Title", Artist: "主唱、嘉宾", Track: 2},
		"solo":          {Album: "Same Title", Artist: "主唱", Track: 1},
		"unrelated":     {Album: "Same Title", Artist: "另一位歌手", Track: 1},
		"compilation-a": {Album: "Compilation", AlbumArtist: "Various Artists", Artist: "主唱", Disc: 2, Track: 1},
		"compilation-b": {Album: "Compilation", AlbumArtist: "Various Artists", Artist: "嘉宾", Disc: 1, Track: 4},
	}
	albums := GroupAlbums(paths, tags)
	if len(albums) != 3 {
		t.Fatalf("grouped albums = %+v, want three", albums)
	}
	want := map[string][]string{
		"主唱":              {"solo", "guest"},
		"另一位歌手":           {"unrelated"},
		"Various Artists": {"compilation-b", "compilation-a"},
	}
	for _, album := range albums {
		if !slices.Equal(album.Songs, want[album.Artist]) {
			t.Errorf("album credit %q has tracks %q, want %q", album.Artist, album.Songs, want[album.Artist])
		}
	}
}
