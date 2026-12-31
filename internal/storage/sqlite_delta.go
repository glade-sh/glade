package storage

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"modernc.org/sqlite"
	"modernc.org/sqlite/lib"
)

// SaveDelta commits the changes since a snapshot previously saved by this
// caller. Independent writes from other connections survive. A competing
// change to a row in the delta or deletion of a newly referenced row aborts
// the entire commit.
func (s *SQLiteStore) SaveDelta(before, after OrgState) error {
	return s.SaveDeltaWithUnsaved(before, after, nil)
}

// SaveDeltaWithUnsaved protects records created or edited outside a save.
// A matching ID on disk could belong to an independent writer.
func (s *SQLiteStore) SaveDeltaWithUnsaved(before, after OrgState, unsaved UnsavedRecords) error {
	return s.saveDelta(before, after, unsaved, "")
}

func (s *SQLiteStore) saveDelta(before, after OrgState, unsaved UnsavedRecords, owner string) error {
	beforeMeta, afterMeta := make(map[string]string), make(map[string]string)
	beforeDomain, err := NormalizeOrgDomainURL(before.DomainURL)
	if err != nil {
		return fmt.Errorf("storage: save org domainUrl: %w", err)
	}
	if err := applySQLiteOrgMetadata(beforeMeta, before, beforeDomain); err != nil {
		return err
	}
	domain, err := NormalizeOrgDomainURL(after.DomainURL)
	if err != nil {
		return fmt.Errorf("storage: save org domainUrl: %w", err)
	}
	if err := applySQLiteOrgMetadata(afterMeta, after, domain); err != nil {
		return err
	}
	if owner == "" && maps.Equal(beforeMeta, afterMeta) && sqliteDataDeltaEmpty(before, after) {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	commit := func() error {
		err := tx.Commit()
		if err != nil && s.sqliteDeltaCommitted(before, after, beforeMeta, afterMeta) {
			return nil
		}
		return err
	}
	// Acquire the writer lock before reading. Both the merge and the save
	// must use the same SQLite generation.
	if _, err := tx.Exec(`update id_sequences set sequence = sequence where 0`); err != nil {
		return err
	}
	if owner != "" {
		if err := releaseJobLease(tx, owner); err != nil {
			return err
		}
	}
	if err := s.saveLockedDelta(tx, before, after, unsaved, beforeMeta, afterMeta); err != nil {
		return err
	}
	return commit()
}

// ClaimLocalJob consumes the exact saved payload and either leases it for
// execution or records a validation failure without entering Processing.
func (s *SQLiteStore) ClaimLocalJob(before, after OrgState, id ID, unsaved UnsavedRecords) error {
	conn, tx, stamp, err := s.beginSQLiteSnapshot(nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer tx.Rollback()
	if _, err := tx.Exec(`update id_sequences set sequence = sequence where 0`); err != nil {
		var busy *sqlite.Error
		if errors.As(err, &busy) && busy.Code()&255 == sqlite3.SQLITE_BUSY {
			return ErrSQLiteSnapshotStale
		}
		return err
	}
	if err := stamp.readDataVersion(tx); err != nil {
		return err
	}
	if base := s.saveBase; base != nil && (stamp.connection == nil || base.connection != stamp.connection || base.data != stamp.data) {
		return ErrSQLiteSnapshotStale
	}
	if lease, err := readJobLease(tx); err != nil {
		return err
	} else if lease.Owner != "" {
		return ErrSQLiteSnapshotStale
	}
	var raw string
	if err := tx.QueryRow(`select value from org_meta where key=?`, localJobPrefix+string(id)).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSQLiteSnapshotStale
		}
		return err
	}
	var job LocalJob
	if err := json.Unmarshal([]byte(raw), &job); err != nil {
		return err
	}
	expected := before.LocalJob(id)
	if job != expected || !before.validLocalJob(id, job) || !before.localJobReady(job) {
		return ErrSQLiteSnapshotStale
	}
	var row []byte
	object, key := job.catalogRow()
	if err := tx.QueryRow("select record_json from records where object_name=? and id=?", object, string(key)).Scan(&row); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSQLiteSnapshotStale
		}
		return err
	}
	if !job.matchesJSON(row) {
		return ErrSQLiteSnapshotStale
	}
	if after.Objects["AsyncApexJob"].Records[id].Fields["Status"].String == "Processing" {
		after.localClaim = newJobLease(job)
	}
	beforeMeta, afterMeta := make(map[string]string), make(map[string]string)
	for _, pair := range []struct {
		org  OrgState
		meta map[string]string
	}{{before, beforeMeta}, {after, afterMeta}} {
		domain, err := NormalizeOrgDomainURL(pair.org.DomainURL)
		if err != nil {
			return err
		}
		if err := applySQLiteOrgMetadata(pair.meta, pair.org, domain); err != nil {
			return err
		}
	}
	if err := s.saveLockedDelta(tx, before, after, unsaved, beforeMeta, afterMeta); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) saveLockedDelta(tx *sql.Tx, before, after OrgState, unsaved UnsavedRecords, beforeMeta, afterMeta map[string]string) error {
	meta, err := sqliteMetadata(tx)
	if err != nil {
		return err
	}
	if replacedSince(beforeMeta, meta) {
		return ErrSQLiteSnapshotStale
	}
	if err := checkSQLiteDeltaReferences(tx, before, after, unsaved); err != nil {
		return err
	}
	mergedMeta := maps.Clone(meta)
	if err := mergeSQLiteMap("org metadata", mergedMeta, beforeMeta, afterMeta,
		func(a, b string) bool { return a == b },
		func(key, value string) { mergedMeta[key] = value },
		func(key string) { delete(mergedMeta, key) },
	); err != nil {
		return err
	}
	if err := matchSQLiteSeedBefore(tx, &before, &after, meta); err != nil {
		return err
	}
	hasTriggers, err := sqliteHasSaveTriggers(tx)
	if err != nil {
		return err
	}
	// Triggers can make deletes observable outside the delta. The full
	// merge also handles legacy definitions and UTF-16 keys.
	if hasTriggers || s.utf16 || meta[metaDuplicateRuleOrigins] != "1" {
		if err := saveSQLiteMergedSnapshot(tx, before, after, mergedMeta); err != nil {
			return err
		}
		return nil
	}
	fullSave, err := sqliteForeignKeysRequireFullSave(tx)
	if err != nil {
		return err
	}
	if fullSave {
		saved, err := trySaveSQLiteForeignKeySnapshot(tx, before, after, mergedMeta)
		if err != nil {
			return err
		}
		if saved {
			return nil
		}
	}
	for key := range beforeMeta {
		if _, kept := mergedMeta[key]; !kept {
			if _, err := tx.Exec(`delete from org_meta where key in (?1, cast(?1 as blob))`, key); err != nil {
				return err
			}
		}
	}
	for key, value := range mergedMeta {
		if previous, exists := meta[key]; exists {
			if previous == value {
				continue
			}
			if _, err := tx.Exec(`delete from org_meta where key in (?1, cast(?1 as blob))`, key); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`insert into org_meta(key, value) values(?, ?)`, key, value); err != nil {
			return err
		}
	}
	developerGrants := beforeMeta[metaOrgFeatures] == meta[metaOrgFeatures] && sqlitePersonAccountAdministratorGrants(before.Features)
	if err := saveSQLiteObjectDelta(tx, before.Objects, &after, developerGrants); err != nil {
		return err
	}
	if err := advanceSQLiteSequences(tx, before.IDSequences, after.IDSequences); err != nil {
		return err
	}
	if err := updateSQLiteReaderVersion(tx); err != nil {
		return err
	}
	return nil
}

// Check the postimage only after an ambiguous commit. Ordinary conflicts
// still fail even if a competing writer produced the same row.
func (s *SQLiteStore) sqliteDeltaCommitted(before, after OrgState, beforeMeta, afterMeta map[string]string) bool {
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false
	}
	defer tx.Rollback()
	meta, err := sqliteMetadata(tx)
	if err != nil {
		return false
	}
	if err := mergeSQLiteMap("org metadata", meta, afterMeta, beforeMeta,
		func(a, b string) bool { return a == b }, func(string, string) {}, func(string) {}); err != nil {
		return false
	}
	live, err := loadSQLiteOrg(tx, nil)
	if err != nil {
		return false
	}
	for name, sequence := range after.IDSequences {
		if sequence > before.IDSequences[name] && sequence > live.IDSequences[name] {
			return false
		}
	}
	// The inverse merge checks the touched rows while allowing unrelated writes.
	return mergeSQLiteObjects(live.Objects, after.Objects, before.Objects) == nil
}

// A fixture saved before edition reconciliation can have a different generated
// default on disk. Match the raw row only if loading it yields the exact before
// snapshot, including its default provenance and every other field.
func matchSQLiteSeedBefore(tx *sql.Tx, before, after *OrgState, meta map[string]string) error {
	old, next := before.Objects["Organization"], after.Objects["Organization"]
	if old.sharesRecordsWith(next) || before.OrgID != meta[metaOrgID] {
		return nil
	}
	seedID := ID(cmp.Or(strings.TrimSpace(before.OrgID), DefaultOrgID))
	id, seed, found := LookupRecordByID(old.Records, seedID)
	if !found || sqliteRecordEqual(seed, next.Records[id]) {
		return nil
	}
	raw, found, err := sqliteDeltaRecord(tx, "Organization", id)
	if err != nil || !found {
		return err
	}
	if raw, _ = RecordForm(old.Definition, raw); sqliteRecordEqual(raw, seed) {
		return nil
	}
	// Load the feature profile that produced the row's current edition.
	organization := NewObjectState(ObjectDefinition{})
	organization.PutRecord(id, raw)
	current := OrgState{OrgID: before.OrgID, Objects: map[string]ObjectState{"Organization": organization}}
	if value, ok := meta[metaOrgFeatures]; ok {
		if err := json.Unmarshal([]byte(value), &current.Features); err != nil {
			return fmt.Errorf("storage: decode org features: %w", err)
		}
	}
	if current.Features == nil {
		// Legacy profiles depend on the current schema overlays and Organization
		// flags. Recover them from the same generation as the raw row.
		current, err = loadSQLiteOrg(tx, nil)
		if err != nil {
			return err
		}
		current.ensureFeatureProfile()
	}
	reconcileSeedOrganizationEdition(&current, false)
	if !sqliteRecordEqual(current.Objects["Organization"].Records[id], seed) {
		return nil
	}
	replace := func(org *OrgState, object ObjectState, record Record) {
		org.Objects = maps.Clone(org.Objects)
		object.adoptRecords(cloneRecordMap(object.Records))
		object.PutRecord(id, record)
		org.Objects["Organization"] = object
	}
	// Loading a legacy profile consumes the retired feature flags in memory.
	// Keep their on-disk values when editing the seed under that same profile.
	flags := maps.Clone(raw.Fields)
	for field := range seed.Fields {
		delete(flags, field)
	}
	if len(flags) != 0 {
		record, kept := next.Records[id]
		if !kept || !slices.Equal(current.Features, before.Features) {
			return sqliteWriteConflict("Organization/" + string(id))
		}
		maps.Copy(flags, record.Fields)
		record.Fields = flags
		replace(after, next, record)
	}
	replace(before, old, raw)
	return nil
}

// Check new lookup edges to pre-existing rows under the writer lock. A parent
// created in this delta is covered by the ordinary insert conflict check.
func checkSQLiteDeltaReferences(tx *sql.Tx, before, after OrgState, unsaved UnsavedRecords) error {
	for name, next := range after.Objects {
		old := before.Objects[name]
		if old.sharesRecordsWith(next) {
			continue
		}
		for id, record := range next.Records {
			prior, existed := old.Records[id]
			if existed && sqliteRecordEqual(prior, record) {
				continue
			}
			if unsaved[name][IDIdentityKey(id)] {
				return unsavedRecordError(name)
			}
			if record.System.IsDeleted {
				continue
			}
			for fieldName, field := range next.Definition.Fields {
				if field.Type != FieldReference || len(field.ReferenceTo) == 0 {
					continue
				}
				value, _ := record.GetField(fieldName)
				target := referenceID(value)
				if target == "" {
					continue
				}
				if len(unsaved) != 0 {
					for _, targetName := range field.ReferenceTo {
						parent, ok := resolveObjectName(after, targetName)
						if ok && unsaved[parent][IDIdentityKey(target)] {
							return unsavedRecordError(parent)
						}
					}
				}
				previous, _ := prior.GetField(fieldName)
				if existed && !prior.System.IsDeleted && IDsEqual(target, referenceID(previous)) {
					continue
				}
				if err := checkSQLiteReferenceTarget(tx, before, after, field.ReferenceTo, target); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func referenceID(value Value) ID {
	switch value.Kind {
	case ValueID:
		return value.ID
	case ValueString:
		return ID(value.String)
	default:
		return ""
	}
}

func checkSQLiteReferenceTarget(tx *sql.Tx, before, after OrgState, targets []string, target ID) error {
	for _, name := range targets {
		parent, ok := resolveObjectName(after, name)
		if !ok {
			continue
		}
		id, next, found := LookupRecordByID(after.Objects[parent].Records, target)
		if !found || next.System.IsDeleted {
			continue
		}
		prior, existed := before.Objects[parent].Records[id]
		if !existed || prior.System.IsDeleted {
			// The delta must insert or restore this row before commit.
			return nil
		}
		live, present, err := sqliteDeltaRecord(tx, parent, id)
		if err != nil {
			return err
		}
		if !present || live.System.IsDeleted {
			return sqliteWriteConflict(fmt.Sprintf("%s/%s", parent, id))
		}
		return nil
	}
	return nil
}

// Inspect both endpoints, since custom child tables can reference save tables.
// An incoming RESTRICT key can block deletion of an untouched parent. In
// that case use the delta and let SQLite enforce the actual row changes.
func sqliteForeignKeysRequireFullSave(tx *sql.Tx) (bool, error) {
	fullSave, err := sqliteTableForeignKeysRequireFullSave(tx)
	if err == nil {
		return fullSave, nil
	}

	// A real table or view can hide the table-valued pragma. The direct
	// PRAGMA syntax still reads the key definitions in that schema.
	fullSave, directErr := sqliteDirectForeignKeysRequireFullSave(tx)
	if directErr != nil {
		return false, fmt.Errorf("storage: inspect SQLite save foreign keys: %w", errors.Join(err, directErr))
	}
	return fullSave, nil
}

const sqliteForeignKeyChildTables = `with child_tables(schema_name, table_name) as (
	select 'main', name from main.sqlite_schema where type = 'table'
	union all
	select 'temp', name from temp.sqlite_schema where type = 'table'
)`

func sqliteTableForeignKeysRequireFullSave(tx *sql.Tx) (bool, error) {
	keys, err := tx.Query(sqliteForeignKeyChildTables + `
		select distinct child.schema_name, child.table_name, fk."table", fk.on_delete,
			child.table_name collate nocase in ` + sqliteSaveTables + `,
			fk."table" collate nocase in ` + sqliteSaveTables + `
		from child_tables as child
		cross join pragma_foreign_key_list(child.table_name, child.schema_name) as fk
		where child.table_name collate nocase in ` + sqliteSaveTables + `
		   or fk."table" collate nocase in ` + sqliteSaveTables)
	if err != nil {
		return false, err
	}
	defer keys.Close()

	var relevant bool
	for keys.Next() {
		var fk sqliteSaveForeignKey
		if err := keys.Scan(&fk.schema, &fk.child, &fk.parent, &fk.onDelete, &fk.childIsSaved, &fk.parentIsSaved); err != nil {
			return false, err
		}
		blocked, err := fk.inspect(tx, &relevant)
		if err != nil || blocked {
			return false, err
		}
	}
	return relevant, keys.Err()
}

func sqliteDirectForeignKeysRequireFullSave(tx *sql.Tx) (bool, error) {
	tables, err := tx.Query(sqliteForeignKeyChildTables + `
		select schema_name, table_name, table_name collate nocase in ` + sqliteSaveTables + ` from child_tables`)
	if err != nil {
		return false, err
	}
	defer tables.Close()
	var relevant bool
	for tables.Next() {
		var schema, table string
		var childIsSaved bool
		if err := tables.Scan(&schema, &table, &childIsSaved); err != nil {
			return false, err
		}
		touchesSaveTable, restrictsDelete, err := sqliteDirectForeignKeyScope(tx, schema, table, childIsSaved)
		if err != nil || restrictsDelete {
			return false, err
		}
		relevant = relevant || touchesSaveTable
	}
	return relevant, tables.Err()
}

func sqliteDirectForeignKeyScope(tx *sql.Tx, schema, table string, childIsSaved bool) (relevant, restrictsDelete bool, err error) {
	// schema is a fixed name from sqliteForeignKeyChildTables.
	keys, err := tx.Query(`pragma ` + schema + `.foreign_key_list('` + strings.ReplaceAll(table, "'", "''") + `')`)
	if err != nil {
		return false, false, err
	}
	defer keys.Close()
	for keys.Next() {
		fk := sqliteSaveForeignKey{schema: schema, child: table, childIsSaved: childIsSaved}
		var ignored any
		if err := keys.Scan(&ignored, &ignored, &fk.parent, &ignored, &ignored, &ignored, &fk.onDelete, &ignored); err != nil {
			return false, false, err
		}
		if err := tx.QueryRow(`select ? collate nocase in `+sqliteSaveTables, fk.parent).Scan(&fk.parentIsSaved); err != nil {
			return false, false, err
		}
		blocked, err := fk.inspect(tx, &relevant)
		if err != nil || blocked {
			return false, blocked, err
		}
	}
	return relevant, false, keys.Err()
}

type sqliteSaveForeignKey struct {
	schema, child, parent, onDelete string
	childIsSaved, parentIsSaved     bool
}

// An empty RESTRICT child cannot block a rewrite required by another key.
func (fk sqliteSaveForeignKey) inspect(tx *sql.Tx, fullSave *bool) (blocked bool, err error) {
	if fk.parentIsSaved && fk.onDelete == "RESTRICT" {
		return fk.hasChildRows(tx)
	}
	if !*fullSave {
		*fullSave, err = fk.requiresFullSave(tx)
	}
	return false, err
}

func (fk sqliteSaveForeignKey) requiresFullSave(tx *sql.Tx) (bool, error) {
	if fk.childIsSaved {
		return true, nil
	}
	if !fk.parentIsSaved {
		return false, nil
	}

	if fk.onDelete == "CASCADE" {
		// A foreign key resolves its parent in the child's schema. Save
		// statements use unqualified names, so temp can shadow main.
		var tempParent bool
		err := tx.QueryRow(`select exists (
			select 1 from temp.sqlite_schema where type in ('table', 'view') and name = ? collate nocase
		)`, fk.parent).Scan(&tempParent)
		if err != nil || tempParent != (fk.schema == "temp") {
			return false, err
		}
	}

	// An incoming foreign key from an empty external table needs no rewrite.
	return fk.hasChildRows(tx)
}

func (fk sqliteSaveForeignKey) hasChildRows(tx *sql.Tx) (bool, error) {
	child := `"` + strings.ReplaceAll(fk.child, `"`, `""`) + `"`
	var populated bool
	err := tx.QueryRow(`select exists (select 1 from ` + fk.schema + `.` + child + `)`).Scan(&populated)
	return populated, err
}

// RefreshConflictingIDSequences repairs the allocator after a failed delta
// using committed sequences and occupied record IDs. The failed request's
// sequences only identify the allocators it used.
func (s *SQLiteStore) RefreshConflictingIDSequences(current *OrgState, attempted OrgState) error {
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	live := make(map[string]uint64)
	if err := loadSQLiteIDSequences(tx, live); err != nil {
		return err
	}
	generator := NewRuntimeIDGeneratorForOrg(&attempted)
	sequences := maps.Clone(current.IDSequences)
	for name, sequence := range attempted.IDSequences {
		if sequence <= sequences[name] {
			continue
		}
		repaired := max(sequences[name], live[name])
		generator.Sequences[name] = repaired
		// Check the range the failed request allocated, then skip any
		// contiguous occupied slots beyond it. Imported records may occupy
		// these slots without having advanced the persisted counter.
		for {
			id, err := generator.Next(name)
			if err != nil {
				return err
			}
			var occupied bool
			if err := tx.QueryRow(`select exists(select 1 from records
				where object_name in (?1, cast(?1 as blob))
				and id in (?2, cast(?2 as blob), ?3, cast(?3 as blob)))`,
				name, id.String(), ID18(id.String())).Scan(&occupied); err != nil {
				return err
			}
			slot := generator.Sequences[name]
			if occupied {
				repaired = slot
			} else if slot >= sequence {
				break
			}
		}
		if repaired > sequences[name] {
			if sequences == nil {
				sequences = make(map[string]uint64)
			}
			sequences[name] = repaired
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	current.IDSequences = sequences
	return nil
}

func advanceSQLiteSequences(tx *sql.Tx, before, after map[string]uint64) error {
	var live map[string]uint64
	for name, sequence := range after {
		if sequence <= before[name] {
			continue
		}
		if live == nil {
			// TEXT and BLOB keys can decode to the same name. Load the
			// sequences exactly as Load does to pick the same live value.
			live = make(map[string]uint64)
			if err := loadSQLiteIDSequences(tx, live); err != nil {
				return err
			}
		}
		if sequence <= live[name] {
			continue
		}
		if _, err := tx.Exec(`delete from id_sequences where object_name in (?1, cast(?1 as blob))`, name); err != nil {
			return err
		}
		if _, err := tx.Exec(`insert into id_sequences(object_name, sequence) values(?, ?)`, name, sequence); err != nil {
			return err
		}
	}
	return nil
}

// A foreign key can reject an otherwise unnecessary rewrite (for example, an
// immediate NO ACTION check on a referenced parent). Undo the whole attempt
// before applying the delta, so SQLite checks only the actual changes.
func trySaveSQLiteForeignKeySnapshot(tx *sql.Tx, before, after OrgState, meta map[string]string) (bool, error) {
	if _, err := tx.Exec(`savepoint glade_fk_snapshot`); err != nil {
		return false, err
	}
	saveErr := saveSQLiteMergedSnapshot(tx, before, after, meta)
	if saveErr != nil {
		var sqliteErr *sqlite.Error
		if !errors.As(saveErr, &sqliteErr) || sqliteErr.Code() != sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY {
			return false, saveErr
		}
		if _, err := tx.Exec(`rollback to glade_fk_snapshot`); err != nil {
			return false, errors.Join(saveErr, err)
		}
	}
	if _, err := tx.Exec(`release glade_fk_snapshot`); err != nil {
		return false, errors.Join(saveErr, err)
	}
	return saveErr == nil, nil
}

func saveSQLiteMergedSnapshot(tx *sql.Tx, before, after OrgState, meta map[string]string) error {
	current, err := loadSQLiteOrg(tx, nil)
	if err != nil {
		return err
	}
	if before.localClaim != after.localClaim {
		current.localClaim = after.localClaim
	}
	for id, job := range before.localJobs {
		if after.localJobs[id] != job {
			current.SetLocalJob(id, after.localJobs[id])
		}
	}
	for id, job := range after.localJobs {
		if _, exists := before.localJobs[id]; !exists {
			current.SetLocalJob(id, job)
		}
	}
	if err := mergeSQLiteObjects(current.Objects, before.Objects, after.Objects); err != nil {
		return err
	}
	for name, sequence := range after.IDSequences {
		if sequence > before.IDSequences[name] {
			current.IDSequences[name] = max(current.IDSequences[name], sequence)
		}
	}
	restore, err := preserveSQLiteSaveColumns(tx)
	if err != nil {
		return err
	}
	if err := saveSQLiteOrg(tx, current, meta); err != nil {
		return err
	}
	return restore()
}

// Columns written by a save, in key order. Other columns belong to the caller.
var sqliteSaveColumns = []struct {
	table   string
	columns []string
}{
	{"org_meta", []string{"key", "value"}},
	{"object_definitions", []string{"name", "definition_json"}},
	{"records", []string{"object_name", "id", "record_json"}},
	{"id_sequences", []string{"object_name", "sequence"}},
}

// A merged snapshot deletes and reinserts every row, writing only the save
// columns. The delta leaves untouched rows in place, so restore the other
// columns of each row whose save columns the rewrite left unchanged.
func preserveSQLiteSaveColumns(tx *sql.Tx) (func() error, error) {
	quote := func(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
	var restores []string
	for i, save := range sqliteSaveColumns {
		// The PRAGMA statement cannot be shadowed by a table named
		// pragma_table_info, and resolves the name as the save statements do.
		rows, err := tx.Query(`pragma table_info(` + quote(save.table) + `)`)
		if err != nil {
			return nil, err
		}
		var extras []string
		for rows.Next() {
			var name string
			var ignored any
			if err := rows.Scan(&ignored, &name, &ignored, &ignored, &ignored, &ignored); err != nil {
				rows.Close()
				return nil, err
			}
			if !slices.ContainsFunc(save.columns, func(column string) bool { return strings.EqualFold(column, name) }) {
				extras = append(extras, quote(name))
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
		if len(extras) == 0 {
			continue
		}
		saved := fmt.Sprintf(`temp.glade_saved_columns_%d`, i)
		if _, err := tx.Exec(`drop table if exists ` + saved); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(`create table ` + saved + ` as select * from ` + save.table); err != nil {
			return nil, err
		}
		match := make([]string, len(save.columns))
		for j, column := range save.columns {
			match[j] = `saved.` + column + ` is ` + save.table + `.` + column
		}
		from := ` from ` + saved + ` as saved where ` + strings.Join(match, ` and `)
		savedExtras := make([]string, len(extras))
		for j, column := range extras {
			savedExtras[j] = `saved.` + column
		}
		restores = append(restores,
			`update `+save.table+` set (`+strings.Join(extras, `, `)+`) = (select `+strings.Join(savedExtras, `, `)+from+` limit 1)
			where exists (select 1`+from+`)`,
			`drop table `+saved)
	}
	return func() error {
		for _, stmt := range restores {
			if _, err := tx.Exec(stmt); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

func saveSQLiteObjectDelta(tx *sql.Tx, before map[string]ObjectState, org *OrgState, developerGrants bool) error {
	after := org.Objects
	if sameMapInstance(before, after) {
		return nil
	}
	batch := newSQLiteRecordBatch(tx, sqliteRecordBatchSize)
	batch.org = org
	defer batch.close()
	for name, old := range before {
		if _, kept := after[name]; kept {
			continue
		}
		live, exists, err := sqliteDeltaDefinition(tx, name)
		if err != nil {
			return err
		}
		if !exists || !sqliteValueEqual(live, old.Definition) {
			return sqliteWriteConflict(name)
		}
		records, err := sqliteDeltaObjectRecords(tx, name)
		if err != nil {
			return err
		}
		if developerGrants {
			for id, record := range records {
				if record.Object == name && record.ID == id && restoreAdministratorGrants(&record) {
					records[id] = record
				}
			}
		}
		if !maps.EqualFunc(records, old.Records, old.Definition.sameStoredRecord) {
			return sqliteWriteConflict(name)
		}
		if _, err := tx.Exec(`delete from records where object_name in (?1, cast(?1 as blob))`, name); err != nil {
			return err
		}
		if _, err := tx.Exec(`delete from object_definitions where name in (?1, cast(?1 as blob))`, name); err != nil {
			return err
		}
	}
	for name, next := range after {
		old, existed := before[name]
		definitionChanged := !existed || !sqliteValueEqual(old.Definition, next.Definition)
		if !definitionChanged && (old.sharesRecordsWith(next) || old.sqliteRecordsEqual(next)) {
			continue
		}
		live, present, err := sqliteDeltaDefinition(tx, name)
		if err != nil {
			return err
		}
		if present != existed || (existed && definitionChanged && !sqliteValueEqual(live, old.Definition)) {
			return sqliteWriteConflict(name)
		}
		if !existed {
			// The full load rejects records without a definition. Check
			// before the new definition can make those rows appear valid.
			var id ID
			err := tx.QueryRow(`select id from records where object_name in (?1, cast(?1 as blob)) limit 1`, name).Scan(&id)
			switch err {
			case nil:
				return fmt.Errorf("storage: orphan record row for undefined object %s/%s", name, id)
			case sql.ErrNoRows:
			default:
				return err
			}
		}
		if definitionChanged {
			raw, err := json.Marshal(next.Definition)
			if err != nil {
				return err
			}
			if existed {
				if _, err := tx.Exec(`delete from object_definitions where name in (?1, cast(?1 as blob))`, name); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(`insert into object_definitions(name, definition_json) values(?, ?)`, name, raw); err != nil {
				return err
			}
		}
		if err := saveSQLiteRecordDelta(batch, name, old, next, developerGrants); err != nil {
			return err
		}
	}
	return batch.flush()
}

func sqliteDeltaDefinition(tx *sql.Tx, name string) (ObjectDefinition, bool, error) {
	var raw []byte
	var definition ObjectDefinition
	err := tx.QueryRow(`select definition_json from object_definitions
		where name in (?1, cast(?1 as blob)) order by name desc limit 1`, name).Scan(&raw)
	if err == sql.ErrNoRows {
		return definition, false, nil
	}
	if err != nil {
		return definition, false, err
	}
	if err := json.Unmarshal(raw, &definition); err != nil {
		return definition, false, fmt.Errorf("storage: decode object definition %s: %w", name, err)
	}
	refreshAssignmentStateFields(&definition)
	return definition, true, nil
}

func sqliteDeltaObjectRecords(tx *sql.Tx, name string) (map[ID]Record, error) {
	rows, err := tx.Query(`select id, record_json from records
		where object_name in (?1, cast(?1 as blob)) order by object_name, id`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make(map[ID]Record)
	for rows.Next() {
		var id ID
		var raw sql.RawBytes
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		record, err := decodeSQLiteDeltaRecord(name, id, raw)
		if err != nil {
			return nil, err
		}
		records[id] = record
	}
	return records, rows.Err()
}

// An insert may collide with a peer that committed the other Salesforce ID
// spelling after the snapshot. A spelling already in the snapshot belongs
// to the caller's input, including an explicit change of the stored key.
func (before ObjectState) sqliteInsertPeerID(id ID) ID {
	alternate := id
	if ValidateID(id) == nil {
		switch len(id) {
		case 15:
			alternate = ID(ID18(string(id)))
		case 18:
			if ID18(string(id[:15])) == string(id) {
				alternate = id[:15]
			}
		}
	}
	if _, known := before.Records[alternate]; known {
		return id
	}
	return alternate
}

func saveSQLiteRecordDelta(batch *sqliteRecordBatch, name string, before, after ObjectState, developerGrants bool) error {
	if before.sharesRecordsWith(after) {
		return nil
	}
	for id, old := range before.Records {
		next, kept := after.Records[id]
		if kept && sqliteRecordEqual(old, next) {
			continue
		}
		live, present, err := sqliteDeltaRecord(batch.tx, name, id)
		if err != nil {
			return err
		}
		if developerGrants && present && live.Object == name && live.ID == id {
			restoreAdministratorGrants(&live)
		}
		if !present || !before.Definition.sameStoredRecord(live, old) {
			return sqliteWriteConflict(fmt.Sprintf("%s/%s", name, id))
		}
		// Replace every storage-class alias of the changed record.
		if _, err := batch.tx.Exec(`delete from records where object_name in (?1, cast(?1 as blob))
			and id in (?2, cast(?2 as blob))`, name, string(id)); err != nil {
			return err
		}
		if kept {
			if err := batch.add(name, id, next); err != nil {
				return err
			}
		}
	}
	for id, record := range after.Records {
		if _, existed := before.Records[id]; existed {
			continue
		}
		alternate := before.sqliteInsertPeerID(id)
		var present bool
		err := batch.tx.QueryRow(`select exists(select 1 from records
			where object_name in (?1, cast(?1 as blob))
			and id in (?2, cast(?2 as blob), ?3, cast(?3 as blob)))`,
			name, string(id), string(alternate)).Scan(&present)
		if err != nil {
			return err
		}
		if present {
			return sqliteWriteConflict(fmt.Sprintf("%s/%s", name, id))
		}
		if err := batch.add(name, id, record); err != nil {
			return err
		}
	}
	return nil
}

func sqliteDeltaRecord(tx *sql.Tx, name string, id ID) (Record, bool, error) {
	var raw []byte
	err := tx.QueryRow(`select record_json from records
		where object_name in (?1, cast(?1 as blob)) and id in (?2, cast(?2 as blob))
		order by object_name desc, id desc limit 1`, name, string(id)).Scan(&raw)
	if err == sql.ErrNoRows {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	record, err := decodeSQLiteDeltaRecord(name, id, raw)
	return record, true, err
}

func decodeSQLiteDeltaRecord(name string, id ID, raw []byte) (Record, error) {
	var record Record
	if err := json.Unmarshal(raw, &record); err != nil {
		return Record{}, fmt.Errorf("storage: decode record %s/%s: %w", name, id, err)
	}
	return record, nil
}

// sqliteDataDeltaEmpty compares the caller's snapshots without consulting the
// database. A no-op must neither take the writer lock nor rewrite live rows.
func sqliteDataDeltaEmpty(before, after OrgState) bool {
	for name, next := range after.IDSequences {
		if next > before.IDSequences[name] {
			return false
		}
	}
	return sameMapInstance(before.Objects, after.Objects) ||
		maps.EqualFunc(before.Objects, after.Objects, func(old, next ObjectState) bool {
			return sqliteValueEqual(old.Definition, next.Definition) &&
				(old.sharesRecordsWith(next) || old.sqliteRecordsEqual(next))
		})
}

func mergeSQLiteObjects(current, before, after map[string]ObjectState) error {
	for name, old := range before {
		if _, kept := after[name]; kept {
			continue
		}
		live, present := current[name]
		if !present || !sqliteValueEqual(live.Definition, old.Definition) || !live.sqliteRecordsEqual(old) {
			return sqliteWriteConflict(name)
		}
		delete(current, name)
	}
	for name, next := range after {
		old, existed := before[name]
		live, present := current[name]
		switch {
		case !existed:
			if present {
				return sqliteWriteConflict(name)
			}
			current[name] = next
			continue
		case !present:
			if !sqliteValueEqual(old.Definition, next.Definition) || !old.sqliteRecordsEqual(next) {
				return sqliteWriteConflict(name)
			}
			continue
		case !sqliteValueEqual(old.Definition, next.Definition):
			if !sqliteValueEqual(live.Definition, old.Definition) {
				return sqliteWriteConflict(name)
			}
			live.Definition = next.Definition
		}
		if !old.sharesRecordsWith(next) {
			for id := range next.Records {
				if _, existed := old.Records[id]; existed {
					continue
				}
				if _, occupied := live.Records[old.sqliteInsertPeerID(id)]; occupied {
					return sqliteWriteConflict(fmt.Sprintf("%s/%s", name, id))
				}
			}
			if err := live.mergeSQLiteRecords(name, old, next); err != nil {
				return err
			}
		}
		current[name] = live
	}
	return nil
}

// mergeSQLiteMap reads all three maps and sends writes through the caller's
// put and remove functions.
func mergeSQLiteMap[K comparable, V any](scope string, current, before, after map[K]V, equal func(V, V) bool, put func(K, V), remove func(K)) error {
	for key, old := range before {
		next, kept := after[key]
		if kept && equal(old, next) {
			continue
		}
		if live, present := current[key]; !present || !equal(live, old) {
			return sqliteWriteConflict(fmt.Sprintf("%s/%v", scope, key))
		}
		if kept {
			put(key, next)
		} else {
			remove(key)
		}
	}
	for key, next := range after {
		if _, existed := before[key]; existed {
			continue
		}
		if _, present := current[key]; present {
			return sqliteWriteConflict(fmt.Sprintf("%s/%v", scope, key))
		}
		put(key, next)
	}
	return nil
}

// Most rows in a detached snapshot have only an ID, object, system fields
// and scalar field values. Prove equality for these without boxing both
// records and walking every field and map entry with reflect.DeepEqual.
func sqliteRecordEqual(a, b Record) bool {
	if a.ID == b.ID && a.Object == b.Object && a.System == b.System &&
		sqlitePlainRecord(a) && sqlitePlainRecord(b) &&
		(sameMapInstance(a.Fields, b.Fields) || maps.EqualFunc(a.Fields, b.Fields, sqliteScalarValuesEqual)) {
		return true
	}
	return sqliteValueEqual(a, b)
}

// sameStoredRecord compares a row on disk with the snapshot that a load made of
// it. The load gives values the form of their field, and the row can still have
// the form that an older version wrote.
func (definition ObjectDefinition) sameStoredRecord(live, loaded Record) bool {
	if sqliteRecordEqual(live, loaded) {
		return true
	}
	live, first := RecordForm(definition, live)
	loaded, second := RecordForm(definition, loaded)
	return (first != nil || second != nil) && sqliteRecordEqual(live, loaded)
}

func sqlitePlainRecord(r Record) bool {
	r.ID, r.Object, r.System, r.Fields = "", "", SystemFields{}, nil
	// New provenance or relationship fields automatically use the full comparison.
	return reflect.ValueOf(&r).Elem().IsZero()
}

func sqliteScalarValuesEqual(a, b Value) bool {
	return a.List == nil && b.List == nil && a.Kind == b.Kind && a.String == b.String &&
		a.Integer == b.Integer && a.Boolean == b.Boolean && a.Decimal == b.Decimal && a.ID == b.ID
}

func sqliteValueEqual[T any](a, b T) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	// Compare the persisted form when loading normalized an omitted field.
	left, leftErr := json.Marshal(a)
	right, rightErr := json.Marshal(b)
	return leftErr == nil && rightErr == nil && bytes.Equal(left, right)
}

// ErrSQLiteWriteConflict means the delta could not be applied to the live snapshot.
var ErrSQLiteWriteConflict = errors.New("storage: concurrent SQLite write")

func sqliteWriteConflict(key string) error {
	return fmt.Errorf("%w to %s", ErrSQLiteWriteConflict, key)
}
