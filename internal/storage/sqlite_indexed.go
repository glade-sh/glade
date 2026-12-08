package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	"modernc.org/sqlite/lib"
)

// The additive index keeps the on-disk v1 format readable and writable by
// earlier releases. Track its backfill in schema_migrations independently of
// the compatibility version reported by user_version.
const sqliteRecordLookupMigration = 2
const sqliteRecordIDPrefix = "substr(cast(id as blob), 1, 15)"
const sqliteLongRecordID = "length(cast(id as blob)) > 15"

const sqliteLookupColumns = `select object_name, id, record_json from records`
const sqliteLookupObject = ` where object_name in (?1, cast(?1 as blob))`
const sqliteLoadExactRecord = sqliteLookupColumns + sqliteLookupObject + ` and id in (?2, cast(?2 as blob))`

// Match Load's ordering so rows that decode to the same Go map key overwrite
// each other in the same order.
const sqliteRecordOrder = ` order by object_name, id`

// Select with the prefix index before sorting. Otherwise SQLite can scan the
// object's primary-key range just to produce rows in order.
const sqliteLoadRecordsByID = `with candidates as materialized (` + sqliteLoadExactRecord + ` union all ` +
	sqliteLookupColumns + sqliteLookupObject + ` and ` +
	sqliteRecordIDPrefix + ` = ?3 and ` + sqliteLongRecordID + `)` +
	` select object_name, id, record_json from candidates` + sqliteRecordOrder

func (s *SQLiteStore) migrateRecordLookup() error {
	var applied bool
	err := s.db.QueryRow(`select exists(select 1 from schema_migrations where version = ?
		and exists(select 1 from sqlite_schema where type = 'index' and name = 'records_by_id_prefix'))`, sqliteRecordLookupMigration).Scan(&applied)
	if err != nil || applied {
		return err
	}
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	// The index is optional. Bound the wait for the exclusive database lock
	// without imposing a deadline on building the index once acquired.
	lockCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	_, err = conn.ExecContext(lockCtx, `begin exclusive`)
	cancel()
	// BEGIN can succeed just as its context expires.
	defer conn.ExecContext(ctx, `rollback`)
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded),
			sqliteErrorIs(err, sqlite3.SQLITE_BUSY),
			sqliteErrorIs(err, sqlite3.SQLITE_LOCKED),
			sqliteErrorIs(err, sqlite3.SQLITE_READONLY):
			return nil
		default:
			return fmt.Errorf("storage: lock database for record lookup migration: %w", err)
		}
	}
	// Both statements are idempotent if another connection upgraded the file
	// before this connection acquired the writer lock.
	// The primary key covers exact keys. Only keys with a suffix need the
	// additional index entry, including on bulk saves.
	if _, err := conn.ExecContext(ctx, `create index if not exists records_by_id_prefix on records(object_name, `+
		sqliteRecordIDPrefix+`) where `+sqliteLongRecordID); err != nil {
		if sqliteErrorIs(err, sqlite3.SQLITE_READONLY) {
			// A read-only v1 file can still use the lookup without the index.
			return nil
		}
		return fmt.Errorf("storage: create record lookup index: %w", err)
	}
	if _, err := conn.ExecContext(ctx, `insert or ignore into schema_migrations(version) values(?)`, sqliteRecordLookupMigration); err != nil {
		return fmt.Errorf("storage: record lookup migration: %w", err)
	}
	_, err = conn.ExecContext(ctx, `commit`)
	return err
}

func sqliteErrorIs(err error, code int) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == code
}

// LoadRecordsByID returns the persisted rows for an exact storage object name
// whose map keys match id under IDsEqual. It includes deleted rows and retains
// the stored keys and payloads. Query callers must handle schema resolution,
// visibility, and any dependencies that require a full load. Only selected
// payloads are decoded, and object definitions are outside this lookup.
func (s *SQLiteStore) LoadRecordsByID(objectName string, id ID) (map[ID]Record, error) {
	query := sqliteLoadExactRecord + sqliteRecordOrder
	args := []any{objectName, string(id)}
	if s.utf16 {
		// A key read from UTF-16 may change when bound as text again.
		// Compare the returned keys in Go, where ID prefixes are also
		// measured in UTF-8 bytes.
		query = sqliteLookupColumns + sqliteRecordOrder
		args = nil
	} else if len(id) >= 15 {
		query = sqliteLoadRecordsByID
		args[1] = string(id[:15])
		args = append(args, []byte(id[:15]))
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make(map[ID]Record)
	var storedObjectName string
	var key ID
	var raw sql.RawBytes
	for rows.Next() {
		if err := rows.Scan(&storedObjectName, &key, &raw); err != nil {
			return nil, err
		}
		if s.utf16 && (storedObjectName != objectName || !IDsEqual(key, id)) {
			continue
		}
		var record Record
		if err := json.Unmarshal(raw, &record); err != nil {
			return nil, fmt.Errorf("storage: decode record %s/%s: %w", objectName, key, err)
		}
		records[key] = record
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, nil
}
