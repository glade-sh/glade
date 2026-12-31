package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	_ "modernc.org/sqlite"
	"modernc.org/sqlite/lib"
)

type SQLiteStore struct {
	db          *sql.DB
	releaseFile func()
	utf16       bool
	recordMatch atomic.Pointer[sqliteRecordMatch]

	// Access saveBase while holding the store's single SQLite connection.
	saveBase *sqliteRecordStamp
}

const sqliteSchemaVersion = 1

// v0.3.x can read the tables but its project refresh discards local state.
const sqliteProjectStateVersion = 2

// v0.4.0 cannot preserve locally deployed Tooling data or purged record IDs.
const sqliteToolingStateVersion = 3

type ProjectBinding struct {
	ProjectRoot       string   `json:"projectRoot,omitempty"`
	SchemaFingerprint string   `json:"schemaFingerprint,omitempty"`
	SourceAPIVersion  string   `json:"sourceApiVersion,omitempty"`
	Namespace         string   `json:"namespace,omitempty"`
	ProjectFeatures   []string `json:"projectFeatures,omitzero"`
	CustomAppCount    int      `json:"customAppCount,omitempty"`
	HasCustomAppCount bool     `json:"-"`
	// DefinitionFingerprint is empty in databases of earlier releases.
	DefinitionFingerprint string `json:"definitionFingerprint,omitempty"`
	// LoadFault is a part of the project that did not load. It is not saved.
	LoadFault error `json:"-"`
}

const (
	metaOrgID                    = "orgId"
	metaAPIVersion               = "apiVersion"
	metaNamespace                = "namespace"
	metaSourceNamespaces         = "glade.org.sourceNamespaces"
	metaOrgDomainURL             = "domainUrl"
	metaOrgMetadata              = "glade.org.metadata"
	metaOccupiedSequences        = "glade.org.occupiedSequences"
	metaPurgedIDPrefix           = "glade.org.purgedId."
	metaOrgFeatures              = "glade.org.features"
	metaStandardDuplicateRules   = "glade.org.standardDuplicateRules"
	metaDuplicateRuleOrigins     = "glade.org.duplicateRuleOrigins"
	metaProjectRoot              = "glade.project.root"
	metaProjectSchemaFingerprint = "glade.project.schemaFingerprint"
	metaProjectSourceAPIVersion  = "glade.project.sourceApiVersion"
	metaProjectNamespace         = "glade.project.namespace"
	metaProjectFeatures          = "glade.project.features"
	metaProjectCustomAppCount    = "glade.project.customAppCount"
	metaProjectDefinitions       = "glade.project.definitionFingerprint"
)

type sqliteMigration struct {
	version    int
	statements []string
}

var sqliteMigrations = []sqliteMigration{{
	version: 1,
	statements: []string{
		`create table if not exists schema_migrations (
			version integer primary key,
			applied_at text not null default (datetime('now'))
		)`,
		`create table if not exists org_meta (
			key text primary key,
			value text not null
		)`,
		`create table if not exists object_definitions (
			name text primary key,
			definition_json blob not null
		)`,
		`create table if not exists records (
			object_name text not null,
			id text not null,
			record_json blob not null,
			primary key(object_name, id)
		)`,
		`create table if not exists id_sequences (
			object_name text primary key,
			sequence integer not null
		)`,
	},
}}

type InspectSummary struct {
	Path          string         `json:"path,omitempty"`
	SchemaVersion int            `json:"schemaVersion,omitempty"`
	Objects       int            `json:"objects"`
	Records       int            `json:"records"`
	ByObject      map[string]int `json:"byObject"`
	Users         int            `json:"users"`
	Profiles      int            `json:"profiles"`
	Permissions   int            `json:"permissions"`
}

func OpenSQLite(path string) (*SQLiteStore, error) {
	return openSQLite(path, nil)
}

// FileBacked reports whether another process can reopen the main database.
func (s *SQLiteStore) FileBacked() (bool, error) {
	var file string
	err := s.db.QueryRow("SELECT file FROM pragma_database_list WHERE name = 'main'").Scan(&file)
	return file != "", err
}

// LoadSQLite reads the org without committing schema changes or backfills.
func LoadSQLite(path string) (OrgState, error) {
	var org OrgState
	store, err := openSQLite(path, &org)
	if err != nil {
		return OrgState{}, err
	}
	return org, store.Close()
}

func openSQLite(path string, loaded *OrgState) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	store := &SQLiteStore{db: db}
	if !SQLiteMemoryVFS(path) {
		store.releaseFile, err = holdSQLiteFile(db)
		if err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	if err := store.init(loaded); err != nil {
		_ = store.Close()
		return nil, err
	}
	var encoding string
	if err := db.QueryRow("pragma encoding").Scan(&encoding); err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("storage: read sqlite encoding: %w", err)
	}
	store.utf16 = encoding != "UTF-8"
	return store, nil
}

func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	if s.releaseFile != nil {
		defer s.releaseFile()
	}
	return s.db.Close()
}

func (s *SQLiteStore) Load() (OrgState, error) {
	return loadSQLiteOrgState(s.db)
}

func loadSQLiteOrgState(db sqliteQuerier) (OrgState, error) {
	org, err := loadSQLiteOrg(db, nil)
	if err == nil {
		finishSQLiteOrgLoad(&org)
	}
	return org, err
}

// Reconcile persisted seed values after raw record comparison, so an
// unchanged-save check can still detect a repaired Organization row.
func finishSQLiteOrgLoad(org *OrgState) {
	org.ensureFeatureProfile()
	reconcileSeedOrganizationEdition(org, false)
	RebuildIndexes(org)
}

// LoadForSave verifies the record JSON during the initial read so a later
// unchanged save can skip a second record scan on this connection.
func (s *SQLiteStore) LoadForSave() (OrgState, error) {
	org, _, _, err := s.loadForSaveWithProjectBinding(false)
	return org, err
}

// LoadForSaveWithProjectBinding reads the binding with the org and establishes
// the base revision for a subsequent full save.
func (s *SQLiteStore) LoadForSaveWithProjectBinding() (OrgState, ProjectBinding, bool, error) {
	return s.loadForSaveWithProjectBinding(true)
}

func (s *SQLiteStore) loadForSaveWithProjectBinding(trackSaveBase bool) (_ OrgState, _ ProjectBinding, _ bool, err error) {
	// Keep ReadOnly so modernc uses a deferred BEGIN with _txlock=immediate
	// or _txlock=exclusive. The query_only pragma below prevents writes.
	conn, tx, stamp, err := s.beginRecordSnapshot(&sql.TxOptions{ReadOnly: true})
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	defer conn.Close()
	var restoreQueryOnly bool
	defer func() {
		_ = tx.Rollback()
		if restoreQueryOnly {
			if _, resetErr := conn.ExecContext(context.Background(), `pragma query_only = off`); resetErr != nil {
				_ = conn.Raw(func(any) error { return driver.ErrBadConn })
				err = errors.Join(err, fmt.Errorf("storage: restore SQLite query_only: %w", resetErr))
			}
		}
	}()

	var queryOnly bool
	if err := tx.QueryRow(`pragma query_only`).Scan(&queryOnly); err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	if !queryOnly {
		restoreQueryOnly = true
		if _, err := tx.Exec(`pragma query_only = on`); err != nil {
			return OrgState{}, ProjectBinding{}, false, err
		}
	}

	canonical := stamp.connection != nil
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	org, err := loadSQLiteOrg(tx, func(record any, raw []byte, duplicate bool) {
		if canonical {
			encoded.Reset()
			canonical = !duplicate && encoder.Encode(record) == nil &&
				bytes.Equal(encoded.Bytes()[:encoded.Len()-1], raw)
		}
	})
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	meta, err := sqliteMetadata(tx)
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	binding, bound, err := sqliteProjectBinding(meta)
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	end := stamp
	if canonical {
		if err := end.read(tx); err != nil {
			return OrgState{}, ProjectBinding{}, false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	if trackSaveBase {
		s.saveBase = &stamp
	}
	if canonical && stamp == end {
		if digest, valid := digestSQLiteRecords(org.Objects); valid {
			s.recordMatch.Store(&sqliteRecordMatch{stamp: stamp, digest: digest})
		}
	}
	finishSQLiteOrgLoad(&org)
	return org, binding, bound, nil
}

// LoadWithProjectBinding reads the org and its project binding from one
// snapshot, so a refresh another connection commits between the two reads
// cannot pair a new binding with the old org.
func (s *SQLiteStore) LoadWithProjectBinding() (OrgState, ProjectBinding, bool, error) {
	conn, tx, stamp, err := s.beginSQLiteSnapshot(nil)
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	defer conn.Close()
	defer tx.Rollback()
	if err := stamp.readDataVersion(tx); err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	org, err := loadSQLiteOrg(tx, nil)
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	meta, err := sqliteMetadata(tx)
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	binding, bound, err := sqliteProjectBinding(meta)
	if err != nil {
		return OrgState{}, ProjectBinding{}, false, err
	}
	// A legacy writer can replace a row while preserving unknown metadata.
	removed := false
	for key := range meta {
		if id, ok := strings.CutPrefix(key, localJobPrefix); ok {
			if _, kept := org.localJobs[ID(id)]; !kept {
				if _, err := tx.Exec("delete from org_meta where key=?", key); err != nil {
					return OrgState{}, ProjectBinding{}, false, err
				}
				removed = true
			}
		}
	}
	if removed {
		if err := tx.Commit(); err != nil {
			return OrgState{}, ProjectBinding{}, false, err
		}
	}
	s.saveBase = &stamp
	finishSQLiteOrgLoad(&org)
	return org, binding, bound, nil
}

// OpenSQLiteUnchanged opens a database and loads its org without committing
// schema changes or backfills. PrepareSave does that before the first save.
func OpenSQLiteUnchanged(path string) (*SQLiteStore, OrgState, error) {
	var org OrgState
	store, err := openSQLite(path, &org)
	if err != nil {
		return nil, OrgState{}, err
	}
	if err := store.trackUnchanged(&org); err != nil {
		return nil, OrgState{}, errors.Join(err, store.Close())
	}
	return store, org, nil
}

// trackUnchanged reads the org together with the revision that guards saves.
func (s *SQLiteStore) trackUnchanged(org *OrgState) error {
	conn, tx, stamp, err := s.beginSQLiteSnapshot(nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer tx.Rollback()
	if err := stamp.readDataVersion(tx); err != nil {
		return err
	}
	// Another process can have raised the version since the database was opened.
	var version int
	if err := tx.QueryRow(`pragma user_version`).Scan(&version); err != nil {
		return err
	}
	if err := checkSQLiteReaderVersion(version); err != nil {
		return err
	}
	var created bool
	if err := tx.QueryRow(`select exists(select 1 from sqlite_schema where type = 'table' and name = 'org_meta')`).Scan(&created); err != nil {
		return err
	}
	if created {
		if *org, err = loadSQLiteOrgState(tx); err != nil {
			return err
		}
	}
	s.saveBase = &stamp
	return nil
}

// PrepareSave commits the schema changes that OpenSQLiteUnchanged left out,
// unless another connection has committed since.
func (s *SQLiteStore) PrepareSave() error {
	changed, _, err := s.ChangedSinceLoad()
	if err != nil {
		return err
	}
	if changed {
		return ErrSQLiteSnapshotStale
	}
	return s.init(nil)
}

// SQLiteRevision names a committed state of a database, as one connection
// sees it.
type SQLiteRevision struct{ stamp sqliteRecordStamp }

// ChangedSinceLoad reports whether another connection has committed since the
// load that guards saves, and the revision it left. Commits of this store do
// not count. A store without such a load reports no change.
func (s *SQLiteStore) ChangedSinceLoad() (bool, SQLiteRevision, error) {
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return false, SQLiteRevision{}, err
	}
	defer conn.Close()
	base := s.saveBase
	if base == nil {
		return false, SQLiteRevision{}, nil
	}
	stamp, err := sqliteConnectionStamp(conn)
	if err != nil {
		return false, SQLiteRevision{}, err
	}
	if err := conn.QueryRowContext(ctx, `pragma main.data_version`).Scan(&stamp.data); err != nil {
		return false, SQLiteRevision{}, err
	}
	changed := stamp.connection == nil || stamp.connection != base.connection || stamp.data != base.data
	return changed, SQLiteRevision{stamp}, nil
}

type sqliteQuerier interface {
	Query(string, ...any) (*sql.Rows, error)
}

func loadSQLiteOrg(db sqliteQuerier, verifyRecord func(any, []byte, bool)) (OrgState, error) {
	org := NewOrgState()
	modernRuleOrigins := false
	var occupiedSequences map[string]uint64
	purgedIDs := make(map[string]map[ID]bool)
	rows, err := db.Query(`select key, value from org_meta`)
	if err != nil {
		return OrgState{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return OrgState{}, err
		}
		switch key {
		case localJobLeaseKey:
			var claim localJobLease
			if json.Unmarshal([]byte(value), &claim) == nil && claim.Owner != "" && claim.ID != "" {
				org.localClaim = &claim
			}
		case metaOrgID:
			org.OrgID = value
		case metaOrgReplacements:
			if org.replacements, err = strconv.ParseUint(value, 10, 64); err != nil {
				return OrgState{}, fmt.Errorf("storage: decode org replacements: %w", err)
			}
		case metaAPIVersion:
			org.APIVersion = value
		case metaNamespace:
			org.Namespace = value
		case metaSourceNamespaces:
			org.sourceNamespaces = strings.Split(value, ",")
		case metaOrgDomainURL:
			domainURL, err := NormalizeOrgDomainURL(value)
			if err != nil {
				return OrgState{}, fmt.Errorf("storage: load org domainUrl: %w", err)
			}
			org.DomainURL = domainURL
		case metaDuplicateRuleOrigins:
			modernRuleOrigins = value == "1"
		case metaStandardDuplicateRules:
			enabled, err := strconv.ParseBool(value)
			if err != nil {
				return OrgState{}, fmt.Errorf("storage: decode standard duplicate rules: %w", err)
			}
			org.StandardDuplicateRules = enabled
		case metaOccupiedSequences:
			if err := json.Unmarshal([]byte(value), &occupiedSequences); err != nil {
				return OrgState{}, fmt.Errorf("storage: decode occupied ID sequences: %w", err)
			}
		case metaOrgFeatures:
			if err := json.Unmarshal([]byte(value), &org.Features); err != nil {
				return OrgState{}, fmt.Errorf("storage: decode org features: %w", err)
			}
		case metaOrgMetadata:
			if err := json.Unmarshal([]byte(value), &org.Metadata); err != nil {
				return OrgState{}, fmt.Errorf("storage: decode org metadata: %w", err)
			}
		default:
			if id, ok := strings.CutPrefix(key, localJobPrefix); ok {
				var job LocalJob
				if err := json.Unmarshal([]byte(value), &job); err != nil {
					return OrgState{}, fmt.Errorf("storage: decode local job: %w", err)
				}
				if org.localJobs == nil {
					org.localJobs = make(map[ID]LocalJob)
				}
				org.localJobs[ID(id)] = job
			}
			if suffix, purged := strings.CutPrefix(key, metaPurgedIDPrefix); purged {
				id, name, ok := strings.Cut(suffix, ".")
				if !ok {
					continue
				}
				if purgedIDs[name] == nil {
					purgedIDs[name] = make(map[ID]bool)
				}
				purgedIDs[name][ID(id)] = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return OrgState{}, err
	}
	defRows, err := db.Query(`select name, definition_json from object_definitions order by name`)
	if err != nil {
		return OrgState{}, err
	}
	defer defRows.Close()
	for defRows.Next() {
		var name string
		var raw []byte
		if err := defRows.Scan(&name, &raw); err != nil {
			return OrgState{}, err
		}
		var definition ObjectDefinition
		if err := json.Unmarshal(raw, &definition); err != nil {
			return OrgState{}, fmt.Errorf("storage: decode object definition %s: %w", name, err)
		}
		if !modernRuleOrigins && len(definition.DuplicateRules) > 0 {
			// Old databases omitted rule origin. Only a structurally equivalent built-in
			// definition can be recognized without project metadata.
			var origins struct {
				DuplicateRules []map[string]json.RawMessage `json:"duplicateRules"`
			}
			if err := json.Unmarshal(raw, &origins); err != nil {
				return OrgState{}, err
			}
			for i := range definition.DuplicateRules {
				rule := &definition.DuplicateRules[i]
				if i >= len(origins.DuplicateRules) {
					continue
				}
				if _, present := origins.DuplicateRules[i]["seeded"]; present {
					continue
				}
				for _, seed := range standardDuplicateRuleSeeds {
					expected := standardDuplicateRule(seed, seed.active)
					expected.Seeded = false
					expected.ID = rule.ID
					if reflect.DeepEqual(*rule, expected) {
						rule.Seeded = true
						break
					}
				}
			}
		}
		refreshAssignmentStateFields(&definition)
		object := NewObjectState(definition)
		object.OccupiedIDSequence, object.PurgedIDs = occupiedSequences[name], purgedIDs[name]
		org.Objects[name] = object
	}
	if err := defRows.Err(); err != nil {
		return OrgState{}, err
	}
	recordRows, err := db.Query(`select object_name, id, record_json from records order by object_name, id`)
	if err != nil {
		return OrgState{}, err
	}
	defer recordRows.Close()
	developerGrants := sqlitePersonAccountAdministratorGrants(org.Features)
	var objectName string
	var id ID
	var raw sql.RawBytes
	jobKeys := make(map[ID]string, len(org.localJobs))
	converted := make(map[string]map[string]bool)
	for recordRows.Next() {
		if err := recordRows.Scan(&objectName, &id, &raw); err != nil {
			return OrgState{}, err
		}
		var record Record
		if err := json.Unmarshal(raw, &record); err != nil {
			return OrgState{}, fmt.Errorf("storage: decode record %s/%s: %w", objectName, id, err)
		}
		object, ok := org.Objects[objectName]
		if !ok {
			return OrgState{}, fmt.Errorf("storage: orphan record row for undefined object %s/%s", objectName, id)
		}
		if object.Records == nil {
			object.SetRecords(make(map[ID]Record))
		}
		if developerGrants && record.Object == objectName && record.ID == id {
			restoreAdministratorGrants(&record)
		}
		_, pending := org.localJobs[id]
		if objectName == "CronTrigger" && len(org.localJobs) > 0 ||
			objectName == "AsyncApexJob" && (pending || org.localClaim != nil && org.localClaim.ID == id) {
			var header struct {
				Key string `json:"localJobKey"`
			}
			if json.Unmarshal(raw, &header) == nil && header.Key != "" {
				jobKeys[id] = header.Key
			}
		}
		if verifyRecord != nil {
			_, duplicate := object.Records[id]
			verifyRecord(org.sqliteRecordValue(record), raw, duplicate)
		}
		// Older versions stored some values in the form of the request. The row
		// on disk keeps it until the record is saved again.
		var changed []string
		if record, changed = RecordForm(object.Definition, record); len(changed) != 0 {
			noteConvertedFields(converted, objectName, object.Definition, changed)
		}
		object.PutRecord(id, record)
		org.Objects[objectName] = object
	}
	if err := recordRows.Err(); err != nil {
		return OrgState{}, err
	}
	if err := loadSQLiteIDSequences(db, org.IDSequences); err != nil {
		return OrgState{}, err
	}
	CanonicalizeObjectKeys(&org)
	org.pruneLocalJobs(jobKeys)
	if c := org.localClaim; c != nil && (jobKeys[c.ID] != c.Owner || !c.matches(org.Objects["AsyncApexJob"].Records[c.ID])) {
		org.localClaim = nil
	}
	RefreshGeneratedCurrencyChoices(&org)
	warnSharedUniqueValues(org, converted)
	return org, nil
}

func loadSQLiteIDSequences(db sqliteQuerier, sequences map[string]uint64) error {
	rows, err := db.Query(`select object_name, sequence from id_sequences`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var objectName string
		var sequence uint64
		if err := rows.Scan(&objectName, &sequence); err != nil {
			return err
		}
		sequences[objectName] = sequence
	}
	return rows.Err()
}

// ErrSQLiteSnapshotStale means that another connection has committed since the
// org was loaded. A full save would remove that commit.
var ErrSQLiteSnapshotStale = errors.New("storage: database changed since it was loaded; retry the command")

func (s *SQLiteStore) Save(org OrgState) error {
	domainURL, err := NormalizeOrgDomainURL(org.DomainURL)
	if err != nil {
		return fmt.Errorf("storage: save org domainUrl: %w", err)
	}
	meta, err := s.Metadata()
	if err != nil {
		return err
	}
	if err := applySQLiteOrgMetadata(meta, org, domainURL); err != nil {
		return err
	}
	conn, tx, stamp, err := s.beginSQLiteSnapshot(nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer tx.Rollback()
	if base := s.saveBase; base != nil {
		// This read establishes the transaction's snapshot. SQLite refuses
		// to upgrade it to a write if another connection commits afterward.
		if err := stamp.readDataVersion(tx); err != nil {
			return err
		}
		if stamp.connection == nil || stamp.connection != base.connection || stamp.data != base.data {
			return ErrSQLiteSnapshotStale
		}
	}
	if err := saveSQLiteOrg(tx, org, meta); err != nil {
		return err
	}
	return tx.Commit()
}

const sqliteSaveTables = `('org_meta', 'object_definitions', 'records', 'id_sequences')`

// Both persistent and connection-local triggers can run during a save.
func sqliteHasSaveTriggers(tx *sql.Tx) (bool, error) {
	var found bool
	err := tx.QueryRow(`select exists (
		select 1 from main.sqlite_schema
		where type = 'trigger' and tbl_name collate nocase in ` + sqliteSaveTables + `
		union all
		select 1 from temp.sqlite_schema
		where type = 'trigger' and tbl_name collate nocase in ` + sqliteSaveTables + `
	)`).Scan(&found)
	return found, err
}

func saveSQLiteOrg(tx *sql.Tx, org OrgState, meta map[string]string) error {
	for _, stmt := range []string{
		`delete from org_meta`,
		`delete from object_definitions`,
		`delete from records`,
		`delete from id_sequences`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}
	// A trigger can observe changes() from the preceding INSERT, including
	// from a different table. Keep the original statement boundaries.
	hasTriggers, err := sqliteHasSaveTriggers(tx)
	if err != nil {
		return err
	}
	batchSize := sqliteRecordBatchSize
	if hasTriggers {
		batchSize = 1
	}
	metaStmt, err := tx.Prepare(`insert into org_meta(key, value) values(?, ?)`)
	if err != nil {
		return err
	}
	defer metaStmt.Close()
	for key, value := range meta {
		if value == "" {
			continue
		}
		if _, err := metaStmt.Exec(key, value); err != nil {
			return err
		}
	}
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	defStmt, err := tx.Prepare(`insert into object_definitions(name, definition_json) values(?, ?)`)
	if err != nil {
		return err
	}
	defer defStmt.Close()
	recordBatch := newSQLiteRecordBatch(tx, batchSize)
	recordBatch.org = &org
	defer recordBatch.close()
	for _, name := range names {
		object := org.Objects[name]
		raw, err := json.Marshal(object.Definition)
		if err != nil {
			return err
		}
		if _, err := defStmt.Exec(name, raw); err != nil {
			return err
		}
		ids := make([]string, 0, len(object.Records))
		for id := range object.Records {
			ids = append(ids, string(id))
		}
		sort.Strings(ids)
		for _, idText := range ids {
			id := ID(idText)
			if err := recordBatch.add(name, id, object.Records[id]); err != nil {
				return err
			}
		}
		// A definition trigger for the next object can observe these rows.
		if err := recordBatch.flush(); err != nil {
			return err
		}
	}
	seqStmt, err := tx.Prepare(`insert into id_sequences(object_name, sequence) values(?, ?)`)
	if err != nil {
		return err
	}
	defer seqStmt.Close()
	for objectName, sequence := range org.IDSequences {
		if _, err := seqStmt.Exec(objectName, sequence); err != nil {
			return err
		}
	}
	return updateSQLiteReaderVersion(tx)
}

func applySQLiteOrgMetadata(meta map[string]string, org OrgState, domainURL string) error {
	metadata, err := json.Marshal(org.Metadata)
	if err != nil {
		return err
	}
	setMetaValue(meta, metaOrgID, org.OrgID)
	setMetaValue(meta, metaAPIVersion, org.APIVersion)
	setMetaValue(meta, metaNamespace, org.Namespace)
	setMetaValue(meta, metaSourceNamespaces, strings.Join(org.sourceNamespaces, ","))
	setMetaValue(meta, metaOrgDomainURL, domainURL)
	delete(meta, metaOrgReplacements)
	if org.replacements != 0 {
		meta[metaOrgReplacements] = strconv.FormatUint(org.replacements, 10)
	}
	setMetaValue(meta, metaOrgMetadata, string(metadata))
	delete(meta, localJobLeaseKey)
	if c := org.localClaim; c != nil && c.matches(org.Objects["AsyncApexJob"].Records[c.ID]) {
		data, err := json.Marshal(c)
		if err != nil {
			return err
		}
		meta[localJobLeaseKey] = string(data)
	}
	delete(meta, metaOccupiedSequences)
	for key := range meta {
		if strings.HasPrefix(key, metaPurgedIDPrefix) || strings.HasPrefix(key, localJobPrefix) {
			delete(meta, key)
		}
	}
	for id, job := range org.localJobs {
		data, err := json.Marshal(job)
		if err != nil {
			return err
		}
		meta[localJobPrefix+string(id)] = string(data)
	}
	var occupied map[string]uint64
	for name, object := range org.Objects {
		for id := range object.PurgedIDs {
			meta[metaPurgedIDPrefix+string(id)+"."+name] = "1"
		}
		if object.OccupiedIDSequence > 0 {
			if occupied == nil {
				occupied = make(map[string]uint64)
			}
			occupied[name] = object.OccupiedIDSequence
		}
	}
	if len(occupied) != 0 {
		encoded, err := json.Marshal(occupied)
		if err != nil {
			return err
		}
		setMetaValue(meta, metaOccupiedSequences, string(encoded))
	}
	features, err := json.Marshal(org.Features)
	if err != nil {
		return err
	}
	setMetaValue(meta, metaOrgFeatures, string(features))
	setMetaValue(meta, metaStandardDuplicateRules, strconv.FormatBool(org.StandardDuplicateRules))
	setMetaValue(meta, metaDuplicateRuleOrigins, "1")
	return nil
}

func (s *SQLiteStore) Metadata() (map[string]string, error) {
	return sqliteMetadata(s.db)
}

func sqliteMetadata(db sqliteQuerier) (map[string]string, error) {
	rows, err := db.Query(`select key, value from org_meta`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	meta := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		meta[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return meta, nil
}

func (s *SQLiteStore) ProjectBinding() (ProjectBinding, bool, error) {
	meta, err := s.Metadata()
	if err != nil {
		return ProjectBinding{}, false, err
	}
	return sqliteProjectBinding(meta)
}

func sqliteProjectBinding(meta map[string]string) (ProjectBinding, bool, error) {
	var err error
	binding := ProjectBinding{
		ProjectRoot:       meta[metaProjectRoot],
		SchemaFingerprint: meta[metaProjectSchemaFingerprint],
		SourceAPIVersion:  meta[metaProjectSourceAPIVersion],
		Namespace:         meta[metaProjectNamespace],

		DefinitionFingerprint: meta[metaProjectDefinitions],
	}
	if raw, ok := meta[metaProjectFeatures]; ok {
		if err := json.Unmarshal([]byte(raw), &binding.ProjectFeatures); err != nil {
			return ProjectBinding{}, false, fmt.Errorf("storage: decode project features: %w", err)
		}
	}
	if raw, ok := meta[metaProjectCustomAppCount]; ok {
		binding.HasCustomAppCount = true
		binding.CustomAppCount, err = strconv.Atoi(raw)
		if err != nil || binding.CustomAppCount < 0 || binding.CustomAppCount > maxCustomAppSeeds {
			return ProjectBinding{}, false, fmt.Errorf("storage: invalid project custom app count")
		}
	}
	ok := binding.ProjectRoot != "" || binding.SchemaFingerprint != "" || binding.SourceAPIVersion != "" || binding.Namespace != ""
	return binding, ok, nil
}

// BackfillProjectFeatures records the baseline when the legacy binding is
// writable. A reader can still use the database if it cannot add the baseline.
func (s *SQLiteStore) BackfillProjectFeatures(binding ProjectBinding) error {
	raw, err := json.Marshal(binding.ProjectFeatures)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Read the binding in this transaction. Upgrading a WAL read snapshot
	// fails immediately if another connection already holds the write lock.
	var matches bool
	err = tx.QueryRow(`select exists(select 1 from org_meta where key = ? and value = ?)`,
		metaProjectSchemaFingerprint, binding.SchemaFingerprint).Scan(&matches)
	if err != nil || !matches {
		return err
	}
	_, err = tx.Exec(`insert into org_meta(key, value) values(?, ?), (?, ?) on conflict(key) do nothing`,
		metaProjectFeatures, string(raw), metaProjectCustomAppCount, strconv.Itoa(binding.CustomAppCount))
	if err == nil {
		err = updateSQLiteReaderVersion(tx)
	}
	if err == nil {
		err = tx.Commit()
	}
	if sqliteErrorIs(err, sqlite3.SQLITE_READONLY) || sqliteErrorIs(err, sqlite3.SQLITE_BUSY) || sqliteErrorIs(err, sqlite3.SQLITE_LOCKED) || sqliteErrorIs(err, sqlite3.SQLITE_FULL) {
		return nil
	}
	return err
}

// RefreshProjectBinding recomputes the project refresh from a write-locked
// database snapshot and commits the refreshed state and binding together.
func (s *SQLiteStore) RefreshProjectBinding(binding ProjectBinding, refresh func(OrgState, ProjectBinding, bool) (OrgState, bool, error)) (OrgState, error) {
	return s.RefreshProject(&binding, refresh)
}

// RefreshProject is RefreshProjectBinding for a refresh that can correct the
// binding before it is saved.
func (s *SQLiteStore) RefreshProject(binding *ProjectBinding, refresh func(OrgState, ProjectBinding, bool) (OrgState, bool, error)) (_ OrgState, err error) {
	conn, tx, stamp, err := s.beginSQLiteSnapshot(nil)
	if err != nil {
		return OrgState{}, err
	}
	defer conn.Close()
	defer tx.Rollback()
	// Acquire the writer lock before any snapshot reads, as in SaveDelta.
	if _, err := tx.Exec(`update id_sequences set sequence = sequence where 0`); err != nil {
		return OrgState{}, err
	}
	if s.saveBase != nil {
		if err := stamp.readDataVersion(tx); err != nil {
			return OrgState{}, err
		}
		defer func() {
			if err == nil {
				// The returned org comes from this newer snapshot.
				s.saveBase = &stamp
			}
		}()
	}
	meta, err := sqliteMetadata(tx)
	if err != nil {
		return OrgState{}, err
	}
	stored, bound, err := sqliteProjectBinding(meta)
	if err != nil {
		return OrgState{}, err
	}
	current, err := loadSQLiteOrg(tx, nil)
	if err != nil {
		return OrgState{}, err
	}
	finishSQLiteOrgLoad(&current)
	org, changed, err := refresh(current, stored, bound)
	if err != nil || (bound && !changed) {
		return org, err
	}
	values, err := sqliteProjectBindingValues(*binding)
	if err != nil {
		return OrgState{}, err
	}
	if !changed {
		if err := setSQLiteProjectBinding(tx, values); err != nil {
			return OrgState{}, err
		}
		return org, tx.Commit()
	}
	domainURL, err := NormalizeOrgDomainURL(org.DomainURL)
	if err != nil {
		return OrgState{}, fmt.Errorf("storage: save org domainUrl: %w", err)
	}
	if err := applySQLiteOrgMetadata(meta, org, domainURL); err != nil {
		return OrgState{}, err
	}
	for key, value := range values {
		setMetaValue(meta, key, value)
	}
	if err := saveSQLiteOrg(tx, org, meta); err != nil {
		return OrgState{}, err
	}
	return org, tx.Commit()
}

func (s *SQLiteStore) SetProjectBinding(binding ProjectBinding) error {
	values, err := sqliteProjectBindingValues(binding)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := setSQLiteProjectBinding(tx, values); err != nil {
		return err
	}
	return tx.Commit()
}

func setSQLiteProjectBinding(tx *sql.Tx, values map[string]string) error {
	for key := range values {
		if _, err := tx.Exec(`delete from org_meta where key = ?`, key); err != nil {
			return err
		}
	}
	stmt, err := tx.Prepare(`insert into org_meta(key, value) values(?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for key, value := range values {
		if value == "" {
			continue
		}
		if _, err := stmt.Exec(key, value); err != nil {
			return err
		}
	}
	return updateSQLiteReaderVersion(tx)
}

func sqliteProjectBindingValues(binding ProjectBinding) (map[string]string, error) {
	values := map[string]string{
		metaProjectRoot:              binding.ProjectRoot,
		metaProjectSchemaFingerprint: binding.SchemaFingerprint,
		metaProjectSourceAPIVersion:  binding.SourceAPIVersion,
		metaProjectNamespace:         binding.Namespace,
		metaProjectFeatures:          "",
		metaProjectCustomAppCount:    strconv.Itoa(binding.CustomAppCount),
		metaProjectDefinitions:       binding.DefinitionFingerprint,
	}
	if binding.ProjectFeatures != nil {
		features, err := json.Marshal(binding.ProjectFeatures)
		if err != nil {
			return nil, err
		}
		values[metaProjectFeatures] = string(features)
	}
	return values, nil
}

func (s *SQLiteStore) Reset(org OrgState) error {
	ResetData(&org)
	return s.Save(org)
}

func (s *SQLiteStore) Inspect(path string) (InspectSummary, error) {
	org, err := s.Load()
	if err != nil {
		return InspectSummary{}, err
	}
	summary := InspectOrg(path, org)
	version, err := s.SchemaVersion()
	if err != nil {
		return InspectSummary{}, err
	}
	summary.SchemaVersion = version
	return summary, nil
}

func InspectOrg(path string, org OrgState) InspectSummary {
	return InspectOrgCounts(path, org, nil)
}

// InspectOrgCounts lets a reader omit tables or count only visible rows.
func InspectOrgCounts(path string, org OrgState, visibleCount func(string, ObjectState) (int, bool)) InspectSummary {
	summary := InspectSummary{Path: path, ByObject: make(map[string]int, len(org.Objects))}
	for name, object := range org.Objects {
		count := len(object.Records)
		if visibleCount != nil {
			n, ok := visibleCount(name, object)
			if !ok {
				continue
			}
			count = n
		}
		summary.Objects++
		summary.ByObject[name] = count
		summary.Records += count
		switch name {
		case "User":
			summary.Users = count
		case "Profile":
			summary.Profiles = count
		case "PermissionSet", "PermissionSetAssignment":
			summary.Permissions += count
		}
	}
	return summary
}

func SchemaFingerprint(org OrgState) (string, error) {
	type fingerprintField struct {
		Name             string    `json:"name"`
		Type             FieldType `json:"type"`
		DisplayType      string    `json:"displayType,omitempty"`
		RelationshipName string    `json:"relationshipName,omitempty"`
		ReferenceTo      []string  `json:"referenceTo,omitempty"`
	}
	type fingerprintObject struct {
		Name      string             `json:"name"`
		KeyPrefix string             `json:"keyPrefix,omitempty"`
		Fields    []fingerprintField `json:"fields"`
	}
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	objects := make([]fingerprintObject, 0, len(names))
	for _, name := range names {
		definition := org.Objects[name].Definition
		fieldNames := make([]string, 0, len(definition.Fields))
		for fieldName := range definition.Fields {
			fieldNames = append(fieldNames, fieldName)
		}
		sort.Strings(fieldNames)
		fields := make([]fingerprintField, 0, len(fieldNames))
		for _, fieldName := range fieldNames {
			field := definition.Fields[fieldName]
			referenceTo := append([]string(nil), field.ReferenceTo...)
			sort.Strings(referenceTo)
			fields = append(fields, fingerprintField{
				Name:             fieldName,
				Type:             field.Type,
				DisplayType:      field.DisplayType,
				RelationshipName: field.RelationshipName,
				ReferenceTo:      referenceTo,
			})
		}
		objects = append(objects, fingerprintObject{
			Name:      name,
			KeyPrefix: definition.KeyPrefix,
			Fields:    fields,
		})
	}
	payload := struct {
		Objects []fingerprintObject `json:"objects"`
	}{Objects: objects}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func setMetaValue(meta map[string]string, key, value string) {
	if value == "" {
		delete(meta, key)
		return
	}
	meta[key] = value
}

func (s *SQLiteStore) init(loaded *OrgState) error {
	if _, err := s.db.Exec(`pragma foreign_keys = on`); err != nil {
		return err
	}
	for _, stmt := range []string{
		`pragma busy_timeout = 5000`,
		`pragma synchronous = normal`,
		`pragma temp_store = memory`,
	} {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	version, err := s.SchemaVersion()
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, migration := range sqliteMigrations {
		if migration.version <= version {
			continue
		}
		for _, stmt := range migration.statements {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("storage: apply sqlite migration %d: %w", migration.version, err)
			}
		}
		if _, err := tx.Exec(`insert or ignore into schema_migrations(version) values(?)`, migration.version); err != nil {
			return fmt.Errorf("storage: record sqlite migration %d: %w", migration.version, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("pragma user_version = %d", migration.version)); err != nil {
			return fmt.Errorf("storage: set sqlite schema version %d: %w", migration.version, err)
		}
	}
	if loaded != nil {
		*loaded, err = loadSQLiteOrgState(tx)
		return err // Roll back any schema initialization done for this read.
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	// A full database can still serve lookups without the optional index.
	if err := s.migrateRecordLookup(); err != nil && !sqliteErrorIs(err, sqlite3.SQLITE_FULL) {
		return err
	}
	return s.migrateCanonicalObjectKeys()
}

// Plain Developer seeds already included the grants before the Person
// Accounts inventory was captured.
func sqlitePersonAccountAdministratorGrants(features []string) bool {
	profile, _ := StandardAPI68DescribeProfile(features)
	return profile == "P2"
}

// migrateCanonicalObjectKeys rewrites a database an older release saved with
// definitions, rows or ID cursors under a case variant of a canonical object
// key. Every load canonicalizes its result; persisting that once keeps the
// saved rows equal to what later delta saves compare against.
func (s *SQLiteStore) migrateCanonicalObjectKeys() error {
	const canonical = businessLicenseApplicationObject
	var legacy bool
	err := s.db.QueryRow(`select exists(
		select 1 from object_definitions where cast(name as text) collate nocase = ?1 and cast(name as text) != ?1
		union all
		select 1 from id_sequences where cast(object_name as text) collate nocase = ?1 and cast(object_name as text) != ?1
	)`, canonical).Scan(&legacy)
	if err != nil || !legacy {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Acquire the writer lock before reading, as in SaveDelta.
	if _, err := tx.Exec(`update id_sequences set sequence = sequence where 0`); err != nil {
		if sqliteErrorIs(err, sqlite3.SQLITE_READONLY) {
			return nil
		}
		return err
	}
	org, err := loadSQLiteOrg(tx, nil)
	if err != nil {
		return err
	}
	meta, err := sqliteMetadata(tx)
	if err != nil {
		return err
	}
	// Occupied ID slots are saved by object key. Other metadata is unchanged.
	if raw := meta[metaOccupiedSequences]; raw != "" {
		var occupied map[string]uint64
		if err := json.Unmarshal([]byte(raw), &occupied); err != nil {
			return fmt.Errorf("storage: decode occupied ID sequences: %w", err)
		}
		if canonicalizeSequenceKeys(occupied, canonical) {
			encoded, err := json.Marshal(occupied)
			if err != nil {
				return err
			}
			meta[metaOccupiedSequences] = string(encoded)
		}
	}
	if err := saveSQLiteOrg(tx, org, meta); err != nil {
		return err
	}
	return tx.Commit()
}

func checkSQLiteReaderVersion(version int) error {
	if version > sqliteToolingStateVersion {
		return fmt.Errorf("storage: sqlite schema version %d is newer than supported version %d", version, sqliteToolingStateVersion)
	}
	return nil
}

// Set the existing SQLite reader floor in the transaction saving state that
// an older release could silently discard on a project refresh or save.
func updateSQLiteReaderVersion(tx *sql.Tx) error {
	var version int
	if err := tx.QueryRow(`pragma user_version`).Scan(&version); err != nil {
		return err
	}
	if err := checkSQLiteReaderVersion(version); err != nil || version == sqliteToolingStateVersion {
		return err
	}
	var required int
	if err := tx.QueryRow(`select case
		when exists(select 1 from org_meta where key in (?1, cast(?1 as blob)) and json_array_length(value, '$.toolingRecords') > 0)
		  or exists(select 1 from org_meta where cast(key as text) glob ?2) then ?3
		when exists(select 1 from org_meta where key in (?4, cast(?4 as blob)) and length(value) > 0)
		  or exists(select 1 from org_meta where key in (?1, cast(?1 as blob)) and json_array_length(value, '$.fixtureFeatures') > 0) then ?5
		else ?6 end`, metaOrgMetadata, metaPurgedIDPrefix+"*", sqliteToolingStateVersion,
		metaProjectRoot, sqliteProjectStateVersion, sqliteSchemaVersion).Scan(&required); err != nil {
		return err
	}
	if required > version {
		_, err := tx.Exec(fmt.Sprintf("pragma user_version = %d", required))
		return err
	}
	return nil
}

func (s *SQLiteStore) SchemaVersion() (int, error) {
	var version int
	if err := s.db.QueryRow(`pragma user_version`).Scan(&version); err != nil {
		return 0, err
	}
	if err := checkSQLiteReaderVersion(version); err != nil {
		return 0, err
	}
	// user_version can require a newer reader for saved state with the same table layout.
	return min(version, sqliteSchemaVersion), nil
}
