package gui

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/kamiertop/ktm/internal/sound"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"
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
	list            ui.ListState
	results         []searchResult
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

func (a *App) searchBar(c *ui.Context) {
	s := &a.search
	t := c.Theme()
	focus := !a.playlistDialog && !a.playlistDeleteDialog && c.Shortcut(ui.Ctrl, ui.KeyF)
	bar := ui.Row(c.Key("search-bar")).Width(260).MinWidth(140).Height(32).PaddingX(8).
		Gap(6).AlignItems(ui.Center).Radius(8).Background(t.Surface).Border(1, t.Border)
	bar.Children(func() {
		components.Icon(c, lucide.Search).Size(15, 15).Shrink(0).TextColor(t.TextMuted)
		input := ui.TextInputBase(c.Key("search-input"), &s.query).Grow(1).MinWidth(0).FillHeight().
			Label("搜索曲库").Placeholder("搜索曲库").FontSize(13).LineHeight(1.6)
		if focus {
			input.Focus()
		}
		query := strings.ToLower(strings.TrimSpace(s.query))
		if query == "" {
			s.open = false
			s.queryKey, s.results = "", nil
		} else if focus || input.Pressed() || input.Changed() {
			s.open = true
		}
		focused := focus || input.Focused()
		if s.open || focused {
			bar.Border(1, t.Accent.Alpha(.58))
		}
		if !s.open {
			if !focused {
				ui.Text(c, "Ctrl+F").Shrink(0).FontSize(10).TextColor(t.TextMuted)
			}
			return
		}

		if s.stale || query != s.queryKey {
			s.stale = false
			s.queryKey, s.selected = query, 0
			s.results = a.searchResults(query)
			s.list.ScrollTo(0, ui.Start)
		}
		if len(s.results) == 0 {
			return
		}
		switch {
		case input.Shortcut(0, ui.KeyDown):
			s.selected = min(s.selected+1, len(s.results)-1)
			s.list.ScrollIntoView(s.selected)
		case input.Shortcut(0, ui.KeyUp):
			s.selected = max(s.selected-1, 0)
			s.list.ScrollIntoView(s.selected)
		}
		if input.Submitted() {
			a.openSearchResult(s.results[s.selected])
		}
	})
	ui.PopoverBase(c, bar, &s.open, func(panel ui.Element) {
		panel.AttachTo(bar, ui.AnchorBottom, ui.AnchorTop).Margin(6, 0, 0, 0).
			Width(354).Padding(8).Radius(10).Background(t.Surface).Border(1, t.Border).
			Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, .20))
		if len(s.results) == 0 {
			ui.Text(c, "没有找到匹配的结果").Padding(8, 6).FontSize(13).TextColor(t.TextMuted)
			return
		}
		ui.List(c.Key("search-results"), &s.list, len(s.results)).
			FillWidth().Height(float32(min(7, len(s.results)) * 42)).
			Rows(func(row ui.ListRow) {
				a.searchResultRow(row.Context, s.results[row.Index], row.Index == s.selected)
			})
	})
}

func (a *App) searchResultRow(c *ui.Context, result searchResult, selected bool) {
	t := c.Theme()
	icon, kind := lucide.Music, "歌曲"
	switch result.kind {
	case searchArtist:
		icon, kind = lucide.UserRound, "歌手"
	case searchAlbum:
		icon, kind = lucide.Disc, "专辑"
	case searchPlaylist:
		icon, kind = lucide.ListMusic, "歌单"
	}
	button := ui.ButtonBase(c).FillWidth().Height(42).PaddingX(8).Radius(7).
		Gap(9).AlignItems(ui.Center).Label(result.name).Tooltip(result.name)
	if selected {
		button.Background(t.Accent.Alpha(.13))
	} else if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	button.Children(func() {
		components.Icon(c, icon).Size(16, 16).Shrink(0).TextColor(t.Accent)
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, result.name).SingleLine().FontSize(13).FontWeight(600)
			if result.detail != "" {
				ui.Text(c, result.detail).SingleLine().FontSize(11).TextColor(t.TextMuted)
			}
		})
		ui.Text(c, kind).Shrink(0).FontSize(11).TextColor(t.TextMuted)
	})
	button.OnClick(func() { a.openSearchResult(result) })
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
