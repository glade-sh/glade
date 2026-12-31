package dml

import (
	"encoding/csv"
	"os"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestR6FlowCapturedAssignmentActiveState(t *testing.T) {
	f, err := os.Open("testdata/r6flow_assignment_active/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			// A rejected probe has no runtime flags. Check the source schema
			// here and replay the exact compiler problems in
			// TestPermissionAssignmentActiveNativeRoutes.
			if row[3] == "COMPILE_ERROR" || row[3] == "DEPLOY_ERROR" {
				want := map[string]string{"anonymous": "COMPILE_ERROR", "isTest": "DEPLOY_ERROR"}[row[1]]
				if row[3] != want || row[4] != want {
					t.Fatalf("unexpected route result: %v", row)
				}
				if visible, known := storage.StandardFeatureFieldVersion("PermissionSetAssignment", "IsRevoked", row[0]); !known || visible {
					t.Fatal("source compiler admitted IsRevoked for a rejected probe")
				}
				return
			}
			if row[3] == "SETUP" {
				if (row[0] != "67.0" && row[0] != "68.0") || row[4] != "SETUP" || row[1] != "isTest" || row[2] != "revoked" {
					t.Fatal("unexpected setup result")
				}
				return
			}
			if (row[3] != "true" && row[3] != "false") || (row[4] != "true" && row[4] != "false") {
				t.Fatalf("invalid captured flags: %v", row)
			}
			fields := map[string]storage.Value{"IsActive": storage.BooleanValue(row[3] == "true"), "IsRevoked": storage.BooleanValue(row[4] == "true")}
			if row[2] == "future" {
				fields["ExpirationDate"] = storage.DateTimeValue("2030-01-04T12:00:00Z")
			}
			if row[2] == "past" {
				fields["ExpirationDate"] = storage.DateTimeValue("2029-12-31T12:00:00Z")
			}
			active, known := storage.PermissionAssignmentState(storage.Record{Fields: fields}, func() time.Time { return now })
			if !known || active != (row[3] == "true") {
				t.Fatalf("active=%v known=%v native=%s", active, known, row[3])
			}
		})
	}
}
