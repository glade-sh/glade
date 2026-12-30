package storage

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
)

// SaveIfChanged avoids a rewrite only when Save would reproduce every row.
// The comparison is a single SQLite read transaction, so another connection's
// commit cannot produce a mixture of generations in the comparison.
func (s *SQLiteStore) SaveIfChanged(org OrgState) error {
	domain, err := NormalizeOrgDomainURL(org.DomainURL)
	if err != nil {
		return fmt.Errorf("storage: save org domainUrl: %w", err)
	}
	conn, tx, stamp, err := s.beginRecordSnapshot(nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer tx.Rollback()
	same, err := sqliteNonRecordRowsMatch(tx, org, domain)
	if err != nil {
		return err
	}
	if same {
		var digest sqliteRecordDigest
		var digestValid bool
		cached := s.recordMatch.Load()
		if stamp.connection != nil && cached != nil && cached.stamp == stamp {
			digest, digestValid = digestSQLiteRecords(org.Objects)
			if digestValid && digest == cached.digest {
				end := stamp
				if err := end.read(tx); err != nil {
					return err
				}
				if stamp == end {
					return tx.Commit()
				}
			}
		}
		same, err = sqliteRecordRowsMatch(tx, org)
		if err != nil {
			return err
		}
		if same {
			end := stamp
			if stamp.connection != nil {
				if err := end.read(tx); err != nil {
					return err
				}
			}
			if err := tx.Commit(); err != nil {
				return err
			}
			if stamp.connection != nil && stamp == end {
				if cached == nil || cached.stamp != stamp {
					digest, digestValid = digestSQLiteRecords(org.Objects)
				}
				if digestValid {
					s.recordMatch.Store(&sqliteRecordMatch{stamp: stamp, digest: digest})
				}
			}
			return nil
		}
	}
	if err := tx.Rollback(); err != nil {
		return err
	}
	if err := conn.Close(); err != nil {
		return err
	}
	return s.Save(org)
}

func sqliteNonRecordRowsMatch(tx *sql.Tx, org OrgState, domain string) (bool, error) {
	rows, err := tx.Query(`select key, value from org_meta`)
	if err != nil {
		return false, err
	}
	stored := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err = rows.Scan(&key, &value); err != nil {
			break
		}
		stored[key] = value
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return false, err
	}
	expected := make(map[string]string, len(stored))
	for key, value := range stored {
		expected[key] = value
	}
	if err := applySQLiteOrgMetadata(expected, org, domain); err != nil {
		return false, err
	}
	for key, value := range expected {
		if value == "" {
			delete(expected, key)
		}
	}
	if !reflect.DeepEqual(stored, expected) {
		return false, nil
	}

	rows, err = tx.Query(`select name, definition_json from object_definitions`)
	if err != nil {
		return false, err
	}
	count := 0
	for rows.Next() {
		var name string
		var raw []byte
		if err = rows.Scan(&name, &raw); err != nil {
			break
		}
		object, ok := org.Objects[name]
		if !ok {
			rows.Close()
			return false, nil
		}
		var expected []byte
		expected, err = json.Marshal(object.Definition)
		if err != nil {
			break
		}
		if !bytes.Equal(raw, expected) {
			rows.Close()
			return false, nil
		}
		count++
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return false, err
	}
	if count != len(org.Objects) {
		return false, nil
	}

	rows, err = tx.Query(`select object_name, sequence from id_sequences`)
	if err != nil {
		return false, err
	}
	count = 0
	for rows.Next() {
		var name string
		var sequence uint64
		if err = rows.Scan(&name, &sequence); err != nil {
			break
		}
		expected, ok := org.IDSequences[name]
		if !ok || sequence != expected {
			rows.Close()
			return false, nil
		}
		count++
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return false, err
	}
	return count == len(org.IDSequences), nil
}

func sqliteRecordRowsMatch(tx *sql.Tx, org OrgState) (bool, error) {
	rows, err := tx.Query(`select object_name, id, record_json from records`)
	if err != nil {
		return false, err
	}
	developerGrants := sqlitePersonAccountAdministratorGrants(org.Features)
	count := 0
	for rows.Next() {
		var name string
		var id ID
		var raw sql.RawBytes
		if err = rows.Scan(&name, &id, &raw); err != nil {
			break
		}
		object, ok := org.Objects[name]
		if !ok {
			rows.Close()
			return false, nil
		}
		record, ok := object.Records[id]
		if !ok {
			rows.Close()
			return false, nil
		}
		var expected []byte
		expected, err = json.Marshal(org.sqliteRecordValue(record))
		if err != nil {
			break
		}
		if !bytes.Equal(raw, expected) &&
			!(developerGrants && sqliteLegacyAdministratorGrantsMatch(name, id, raw, expected)) &&
			!org.sqliteOlderFormMatches(object.Definition, raw, expected) {
			rows.Close()
			return false, nil
		}
		count++
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return false, err
	}
	expectedCount := 0
	for _, object := range org.Objects {
		expectedCount += len(object.Records)
	}
	if count != expectedCount {
		return false, nil
	}

	return true, nil
}

// sqliteOlderFormMatches reports whether loading the row gives the expected
// one, because an older version wrote some values in another form.
func (org OrgState) sqliteOlderFormMatches(definition ObjectDefinition, raw, expected []byte) bool {
	var stored Record
	if json.Unmarshal(raw, &stored) != nil {
		return false
	}
	if canonical, err := json.Marshal(org.sqliteRecordValue(stored)); err != nil || !bytes.Equal(canonical, raw) {
		return false
	}
	typed, changed := RecordForm(definition, stored)
	if changed == nil {
		return false
	}
	projected, err := json.Marshal(org.sqliteRecordValue(typed))
	return err == nil && bytes.Equal(projected, expected)
}

// Compare a read-only legacy seed using the same defaults as Load.
func sqliteLegacyAdministratorGrantsMatch(object string, id ID, raw, expected []byte) bool {
	if object != "Profile" && object != "PermissionSet" {
		return false
	}
	var stored Record
	if json.Unmarshal(raw, &stored) != nil || stored.Object != object || stored.ID != id {
		return false
	}
	canonical, err := json.Marshal(stored)
	if err != nil || !bytes.Equal(canonical, raw) || !restoreAdministratorGrants(&stored) {
		return false
	}
	projected, err := json.Marshal(stored)
	return err == nil && bytes.Equal(projected, expected)
}
