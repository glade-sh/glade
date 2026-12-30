package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// namedBlockers is how many records of one object the message names. It writes
// "..." once for every further record.
const namedBlockers = 4

// restrictedByNamedChildren gives Salesforce's text for a delete that records
// block through restricted custom lookups: one sentence for each child object,
// each ended by a line break. It names the record that the statement deletes,
// also when a cascade reached the blocked one. No row has the text for a
// standard lookup.
//
// NATIVE cascade_delete_lookups/org.tsv CasRows.restricted and
// restrictedElsewhere, and restrict_blocker_names/org.tsv twoSame, twoObjects,
// manyMany and standardParent, at API 50.0, 62.0, 67.0 and 68.0.
func (e *Engine) restrictedByNamedChildren(objectName string, id storage.ID, seen map[string]bool, ctx *deleteContext, parent *cascadeDeleteParent) (string, bool) {
	if e.EarlierRefusalsOnly || e.BlockerReadable == nil {
		return "", false
	}
	// The relations come in the order of their child objects.
	var children []string
	blockers := map[string][]storage.ID{}
	named := map[storage.ID]bool{}
	for _, relation := range e.restrictedDeleteRelations(objectName, ctx) {
		records := e.Org.Objects[relation.childObject].Records
		for _, childID := range e.referenceIndexForRelation(relation, ctx)[deleteRelationIndexKey(relation, id)] {
			record, found := records[childID]
			// One record that two fields link to the parent is named once.
			if !found || named[childID] || !e.blocksDelete(objectName, id, relation, childID, record, seen, parent) {
				continue
			}
			if !customLookup(relation) || !e.mayNameBlocker(relation.childObject, record) {
				return "", false
			}
			named[childID] = true
			if _, listed := blockers[relation.childObject]; !listed {
				children = append(children, relation.childObject)
			}
			blockers[relation.childObject] = append(blockers[relation.childObject], childID)
		}
	}
	if len(children) == 0 {
		return "", false
	}
	for parent != nil {
		objectName, id = parent.object, parent.id
		system := e.Org.Objects[objectName].Records[id].System
		if system.CascadeDeletedByID == "" {
			break
		}
		parent = &cascadeDeleteParent{object: system.CascadeDeletedByObject, id: system.CascadeDeletedByID}
	}
	_, root, found := storage.LookupRecordByID(e.Org.Objects[objectName].Records, id)
	if !found || !e.mayNameBlocker(objectName, root) {
		return "", false
	}
	rootName, ok := recordName(root)
	if !ok {
		return "", false
	}
	var text strings.Builder
	for _, child := range children {
		label := strings.ToLower(e.Org.Objects[child].Definition.PluralLabel)
		if label == "" {
			return "", false
		}
		ids := blockers[child]
		slices.Sort(ids)
		names := make([]string, len(ids))
		for i, childID := range ids {
			if i >= namedBlockers {
				names[i] = "..."
				continue
			}
			name, ok := recordName(e.Org.Objects[child].Records[childID])
			if !ok {
				return "", false
			}
			names[i] = name
		}
		text.WriteString("Your attempt to delete " + rootName + " could not be completed because it is associated with the following " + label + ".: " + strings.Join(names, ", ") + "\n")
	}
	return text.String(), true
}

// mayNameBlocker reports that the reader of the message may see the record. A
// user-mode statement is held to what its user can read, too.
func (e *Engine) mayNameBlocker(objectName string, record storage.Record) bool {
	if !e.BlockerReadable(objectName, record) {
		return false
	}
	if !e.Options.ApexUserMode && !e.Options.ExplicitUserMode {
		return true
	}
	return e.UserModeRecordVisible != nil && e.UserModeRecordVisible(objectName, record)
}

func recordName(record storage.Record) (string, bool) {
	value := record.Fields["Name"]
	return value.String, value.Kind == storage.ValueString && value.String != ""
}
