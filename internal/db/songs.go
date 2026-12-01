package db

import "context"

func (db *DB) Songs() ([]string, error) {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS library_songs (path TEXT PRIMARY KEY NOT NULL)`); err != nil {
		return nil, err
	}
	var paths []string
	err := db.Select(&paths, `SELECT path FROM library_songs ORDER BY path`)
	return paths, err
}

// ReplaceSongs publishes the complete scan in one transaction.
func (db *DB) ReplaceSongs(ctx context.Context, paths []string) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM library_songs`); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO library_songs (path) VALUES (?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, path := range paths {
		if _, err := stmt.ExecContext(ctx, path); err != nil {
			return err
		}
	}
	return tx.Commit()
}
