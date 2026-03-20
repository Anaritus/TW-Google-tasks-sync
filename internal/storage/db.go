package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type SyncState struct {
	TwUUID           string
	GtID             string
	LastSyncTwMod    time.Time
	LastSyncGtUpdate time.Time
	Etag             string
}

type DB struct {
	db *sql.DB
}

func NewDB(dbPath string) (*DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return &DB{db: db}, nil
}

func createTables(db *sql.DB) error {
	schema := `
  CREATE TABLE IF NOT EXISTS sync_state (
    tw_uuid TEXT PRIMARY KEY,
    gt_id TEXT UNIQUE,
    last_sync_tw_modified INTEGER NOT NULL,
    last_sync_gt_updated INTEGER NOT NULL,
    etag TEXT
  );

  CREATE INDEX IF NOT EXISTS idx_gt_id ON sync_state(gt_id);

  CREATE TABLE IF NOT EXISTS sync_metadata (
    key TEXT PRIMARY KEY,
    value TEXT
  );
  `

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

func (d *DB) Close() error {
	return d.db.Close()
}

// GetByTaskwarriorUUID retrieves sync state by Taskwarrior UUID
func (d *DB) GetByTaskwarriorUUID(uuid string) (*SyncState, error) {
	var state SyncState
	var twMod, gtUpdate int64

	err := d.db.QueryRow(
		`SELECT tw_uuid, gt_id, last_sync_tw_modified, last_sync_gt_updated, etag
     FROM sync_state WHERE tw_uuid = ?`,
		uuid,
	).Scan(&state.TwUUID, &state.GtID, &twMod, &gtUpdate, &state.Etag)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	state.LastSyncTwMod = time.Unix(twMod, 0)
	state.LastSyncGtUpdate = time.Unix(gtUpdate, 0)

	return &state, nil
}

// GetByGoogleTaskID retrieves sync state by Google Task ID
func (d *DB) GetByGoogleTaskID(gtID string) (*SyncState, error) {
	var state SyncState
	var twMod, gtUpdate int64

	err := d.db.QueryRow(
		`SELECT tw_uuid, gt_id, last_sync_tw_modified, last_sync_gt_updated, etag
     FROM sync_state WHERE gt_id = ?`,
		gtID,
	).Scan(&state.TwUUID, &state.GtID, &twMod, &gtUpdate, &state.Etag)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	state.LastSyncTwMod = time.Unix(twMod, 0)
	state.LastSyncGtUpdate = time.Unix(gtUpdate, 0)

	return &state, nil
}

// Save creates or updates a sync state entry
func (d *DB) Save(state *SyncState) error {
	_, err := d.db.Exec(
		`INSERT OR REPLACE INTO sync_state 
     (tw_uuid, gt_id, last_sync_tw_modified, last_sync_gt_updated, etag)
     VALUES (?, ?, ?, ?, ?)`,
		state.TwUUID,
		state.GtID,
		state.LastSyncTwMod.Unix(),
		state.LastSyncGtUpdate.Unix(),
		state.Etag,
	)
	return err
}

// DeleteByTaskwarriorUUID removes a sync state entry
func (d *DB) DeleteByTaskwarriorUUID(uuid string) error {
	_, err := d.db.Exec(`DELETE FROM sync_state WHERE tw_uuid = ?`, uuid)
	return err
}

// DeleteByGoogleTaskID removes a sync state entry
func (d *DB) DeleteByGoogleTaskID(gtID string) error {
	_, err := d.db.Exec(`DELETE FROM sync_state WHERE gt_id = ?`, gtID)
	return err
}

// GetAllStates retrieves all sync states
func (d *DB) GetAllStates() ([]*SyncState, error) {
	rows, err := d.db.Query(
		`SELECT tw_uuid, gt_id, last_sync_tw_modified, last_sync_gt_updated, etag
     FROM sync_state`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*SyncState
	for rows.Next() {
		var state SyncState
		var twMod, gtUpdate int64

		err := rows.Scan(
			&state.TwUUID,
			&state.GtID,
			&twMod,
			&gtUpdate,
			&state.Etag,
		)
		if err != nil {
			return nil, err
		}

		state.LastSyncTwMod = time.Unix(twMod, 0)
		state.LastSyncGtUpdate = time.Unix(gtUpdate, 0)

		states = append(states, &state)
	}

	return states, rows.Err()
}

// SetMetadata stores a key-value metadata pair
func (d *DB) SetMetadata(key, value string) error {
	_, err := d.db.Exec(
		`INSERT OR REPLACE INTO sync_metadata (key, value) VALUES (?, ?)`,
		key,
		value,
	)
	return err
}

// GetMetadata retrieves a metadata value
func (d *DB) GetMetadata(key string) (string, error) {
	var value string
	err := d.db.QueryRow(
		`SELECT value FROM sync_metadata WHERE key = ?`,
		key,
	).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// DBPath returns the default database path
func DBPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(
		home,
		".config",
		"tw-gsync",
		"sync.db",
	), nil
}
