package gui

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/assets/lucide"
	"github.com/kamiertop/ktm/internal/sound"
)

type searchKind int

const (
	searchSong searchKind = iota
	searchArtist
	searchAlbum
	searchPlaylist
)

type searchResult struct {
	kind                 searchKind
	name, detail, target string
}

type searchTrack struct {
	result    searchResult
	nameKey   string
	searchKey string
}

type searchState struct {
	query, queryKey string
	open            bool
	stale           bool
	selected        int

	results []searchResult
}

func indexSearchTracks(paths []string, tags map[string]sound.TrackMetadata) []searchTrack {
	index := make([]searchTrack, 0, len(paths))
	for _, path := range paths {
		tag := tags[path]
		filename := songTitle(path)
		name := strings.TrimSpace(tag.Title)
		if name == "" {
			name = filename
		}
		detail := tag.Artist
		if tag.Album != "" {
			if detail != "" {
				detail += " · "
			}
			detail += tag.Album
		}
		index = append(index, searchTrack{
			result:    searchResult{kind: searchSong, name: name, detail: detail, target: path},
			nameKey:   strings.ToLower(name),
			searchKey: strings.ToLower(strings.Join([]string{name, filename, tag.Artist, tag.Album, tag.AlbumArtist}, "\n")),
		})
	}
	return index
}

// Name matches rank above matches in credits or filenames.
func (a *App) searchResults(query string) []searchResult {
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return nil
	}
	var ranked [4][]searchResult
	add := func(result searchResult, name, fields string) {
		for _, term := range terms {
			if !strings.Contains(fields, term) {
				return
			}
		}
		rank := 3
		switch {
		case name == query:
			rank = 0
		case strings.HasPrefix(name, query):
			rank = 1
		case strings.Contains(name, query):
			rank = 2
		}
		ranked[rank] = append(ranked[rank], result)
	}
	for _, artist := range a.artists {
		name := strings.ToLower(artist.Name)
		add(searchResult{kind: searchArtist, name: artist.Name, target: artist.Key}, name, name)
	}
	for _, album := range a.albums {
		name := strings.ToLower(album.Name)
		add(searchResult{kind: searchAlbum, name: album.Name, detail: album.Artist, target: album.Key},
			name, name+"\n"+strings.ToLower(album.Artist))
	}
	for _, playlist := range a.playlists {
		name := strings.ToLower(playlist.Name)
		add(searchResult{kind: searchPlaylist, name: playlist.Name, target: strconv.FormatInt(playlist.ID, 10)}, name, name)
	}
	for _, track := range a.searchTracks {
		add(track.result, track.nameKey, track.searchKey)
	}
	results := ranked[0]
	for _, bucket := range ranked[1:] {
		results = append(results, bucket...)
	}
	return results
}

func (a *App) searchBar() {
	s := &a.search
	query := ui.NewSignal(s.query)
	open := bound(&s.open)
	selected := ui.NewSignal(s.selected)
	results := ui.NewSignalFunc(s.results, nil)
	focused := ui.NewSignal(false)
	bar := ui.Row().Key("search-bar").Style(
		style.Width(260), style.MinWidth(140), style.Height(32),
		style.Padding(0, 8, 0, 8), style.Gap(6), style.Align(style.Center),
		style.Radius(8), style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.When(func() bool { return open.Get() || focused.Get() }, style.BorderColor(style.Palette.Accent.Alpha(.58))),
	)
	bar.Children(func() {
		ui.Icon(lucide.Search).Style(style.Width(15), style.Height(15)).Style(style.Shrink(0)).Style(style.TextColor(style.Palette.TextMuted))

		input := ui.TextInputBase(query).Placeholder("搜索曲库").Key("search-input").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.FontSize(13)).Label("搜索曲库")
		update := func() {
			s.query = query.Get()
			q := strings.ToLower(strings.TrimSpace(s.query))
			if s.stale || q != s.queryKey {
				s.queryKey = q
				s.stale = false
				s.selected = 0
				selected.Set(0)
				s.results = nil
				if q != "" {
					s.results = a.searchResults(q)
				}
				results.Set(s.results)
			}
			open.Set(q != "")
		}
		input.OnChange(update).OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				update()
			}
		}).OnFocus(func(in bool) {
			focused.Set(in)
		})
		ui.Shortcut(ui.Ctrl, ui.KeyF, func() {
			if !a.playlistDialog && !a.playlistDeleteDialog {
				input.Focus()
				update()
			}
		})
		input.OnKey(func(e ui.KeyEvent) bool {
			if !open.Get() || len(s.results) == 0 {
				return false
			}
			switch e.Key {
			case ui.KeyDown:
				s.selected = min(s.selected+1, len(s.results)-1)
			case ui.KeyUp:
				s.selected = max(0, s.selected-1)
			case ui.KeyEnter:
				a.openSearchResult(s.results[s.selected])
				open.Set(false)
				a.refresh()
				return true
			default:
				return false
			}
			selected.Set(s.selected)
			return true
		})
		ui.Show(func() bool { return !open.Get() && !focused.Get() }, func() { ui.Text("Ctrl+F").Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted)) })
	})
	ui.PopoverBase(bar, open, func(panel ui.Element) {
		panel.Style(
			style.Attach(style.AnchorBottom, style.AnchorTop), style.Margin(6, 0, 0, 0),
			style.Width(354), style.Padding(8), style.Radius(10),
			style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 24, Color: style.RGBA(0, 0, 0, .20)}),
		)
		ui.Show(func() bool { return len(results.Get()) == 0 }, func() {
			ui.Text("没有找到匹配的结果").Style(style.Padding(8, 6), style.FontSize(13), style.TextColor(style.Palette.TextMuted))
		}, func() {
			isSelected := ui.NewSelector(selected)
			list := ui.List(results, func(v searchResult) searchResult { return v }, func(item searchResult, row ui.ListRow) {
				a.searchResultRow(item, func() bool { return isSelected.Is(row.Index()) })
			})
			list.Key("search-results").Style(
				style.Width(style.Fill),
				style.Height(func() float32 { return float32(min(7, len(results.Get())) * 42) }),
			)
			ui.WatchFunc(func() int {
				results.Get()
				return selected.Get()
			}, func(i, _ int) {
				if i >= 0 && i < len(results.Peek()) {
					list.ScrollTo(i, 0)
				}
			}, nil)
		})
	})
}

func (a *App) searchResultRow(result searchResult, selected func() bool) {
	icon, kind := lucide.Music, "歌曲"
	switch result.kind {
	case searchArtist:
		icon, kind = lucide.UserRound, "歌手"
	case searchAlbum:
		icon, kind = lucide.Disc, "专辑"
	case searchPlaylist:
		icon, kind = lucide.ListMusic, "歌单"
	}
	button := ui.ButtonBase().Style(
		style.Width(style.Fill),
		style.Height(42),
		style.Padding(0, 8, 0, 8),
		style.Radius(7),
		style.Gap(9),
		style.Align(style.Center),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.When(selected, style.Background(style.Palette.Accent.Alpha(.13)), style.Hover()),
	).Label(result.name).Tooltip(result.name)
	button.Children(func() {
		ui.Icon(icon).Style(style.Width(16), style.Height(16)).Style(style.Shrink(0)).Style(style.TextColor(style.Palette.Accent))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
			ui.Text(result.name).Style(style.SingleLine(true), style.FontSize(13), style.FontWeight(600))
			if result.detail != "" {
				ui.Text(result.detail).Style(style.SingleLine(true), style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			}
		})
		ui.Text(kind).Style(style.NoShrink(true), style.FontSize(11), style.TextColor(style.Palette.TextMuted))
	})
	button.OnClick(func() { defer a.refresh(); a.openSearchResult(result) })
}

func (a *App) openSearchResult(result searchResult) {
	a.search.open = false
	switch result.kind {
	case searchSong:
		a.playFromSource(result.target, nil)
	case searchArtist:
		a.router.Push(routeArtists + "?artist=" + url.QueryEscape(result.target))
	case searchAlbum:
		a.router.Push(routeAlbums + "?album=" + url.QueryEscape(result.target))
	case searchPlaylist:
		id, _ := strconv.ParseInt(result.target, 10, 64)
		a.openPlaylist(id)
	}
}
