package dml

import (
	"fmt"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func sharingEngine() *Engine {
	org := testOrg()
	engine := NewEngine(&org)
	engine.sharedCharges = make(map[flowChargeKey]FlowCharges)
	engine.flowStatements = make(map[flowQueryKey]int)
	return &engine
}

func sharedRow(target int, value string) storage.Record {
	return storage.Record{Object: "Account", ID: storage.ID(fmt.Sprintf("001%012d", target)), Fields: map[string]storage.Value{"Num__c": storage.DecimalValue(value)}}
}

// The save of an element depends only on the earlier edits of the same target: the
// place of an equal one, or the one behind all others.
func TestSharedElementSavePlaces(t *testing.T) {
	type edit struct {
		element flowQueryKey
		row     storage.Record
		at      int
	}
	random := rand.New(rand.NewPCG(5, 6))
	engine := sharingEngine()
	var edits []edit
	for step := range 3000 {
		engine.flowElement = flowQueryKey{"Flow", "update", fmt.Sprint("Element", random.IntN(2))}
		engine.flowStatements[engine.flowElement] = 1
		var rows []storage.Record
		for range 1 + random.IntN(3) {
			row := sharedRow(random.IntN(20), []string{"1", "1.0", "2", "3", "2.00", "4"}[random.IntN(6)])
			if random.IntN(2) == 0 {
				row.ID += "AAA"
			}
			rows = append(rows, row)
		}
		save, last, added := 0, 0, []edit(nil)
		for _, known := range edits {
			if known.element == engine.flowElement {
				last = max(last, known.at)
			}
		}
		for _, row := range rows {
			at, seen := 0, false
			for _, known := range edits {
				if known.element == engine.flowElement && storage.IDsEqual(known.row.ID, row.ID) {
					if seen = storage.SameNumber(known.row.Fields["Num__c"], row.Fields["Num__c"]); seen {
						at = known.at
						break
					}
					at = max(at, known.at+1)
				}
			}
			if !seen {
				added = append(added, edit{engine.flowElement, row, at})
			}
			save = max(save, at)
		}
		edits = append(edits, added...)
		if got := engine.shareElementSave("update", rows); got != save {
			t.Fatalf("step %d: save %d, want %d", step, got, save)
		}
		if _, open := engine.flowStatements[engine.flowElement]; open == (save > last) {
			t.Fatalf("step %d: statement open %t, save %d after %d", step, open, save, last)
		}
	}
}

// A delete of many records whose flow updates one record each takes time in
// proportion to them, and so does one whose flow updates one record in many ways.
func TestSharedElementSaveTimeGrowsWithTheRows(t *testing.T) {
	for name, row := range map[string]func(int) storage.Record{
		"many targets": func(i int) storage.Record { return sharedRow(i, "1") },
		"one target":   func(i int) storage.Record { return sharedRow(1, fmt.Sprint(i)) },
	} {
		measure := func(rows int) time.Duration {
			best := time.Hour
			for range 3 {
				engine := sharingEngine()
				engine.flowElement = flowQueryKey{"Flow", "update", "Element"}
				start := time.Now()
				for i := range rows {
					engine.shareElementSave("update", []storage.Record{row(i)})
				}
				best = min(best, time.Since(start))
			}
			return best
		}
		few, many := measure(500), measure(8000)
		t.Logf("%s: 500 rows %v, 8000 rows %v", name, few, many)
		if many > few*80 { // 16 times the rows. The square is 256.
			t.Errorf("%s: 500 rows take %v, 8000 rows %v", name, few, many)
		}
	}
}
