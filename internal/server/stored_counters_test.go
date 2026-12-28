package server

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestStoredCountersOnFirstStart(t *testing.T) {
	org := testOrg()
	for _, name := range []string{"ProcessInstance", "ProcessInstanceStep", "ProcessInstanceWorkitem", "ProcessInstanceHistory"} {
		storage.EnsureStandardObject(&org, name)
	}
	storage.EnsureUniqueKeyPrefixes(&org)
	g := storage.NewRuntimeIDGeneratorForOrg(&org)
	for _, name := range []string{"Account", "ProcessInstance", "ProcessInstanceStep", "ProcessInstanceWorkitem"} {
		g.Sequences[name] = 70
		id, err := g.Next(name)
		if err != nil {
			t.Fatal(err)
		}
		target := name
		if name == "ProcessInstanceStep" {
			target = "ProcessInstanceHistory"
		}
		if name != "ProcessInstance" {
			id = storage.ID(storage.ID18(string(id)))
		}
		table := org.Objects[target]
		row := storage.Record{Object: target, ID: id}
		row.System.IsDeleted = true
		table.PutRecord(id, row)
		org.Objects[target] = table
	}
	// The step table can still be lazy when only its history was imported.
	delete(org.Objects, "ProcessInstanceStep")
	org.IDSequences["ProcessInstanceWorkitem"] = 90
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "stored.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(&loaded, store)
	defer s.Close()
	for name, want := range map[string]uint64{"Account": 71, "ProcessInstance": 71, "ProcessInstanceStep": 71, "ProcessInstanceWorkitem": 90} {
		if got := s.Org.IDSequences[name]; got != want {
			t.Errorf("%s counter = %d, want %d", name, got, want)
		}
	}
	disk, err := store.Load()
	if err != nil || disk.IDSequences["Account"] != 0 {
		t.Fatal("startup wrote the repaired counter to disk")
	}
}

func TestRestartAdvancesPastHighestImportedID(t *testing.T) {
	h := newRestartTest(t)
	g := storage.NewRuntimeIDGeneratorForOrg(h.current.Org)
	g.Sequences["Account"] = 1234
	id, err := g.Next("Account")
	if err != nil {
		t.Fatal(err)
	}
	h.addByPeer(storage.ID(storage.ID18(string(id))), "Peer")
	rec := h.insert(strings.NewReader(`{"Name":"Next"}`))
	if rec.Code != http.StatusCreated || h.starts != 2 || h.current.Org.IDSequences["Account"] != 1236 {
		t.Fatalf("insert HTTP %d, starts %d, counter %d", rec.Code, h.starts, h.current.Org.IDSequences["Account"])
	}
	h.wantSaved("Peer", "Next")
}

func TestStoredCounterPass(t *testing.T) {
	org := testOrg()
	table := org.Objects["Account"]
	g := storage.NewRuntimeIDGeneratorForOrg(&org)
	for i := range 10_000 {
		id, err := g.Next("Account")
		if err != nil {
			t.Fatal(err)
		}
		if i%2 == 1 {
			id = storage.ID(storage.ID18(string(id)))
		}
		table.PutRecord(id, storage.Record{ID: id, Object: "Account"})
	}
	org.Objects["Account"] = table
	for name, id := range map[string]storage.ID{"AsyncApexJob": "707000000000050", "CronTrigger": "08e000000000071", "Other__c": "0011abc00000001"} {
		state := storage.NewObjectState(storage.ObjectDefinition{APIName: name, KeyPrefix: string(id[:3])})
		state.PutRecord(id, storage.Record{Object: name, ID: id})
		org.Objects[name] = state
	}
	if visited := org.AdvanceStoredIDSequences(); visited != 10_003 {
		t.Fatalf("visited %d keys for 10003 rows", visited)
	}
	if org.IDSequences["Account"] != 10_000 || org.IDSequences["Other__c"] != 10_000 || org.IDSequences["AsyncApexJob"] != 71 {
		t.Fatalf("unexpected counters %v", org.IDSequences)
	}
}

func storedAccounts(b *testing.B) storage.OrgState {
	b.Helper()
	org := testOrg()
	table := org.Objects["Account"]
	g := storage.NewRuntimeIDGeneratorForOrg(&org)
	for range 10_000 {
		id, err := g.Next("Account")
		if err != nil {
			b.Fatal(err)
		}
		table.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Stored")}})
	}
	org.Objects["Account"] = table
	org.IDSequences = g.Sequences
	return org
}

func BenchmarkStoredAccountInsert(b *testing.B) {
	org := storedAccounts(b)
	engine := dml.NewEngine(&org)
	rows := []storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("New")}}}
	b.ReportAllocs()
	for b.Loop() {
		if result := engine.Insert(rows); !result[0].Success {
			b.Fatal(result[0].StatusCode)
		}
	}
}

func BenchmarkStoredServerStart(b *testing.B) {
	path := filepath.Join(b.TempDir(), "start.sqlite")
	seed, err := storage.OpenSQLite(path)
	if err != nil {
		b.Fatal(err)
	}
	if err := seed.Save(storedAccounts(b)); err != nil {
		b.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		store, err := storage.OpenSQLite(path)
		if err != nil {
			b.Fatal(err)
		}
		org, _, _, err := store.LoadWithProjectBinding()
		if err != nil {
			b.Fatal(err)
		}
		s := NewWithStore(&org, store)
		if len(s.Org.Objects["Account"].Records) != 10_000 || s.Org.IDSequences["Account"] != 10_000 {
			b.Fatal("changed records or counter")
		}
		if err := s.Close(); err != nil {
			b.Fatal(err)
		}
		if err := store.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

func TestRestartPreservesAdoptedApprovalHistory(t *testing.T) {
	for _, tc := range []struct {
		owner string
		id    storage.ID
	}{
		{"ProcessInstanceStep", "04h100000000001"},
		{"ProcessInstanceWorkitem", "04i100000000001"},
	} {
		t.Run(tc.owner, func(t *testing.T) {
			h := newRestartTest(t)
			org, err := h.peer.Load()
			if err != nil {
				t.Fatal(err)
			}
			history := storage.FixtureObject{Name: "ProcessInstanceHistory", Records: []storage.FixtureRecord{{
				ID: tc.id, Fields: map[string]storage.Value{"Comments": storage.StringValue("keep")},
			}}}
			fixture := storage.NewFixture()
			fixture.Objects = []storage.FixtureObject{approvalDefinitionFixture(), history}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			if _, ok := org.Objects[tc.owner]; ok || org.Objects[history.Name].Definition.KeyPrefix != string(tc.id[:3]) {
				t.Fatal("expected history to adopt the absent object's prefix")
			}
			if err := h.peer.Save(org); err != nil {
				t.Fatal(err)
			}
			runAfterImport(t, h, submitAfterImport)
			saved, err := h.peer.Load()
			if err != nil {
				t.Fatal(err)
			}
			rows := saved.Objects[history.Name].Records
			if len(rows) != 3 || rows[tc.id].Fields["Comments"].String != "keep" || saved.IDSequences[tc.owner] != 2 {
				t.Fatalf("history has %d rows, %s counter %d", len(rows), tc.owner, saved.IDSequences[tc.owner])
			}
		})
	}
}

func TestRestartFixtureUsesStoredSpelling(t *testing.T) {
	short := storage.ID("00110000000000A")
	long := storage.ID(storage.ID18(string(short)))
	for _, pair := range [][2]storage.ID{{long, short}, {short, long}} {
		h := newRestartTest(t)
		h.addByPeer(pair[0], "Peer")
		postImportedRows(t, h, "merge", storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{{
			ID: pair[1], Fields: map[string]storage.Value{"Name": storage.StringValue("Merged")},
		}}})
		saved, err := h.peer.Load()
		if err != nil {
			t.Fatal(err)
		}
		rows := saved.Objects["Account"].Records
		if h.starts != 2 || len(rows) != 1 || rows[pair[0]].ID != pair[0] || rows[pair[0]].Fields["Name"].String != "Merged" {
			t.Fatalf("merge into %d-character key: %d rows after %d starts", len(pair[0]), len(rows), h.starts)
		}
	}
}

func TestStoredFixtureLoadCounters(t *testing.T) {
	for _, mode := range []string{"merge", "replace"} {
		t.Run(mode, func(t *testing.T) {
			h := newRestartTest(t)
			postImportedRows(t, h, mode, storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{
				{ID: "00110000000000B"}, {ID: storage.ID(storage.ID18("00110000000000B")), Fields: map[string]storage.Value{"Name": storage.StringValue("Last")}},
			}})
			saved, err := h.peer.Load()
			if err != nil {
				t.Fatal(err)
			}
			for _, org := range []*storage.OrgState{h.current.Org, &saved} {
				rows := org.Objects["Account"].Records
				if org.IDSequences["Account"] != 11 || len(rows) != 1 || rows["00110000000000B"].Fields["Name"].String != "Last" {
					t.Fatalf("after load: counter %d, rows %d", org.IDSequences["Account"], len(rows))
				}
			}
		})
	}
}

func TestStoredCounterHeadroom(t *testing.T) {
	const offset = 131621703842267136 // 36^11
	const limit = 36*offset - 1 - 1_000_000
	for _, extra := range []uint64{0, 1} {
		org := testOrg()
		for name, id := range map[string]storage.ID{
			"Account":     storage.ID("001" + strings.ToUpper(strconv.FormatUint(limit+extra, 36))),
			"CronTrigger": storage.ID("08e" + strconv.FormatUint(999_998_999_999+extra, 10)),
		} {
			table := storage.NewObjectState(storage.ObjectDefinition{APIName: name, KeyPrefix: string(id[:3])})
			table.PutRecord(id, storage.Record{ID: id, Object: name})
			org.Objects[name] = table
		}
		org.AdvanceStoredIDSequences()
		wantAccount, wantJob := uint64(limit-offset), uint64(999_998_999_999)
		if extra != 0 {
			wantAccount, wantJob = 0, 0
		}
		if org.IDSequences["Account"] != wantAccount || org.IDSequences["AsyncApexJob"] != wantJob {
			t.Fatalf("boundary +%d: counters %v", extra, org.IDSequences)
		}
	}
}
