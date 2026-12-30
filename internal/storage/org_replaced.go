package storage

import (
	"fmt"
	"hash/fnv"
)

// metaOrgReplacements counts how often the records of the database were
// removed as a whole. Two processes compare it: after a reset an ID can name
// another record, which nothing else in the database shows.
const metaOrgReplacements = "glade.org.replacements"

// MarkReplaced notes that the org takes the place of previous. A reset does
// this itself. Call it for an org that was built anew.
func (o *OrgState) MarkReplaced(previous OrgState) {
	o.replacements = previous.replacements + 1
}

// ContinuesOrg reports whether IDs handed out for previous still name the same
// records in o: it is the same org, saved again and not replaced.
func (o *OrgState) ContinuesOrg(previous OrgState) bool {
	if o.OrgID != previous.OrgID || o.replacements != previous.replacements {
		return false
	}
	// An older Glade resets without counting it, and a backup can be copied
	// back. Both take the ID counters back.
	for name, sequence := range previous.IDSequences {
		if o.IDSequences[name] < sequence {
			return false
		}
	}
	return true
}

// replacedSince reports that the saved org took the place of the one that a
// delta was made from. An ID in the delta can then name another record. An old
// database without an org ID says nothing about it.
func replacedSince(before, saved map[string]string) bool {
	return before[metaOrgReplacements] != saved[metaOrgReplacements] ||
		before[metaOrgID] != "" && saved[metaOrgID] != "" && before[metaOrgID] != saved[metaOrgID]
}

// OrgIdentity names the org in the database file, and stays the same when a
// later process opens it. It is 0 without a file.
func (s *SQLiteStore) OrgIdentity(org OrgState) (uint64, error) {
	var file string
	if err := s.db.QueryRow("SELECT file FROM pragma_database_list WHERE name = 'main'").Scan(&file); err != nil || file == "" {
		return 0, err
	}
	hash := fnv.New64a()
	fmt.Fprintf(hash, "%q %q %d", file, org.OrgID, org.replacements)
	return max(hash.Sum64(), 1), nil
}
