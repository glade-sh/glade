package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectedPathKeepsIDsBeforeMissingParent(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	accounts := org.Objects["Account"]
	const path = "Parent.Parent.Parent.Name"
	top := storage.Record{Object: "Account", ID: "001000000000001"}
	mid := storage.Record{Object: "Account", ID: "001000000000002", Fields: map[string]storage.Value{"ParentId": storage.IDValue(top.ID)}}
	leaf := storage.Record{Object: "Account", ID: "001000000000003", Fields: map[string]storage.Value{"ParentId": storage.IDValue(mid.ID)}}
	accounts.Records = map[storage.ID]storage.Record{top.ID: top, mid.ID: mid, leaf.ID: leaf}
	org.Objects["Account"] = accounts
	result, err := ParseAndExecute(org, "SELECT "+path+" FROM Account ORDER BY Id DESC")
	if err != nil || len(result.Records) != 3 {
		t.Fatalf("query returned %d records, %v", len(result.Records), err)
	}
	for name, row := range map[string]storage.Record{
		"query":  result.Records[0],
		"search": ProjectParentFields(org, leaf, []string{path}, ""),
	} {
		if row.Fields["Parent.Id"].ID != mid.ID || row.Fields["Parent.Parent.Id"].ID != top.ID {
			t.Errorf("%s lost a parent before the null lookup", name)
		}
		if v, ok := row.Fields["Parent.Parent.Parent"]; !ok || v.Kind != storage.ValueNull {
			t.Errorf("%s lost the null relationship", name)
		}
	}
}
