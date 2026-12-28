package vm

import (
	"bytes"
	"encoding/base64"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func localJobMachine(t *testing.T) *VM {
	t.Helper()
	org := storage.NewOrgState()
	org.SetLocalJobClock(time.Now)
	m := New(nil)
	m.SetOrg(&org)
	if err := m.RegisterClass(Class{Name: "Parcel", Interfaces: []string{"Queueable"}, Fields: map[string]Field{
		"temporary": {Name: "temporary", Type: "Object", Modifiers: []string{"transient"}},
	}}); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLocalJobValueGraph(t *testing.T) {
	m := localJobMachine(t)
	obj := Object("Parcel")
	obj.Fields["temporary"] = String("discard-this-marker")
	obj.Fields["self"] = obj
	price, err := decimalFromText("12345678901234.5600")
	if err != nil {
		t.Fatal(err)
	}
	price.ExplicitScale = true
	stamp := platformScalar("Datetime", "2031-01-02T03:04:05.678Z")
	stamp.datetimeWeekTerm = 18
	binary := NewBlobValue("\xff\x00\x80a")
	list := List(Null, Bool(true), Int(-42), longIntValue(math.MaxInt64), price, stamp, binary, String("a\xfeb"))
	list.Static = "List<Object>"
	list.Runtime = "List<Object>"
	obj.Fields["list"] = list
	obj.Fields["alias"] = list
	obj.Fields["set"] = Set(String("b"), String("a"))
	table := Map()
	for _, k := range []string{"z", "\xff", "a"} {
		key := mapKey(String(k))
		table.Coll.GetMap()[key] = list
		table.Coll.GetMapKeys()[key] = String(k)
		table.AddMapOrder(key)
	}
	obj.Fields["map"] = table
	key := Object("Key")
	byIdentity := Map()
	identity := graphIdentityMapKey(key)
	byIdentity.Coll.GetMap()[identity] = list
	byIdentity.Coll.GetMapKeys()[identity] = key
	byIdentity.AddMapOrder(identity)
	obj.Fields["indexed"], obj.Fields["key"] = byIdentity, key
	job := AsyncJob{Kind: "Queueable", ID: m.nextAsyncJobID(), Object: obj, NotBefore: time.Now().UTC()}
	if err := m.enqueueTimedJob(job); err != nil {
		t.Fatal(err)
	}
	stored := m.Org.LocalJob(storage.ID(job.ID))
	data, err := base64.StdEncoding.DecodeString(stored.Payload)
	if err != nil || bytes.Contains(data, []byte("discard-this-marker")) {
		t.Fatal("transient content in payload")
	}
	if byIdentity.Coll.GetMapOrder()[0] != identity {
		t.Error("encoding changed the original map order")
	}
	p, err := decodeLocalJob(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.object()
	if err != nil {
		t.Fatal(err)
	}
	restoredKey := graphIdentityMapKey(got.Fields["key"])
	indexed := got.Fields["indexed"].Coll
	if indexed.GetMap()[restoredKey].Ref != got.Fields["list"].Ref || len(indexed.GetMapOrder()) != 1 || indexed.GetMapOrder()[0] != restoredKey {
		t.Error("identity key lost")
	}
	if got.Ref == obj.Ref || got.Fields["self"].Ref != got.Ref || got.Fields["alias"].Ref != got.Fields["list"].Ref {
		t.Error("aliases or cycle lost")
	}
	if v := got.Fields["temporary"]; v.Kind != "" && v.Kind != ValueNull {
		t.Error("transient field persisted")
	}
	if got.Fields["list"].Static != list.Static || got.Fields["list"].Runtime != list.Runtime {
		t.Error("collection types lost")
	}
	if items := got.Fields["list"].Coll.GetList(); len(items) != len(list.Coll.GetList()) {
		t.Error("list length changed")
	} else {
		for i, before := range list.Coll.GetList() {
			after := items[i]
			before.Ref, after.Ref = 0, 0
			if !reflect.DeepEqual(before, after) {
				t.Errorf("list item %d (%s %s) changed", i, before.Kind, before.Type)
			}
		}
	}
	if !reflect.DeepEqual(got.Fields["set"].Coll.GetSet(), obj.Fields["set"].Coll.GetSet()) {
		t.Error("set order changed")
	}
	recovered := got.Fields["map"]
	if !reflect.DeepEqual(recovered.Coll.GetMapOrder(), table.Coll.GetMapOrder()) || !reflect.DeepEqual(recovered.Coll.GetMapKeys(), table.Coll.GetMapKeys()) {
		t.Error("map keys or order changed")
	}
	for key := range table.Coll.GetMap() {
		if recovered.Coll.GetMap()[key].Ref != got.Fields["list"].Ref {
			t.Error("map alias lost")
		}
	}
}

func TestLocalJobRejectsUnsafeState(t *testing.T) {
	for _, v := range []Value{String("local-session"), String("request-marker"), String("page-marker"), String("protected-marker"), Object("ConnectApi.NamedCredentialInput"), Object("NamedCredential"), Object("AuthSession"), Object("ConnectApi.ExternalCredential"), Object("ProtectedCredential"), {Kind: "unknown"}} {
		m := localJobMachine(t)
		m.Org.Metadata.Labels = []storage.LabelMetadata{{Protected: true, Value: "protected-marker"}}
		m.currentPage = newPageReference("")
		m.SetCurrentPageRequestHeaders(map[string]string{"Cookie": "sid=page-marker"})
		m.restRequest = NewRestRequestValue()
		m.restRequest.Fields["headers"] = NewStringMapValue(map[string]string{"authorization": "Bearer request-marker"})
		obj := Object("Parcel")
		obj.Fields["nested"] = List(v)
		_, err := m.enqueueJob([]Value{obj, Int(1)}, &Result{})
		if err == nil || !strings.Contains(err.Error(), "delayed job") || m.Org.LocalJobCount() != 0 || len(m.Org.Objects["AsyncApexJob"].Records) != 0 {
			t.Errorf("%s %s: expected a rejected enqueue without a row", v.Kind, v.Type)
		}
	}
}

func TestLocalJobStoresOnlyCurrentMembers(t *testing.T) {
	for _, kind := range []string{"set", "map"} {
		t.Run(kind, func(t *testing.T) {
			m := localJobMachine(t)
			key := Object("Account")
			key.Fields["Description"] = String("erased-field-marker")
			obj := Object("Parcel")
			switch kind {
			case "set":
				hash, err := m.captureSetInsertionHash(key)
				if err != nil || !hash.tracked {
					t.Fatalf("capture: %v", err)
				}
				obj.Fields["items"] = appendSetEntry(Set(), key, hash)
			case "map":
				items := Map()
				raw := mapKey(key)
				items.Coll.GetMap()[raw] = String("current")
				items.Coll.GetMapKeys()[raw] = key
				items.AddMapOrder(raw)
				obj.Fields["items"] = items
			}
			delete(key.Fields, "Description")
			payload, err := m.encodeLocalJob(localJobPayload{}, obj, &storage.LocalJob{})
			if err != nil {
				t.Fatal(err)
			}
			data, err := base64.StdEncoding.DecodeString(payload)
			if err != nil || bytes.Contains(data, []byte("erased-field-marker")) {
				t.Fatal("previous field retained in payload")
			}
		})
	}
}

func TestLocalJobRejectsUnavailableCallback(t *testing.T) {
	m := localJobMachine(t)
	storage.EnsureDeterministicPlatformData(m.Org)
	job := AsyncJob{Kind: "Queueable", ID: m.nextAsyncJobID(), Object: Object("Parcel"), NotBefore: time.Now().UTC()}
	if err := m.enqueueTimedJob(job); err != nil {
		t.Fatal(err)
	}
	saved := m.Org.LocalJob(storage.ID(job.ID))
	if _, err := m.PrepareLocalJob(saved); err == nil || !strings.Contains(err.Error(), "execute method") {
		t.Fatalf("missing callback: %v", err)
	}
	delete(m.Org.Objects, "User")
	if _, err := m.PrepareLocalJob(saved); err == nil || !strings.Contains(err.Error(), "submitting user") {
		t.Fatalf("missing submitter: %v", err)
	}
}
