package library

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/kamiertop/ktm/internal/sound"
)

type Album struct {
	Key, Name, Artist string
	Songs             []string
}

func GroupAlbums(paths []string, tags map[string]sound.TrackMetadata) []Album {
	credits := make(map[string]map[string]string)
	for _, path := range paths {
		tag := tags[path]
		name := strings.ToLower(strings.TrimSpace(tag.Album))
		artist := strings.TrimSpace(tag.AlbumArtist)
		if artist == "" {
			artist = strings.TrimSpace(tag.Artist)
		}
		if name == "" || artist == "" {
			continue
		}
		if credits[name] == nil {
			credits[name] = make(map[string]string)
		}
		key := strings.ToLower(artist)
		if _, exists := credits[name][key]; !exists {
			credits[name][key] = artist
		}
	}
	var albums []Album
	indices := make(map[string]int)
	for _, path := range paths {
		tag := tags[path]
		name := strings.TrimSpace(tag.Album)
		if name == "" {
			continue
		}
		artist := strings.TrimSpace(tag.AlbumArtist)
		if artist == "" {
			artist = albumTrackCredit(strings.TrimSpace(tag.Artist), credits[strings.ToLower(name)])
		}
		key := strings.ToLower(name) + "\x00" + strings.ToLower(artist)
		i, exists := indices[key]
		if !exists {
			i = len(albums)
			indices[key] = i
			albums = append(albums, Album{Key: key, Name: name, Artist: artist})
		}
		albums[i].Songs = append(albums[i].Songs, path)
	}
	for _, album := range albums {
		slices.SortStableFunc(album.Songs, func(a, b string) int {
			first, second := tags[a], tags[b]
			return cmp.Or(
				cmp.Compare(max(1, first.Disc), max(1, second.Disc)),
				cmp.Compare(trackOrder(first.Track), trackOrder(second.Track)),
			)
		})
	}
	slices.SortFunc(albums, func(a, b Album) int { return strings.Compare(a.Key, b.Key) })
	return albums
}

// A guest credit can use an artist credited alone on the same album when the
// tags point to exactly one such artist.
func albumTrackCredit(artist string, credits map[string]string) string {
	parts := strings.FieldsFunc(artist, func(r rune) bool {
		return r == '、' || r == ';' || r == '；'
	})
	if len(parts) < 2 {
		return artist
	}
	var match string
	for _, part := range parts {
		if candidate := credits[strings.ToLower(strings.TrimSpace(part))]; candidate != "" {
			if match != "" && candidate != match {
				return artist
			}
			match = candidate
		}
	}
	if match != "" {
		return match
	}
	return artist
}

func trackOrder(track int) int {
	if track == 0 {
		return math.MaxInt
	}
	return track
}
