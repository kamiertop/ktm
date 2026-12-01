package library

import (
	"context"
	"slices"
	"strings"

	"github.com/kamiertop/ktm/internal/sound"
)

type Artist struct {
	Key   string
	Name  string
	Songs []string
}

func ReadMetadata(ctx context.Context, paths []string) (map[string]sound.TrackMetadata, error) {
	tags := make(map[string]sound.TrackMetadata, len(paths))
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		tags[path] = sound.ReadMetadata(path)
	}
	return tags, ctx.Err()
}

func GroupArtists(paths []string, tags map[string]sound.TrackMetadata) []Artist {
	var artists []Artist
	indices := make(map[string]int)
	for _, path := range paths {
		name := strings.TrimSpace(tags[path].Artist)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		i, exists := indices[key]
		if !exists {
			i = len(artists)
			indices[key] = i
			artists = append(artists, Artist{Key: key, Name: name})
		}
		artists[i].Songs = append(artists[i].Songs, path)
	}
	slices.SortFunc(artists, func(a, b Artist) int { return strings.Compare(a.Key, b.Key) })
	return artists
}
