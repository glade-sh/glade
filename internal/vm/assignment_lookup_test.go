package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// An inactive grant must not make the cost of reading one live grant
// proportional to the number of unrelated assignments.
func TestAssignmentLookupAllocations(t *testing.T) {
	allocations := func(count int) float64 {
		org := storage.NewOrgState()
		org.APIVersion = "68.0"
		storage.EnsureStandardObject(&org, "PermissionSetAssignment")
		table := org.Objects["PermissionSetAssignment"]
		for i := 1; i <= count; i++ {
			id := storage.ID(fmt.Sprintf("0Pa%012d", i))
			table.PutRecord(id, storage.Record{ID: id, Object: "PermissionSetAssignment", Fields: map[string]storage.Value{"IsRevoked": storage.BooleanValue(i == 2)}})
		}
		org.Objects["PermissionSetAssignment"] = table
		m := New(nil)
		m.SetOrg(&org)
		m.currentClass = "ReadGrants"
		m.currentMethod = Method{ClassName: m.currentClass, APIVersion: org.APIVersion}
		return testing.AllocsPerRun(5, func() {
			rows, err := m.executeSOQLRowsWithExpander("SELECT Id FROM PermissionSetAssignment WHERE Id='0Pa000000000001'", nil, m.expandSOQLBinds, Null, "")
			if err != nil || len(rows) != 1 {
				t.Fatalf("read %d rows: %v", len(rows), err)
			}
		})
	}
	small, large := allocations(8), allocations(1024)
	t.Logf("allocations for 8 and 1024 grants: %.0f %.0f", small, large)
	if large > small+128 {
		t.Fatalf("one Id lookup grew from %.0f to %.0f allocations", small, large)
	}
}
