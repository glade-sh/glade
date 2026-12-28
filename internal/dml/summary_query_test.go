package dml_test

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSummaryBatchDifferential(t *testing.T) {
	dml.RunSummaryBatchDifferential(t, func(t *testing.T, org storage.OrgState) []storage.Record {
		t.Helper()
		var rows []storage.Record
		for _, source := range []string{
			"SELECT Id, Total__c, count__c, min__c, max__c, sum__c, Echo__c FROM Account ORDER BY Id",
			"SELECT Id, All__c FROM Plain__c ORDER BY Id",
		} {
			query, err := soql.Parse(source)
			if err != nil {
				t.Fatal(err)
			}
			result, err := soql.Execute(org, query)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Records) != len(org.Objects[query.Object].Records) {
				t.Fatalf("missing %s parents", query.Object)
			}
			rows = append(rows, result.Records...)
		}
		return rows
	})
}
