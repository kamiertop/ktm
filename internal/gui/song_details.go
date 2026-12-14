package gui

import (
	"container/list"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/sound"
)

const (
	maxSongDetails     = 112
	songDetailsWorkers = 3
)

type songDetails struct {
	cover    *ui.Bitmap
	duration time.Duration
}

type songDetailEntry struct {
	path    string
	details songDetails
}

type songDetailsCache struct {
	changed *ui.Signal[int]
	items   map[string]*list.Element
	recent  list.List
	loading map[string]bool
}

func (c *songDetailsCache) remember(path string, details songDetails) {
	if entry := c.items[path]; entry != nil {
		entry.Value = songDetailEntry{path, details}
		c.recent.MoveToFront(entry)
		return
	}
	c.items[path] = c.recent.PushFront(songDetailEntry{path, details})
	if c.recent.Len() > maxSongDetails {
		oldest := c.recent.Back()
		delete(c.items, oldest.Value.(songDetailEntry).path)
		c.recent.Remove(oldest)
	}
}

func (a *App) detailsForSong(path string) *ui.Memo[songDetails] {
	if a.songDetails == nil {
		a.songDetails = &songDetailsCache{
			changed: ui.NewSignal(0),
			items:   make(map[string]*list.Element),
			loading: make(map[string]bool),
		}
	}
	cache := a.songDetails
	return ui.NewMemo(func() songDetails {
		var details songDetails
		// Virtualized views call this only for nearby rows. A completed read
		// repaints the view, giving the next visible row a free slot.
		if entry := cache.items[path]; entry != nil {
			cache.recent.MoveToFront(entry)
			details = entry.Value.(songDetailEntry).details
		} else if a.window != nil && !a.quitting {
			cache.changed.Get()
			if len(cache.loading) < songDetailsWorkers && !cache.loading[path] {
				cache.loading[path] = true
				go func() {
					loaded := songDetails{cover: loadTrackCoverScaled(path, 320), duration: sound.TrackDuration(path)}
					a.window.Update(func() {
						if a.songDetails == cache {
							delete(cache.loading, path)
							cache.remember(path, loaded)
							cache.changed.Set(cache.changed.Peek() + 1)
						}
					})
				}()
			}
		}
		if a.track == path {
			if a.trackCover != nil {
				details.cover = a.trackCover
			}
			if a.duration > 0 {
				details.duration = a.duration
			}
		}
		return details
	})
}
