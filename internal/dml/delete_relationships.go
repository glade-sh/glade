package dml

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// validateDeleteReferences refuses a delete that a restricting lookup forbids.
// seen holds what this cascade has deleted: a custom lookup between two children
// of one parent restricts the delete of the parent, whichever child goes first. A
// record above the target in the cascade does not count. It is deleted first, and
// no captured row has one that restricts the delete of its own detail.
//
// NATIVE cascade_delete_lookups/org.tsv, CasRows.restricted at 50.0, 62.0, 67.0 and 68.0.
func (e *Engine) validateDeleteReferences(objectName string, id storage.ID, seen map[string]bool, ctx *deleteContext, cascadeParent *cascadeDeleteParent) error {
	account := strings.EqualFold(objectName, "Account")
	if account {
		if err := e.validateAccountDeleteChildren(id); err != nil {
			return err
		}
	}
	relations := e.restrictedDeleteRelations(objectName, ctx)
	for _, relation := range relations {
		if account && strings.EqualFold(relation.childObject, "Case") && strings.EqualFold(relation.field, "AccountId") {
			// validateAccountDeleteChildren holds the native Case rule.
			continue
		}
		childrenByParent := e.referenceIndexForRelation(relation, ctx)
		for _, childID := range childrenByParent[deleteRelationIndexKey(relation, id)] {
			childObject := e.Org.Objects[relation.childObject]
			childRecord, ok := childObject.Records[childID]
			if ok && e.blocksDelete(objectName, id, relation, childID, childRecord, seen, cascadeParent) {
				if text, ok := e.restrictedByNamedChildren(objectName, id, seen, ctx, cascadeParent); ok {
					// Salesforce names no field here.
					return dmlErrorf("DELETE_FAILED", nil, "%s", text)
				}
				return dmlErrorf("DELETE_FAILED", []string{relation.field}, "dml: cannot delete %s %s because %s records reference it", objectName, id, relation.childObject)
			}
		}
	}
	return nil
}

// blocksDelete reports that a record on a restricting relation forbids the
// delete of the record that it names.
func (e *Engine) blocksDelete(objectName string, id storage.ID, relation deleteRelation, childID storage.ID, child storage.Record, seen map[string]bool, cascadeParent *cascadeDeleteParent) bool {
	if child.System.IsDeleted && !(customLookup(relation) && seen[relation.childObject+":"+string(childID)] &&
		!e.aboveInCascade(cascadeParent, relation.childObject, childID)) {
		return false
	}
	if strings.EqualFold(objectName, "Account") && accountDeleteCascades(relation.childObject, relation.field, child) {
		return false
	}
	return e.ownsDeleteReference(objectName, id, child, relation.field)
}

// aboveInCascade reports that the cascade reached the target through this record.
func (e *Engine) aboveInCascade(parent *cascadeDeleteParent, objectName string, id storage.ID) bool {
	for parent != nil {
		if parent.object == objectName && parent.id == id {
			return true
		}
		above := e.Org.Objects[parent.object].Records[parent.id].System
		if above.CascadeDeletedByID == "" {
			return false
		}
		parent = &cascadeDeleteParent{object: above.CascadeDeletedByObject, id: above.CascadeDeletedByID}
	}
	return false
}

func customLookup(relation deleteRelation) bool {
	return hasCustomSuffix(relation.childObject) && hasCustomSuffix(relation.field)
}

func hasCustomSuffix(name string) bool {
	return len(name) > 3 && strings.EqualFold(name[len(name)-3:], "__c")
}

// A logged EmailMessage owns its Task through the ActivityId on the message.
func (e *Engine) linkedEmailTask(message storage.Record) storage.ID {
	if message.Object != "EmailMessage" {
		return ""
	}
	tasks := e.Org.Objects["Task"]
	if hasActiveBeforeDeleteFlow(tasks.Definition) {
		return ""
	}
	id, task, found := storage.LookupRecordByID(tasks.Records, idFromStorageValue(message.Fields["ActivityId"]))
	if !found || task.System.IsDeleted || task.Fields["TaskSubtype"].String != "Email" {
		return ""
	}
	return id
}

// articleVersions relates an article to the versions that go and come back with it.
var articleVersions = deleteRelation{childObject: "Knowledge__kav", field: "KnowledgeArticleId"}

// recordPosts relates a record to its feed posts, which go and come back with
// it. NATIVE internal/vm/testdata/conformance/custom_feed_object/org.tsv a_rows.
var recordPosts = deleteRelation{childObject: "FeedItem", field: "ParentId"}

// postIndex lists the feed posts by record. It reads every post, so one delete
// statement builds it once.
func (e *Engine) postIndex(ctx *deleteContext) map[storage.ID][]storage.ID {
	if ctx == nil {
		return e.indexReferences(recordPosts, false)
	}
	index, ok := ctx.referenceIndex[recordPosts]
	if !ok {
		index = e.indexReferences(recordPosts, false)
		ctx.referenceIndex[recordPosts] = index
	}
	return index
}

func (e *Engine) cascadeDeleteChildren(objectName string, id storage.ID, seen map[string]bool, ctx *deleteContext) error {
	if objectName == "Knowledge__ka" {
		// An article takes all its versions with it. The describe result does not
		// call this a cascade, and the versions are not counted as DML rows.
		if err := e.cascadeDeleteRelation(objectName, id, articleVersions, e.referenceIndexForRelation(articleVersions, nil), seen, ctx); err != nil {
			return err
		}
	}
	for _, relation := range setupCascades[objectName] {
		if err := e.cascadeDeleteRelation(objectName, id, relation, e.indexReferences(relation, false), seen, ctx); err != nil {
			return err
		}
	}
	if objectName != "FeedItem" && len(e.Org.Objects["FeedItem"].Records) != 0 {
		if err := e.cascadeDeleteRelation(objectName, id, recordPosts, e.postIndex(ctx), seen, ctx); err != nil {
			return err
		}
	}
	relations := e.cascadeDeleteRelations(objectName, ctx)
	for _, relation := range relations {
		if err := e.cascadeDeleteRelation(objectName, id, relation, e.referenceIndexForRelation(relation, ctx), seen, ctx); err != nil {
			return err
		}
	}
	for _, relation := range relations {
		e.dropDeletedDetails(objectName, id, relation, seen, ctx)
	}
	return nil
}

// dropDeletedDetails takes the details that an earlier delete removed out of
// the recycle bin when their master, or another master of theirs, goes too.
// Nothing brings them back. ALL ROWS still returns them, except a partner pair
// that an earlier statement deleted. Details that went with this same record
// come back with it.
//
// NATIVE cascade_undelete/org.tsv, @IsTest at 50.0, 62.0 and 68.0.
func (e *Engine) dropDeletedDetails(objectName string, id storage.ID, relation deleteRelation, seen map[string]bool, ctx *deleteContext) {
	key := deleteRelationIndexKey(relation, id)
	var earlier []storage.ID
	if ctx != nil {
		earlier = ctx.deletedDetails[relation][key]
		for _, childID := range ctx.referenceIndex[relation][key] {
			e.dropDeletedDetail(objectName, id, relation, childID, seen, false)
		}
	} else {
		earlier = e.indexReferences(relation, true)[key]
	}
	for _, childID := range earlier {
		e.dropDeletedDetail(objectName, id, relation, childID, seen, true)
	}
}

func (e *Engine) dropDeletedDetail(objectName string, id storage.ID, relation deleteRelation, childID storage.ID, seen map[string]bool, earlier bool) {
	if seen[relation.childObject+":"+string(childID)] {
		return
	}
	child, ok := e.Org.Objects[relation.childObject].Records[childID]
	if !ok || !child.System.IsDeleted || child.System.RecycleBinEmptied || !e.ownsDeleteReference(objectName, id, child, relation.field) {
		return
	}
	storage.EnsureMutableObjectRecords(e.Org, relation.childObject)
	childObject := e.Org.Objects[relation.childObject]
	child = childObject.Records[childID]
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate(relation.childObject, childID, child)
	}
	if earlier && materializedDMLObject(relation.childObject) == accountPartnerObject {
		e.purgePartner(childID)
		return
	}
	child.System.RecycleBinEmptied = true
	childObject.PutRecord(childID, child)
	e.Org.Objects[relation.childObject] = childObject
}

func (e *Engine) cascadeDeleteRelation(objectName string, id storage.ID, relation deleteRelation, childrenByParent map[storage.ID][]storage.ID, seen map[string]bool, ctx *deleteContext) error {
	for _, childID := range childrenByParent[deleteRelationIndexKey(relation, id)] {
		childObject := e.Org.Objects[relation.childObject]
		childRecord, ok := childObject.Records[childID]
		if !ok || childRecord.System.IsDeleted {
			continue
		}
		if e.ownsDeleteReference(objectName, id, childRecord, relation.field) {
			if err := e.deleteRecord(relation.childObject, childID, seen, ctx, &cascadeDeleteParent{object: objectName, id: id}); err != nil {
				return err
			}
		}
	}
	return nil
}

type cascadeParent struct {
	object string
	id     storage.ID
}

// restoreCascadeDeletedChildren restores what the delete of a record took with
// it. A child of two parents that come back together waits until both are
// active, also when they are on different branches (cascade_undelete r1 rows).
// The lookups to the record and to all of these children have their values again.
func (e *Engine) restoreCascadeDeletedChildren(objectName string, id storage.ID) {
	active := map[string]map[storage.ID]bool{objectName: {deleteReferenceID(id): true}}
	defer func() {
		for _, restoredObject := range slices.Sorted(maps.Keys(active)) {
			e.restoreDeletedParentReferences(restoredObject, active[restoredObject])
		}
	}()
	parents := []cascadeParent{{objectName, id}}
	for restored := true; restored; {
		restored = false
		var waiting []cascadeParent
		for i := 0; i < len(parents); i++ {
			children, waits := e.restoreCascadeDeletedRelations(parents[i].object, parents[i].id)
			parents = append(parents, children...)
			for _, child := range children {
				if active[child.object] == nil {
					active[child.object] = map[storage.ID]bool{}
				}
				active[child.object][deleteReferenceID(child.id)] = true
			}
			restored = restored || len(children) > 0
			if waits {
				waiting = append(waiting, parents[i])
			}
		}
		parents = waiting
	}
}

// restoreCascadeDeletedRelations restores the children whose parents are all
// active. It returns them and whether one had to wait.
func (e *Engine) restoreCascadeDeletedRelations(objectName string, id storage.ID) (restored []cascadeParent, waiting bool) {
	relations := e.cascadeDeleteRelations(objectName, nil)
	if objectName != "FeedItem" {
		relations = append(relations, recordPosts)
	}
	emailActivity := deleteRelation{childObject: "Task"}
	if objectName == "EmailMessage" {
		relations = append(relations, emailActivity)
	}
	if objectName == "Knowledge__ka" {
		// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1NbUnd, N1NbUndP 50.0, 62.0, 67.0, 68.0
		relations = append(relations, articleVersions)
	}
	for _, relation := range relations {
		childObject := e.Org.Objects[relation.childObject]
		candidates := childObject.Records
		linkedActivity := objectName == "EmailMessage" && relation == emailActivity
		if linkedActivity {
			// ActivityId is on the parent. Only its linked Task is a candidate.
			activity := idFromStorageValue(e.Org.Objects[objectName].Records[id].Fields["ActivityId"])
			taskID, task, ok := storage.LookupRecordByID(candidates, activity)
			if !ok || task.System.CascadeDeletedByID != id {
				continue
			}
			candidates = map[storage.ID]storage.Record{taskID: task}
		}
		changed := false
		var deleted []storage.ID
		for childID, child := range candidates {
			if child.System.IsDeleted && !child.System.RecycleBinEmptied && strings.EqualFold(child.System.CascadeDeletedByObject, objectName) && storage.IDsEqual(child.System.CascadeDeletedByID, id) {
				deleted = append(deleted, childID)
			}
		}
		slices.Sort(deleted)
		for _, childID := range deleted {
			child := candidates[childID]
			if !linkedActivity {
				value, ok := child.GetField(relation.field)
				if !ok || !storage.IDsEqual(idFromStorageValue(value), id) {
					continue
				}
			}
			if e.childHasDeletedCascadeMaster(childObject, child) {
				waiting = true
				continue
			}
			if _, cloned := storage.EnsureMutableObjectRecords(e.Org, relation.childObject); cloned {
				childObject = e.Org.Objects[relation.childObject]
				child = childObject.Records[childID]
			}
			if e.IsolationJournal != nil {
				e.IsolationJournal.RecordUpdate(relation.childObject, childID, child)
			}
			before := child.Clone()
			child.System.IsDeleted = false
			child.System.RecycleBinEmptied = false
			child.System.CascadeDeletedByObject = ""
			child.System.CascadeDeletedByID = ""
			stamp := e.systemTimestamp()
			child.System.LastModifiedDate = stamp
			child.System.SystemModstamp = stamp
			child.System.LastModifiedByID = e.systemUserID()
			childObject.PutRecord(childID, child)
			e.Org.Objects[relation.childObject] = childObject
			e.addUniqueIndexRecord(relation.childObject, childObject.Definition, child)
			e.rollUp(relation.childObject, before, child, true)
			changed = true
			restored = append(restored, cascadeParent{relation.childObject, childID})
		}
		if changed {
			childObject.Indexes = nil
			e.Org.Objects[relation.childObject] = childObject
		}
	}
	return restored, waiting
}

// childHasDeletedCascadeMaster prevents a cascade-deleted junction child from
// being restored while any cascade-owning parent it still references is deleted.
// The relation that initiated this restore is included; by this point it is active.
func (e *Engine) childHasDeletedCascadeMaster(childObject storage.ObjectState, child storage.Record) bool {
	for _, relation := range childObject.Definition.Relations {
		if !relation.CascadeDelete {
			continue
		}
		value, ok := child.GetField(relation.Field)
		if !ok {
			continue
		}
		parentID := idFromStorageValue(value)
		if parentID == "" {
			continue
		}
		for _, parentObjectName := range relation.ParentObjects {
			parentObjectName, ok := storage.ResolveObjectName(*e.Org, parentObjectName)
			if !ok {
				continue
			}
			parentObject := e.Org.Objects[parentObjectName]
			_, parent, ok := storage.LookupRecordByID(parentObject.Records, parentID)
			if ok && parent.System.IsDeleted {
				return true
			}
		}
	}
	return false
}

// An optional self lookup without a delete policy clears only between
// children of the same cascade. Explicit delete policies take precedence.
// NATIVE internal/apextest/testdata/conformance/cascade_delete_lookups/org.tsv:10-13
func siblingLookup(def storage.ObjectDefinition, relation storage.Relationship) bool {
	if relation.SetNullOnDelete || relation.RestrictedDelete || relation.CascadeDelete || relation.Polymorphic ||
		len(relation.ParentObjects) != 1 || !strings.EqualFold(relation.ParentObjects[0], def.APIName) {
		return false
	}
	// A system-managed link has its own delete and restore rules.
	// NATIVE opportunity_partner/org.tsv:18-22.
	field, ok := def.Fields[relation.Field]
	return ok && !field.MasterDetail && !field.Required && storage.FieldFlagValue(field.Nillable, true) &&
		(storage.FieldFlagValue(field.Createable, true) || storage.FieldFlagValue(field.Updateable, true))
}

// A sibling can be next in the cascade or already deleted by it.
func (e *Engine) cascadeSibling(target, child storage.Record, ctx *deleteContext) bool {
	owner, id := target.System.CascadeDeletedByObject, target.System.CascadeDeletedByID
	if owner == "" || id == "" {
		return false
	}
	if child.System.IsDeleted {
		return child.System.CascadeDeletedByObject == owner && child.System.CascadeDeletedByID == id
	}
	for _, relation := range ctx.cascadeByParent[owner] {
		if relation.childObject == child.Object && e.ownsDeleteReference(owner, id, child, relation.field) {
			return true
		}
	}
	return false
}

func (e *Engine) buildDeleteContext() *deleteContext {
	if e == nil || e.Org == nil {
		return nil
	}
	ctx := &deleteContext{
		restrictedByParent: make(map[string][]deleteRelation),
		cascadeByParent:    make(map[string][]deleteRelation),
		setNullByParent:    make(map[string][]deleteRelation),
		referenceIndex:     make(map[deleteRelation]map[storage.ID][]storage.ID),
		deletedDetails:     make(map[deleteRelation]map[storage.ID][]storage.ID),
	}
	for childObjectName, childObject := range e.Org.Objects {
		for _, relation := range childObject.Definition.Relations {
			cascadeOnly := siblingLookup(childObject.Definition, relation)
			if !relation.RestrictedDelete && !relation.CascadeDelete && !relation.SetNullOnDelete && !cascadeOnly {
				continue
			}
			rel := deleteRelation{childObject: childObjectName, field: relation.Field, setNull: relation.SetNullOnDelete || cascadeOnly, siblingsOnly: cascadeOnly}
			ctx.referenceIndex[rel] = e.referenceIndexForRelation(rel, nil)
			if relation.CascadeDelete {
				ctx.deletedDetails[rel] = e.indexReferences(rel, true)
			}
			for _, parentObject := range relation.ParentObjects {
				if relation.RestrictedDelete {
					ctx.restrictedByParent[parentObject] = append(ctx.restrictedByParent[parentObject], rel)
				}
				if relation.CascadeDelete {
					ctx.cascadeByParent[parentObject] = append(ctx.cascadeByParent[parentObject], rel)
				}
				if rel.setNull {
					if canonical, ok := storage.ResolveObjectName(*e.Org, parentObject); ok {
						ctx.setNullByParent[canonical] = append(ctx.setNullByParent[canonical], rel)
					}
				}
			}
		}
	}
	for _, byParent := range []map[string][]deleteRelation{ctx.restrictedByParent, ctx.cascadeByParent, ctx.setNullByParent} {
		for _, relations := range byParent {
			sortDeleteRelations(relations)
		}
	}
	return ctx
}

// sortDeleteRelations puts relations that were found by a walk over the org's
// objects in a fixed order: by child object, and within one object as declared.
// The order decides which relation an error names.
func sortDeleteRelations(relations []deleteRelation) []deleteRelation {
	slices.SortStableFunc(relations, func(a, b deleteRelation) int { return strings.Compare(a.childObject, b.childObject) })
	return relations
}

func (e *Engine) restrictedDeleteRelations(objectName string, ctx *deleteContext) []deleteRelation {
	if ctx != nil {
		if relations, ok := ctx.restrictedByParent[objectName]; ok {
			return relations
		}
		return nil
	}
	out := make([]deleteRelation, 0)
	for childObjectName, childObject := range e.Org.Objects {
		for _, relation := range childObject.Definition.Relations {
			if relation.RestrictedDelete && containsString(relation.ParentObjects, objectName) {
				out = append(out, deleteRelation{childObject: childObjectName, field: relation.Field})
			}
		}
	}
	return sortDeleteRelations(out)
}

func (e *Engine) cascadeDeleteRelations(objectName string, ctx *deleteContext) []deleteRelation {
	if ctx != nil {
		if relations, ok := ctx.cascadeByParent[objectName]; ok {
			return relations
		}
		return nil
	}
	out := make([]deleteRelation, 0)
	for childObjectName, childObject := range e.Org.Objects {
		for _, relation := range childObject.Definition.Relations {
			if relation.CascadeDelete && containsString(relation.ParentObjects, objectName) {
				out = append(out, deleteRelation{childObject: childObjectName, field: relation.Field})
			}
		}
	}
	return sortDeleteRelations(out)
}

// CascadeObjects returns the objects of which a delete can take records: the
// named ones and all that cascade from them. It reads only the definitions.
func (e *Engine) CascadeObjects(objects []string) []string {
	children := make(map[string][]string)
	for child, object := range e.Org.Objects {
		for _, relation := range object.Definition.Relations {
			if !relation.CascadeDelete {
				continue
			}
			for _, parent := range relation.ParentObjects {
				children[parent] = append(children[parent], child)
			}
		}
	}
	seen := make(map[string]bool)
	reached := slices.Clone(objects)
	for i := 0; i < len(reached); i++ {
		if seen[reached[i]] {
			continue
		}
		seen[reached[i]] = true
		reached = append(reached, children[reached[i]]...)
	}
	return slices.Sorted(maps.Keys(seen))
}

func (e *Engine) referenceIndexForRelation(relation deleteRelation, ctx *deleteContext) map[storage.ID][]storage.ID {
	if ctx != nil {
		return ctx.referenceIndex[relation]
	}
	return e.indexReferences(relation, false)
}

// indexReferences lists the active or the deleted children by their parent, and
// for a lookup that a delete clears both, ordered by Id. The order of a delete
// decides which record an error names.
func (e *Engine) indexReferences(relation deleteRelation, deleted bool) map[storage.ID][]storage.ID {
	index := make(map[storage.ID][]storage.ID)
	for childID, child := range e.Org.Objects[relation.childObject].Records {
		if child.System.IsDeleted != deleted && !relation.setNull {
			continue
		}
		value, ok := child.GetField(relation.field)
		if !ok {
			continue
		}
		parentID := idFromStorageValue(value)
		if parentID == "" {
			continue
		}
		key := deleteRelationIndexKey(relation, parentID)
		index[key] = append(index[key], childID)
	}
	for _, children := range index {
		slices.Sort(children)
	}
	return index
}

func deleteRelationIndexKey(relation deleteRelation, id storage.ID) storage.ID {
	if relation.setNull {
		return deleteReferenceID(id)
	}
	return storage.ID(storage.ID18(string(id)))
}

func (e *Engine) ownsDeleteReference(objectName string, parentID storage.ID, child storage.Record, field string) bool {
	value, _ := child.GetField(field)
	referenceID := idFromStorageValue(value)
	if referenceID == parentID {
		return true
	}
	if storage.ID18(string(referenceID)) != storage.ID18(string(parentID)) {
		return false
	}
	// An existing exact key names its own imported parent.
	_, exact := e.Org.Objects[objectName].Records[referenceID]
	return !exact
}

func (e *Engine) applyBeforeDeleteFlowsWithReferences(objectName string, record storage.Record, ctx *deleteContext) error {
	end, err := e.beginFlowDeleteRun(record.ID)
	if err != nil {
		return err
	}
	defer end()
	if ctx == nil {
		return e.applyBeforeDeleteFlows(objectName, record)
	}
	before := e.deleteReferenceTokens(ctx)
	if err := e.applyBeforeDeleteFlows(objectName, record); err != nil {
		return err
	}
	e.refreshChangedReferences(ctx, before)
	return nil
}

func (e *Engine) deleteReferenceTokens(ctx *deleteContext) map[string]storage.RecordsToken {
	tokens := make(map[string]storage.RecordsToken)
	for relation := range ctx.referenceIndex {
		if _, captured := tokens[relation.childObject]; !captured {
			tokens[relation.childObject], _ = e.Org.Objects[relation.childObject].RecordsToken()
		}
	}
	return tokens
}

// Ordinary delete and set-null writes only remove candidates, which the
// readers already recheck. Flow can also add or move them.
func (e *Engine) refreshChangedReferences(ctx *deleteContext, before map[string]storage.RecordsToken) {
	for relation := range ctx.referenceIndex {
		token, versioned := e.Org.Objects[relation.childObject].RecordsToken()
		if versioned && token == before[relation.childObject] {
			continue
		}
		ctx.referenceIndex[relation] = e.referenceIndexForRelation(relation, nil)
		ctx.referenceRefreshes++
	}
}

func upsertExternalID(definition storage.ObjectDefinition, namespace string, record storage.Record, externalIDField string, allowIDLookup bool) (string, storage.Value, bool, error) {
	if externalIDField != "" {
		fieldName := externalIDField
		if canonical, ok := storage.ResolveFieldName(definition, namespace, fieldName); ok {
			fieldName = canonical
		}
		field, ok := definition.Fields[fieldName]
		if !ok {
			return "", storage.Value{}, false, dmlErrorf("INVALID_FIELD", []string{externalIDField}, "dml: unknown external id field %s.%s", record.Object, externalIDField)
		}
		if !field.ExternalID && !(allowIDLookup && field.IDLookup) && !(strings.EqualFold(fieldName, "Name") && storage.IsCustomSettingDefinition(definition)) {
			return "", storage.Value{}, false, dmlErrorf("INVALID_FIELD", []string{fieldName}, "dml: field %s.%s is not an external id", record.Object, fieldName)
		}
		value, ok := record.Fields[fieldName]
		if !ok || value.Kind == storage.ValueNull {
			return fieldName, storage.Value{}, false, dmlErrorf("MISSING_ARGUMENT", []string{fieldName}, "dml: external id field %s.%s is missing", record.Object, fieldName)
		}
		return fieldName, value, true, nil
	}
	return "", storage.Value{}, false, nil
}

func idFromStorageValue(value storage.Value) storage.ID {
	switch value.Kind {
	case storage.ValueID:
		return value.ID
	case storage.ValueString:
		return storage.ID(value.String)
	default:
		return ""
	}
}

// putLookupChange stores a row whose lookup was cleared or restored.
func (e *Engine) putLookupChange(objectName string, object storage.ObjectState, id storage.ID, before, after storage.Record) {
	if !before.System.IsDeleted {
		e.removeUniqueIndexRecord(objectName, object.Definition, before)
	}
	object.PutRecord(id, after)
	// Parent DML does not rebuild this indirectly changed child object.
	// Drop its candidate indexes so queries scan the updated records.
	object.Indexes = nil
	e.Org.Objects[objectName] = object
	if !after.System.IsDeleted {
		e.addUniqueIndexRecord(objectName, object.Definition, after)
	}
}

// A lookup reads null as long as its target is in the recycle bin, on active and
// on deleted rows alike, so no order of a cascade shows in it. The value is kept
// in ClearedReferences and comes back with the target, also on a row that has
// left the recycle bin for good and that ALL ROWS still returns.
//
// SetNull is a relationship side effect, not a child DML update. Apply it before
// the VM dispatches the parent's after-delete triggers, without mutating any
// previously queried Apex record values.
//
// NATIVE cascade_delete_lookups/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func (e *Engine) clearDeletedParentReferences(objectName string, id storage.ID, ctx *deleteContext) {
	if ctx == nil {
		ctx = e.buildDeleteContext()
	}
	for _, relation := range ctx.setNullByParent[objectName] {
		index := e.referenceIndexForRelation(relation, ctx)
		for _, childID := range index[deleteReferenceID(id)] {
			childObject := e.Org.Objects[relation.childObject]
			child, ok := childObject.Records[childID]
			if !ok {
				continue
			}
			if relation.siblingsOnly && !e.cascadeSibling(e.Org.Objects[objectName].Records[id], child, ctx) {
				continue
			}
			value, present := child.GetField(relation.field)
			if !present || !storage.IDsEqual(idFromStorageValue(value), id) {
				continue
			}
			// A spelling that is another stored record's exact ID names that record.
			if reference := idFromStorageValue(value); reference != id {
				if _, other := e.Org.Objects[objectName].Records[reference]; other {
					continue
				}
			}
			storage.EnsureMutableObjectRecords(e.Org, relation.childObject)
			childObject = e.Org.Objects[relation.childObject]
			child = childObject.Records[childID]
			if e.IsolationJournal != nil {
				e.IsolationJournal.RecordUpdate(relation.childObject, childID, child)
			}
			updated := child.Clone()
			field := relation.field
			if canonical, ok := storage.ResolveFieldName(childObject.Definition, e.Org.Namespace, field); ok {
				field = canonical
			}
			if updated.ClearedReferences == nil {
				updated.ClearedReferences = make(map[string]storage.ClearedReference)
			}
			for name := range updated.ClearedReferences {
				if strings.EqualFold(name, field) {
					delete(updated.ClearedReferences, name)
				}
			}
			e.rememberClearedLookup(&updated, childObject.Definition, field, id)
			updated.ClearedReferences[field] = storage.ClearedReference{ParentObject: objectName, ParentID: idFromStorageValue(value)}
			deleteCaseInsensitiveFieldAlias(childObject.Definition, e.Org.Namespace, updated.Fields, field)
			delete(updated.Fields, field)
			deleteExplicitNull(updated.ExplicitNulls, field)
			if updated.ExplicitNulls == nil {
				updated.ExplicitNulls = make(map[string]bool)
			}
			updated.ExplicitNulls[field] = true
			e.putLookupChange(relation.childObject, childObject, childID, child, updated)
		}
	}
}

// Undeleting records restores the optional lookups their deletion cleared, on
// active and on deleted rows alike, including children updated sparsely or
// explicitly assigned null meanwhile. ids holds deleteReferenceID of each.
func (e *Engine) restoreDeletedParentReferences(objectName string, ids map[storage.ID]bool) {
	var relations []deleteRelation
	for childName, child := range e.Org.Objects {
		for _, relation := range child.Definition.Relations {
			if !relation.SetNullOnDelete && !siblingLookup(child.Definition, relation) {
				continue
			}
			for _, parentName := range relation.ParentObjects {
				if parent, ok := storage.ResolveObjectName(*e.Org, parentName); ok && parent == objectName {
					relations = append(relations, deleteRelation{childObject: childName, field: relation.Field})
					break
				}
			}
		}
	}
	for _, relation := range relations {
		childObject := e.Org.Objects[relation.childObject]
		field := relation.field
		if canonical, ok := storage.ResolveFieldName(childObject.Definition, e.Org.Namespace, field); ok {
			field = canonical
		}
		for childID, child := range childObject.Records {
			provenanceField := ""
			var reference storage.ClearedReference
			for name, saved := range child.ClearedReferences {
				if strings.EqualFold(name, field) && strings.EqualFold(saved.ParentObject, objectName) && ids[deleteReferenceID(saved.ParentID)] {
					provenanceField, reference = name, saved
					break
				}
			}
			if provenanceField == "" {
				continue
			}
			storage.EnsureMutableObjectRecords(e.Org, relation.childObject)
			childObject = e.Org.Objects[relation.childObject]
			child = childObject.Records[childID]
			if e.IsolationJournal != nil {
				e.IsolationJournal.RecordUpdate(relation.childObject, childID, child)
			}
			updated := child.Clone()
			delete(updated.ClearedReferences, provenanceField)
			value, present := child.GetField(field)
			if !present || value.Kind == storage.ValueNull {
				if updated.Fields == nil {
					updated.Fields = make(map[string]storage.Value)
				}
				deleteCaseInsensitiveFieldAlias(childObject.Definition, e.Org.Namespace, updated.Fields, field)
				updated.Fields[field] = storage.IDValue(reference.ParentID)
				deleteExplicitNull(updated.ExplicitNulls, field)
			}
			e.putLookupChange(relation.childObject, childObject, childID, child, updated)
			childObject = e.Org.Objects[relation.childObject]
		}
	}
}

func deleteReferenceID(id storage.ID) storage.ID {
	if len(id) >= 15 {
		return id[:15]
	}
	return id
}
