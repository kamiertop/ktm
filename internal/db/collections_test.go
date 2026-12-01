package db

import (
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
)

func TestPlaylistIDsAreNotReusedAfterMigration(t *testing.T) {
	t.Setenv("TURSO_GO_CACHE_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "library.db")
	conn, err := sqlx.Open(driverName, path)
	if err != nil {
		t.Fatal(err)
	}
	store := &DB{DB: conn}
	defer store.Close()
	if _, err := store.Exec(`CREATE TABLE playlists (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE)`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Exec(`INSERT INTO playlists (id, name) VALUES (27, 'legacy')`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Collections(); err != nil {
		t.Fatal(err)
	}
	if err := store.DeletePlaylist(27); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := sqlx.Open(driverName, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	store = &DB{DB: reopened}
	if _, _, err := store.Collections(); err != nil {
		t.Fatal(err)
	}
	playlist, err := store.CreatePlaylist("new", "first.mp3")
	if err != nil || playlist.ID <= 27 {
		t.Fatalf("new playlist = %+v (%v), want an ID greater than 27", playlist, err)
	}
}
