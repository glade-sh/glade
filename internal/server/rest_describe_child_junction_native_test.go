package server_test

import (
	"encoding/json"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// The established Contact.AccountId child row in both P0 Account REST
// captures includes both junction arrays, each with zero entries.
func TestRESTGenericChildJunctionArraysNativeConformance(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Contact")
			var actual struct {
				ChildRelationships []map[string]json.RawMessage
			}
			readRESTDescribe(t, &org, api, "Account", &actual)
			for _, row := range actual.ChildRelationships {
				if string(row["childSObject"]) != `"Contact"` || string(row["field"]) != `"AccountId"` {
					continue
				}
				for _, key := range []string{"junctionIdListNames", "junctionReferenceTo"} {
					if got := string(row[key]); got != "[]" {
						t.Errorf("%s = %q, want []", key, got)
					}
				}
				return
			}
			t.Fatal("Account describe omitted Contact.AccountId")
		})
	}
}
