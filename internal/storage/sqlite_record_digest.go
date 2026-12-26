package storage

import (
	"context"
	"database/sql"
	"hash/maphash"
	"reflect"
)

type sqliteRecordDigest [2]uint64

type sqliteRecordStamp struct {
	connection any
	data       int64
	schema     int64
	changes    int64
}

type sqliteRecordMatch struct {
	stamp  sqliteRecordStamp
	digest sqliteRecordDigest
}

func (stamp *sqliteRecordStamp) readDataVersion(tx *sql.Tx) error {
	return tx.QueryRow(`pragma main.data_version`).Scan(&stamp.data)
}

func (stamp *sqliteRecordStamp) read(tx *sql.Tx) error {
	if err := stamp.readDataVersion(tx); err != nil {
		return err
	}
	if err := tx.QueryRow(`pragma main.schema_version`).Scan(&stamp.schema); err != nil {
		return err
	}
	return tx.QueryRow(`select total_changes()`).Scan(&stamp.changes)
}

func (s *SQLiteStore) beginRecordSnapshot(opts *sql.TxOptions) (*sql.Conn, *sql.Tx, sqliteRecordStamp, error) {
	conn, tx, stamp, err := s.beginSQLiteSnapshot(opts)
	if err != nil {
		return nil, nil, stamp, err
	}
	if stamp.connection != nil {
		if err := stamp.read(tx); err != nil {
			tx.Rollback()
			conn.Close()
			return nil, nil, stamp, err
		}
	}
	return conn, tx, stamp, nil
}

func (s *SQLiteStore) beginSQLiteSnapshot(opts *sql.TxOptions) (*sql.Conn, *sql.Tx, sqliteRecordStamp, error) {
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, nil, sqliteRecordStamp{}, err
	}
	stamp, err := sqliteConnectionStamp(conn)
	if err != nil {
		conn.Close()
		return nil, nil, stamp, err
	}
	tx, err := conn.BeginTx(ctx, opts)
	if err != nil {
		conn.Close()
		return nil, nil, stamp, err
	}
	return conn, tx, stamp, nil
}

// PRAGMA data_version and total_changes are connection-local. A replaced
// driver connection must never inherit a verified generation.
func sqliteConnectionStamp(conn *sql.Conn) (stamp sqliteRecordStamp, err error) {
	err = conn.Raw(func(driverConn any) error {
		if reflect.ValueOf(driverConn).Kind() == reflect.Pointer {
			stamp.connection = driverConn
		}
		return nil
	})
	return stamp, err
}

var sqliteRecordDigestSeeds = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}

// The keyed digest covers the JSON-persisted parts of Record, including map
// keys and list order. Map entries combine in any order. It is process-local
// and only reused for a SQLite generation already verified byte for byte.
func digestSQLiteRecords(objects map[string]ObjectState) (sqliteRecordDigest, bool) {
	var digest sqliteRecordDigest
	hashers := [2]sqliteRecordHasher{{seed: sqliteRecordDigestSeeds[0]}, {seed: sqliteRecordDigestSeeds[1]}}
	for name, object := range objects {
		for id, record := range object.Records {
			for i := range hashers {
				hasher := &hashers[i]
				digest[i] ^= maphash.Comparable(hasher.seed, struct {
					name, id string
					record   uint64
				}{name, string(id), hasher.record(record, 0)})
			}
		}
	}
	return digest, !hashers[0].tooDeep && !hashers[1].tooDeep
}

// Excessive nesting may contain a cycle. Leave validation of such input to
// the exact JSON path, which can return the normal encoding error.
const sqliteRecordHashMaxDepth = 100

type sqliteRecordHasher struct {
	seed    maphash.Seed
	tooDeep bool
}

func (hasher *sqliteRecordHasher) beyondDepth(depth int) bool {
	if depth > sqliteRecordHashMaxDepth {
		hasher.tooDeep = true
	}
	return hasher.tooDeep
}

func (hasher *sqliteRecordHasher) record(record Record, depth int) uint64 {
	if hasher.beyondDepth(depth) {
		return 0
	}
	seed := hasher.seed
	fields := func(value Value) uint64 { return hasher.value(value, depth+1) }
	children := func(records []Record) uint64 { return hasher.children(records, depth+1) }
	system := record.System
	system.HiddenFromSOQL = false
	var bodySegments uint64
	if len(record.FeedItemBodySegments) != 0 {
		var hash maphash.Hash
		hash.SetSeed(seed)
		for _, segment := range record.FeedItemBodySegments {
			maphash.WriteComparable(&hash, segment)
		}
		bodySegments = hash.Sum64()
	}
	return maphash.Comparable(seed, struct {
		id, object, source                string
		test, sharing, hierarchy          bool
		system                            SystemFields
		fields, children, nulls, defaults uint64
		cleared, bodySegments             uint64
	}{
		string(record.ID), record.Object, record.MetadataSourceUnit,
		record.TestAssigned, record.CriteriaSharingOwned, record.HierarchyNameUsesRecordID,
		system,
		hashSQLiteMap(seed, record.Fields, fields),
		hashSQLiteMap(seed, record.Children, children),
		hashSQLiteMap(seed, record.ExplicitNulls, func(value bool) uint64 { return maphash.Comparable(seed, value) }),
		hashSQLiteMap(seed, record.InsertDefaults, fields),
		hashSQLiteMap(seed, record.ClearedReferences, func(value ClearedReference) uint64 { return maphash.Comparable(seed, value) }),
		bodySegments,
	})
}

func hashSQLiteMap[V any](seed maphash.Seed, values map[string]V, hashValue func(V) uint64) uint64 {
	if len(values) == 0 {
		return 0
	}
	var entries uint64
	for key, value := range values {
		entries ^= maphash.Comparable(seed, struct {
			key  string
			hash uint64
		}{key, hashValue(value)})
	}
	return maphash.Comparable(seed, [2]uint64{uint64(len(values)), entries})
}

func (hasher *sqliteRecordHasher) children(children []Record, depth int) uint64 {
	var hash maphash.Hash
	hash.SetSeed(hasher.seed)
	maphash.WriteComparable(&hash, children == nil)
	for _, child := range children {
		maphash.WriteComparable(&hash, hasher.record(child, depth))
	}
	return hash.Sum64()
}

func (hasher *sqliteRecordHasher) value(value Value, depth int) uint64 {
	if hasher.beyondDepth(depth) {
		return 0
	}
	var list uint64
	if len(value.List) != 0 {
		var hash maphash.Hash
		hash.SetSeed(hasher.seed)
		for _, item := range value.List {
			maphash.WriteComparable(&hash, hasher.value(item, depth+1))
		}
		list = hash.Sum64()
	}
	return maphash.Comparable(hasher.seed, struct {
		kind, text, decimal, id string
		integer                 int64
		boolean                 bool
		list                    uint64
	}{string(value.Kind), value.String, value.Decimal, string(value.ID), value.Integer, value.Boolean, list})
}
