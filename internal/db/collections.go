package db

type Playlist struct {
	ID    int64
	Name  string
	Songs []string
}

func (db *DB) Collections() (map[string]bool, []Playlist, error) {
	for _, schema := range []string{
		`CREATE TABLE IF NOT EXISTS favorites (path TEXT PRIMARY KEY NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS playlists (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE)`,
		`CREATE TABLE IF NOT EXISTS playlist_songs (
			playlist_id INTEGER NOT NULL REFERENCES playlists(id),
			path TEXT NOT NULL,
			PRIMARY KEY (playlist_id, path)
		)`,
	} {
		if _, err := db.Exec(schema); err != nil {
			return nil, nil, err
		}
	}
	var paths []string
	if err := db.Select(&paths, `SELECT path FROM favorites`); err != nil {
		return nil, nil, err
	}
	favorites := make(map[string]bool, len(paths))
	for _, path := range paths {
		favorites[path] = true
	}
	var playlists []Playlist
	if err := db.Select(&playlists, `SELECT id, name FROM playlists ORDER BY id`); err != nil {
		return nil, nil, err
	}
	indices := make(map[int64]int, len(playlists))
	for i, playlist := range playlists {
		indices[playlist.ID] = i
	}
	var entries []struct {
		PlaylistID int64 `db:"playlist_id"`
		Path       string
	}
	if err := db.Select(&entries, `SELECT playlist_id, path FROM playlist_songs ORDER BY rowid`); err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		if i, ok := indices[entry.PlaylistID]; ok {
			playlists[i].Songs = append(playlists[i].Songs, entry.Path)
		}
	}
	return favorites, playlists, nil
}

func (db *DB) SetFavorite(path string, liked bool) error {
	query := `DELETE FROM favorites WHERE path = ?`
	if liked {
		query = `INSERT OR IGNORE INTO favorites (path) VALUES (?)`
	}
	_, err := db.Exec(query, path)
	return err
}

func (db *DB) AddPlaylistSong(id int64, path string) error {
	_, err := db.Exec(`INSERT OR IGNORE INTO playlist_songs (playlist_id, path) VALUES (?, ?)`, id, path)
	return err
}

func (db *DB) CreatePlaylist(name, firstSong string) (Playlist, error) {
	tx, err := db.Beginx()
	if err != nil {
		return Playlist{}, err
	}
	defer tx.Rollback()
	playlist := Playlist{Name: name}
	if err := tx.Get(&playlist.ID, `INSERT INTO playlists (name) VALUES (?) RETURNING id`, name); err != nil {
		return Playlist{}, err
	}
	if firstSong != "" {
		if _, err := tx.Exec(`INSERT INTO playlist_songs (playlist_id, path) VALUES (?, ?)`, playlist.ID, firstSong); err != nil {
			return Playlist{}, err
		}
		playlist.Songs = []string{firstSong}
	}
	if err := tx.Commit(); err != nil {
		return Playlist{}, err
	}
	return playlist, nil
}
