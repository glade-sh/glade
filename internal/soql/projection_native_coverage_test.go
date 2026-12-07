package soql

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecuteNativeProjectionIdentity(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "soql_duplicate_projection", "org.tsv")
	file, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 4
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	var seen int
	for _, row := range rows {
		if row[0] != org.APIVersion || row[1] != "anonymous" {
			continue
		}
		seen++
		query, want := row[2], row[3]
		t.Run(query, func(t *testing.T) {
			_, err := ParseAndExecute(org, query)
			if want == "accepted" {
				if err != nil {
					t.Fatalf("native accepted the query: %v", err)
				}
				return
			}
			var queryErr *QueryError
			if !errors.As(err, &queryErr) || queryErr.Message != want {
				t.Fatalf("got %v, want QueryException message %q", err, want)
			}
		})
	}
	if seen != 8 {
		t.Fatalf("exercised %d native projection rows, want 8", seen)
	}
}

func TestExecuteNativeCountMissingProjection(t *testing.T) {
	// namespaced_standard_field_soql/neighbor-probes-r3-g5/42/org.tsv
	// captures the dynamic QueryException and the inline field position.
	const field = "g5reed__Missing__c"
	const query = "SELECT COUNT(" + field + ") FROM Account"
	const want = "Invalid field: 'g5reed__Missing__c'"

	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	org.Metadata.PackageFieldsNarrow = true
	storage.EnsureStandardObject(&org, "Account")
	_, err := ParseAndExecute(org, query)
	var queryErr *QueryError
	if !errors.As(err, &queryErr) || queryErr.Message != want {
		t.Fatalf("got %v, want QueryException message %q", err, want)
	}

	line, column, ok := QueryFieldPosition(query, strings.ToUpper(field))
	if !ok || line != 1 || column != 14 {
		t.Fatalf("field position = %d:%d, found=%v, want 1:14", line, column, ok)
	}
}

func TestProjectNativeParentLookup(t *testing.T) {
	// sosl_fidelity/r3g5-31/org.tsv captures Account.Name in indexed SOSL
	// results. soql_relationships.json R002 and R033 capture the lookup ID
	// with a parent and the null relationship without one.
	const accountID storage.ID = "001000000000001"
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	account := org.Objects["Account"]
	account.Records = map[storage.ID]storage.Record{
		accountID: {
			ID:     accountID,
			Object: "Account",
			Fields: map[string]storage.Value{"Name": storage.StringValue("Ivory Alder")},
		},
	}
	org.Objects["Account"] = account

	t.Run("linked", func(t *testing.T) {
		contact := storage.Record{
			Object: "Contact",
			Fields: map[string]storage.Value{"AccountId": storage.IDValue(accountID)},
		}
		row := ProjectParentFields(org, contact, []string{"Account.Name"}, "")
		if got := row.Fields["Account.Name"]; got.Kind != storage.ValueString || got.String != "Ivory Alder" {
			t.Fatalf("Account.Name = %#v, want Ivory Alder", got)
		}
		if got := row.Fields["AccountId"]; got.Kind != storage.ValueID || got.ID != accountID {
			t.Fatalf("AccountId = %#v, want %s", got, accountID)
		}
	})
	t.Run("empty", func(t *testing.T) {
		contact := storage.Record{Object: "Contact"}
		row := ProjectParentFields(org, contact, []string{"Account.Name"}, "")
		if got := row.Fields["Account"]; got.Kind != storage.ValueNull {
			t.Fatalf("Account = %#v, want null", got)
		}
	})
}
