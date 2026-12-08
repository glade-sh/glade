package vm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPreparedChildTargetsMatchFullWalk(t *testing.T) {
	// Warm the cache through a read route whose definitions differ from
	// the installed objects. Their relationship targets are absent from
	// the raw plan. Include a Unicode spelling that folds to an ASCII key.
	makeMachine := func() *VM {
		machine := describePruningClone(describePruningTemplate())
		storage.MaterializeStandardObjectSpread(machine.Org)
		machine.ensureMetadataCacheGeneration()
		for i := 0; i < 40; i++ {
			child := fmt.Sprintf("Branch%03d__c", i)
			parent := "pkg__Warm__c"
			if i == 0 {
				parent = "Key__c"
			}
			def := candidatePlanChild(child, parent, "Branches__r", 0).Definition
			machine.describePreparedDefinition(child, def)
		}
		return machine
	}
	indexed, full := makeMachine(), makeMachine()
	full.childDescribePlan = &childDescribePlan{fallback: true}
	// Publish one further definition after the index exists.
	indexed.describeChildCandidateNames("Warm__c", false, false)
	for _, machine := range []*VM{indexed, full} {
		child := "Branch100__c"
		machine.describePreparedDefinition(child, candidatePlanChild(child, "Late__c", "LateBranches__r", 0).Definition)
	}
	for _, parent := range []string{"Warm__c", "Key__c", "Late__c"} {
		want := full.describeChildRelationships(parent)
		got := indexed.describeChildRelationships(parent)
		if len(want) == 0 {
			t.Fatalf("full walk returned no children for %s", parent)
		}
		encode := func(values []Value) []byte {
			b, err := json.Marshal(values)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		if !bytes.Equal(encode(want), encode(got)) {
			t.Fatalf("ordered child relationships differ for %s", parent)
		}
	}
	if indexed.preparedChildTargets == nil {
		t.Fatal("prepared child targets were not indexed")
	}
}
