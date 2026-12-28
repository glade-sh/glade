package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// syntheticGrantParents rules out missing (object, parent) pairs. An entry
// means the caller must still perform its original scan. This preserves its
// first-match behavior for duplicate rows, field spelling, and deleted rows.
type syntheticGrantParents map[string]map[string]bool

func indexSyntheticGrantParents(org *storage.OrgState) syntheticGrantParents {
	index := make(syntheticGrantParents)
	for _, row := range org.Objects["ObjectPermissions"].Records {
		parent, exact := row.Fields["ParentId"]
		if !exact {
			// A differently cased key uses GetField's folded lookup.
			// Preserve that lookup even for conflicting spellings.
			return nil
		}
		parentID := permissionParentKey(storageValueIDText(parent))
		if parentID == "" {
			continue
		}
		// Include every possible GetField result, including old fixtures
		// with a differently cased SObjectType or multiple folded keys.
		for key, field := range row.Fields {
			if !strings.EqualFold(key, "SObjectType") || field.Kind != storage.ValueString {
				continue
			}
			if !isASCII(field.String) {
				return nil
			}
			object := strings.ToLower(field.String)
			if index[object] == nil {
				index[object] = make(map[string]bool)
			}
			index[object][parentID] = true
		}
	}
	for _, denied := range storage.DeniedProfileObjects(org) {
		object := strings.ToLower(denied.Object)
		if index[object] == nil {
			index[object] = make(map[string]bool)
		}
		index[object][permissionParentKey(string(denied.Set))] = true
	}
	return index
}

func (index syntheticGrantParents) mayMatch(object string, parents ...string) bool {
	// Namespace resolution may match a differently spelled custom object.
	// Unicode EqualFold is also more permissive than ASCII lowercasing.
	if !isASCII(object) || hasSuffixFold(object, "__c") {
		return true
	}
	candidates := index[strings.ToLower(object)]
	for _, parent := range parents {
		if candidates[permissionParentKey(parent)] {
			return true
		}
	}
	return false
}
