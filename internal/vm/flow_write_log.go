package vm

import (
	"reflect"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// The ordered write log of after-save Flow self-updates.
//
// A collecting save stores each Update Records write of an interview to its
// own record at once (later elements read it) and defers the record's update
// triggers. Salesforce runs each element's write as its own save: its before
// triggers edit it, its after triggers see it, and the next element writes on
// top of the result (Apex order of execution). The log replays the collected
// writes in that order: the store is rewound to the records as the
// interviews found them, then each round of writes is applied, triggered and
// kept in turn. Every applied write keeps its before and after image, so a
// rejected interview's whole log can be unwound before the survivors' after
// triggers run. System.OwnerID is a field of the log like any other.

// flowWriteOwner is the log key of System.OwnerID.
const flowWriteOwner = "\x00OwnerId"

type flowFieldState struct {
	value     storage.Value
	owner     storage.ID
	has, null bool
}

// flowRecordOwner is the record's owner: an OwnerId field (an Apex trigger's
// assignment) wins over System.OwnerID.
func flowRecordOwner(record storage.Record) storage.ID {
	for field, value := range record.Fields {
		if !strings.EqualFold(field, "OwnerId") {
			continue
		}
		switch value.Kind {
		case storage.ValueID:
			if value.ID != "" {
				return value.ID
			}
		case storage.ValueString:
			if value.String != "" {
				return storage.ID(value.String)
			}
		}
	}
	return record.System.OwnerID
}

// dropFlowOwnerFields removes OwnerId field aliases; the store keeps the
// owner in System.OwnerID.
func dropFlowOwnerFields(record *storage.Record) {
	for field := range record.Fields {
		if strings.EqualFold(field, "OwnerId") {
			delete(record.Fields, field)
		}
	}
	for field := range record.ExplicitNulls {
		if strings.EqualFold(field, "OwnerId") {
			delete(record.ExplicitNulls, field)
		}
	}
}

func flowField(record storage.Record, key string) flowFieldState {
	if key == flowWriteOwner {
		owner := flowRecordOwner(record)
		return flowFieldState{owner: owner, has: owner != ""}
	}
	value, has := record.Fields[key]
	return flowFieldState{value: value, has: has, null: record.ExplicitNulls[key]}
}

func (s flowFieldState) same(other flowFieldState, key string) bool {
	if s.has != other.has || s.null != other.null {
		return false
	}
	if !s.has {
		return true
	}
	if key == flowWriteOwner {
		return storage.IDsEqual(s.owner, other.owner)
	}
	return reflect.DeepEqual(s.value, other.value)
}

func setFlowField(record *storage.Record, key string, state flowFieldState) {
	if key == flowWriteOwner {
		dropFlowOwnerFields(record)
		record.System.OwnerID = state.owner
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if record.ExplicitNulls == nil {
		record.ExplicitNulls = make(map[string]bool)
	}
	if state.has {
		record.Fields[key] = state.value.Clone()
	} else {
		delete(record.Fields, key)
	}
	if state.null {
		record.ExplicitNulls[key] = true
	} else {
		delete(record.ExplicitNulls, key)
	}
}

// flowWriteKeys lists the fields a write changed from before to after, and
// the fields its input assigned even to an unchanged value.
func flowWriteKeys(before, after storage.Record, input *storage.Record) []string {
	keys := make(map[string]bool)
	consider := func(key string) {
		if strings.EqualFold(key, "OwnerId") {
			key = flowWriteOwner
		}
		if !keys[key] && !flowField(before, key).same(flowField(after, key), key) {
			keys[key] = true
		}
	}
	for key := range before.Fields {
		consider(key)
	}
	for key := range after.Fields {
		consider(key)
	}
	for key := range before.ExplicitNulls {
		consider(key)
	}
	for key := range after.ExplicitNulls {
		consider(key)
	}
	consider(flowWriteOwner)
	if input != nil {
		if input.System.OwnerID != "" {
			keys[flowWriteOwner] = true
		}
		assigned := func(field string) {
			if strings.EqualFold(field, "OwnerId") {
				keys[flowWriteOwner] = true
			}
			if key, ok := flowRecordKey(after, field); ok {
				keys[key] = true
			}
		}
		for field := range input.Fields {
			assigned(field)
		}
		for field, isNull := range input.ExplicitNulls {
			if isNull {
				assigned(field)
			}
		}
	}
	out := make([]string, 0, len(keys))
	for key := range keys {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// flowRecordKey resolves an input field name to the record's own key.
func flowRecordKey(record storage.Record, field string) (string, bool) {
	if _, ok := record.Fields[field]; ok || record.ExplicitNulls[field] {
		return field, true
	}
	for key := range record.Fields {
		if strings.EqualFold(key, field) {
			return key, true
		}
	}
	for key := range record.ExplicitNulls {
		if strings.EqualFold(key, field) {
			return key, true
		}
	}
	return "", false
}

// flowWrite is one applied write: the record before and after it, and the
// fields it owns.
type flowWrite struct {
	object        string
	id            storage.ID
	keys          []string
	before, after storage.Record
}

type flowOwnerRef struct {
	object string
	id     storage.ID
}

// flowWriteLog holds the applied writes of each origin (the saved row whose
// interview made them), keyed by Id identity.
type flowWriteLog struct {
	vm      *VM
	applied map[storage.ID][]flowWrite
	owners  []flowOwnerRef
}

func (vm *VM) newFlowWriteLog() *flowWriteLog {
	return &flowWriteLog{vm: vm, applied: make(map[storage.ID][]flowWrite)}
}

func (l *flowWriteLog) lookup(object string, id storage.ID) (storage.ID, storage.Record, bool) {
	vm := l.vm
	if vm == nil || vm.Org == nil || id == "" {
		return "", storage.Record{}, false
	}
	storage.EnsureMutableObjectRecords(vm.Org, object)
	state, ok := vm.Org.Objects[object]
	if !ok {
		return "", storage.Record{}, false
	}
	storedID, record, ok := storage.LookupRecordByID(state.Records, id)
	if ok {
		record.Object = object
	}
	return storedID, record, ok
}

func (l *flowWriteLog) put(object string, storedID storage.ID, record storage.Record) {
	state := l.vm.Org.Objects[object]
	if before, ok := state.Records[storedID]; ok {
		l.vm.recordIsolationJournalMutation(object, storedID, before, true)
	}
	state.PutRecord(storedID, record)
	l.vm.Org.Objects[object] = state
}

func (l *flowWriteLog) ownerChanged(object string, id storage.ID) {
	l.owners = append(l.owners, flowOwnerRef{object: object, id: id})
}

// flushOwners reconciles the owner shares of records whose stored owner the
// log changed, before anything can query them.
func (l *flowWriteLog) flushOwners() error {
	owners := l.owners
	l.owners = nil
	seen := make(map[flowOwnerRef]bool, len(owners))
	for _, ref := range owners {
		ref.id = storage.IDIdentityKey(ref.id)
		if seen[ref] {
			continue
		}
		seen[ref] = true
		storedID, _, ok := l.lookup(ref.object, ref.id)
		if !ok {
			continue
		}
		if err := dml.ReconcileOwnerShares(l.vm.Org, l.vm.isolationJournal, ref.object, storedID); err != nil {
			return err
		}
	}
	return nil
}

// undo reverts each field of a write that still holds the write's value.
func (l *flowWriteLog) undo(write flowWrite) {
	storedID, current, ok := l.lookup(write.object, write.id)
	if !ok {
		return
	}
	reverted := current.Clone()
	changed := false
	for _, key := range write.keys {
		now := flowField(current, key)
		if !now.same(flowField(write.after, key), key) {
			continue // written since
		}
		target := flowField(write.before, key)
		if now.same(target, key) {
			continue
		}
		setFlowField(&reverted, key, target)
		changed = true
		if key == flowWriteOwner {
			l.ownerChanged(write.object, write.id)
		}
	}
	if changed {
		l.put(write.object, storedID, reverted)
	}
}

// unwindOrigins undoes the applied writes of each origin, newest first.
func (l *flowWriteLog) unwindOrigins(origins map[storage.ID]bool) {
	keys := make([]storage.ID, 0, len(origins))
	for origin, failed := range origins {
		if failed {
			keys = append(keys, storage.IDIdentityKey(origin))
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, origin := range keys {
		writes := l.applied[origin]
		for i := len(writes) - 1; i >= 0; i-- {
			l.undo(writes[i])
		}
		delete(l.applied, origin)
	}
}

type flowLogField struct {
	object string
	id     storage.ID
	key    string
}

// rewind returns every record the collected writes touched to its state
// before the first of them, field by field. A field something else wrote
// after the last logged write keeps that value and leaves the log.
func (l *flowWriteLog) rewind(batches [][]dml.FlowSourceUpdate) map[flowLogField]bool {
	type fieldSpan struct{ first, last flowFieldState }
	type recordSpan struct {
		object string
		id     storage.ID
		keys   []string
	}
	spans := make(map[flowLogField]*fieldSpan)
	var records []*recordSpan
	byRecord := make(map[flowLogField]*recordSpan)
	for _, batch := range batches {
		for _, update := range batch {
			identity := storage.IDIdentityKey(update.ID)
			record := byRecord[flowLogField{object: update.Object, id: identity}]
			if record == nil {
				record = &recordSpan{object: update.Object, id: update.ID}
				byRecord[flowLogField{object: update.Object, id: identity}] = record
				records = append(records, record)
			}
			for _, key := range flowSourceUpdateKeys(update) {
				field := flowLogField{object: update.Object, id: identity, key: key}
				span := spans[field]
				if span == nil {
					span = &fieldSpan{first: flowField(update.Prior, key)}
					spans[field] = span
					record.keys = append(record.keys, key)
				}
				span.last = flowField(update.Current, key)
			}
		}
	}
	excluded := make(map[flowLogField]bool)
	for _, record := range records {
		storedID, current, ok := l.lookup(record.object, record.id)
		if !ok {
			continue
		}
		rewound := current.Clone()
		changed := false
		for _, key := range record.keys {
			field := flowLogField{object: record.object, id: storage.IDIdentityKey(record.id), key: key}
			span := spans[field]
			now := flowField(current, key)
			if !now.same(span.last, key) {
				excluded[field] = true
				continue
			}
			if now.same(span.first, key) {
				continue
			}
			setFlowField(&rewound, key, span.first)
			changed = true
			if key == flowWriteOwner {
				l.ownerChanged(record.object, record.id)
			}
		}
		if changed {
			l.put(record.object, storedID, rewound)
		}
	}
	return excluded
}

// apply stores one collected write on top of the record as the replay has
// left it and returns that record before and after the write.
func (l *flowWriteLog) apply(update dml.FlowSourceUpdate, excluded map[flowLogField]bool) (storage.Record, storage.Record) {
	storedID, current, ok := l.lookup(update.Object, update.ID)
	if !ok {
		return update.Prior.Clone(), update.Current.Clone()
	}
	before := current.Clone()
	next := current.Clone()
	identity := storage.IDIdentityKey(update.ID)
	changed := false
	for _, key := range flowSourceUpdateKeys(update) {
		if excluded[flowLogField{object: update.Object, id: identity, key: key}] {
			continue
		}
		value := flowField(update.Current, key)
		if flowField(next, key).same(value, key) {
			continue
		}
		setFlowField(&next, key, value)
		changed = true
		if key == flowWriteOwner {
			l.ownerChanged(update.Object, update.ID)
		}
	}
	if changed {
		l.put(update.Object, storedID, next)
	}
	return before, next.Clone()
}

func flowSourceUpdateKeys(update dml.FlowSourceUpdate) []string {
	return flowWriteKeys(update.Prior, update.Current, &update.Input)
}
