package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPermissionGroupBackingNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "permission_group_backing", "GroupShapeTest", []string{"62.0", "67.0"}, 2)
}

// The native group has one linked backing permission set (org.tsv).
func TestProjectPermissionSetGroupSetupReusesBackingSet(t *testing.T) {
	p, err := project.Load("testdata/conformance/permission_group_backing/project")
	if err != nil {
		t.Fatal(err)
	}
	var org storage.OrgState
	for range 2 {
		applyProjectPermissionSetGroupRecords(&org, p, p.ReadFile)
		groupID, ok := recordFieldID(org.Objects["PermissionSetGroup"], "DeveloperName", "Grove_Access")
		if !ok {
			t.Fatal("permission set group missing")
		}
		count := 0
		for _, record := range org.Objects["PermissionSet"].Records {
			if record.Fields["PermissionSetGroupId"].ID == groupID && record.Fields["Type"].String == "Group" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("linked backing permission sets = %d, want 1", count)
		}
	}
}
