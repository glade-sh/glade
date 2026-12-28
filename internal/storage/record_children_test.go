package storage

import (
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
	"unsafe"
	"weak"
)

func TestLiveChildrenFollowTable(t *testing.T) {
	table := versionedObject()
	stale := table
	const p ID = "a00000000000001"
	row := Record{ID: "child", Fields: map[string]Value{"First": IDValue(ID(ID18(string(p)))), "Second": StringValue("other")}}
	table.PutRecord(row.ID, row)
	check := func(table ObjectState, field string, parent ID, want ...ID) {
		t.Helper()
		index := table.LiveChildren(field)
		if index == nil {
			t.Fatal("tracked table lacks index")
		}
		if got := slices.Sorted(index.IDs(parent)); !slices.Equal(got, want) {
			t.Fatalf("%s %s: %v, want %v", field, parent, got, want)
		}
	}
	check(table, "First", p, row.ID)
	check(table, "Second", "other", row.ID)
	row.Fields["First"] = IDValue("next")
	stale.PutRecord(row.ID, row)
	check(table, "First", p)
	check(table, "First", "next", row.ID)
	check(table, "Second", "other", row.ID)
	row.System.IsDeleted = true
	table.PutRecord(row.ID, row)
	check(stale, "First", "next")
	check(stale, "Second", "other")
	row.System.IsDeleted = false
	table.PutRecord(row.ID, row)
	check(stale, "First", "next", row.ID)
	detached := table.Clone()
	row.Fields["First"] = IDValue(p)
	stale.TouchRecords()
	check(table, "First", "next")
	check(table, "First", p, row.ID)
	check(detached, "First", "next", row.ID)
	stale.DeleteRecord(row.ID)
	check(table, "First", p)
	table.PutRecord(row.ID, row)
	check(table, "First", p, row.ID)
	table.ClearRecords()
	check(stale, "First", p)
	table.SetRecords(detached.Records)
	check(table, "First", "next", row.ID)
	check(stale, "First", "next")
	if (ObjectState{Records: map[ID]Record{}}).LiveChildren("First") != nil {
		t.Fatal("cached an unversioned table")
	}
}

func TestLiveChildrenLeavePlainClockSizeAndVersionsAlone(t *testing.T) {
	if got := unsafe.Sizeof(recordsClock{}); got != 8 {
		t.Fatalf("plain table clock grew to %d bytes", got)
	}
	table := versionedObject()
	table.PutRecord("a", Record{ID: "a"})
	before, _ := table.RecordsToken()
	table.LiveChildren("Parent")
	after, _ := table.RecordsToken()
	if after != before || table.RecordsVersion() != 1 {
		t.Fatal("building an index counted as a write")
	}
	table.PutRecord("b", Record{ID: "b"})
	next, _ := table.RecordsToken()
	if !next.FollowsOne(after) || table.RecordsVersion() != 2 {
		t.Fatal("lost an indexed table write")
	}
}

func TestLiveChildrenConcurrentSnapshots(t *testing.T) {
	table := versionedObject()
	row := Record{ID: "child", Fields: map[string]Value{"First": IDValue("one"), "Second": IDValue("two")}}
	table.PutRecord(row.ID, row)
	var readers sync.WaitGroup
	for i := range 16 {
		readers.Go(func() {
			snapshot := table.CloneRuntimeSnapshot()
			field, parent := "First", ID("one")
			if i%2 == 1 {
				field, parent = "Second", "two"
			}
			if ids := slices.Collect(snapshot.LiveChildren(field).IDs(parent)); !slices.Equal(ids, []ID{row.ID}) {
				t.Errorf("snapshot %d lost %s", i, field)
			}
			org := OrgState{Objects: map[string]ObjectState{"Detail__c": snapshot}}
			local, cloned := EnsureMutableObjectRecords(&org, "Detail__c")
			if !cloned {
				t.Error("snapshot did not detach")
				return
			}
			local.DeleteRecord(row.ID)
			if ids := slices.Collect(local.LiveChildren(field).IDs(parent)); len(ids) != 0 {
				t.Errorf("snapshot %d kept a deleted row", i)
			}
		})
	}
	readers.Wait()
	for field, value := range row.Fields {
		if ids := slices.Collect(table.LiveChildren(field).IDs(value.ID)); !slices.Equal(ids, []ID{row.ID}) {
			t.Errorf("source lost %s", field)
		}
	}
}

// Discard an indexed map while its detached copy survives.
func TestLiveChildrenReleasedWithTable(t *testing.T) {
	var keep []ObjectState
	var dropped []weak.Pointer[ChildIndex]
	for range 128 {
		table := versionedObject()
		table.PutRecord("child", Record{ID: "child", Fields: map[string]Value{"Parent": IDValue("p")}})
		dropped = append(dropped, weak.Make(table.LiveChildren("Parent")))
		table.RecordsToken() // The test verifier must not retain the table either.
		keep = append(keep, table.Clone())
	}
	defer runtime.KeepAlive(keep)
	for range 10 {
		runtime.GC()
		if !slices.ContainsFunc(dropped, func(index weak.Pointer[ChildIndex]) bool { return index.Value() != nil }) {
			return
		}
	}
	t.Fatal("membership retained after dropping the last copy of a table")
}

func TestLiveChildrenPlainAllocation(t *testing.T) {
	if size := unsafe.Sizeof(*tableOf(newRecordsClock())); size != 8 {
		t.Fatalf("plain clock allocation = %d bytes, want 8", size)
	}
}

func TestLiveChildrenReleasedWithSurvivingToken(t *testing.T) {
	table := versionedObject()
	table.PutRecord("child", Record{ID: "child", Fields: map[string]Value{"Parent": IDValue("p")}})
	dropped := weak.Make(table.LiveChildren("Parent"))
	token, _ := table.RecordsToken()
	defer runtime.KeepAlive(token)
	for range 10 {
		runtime.GC()
		if dropped.Value() == nil {
			return
		}
	}
	t.Fatal("token retained a discarded table's index")
}

// A save keeps one field's index while another field's index is found stale.
func TestLiveChildrenHeldIndexOutlivesStaleSibling(t *testing.T) {
	table := versionedObject()
	row := Record{ID: "first", Fields: map[string]Value{"First": IDValue("one"), "Second": IDValue("two")}}
	table.PutRecord(row.ID, row)
	table.LiveChildren("Second")
	held := table.LiveChildren("First")
	row.Fields["Second"] = IDValue("moved") // Another table shares the field map.
	table.LiveChildren("Second")
	table.PutRecord("later", Record{ID: "later", Fields: map[string]Value{"First": IDValue("new")}})
	if got := slices.Collect(held.IDs("new")); !slices.Equal(got, []ID{"later"}) {
		t.Fatalf("held index missed a later row: %v", got)
	}
}

func childRow(parent ID) Record {
	return Record{Fields: map[string]Value{"Parent__c": IDValue(parent)}}
}

func childCount(index *ChildIndex, parent ID) (n int) {
	for range index.IDs(parent) {
		n++
	}
	return n
}

func hasMetadata(o ObjectState) bool {
	_, ok := metadataByClock.Load(tableOf(o.recordsClock))
	return ok
}

// A tracked table can be left without a map. It has no index and stores none,
// and the index is right once the first record comes.
func TestLiveChildrenWithoutRecordMap(t *testing.T) {
	state := NewObjectState(ObjectDefinition{APIName: "Child__c"})
	state.Records = nil
	if index := state.LiveChildren("Parent__c"); index != nil {
		t.Fatal("index for a table without a map")
	}
	state.TouchRecords()
	state.metadata()
	if hasMetadata(state) {
		t.Fatal("metadata stored without a map to end it")
	}
	state.PutRecord("a00000000000001AAA", childRow("001000000000001AAA"))
	index := state.LiveChildren("Parent__c")
	if index == nil || childCount(index, "001000000000001AAA") != 1 {
		t.Fatal("first record is missing from the index")
	}
	state.PutRecord("a00000000000002AAA", childRow("001000000000001AAA"))
	if childCount(index, "001000000000001AAA") != 2 {
		t.Fatal("later record is missing from the held index")
	}
}

// Tables without a clock must never read one shared index.
func TestLiveChildrenWithoutClockShareNothing(t *testing.T) {
	first := ObjectState{Records: map[ID]Record{"a00000000000001AAA": childRow("001000000000001AAA")}}
	second := ObjectState{Records: map[ID]Record{"a00000000000002AAA": childRow("001000000000002AAA")}}
	for _, state := range []ObjectState{first, second} {
		if state.LiveChildren("Parent__c") != nil {
			t.Fatal("index for an unversioned table")
		}
		state.TouchRecords()
		if state.metadata() == state.metadata() {
			t.Fatal("unversioned tables keep shared metadata")
		}
	}
	if _, ok := metadataByClock.Load(tableOf(nil)); ok {
		t.Fatal("metadata stored under the nil clock")
	}
}

// A replaced map has its own clock and index, and the old map's cleanup does
// not take them away.
func TestLiveChildrenAfterNewRecordMap(t *testing.T) {
	state := NewObjectState(ObjectDefinition{APIName: "Child__c"})
	state.PutRecord("a00000000000001AAA", childRow("001000000000001AAA"))
	state.LiveChildren("Parent__c")
	old := tableOf(state.recordsClock)
	state.SetRecords(map[ID]Record{"a00000000000002AAA": childRow("001000000000002AAA")})
	clone := state.CloneRuntime()
	for _, table := range []ObjectState{state, clone} {
		index := table.LiveChildren("Parent__c")
		if childCount(index, "001000000000001AAA") != 0 || childCount(index, "001000000000002AAA") != 1 {
			t.Fatal("index of another map")
		}
	}
	for range 100 {
		runtime.GC()
		if _, ok := metadataByClock.Load(old); !ok {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if _, ok := metadataByClock.Load(old); ok {
		t.Fatal("the old map's index was not released")
	}
	if !hasMetadata(state) || !hasMetadata(clone) {
		t.Fatal("a map in use lost its index")
	}
	runtime.KeepAlive(state.Records)
	runtime.KeepAlive(clone.Records)
}
