package dml_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func mixedDuplicateBatch(n int) (storage.OrgState, []storage.Record) {
	org, rows := duplicateIndexFixture(n)
	leads := org.Objects["Lead"]
	rule := &leads.Definition.DuplicateRules[0]
	rule.ActionOnInsert = "Block"
	rule.AlertText = "Similar lead already exists"
	rule.MatchRules[0].Items = []storage.MatchingRuleItem{
		{Field: "LastName", Method: "LastName", BlankBehavior: "MatchBlanks"},
		{Field: "City", Method: "Exact", BlankBehavior: "MatchBlanks"},
	}
	for i := 0; i < n; i++ {
		id := storage.ID(fmt.Sprintf("00Q%012d", i+1))
		lead := leads.Records[id]
		lead.Fields["City"] = storage.StringValue(fmt.Sprintf("City %d", i))
	}
	for i := range rows {
		city := n + i
		if i%2 == 0 {
			city = i * 13 % n
		}
		rows[i].Fields["City"] = storage.StringValue(fmt.Sprintf("  cITY %d  ", city))
	}
	org.Objects["Lead"] = leads
	return org, rows
}

func TestMixedDuplicateInsertMatchesScan(t *testing.T) {
	base, rows := mixedDuplicateBatch(520)
	leads := base.Objects["Lead"]
	lastNames := []string{"Harlow", "  harlow III ", "Frost", "Martinpz", "  ", "Al-Rashid"}
	inputNames := []string{"  HARLOW III  ", "harlow", "Frosr", "Martinez", "Smith", "Alrashid"}
	for i, name := range lastNames {
		id := storage.ID(fmt.Sprintf("00Q%012d", i+1))
		lead := leads.Records[id]
		lead.Fields["LastName"] = storage.StringValue(name)
		rows[i].Fields["LastName"] = storage.StringValue(inputNames[i])
		rows[i].Fields["City"] = storage.StringValue(fmt.Sprintf(" cITY %d ", i))
	}
	// An older stored row with a noncanonical field name and a blank City
	// must still reach the scorer.
	aliased := leads.Records["00Q000000000007"]
	delete(aliased.Fields, "LastName")
	delete(aliased.Fields, "City")
	aliased.Fields["lastname"] = storage.StringValue("Harlow")
	rows[6].Fields["LastName"] = storage.StringValue("Harlow III")
	rows[6].Fields["City"] = storage.NullValue()
	rows[7].Fields["LastName"] = storage.StringValue("Harlow")
	rows[7].Fields["City"] = storage.StringValue("  ")
	base.Objects["Lead"] = leads

	run := func(reference bool) []dml.Result {
		org := storage.SnapshotRuntimeOrg(&base)
		engine := dml.NewEngine(&org)
		engine.Options.EnforceDuplicateRules = true
		engine.Now = func() time.Time { return time.Date(2023, 10, 8, 0, 0, 0, 0, time.UTC) }
		if reference {
			engine.DuplicateMatcher = func(rule storage.DuplicateRule, row storage.Record, exclude func(storage.ID) bool) (dml.DuplicateResult, bool) {
				return dml.FindDuplicateMatches(&org, rule, row, exclude)
			}
		}
		batch := make([]storage.Record, len(rows))
		for i := range rows {
			batch[i] = rows[i].Clone()
		}
		return engine.Insert(batch)
	}

	want := run(true)
	for i, blocked := range []bool{true, true, false, true, false, true, true, true} {
		if got := want[i]; got.Success == blocked || blocked && (got.StatusCode != "DUPLICATES_DETECTED" || !strings.Contains(got.Error, "Similar lead already exists")) {
			t.Fatalf("reference row %d: %+v, want blocked=%t", i, got, blocked)
		}
	}
	got := run(false)
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Fatalf("row %d: indexed result %+v, scan result %+v", i, got[i], want[i])
		}
	}

	t.Run("allocation_budget", func(t *testing.T) {
		org, inputs := mixedDuplicateBatch(520)
		leads := org.Objects["Lead"]
		for _, lead := range leads.Records {
			lead.Fields["LastName"] = storage.StringValue("DE LA CRUZ")
		}
		inputs[0].Fields["LastName"] = storage.StringValue("Newton")
		inputs[1].Fields["LastName"] = storage.StringValue("Harlow")
		rule := leads.Definition.DuplicateRules[0]

		// Each run starts a fresh operation. Its first lookup scans directly,
		// and its second can reuse the key for all 520 stored last names.
		allocs := testing.AllocsPerRun(5, func() {
			var scan dml.DuplicateMatchScan
			for _, row := range inputs[:2] {
				result, supported := scan.Find(&org, rule, row, nil, nil, nil)
				if !supported || result.HasRecords() {
					t.Fatalf("expected a supported lookup with no matches: %+v", result)
				}
			}
		})
		if allocs > 256 {
			t.Fatalf("mixed duplicate scan allocated %.0f times, want at most 256", allocs)
		}
		t.Logf("mixed duplicate scan allocated %.0f times", allocs)
	})
}

func BenchmarkDuplicateInsertMixed200(b *testing.B) {
	base, rows := mixedDuplicateBatch(5000)
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		org := storage.SnapshotRuntimeOrg(&base)
		engine := dml.NewEngine(&org)
		engine.Options.EnforceDuplicateRules = true
		batch := make([]storage.Record, len(rows))
		for i := range rows {
			batch[i] = rows[i].Clone()
		}
		b.StartTimer()
		for _, result := range engine.Insert(batch) {
			if !result.Success && result.StatusCode != "DUPLICATES_DETECTED" {
				b.Fatalf("insert: %+v", result)
			}
		}
	}
}
