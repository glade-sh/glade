package dml

import (
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSummaryCandidatesPreserveChildRelations(t *testing.T) {
	org := storage.NewOrgState()
	org.RuntimeSchemaStamp = "summary-generation"
	for i := 0; i < 16; i++ {
		parent, child := fmt.Sprintf("Parent%d__c", i), fmt.Sprintf("Child%d__c", i)
		org.Objects[child] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: child, Fields: map[string]storage.Field{"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference}}}}
		fields := map[string]storage.Field{"Count__c": {APIName: "Count__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: child + ".Parent__c"}}
		for j := 0; j < 512; j++ {
			key := fmt.Sprintf("Value%d__c", j)
			fields[key] = storage.Field{APIName: key, Type: storage.FieldString}
		}
		org.Objects[parent] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: parent, Fields: fields}}
	}
	engine := NewEngine(&org)
	start := time.Now()
	for i := 0; i < 16; i++ {
		got := engine.summaryRelationsForChild(fmt.Sprintf("Child%d__c", i))
		if len(got) != 1 || got[0].parentObject != fmt.Sprintf("Parent%d__c", i) || got[0].parentField != "Count__c" || got[0].fkFieldName != "Parent__c" {
			t.Fatalf("child %d: %#v", i, got)
		}
	}
	if got := engine.summaryRelationsForChild("Missing__c"); len(got) != 0 {
		t.Fatalf("negative lookup: %#v", got)
	}
	t.Logf("16 children and one negative lookup: %.6fs", time.Since(start).Seconds())
}

func TestSummaryCandidatesKeepMutableOrgLookupsLive(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["First__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "First__c", Fields: map[string]storage.Field{"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference}}}}
	org.Objects["Second__c"] = org.Objects["First__c"]
	org.Objects["Parent__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Parent__c", Fields: map[string]storage.Field{}}}
	engine := NewEngine(&org)
	if got := engine.summaryRelationsForChild("First__c"); len(got) != 0 {
		t.Fatal(got)
	}
	org.Objects["Parent__c"].Definition.Fields["Count__c"] = storage.Field{APIName: "Count__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Second__c.Parent__c"}
	if got := engine.summaryRelationsForChild("Second__c"); len(got) != 1 {
		t.Fatal(got)
	}
}

// A filtered COUNT has no summarized field. It still belongs to the
// upsert group that changed its filter input.
func TestSummaryGroupIncludesFilteredCount(t *testing.T) {
	org := summaryCostOrg()
	org.Objects["Plain__c"].Definition.Fields["Line__c"] = storage.Field{APIName: "Line__c", Type: storage.FieldReference, ReferenceTo: []string{"Line__c"}}
	org.Objects["Line__c"].Definition.Fields["Parts__c"] = storage.Field{APIName: "Parts__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Plain__c.Line__c"}
	field := org.Objects["Account"].Definition.Fields["Lines__c"]
	field.SummaryFilterItems = []storage.SummaryFilterItem{{Field: "Line__c.Parts__c", Operation: "greaterThan", Value: "0"}}
	org.Objects["Account"].Definition.Fields["Lines__c"] = field
	var children []storage.Record
	for i := 1; i <= 2; i++ {
		parent := storage.ID(fmt.Sprintf("001%012d", i))
		line := storage.ID(fmt.Sprintf("a00%012d", i))
		org.Objects["Account"].Records[parent] = storage.Record{Object: "Account", ID: parent, Fields: map[string]storage.Value{"Lines__c": storage.IntegerValue(0)}}
		org.Objects["Line__c"].Records[line] = storage.Record{Object: "Line__c", ID: line, Fields: map[string]storage.Value{"Account__c": storage.IDValue(parent)}}
		children = append(children, storage.Record{Object: "Plain__c", Fields: map[string]storage.Value{"Line__c": storage.IDValue(line)}})
	}
	engine := NewEngine(&org)
	engine.BeginSummaryHold("upsert", children)
	defer engine.DropSummaryHold()
	for _, result := range engine.Upsert(children) {
		if !result.Success {
			t.Fatal(result.Error)
		}
	}
	for i, child := range children {
		engine.SetSummaryTakeScope([]storage.Record{child})
		got := engine.TakeSummaryUpdates()
		engine.ClearSummaryTakeScope()
		if len(got) != 2 || got[0].After.ID != child.Fields["Line__c"].ID || got[1].After.ID != got[0].After.Fields["Account__c"].ID || got[1].After.Fields["Lines__c"].Integer != 1 {
			t.Fatalf("group %d should include its line and account, got %d updates", i, len(got))
		}
	}
}
