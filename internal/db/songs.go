package db

import (
	"context"
	"fmt"

	"github.com/kamiertop/ktm/internal/sound"
)

type SongLibrary struct {
	Paths         []string
	Tags          map[string]sound.TrackMetadata
	Covers        map[GroupCoverKey][]byte
	NeedsMetadata bool
}

type GroupCoverKey struct {
	Page, Group string
}

func (db *DB) Songs() (SongLibrary, error) {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS library_songs (path TEXT PRIMARY KEY NOT NULL)`); err != nil {
		return SongLibrary{}, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS library_song_titles (
		path TEXT PRIMARY KEY NOT NULL,
		title TEXT NOT NULL
	)`); err != nil {
		return SongLibrary{}, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS library_song_artists (
		path TEXT PRIMARY KEY NOT NULL,
		artist TEXT NOT NULL
	)`); err != nil {
		return SongLibrary{}, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS library_song_albums (
		path TEXT PRIMARY KEY NOT NULL,
		album TEXT NOT NULL,
		album_artist TEXT NOT NULL,
		disc INTEGER NOT NULL,
		track INTEGER NOT NULL
	)`); err != nil {
		return SongLibrary{}, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS library_group_covers (
		page TEXT NOT NULL,
		group_key TEXT NOT NULL,
		thumbnail BLOB,
		PRIMARY KEY (page, group_key)
	)`); err != nil {
		return SongLibrary{}, err
	}
	var rows []struct {
		Path                 string
		Title, Artist, Album *string
		AlbumArtist          string `db:"album_artist"`
		Disc, Track          int
	}
	if err := db.Select(&rows, `SELECT s.path, t.title, a.artist, b.album, COALESCE(b.album_artist, '') AS album_artist,
		COALESCE(b.disc, 0) AS disc, COALESCE(b.track, 0) AS track
		FROM library_songs s
		LEFT JOIN library_song_titles t ON s.path = t.path
		LEFT JOIN library_song_artists a ON s.path = a.path
		LEFT JOIN library_song_albums b ON s.path = b.path ORDER BY s.path`); err != nil {
		return SongLibrary{}, err
	}
	result := SongLibrary{Paths: make([]string, 0, len(rows)), Tags: make(map[string]sound.TrackMetadata, len(rows))}
	for _, row := range rows {
		result.Paths = append(result.Paths, row.Path)
		tags := sound.TrackMetadata{AlbumArtist: row.AlbumArtist, Disc: row.Disc, Track: row.Track}
		if row.Title != nil {
			tags.Title = *row.Title
		}
		if row.Artist != nil {
			tags.Artist = *row.Artist
		}
		if row.Album != nil {
			tags.Album = *row.Album
		}
		// An empty tag is stored too, so only legacy entries need a backfill.
		if row.Title == nil || row.Artist == nil || row.Album == nil {
			result.NeedsMetadata = true
		}
		if row.Title != nil || row.Artist != nil || row.Album != nil {
			result.Tags[row.Path] = tags
		}
	}
	var covers []struct {
		Page      string
		Group     string `db:"group_key"`
		Thumbnail []byte
	}
	if err := db.Select(&covers, `SELECT page, group_key, thumbnail FROM library_group_covers`); err != nil {
		return SongLibrary{}, err
	}
	result.Covers = make(map[GroupCoverKey][]byte, len(covers))
	for _, cover := range covers {
		result.Covers[GroupCoverKey{Page: cover.Page, Group: cover.Group}] = cover.Thumbnail
	}
	return result, nil
}

// ReplaceSongs publishes the complete scan in one transaction.
func (db *DB) ReplaceSongs(ctx context.Context, paths []string, tags map[string]sound.TrackMetadata, covers map[GroupCoverKey][]byte) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin song replacement: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_song_titles`); err != nil {
		return fmt.Errorf("clear song titles: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_group_covers`); err != nil {
		return fmt.Errorf("clear group covers: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_song_albums`); err != nil {
		return fmt.Errorf("clear album tags: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_song_artists`); err != nil {
		return fmt.Errorf("clear artist tags: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_songs`); err != nil {
		return fmt.Errorf("clear songs: %w", err)
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO library_songs (path) VALUES (?)`)
	if err != nil {
		return fmt.Errorf("prepare song insert: %w", err)
	}
	defer stmt.Close()
	titleStmt, err := tx.PrepareContext(ctx, `INSERT INTO library_song_titles (path, title) VALUES (?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare song title insert: %w", err)
	}
	defer titleStmt.Close()
	artistStmt, err := tx.PrepareContext(ctx, `INSERT INTO library_song_artists (path, artist) VALUES (?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare artist tag insert: %w", err)
	}
	defer artistStmt.Close()
	albumStmt, err := tx.PrepareContext(ctx, `INSERT INTO library_song_albums
		(path, album, album_artist, disc, track) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare album tag insert: %w", err)
	}
	defer albumStmt.Close()
	for _, path := range paths {
		if _, err := stmt.ExecContext(ctx, path); err != nil {
			return fmt.Errorf("insert song %q: %w", path, err)
		}
		tag := tags[path]
		if _, err := titleStmt.ExecContext(ctx, path, tag.Title); err != nil {
			return fmt.Errorf("insert song title for %q: %w", path, err)
		}
		if _, err := artistStmt.ExecContext(ctx, path, tag.Artist); err != nil {
			return fmt.Errorf("insert artist tag for %q: %w", path, err)
		}
		if _, err := albumStmt.ExecContext(ctx, path, tag.Album, tag.AlbumArtist, tag.Disc, tag.Track); err != nil {
			return fmt.Errorf("insert album tag for %q: %w", path, err)
		}
	}
	coverStmt, err := tx.PrepareContext(ctx, `INSERT INTO library_group_covers (page, group_key, thumbnail) VALUES (?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare group cover insert: %w", err)
	}
	defer coverStmt.Close()
	for key, thumbnail := range covers {
		var data any
		if len(thumbnail) > 0 {
			data = thumbnail
		}
		if _, err := coverStmt.ExecContext(ctx, key.Page, key.Group, data); err != nil {
			return fmt.Errorf("save %s cover for %q: %w", key.Page, key.Group, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit song replacement: %w", err)
	}
	return nil
}
