package vm

import (
	"slices"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// recordAccessTargets lists, for each object, the Ids of the records a direct
// UserRecordAccess query names. Nil stands for a filter that names none: every
// record of the org then gets a row.
type recordAccessTargets map[string][]string

// recordAccessKey is the first 15 characters of an Id without case. SOQL
// compares an Id with a string without case, so the key may take in a record
// the filter then rejects. It never misses one the filter accepts.
type recordAccessKey [15]byte

func recordAccessKeyOf(id storage.ID) (key recordAccessKey) {
	for i := range min(len(id), len(key)) {
		c := id[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		key[i] = c
	}
	return key
}

// recordAccessTargets finds the records a filter names. It reads the Ids of all
// records once; computing the access of one record costs far more than that.
func (vm *VM) recordAccessTargets(where *soql.Condition) recordAccessTargets {
	ids, named := soql.UserRecordAccessRecordIDs(where)
	if !named {
		return nil
	}
	wanted := make(map[recordAccessKey]struct{}, len(ids))
	for _, id := range ids {
		wanted[recordAccessKeyOf(id)] = struct{}{}
	}
	targets := recordAccessTargets{}
	for objectName, object := range vm.Org.Objects {
		var found []string
		for id, record := range object.Records {
			if record.ID != "" {
				id = record.ID
			}
			if _, ok := wanted[recordAccessKeyOf(id)]; ok && id != "" {
				found = append(found, string(id))
			}
		}
		if len(found) != 0 {
			slices.Sort(found)
			targets[objectName] = found
		}
	}
	return targets
}

// includes reports a record that gets a computed row.
func (targets recordAccessTargets) includes(objectName, id string) bool {
	if targets == nil {
		return true
	}
	_, found := slices.BinarySearch(targets[objectName], id)
	return found
}

// recordAccessIDs returns the Ids of an object's records in the order that
// numbers their rows.
func recordAccessIDs(object storage.ObjectState) []string {
	ids := make([]string, 0, len(object.Records))
	for id, record := range object.Records {
		if record.ID != "" {
			id = record.ID
		}
		if id != "" {
			ids = append(ids, string(id))
		}
	}
	slices.Sort(ids)
	return ids
}
