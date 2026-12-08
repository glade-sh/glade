package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestLeadStatusDescribeTracksCapturedShape(t *testing.T) {
	org := testDataOrg()
	org.APIVersion = "65.0"
	plain := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}
	unmarked := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	storage.ApplyProjectOrgShape(&org, plain)
	storage.EnsureStandardObject(&org, "Lead")
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`String status = String.valueOf(Lead.Status.getDescribe().getDefaultValue());`, CompileOptions{APIVersion: "65.0"})
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		features []string
		want     string
	}{
		{plain, "Open - Not Contacted"},
		{unmarked, "Open"},
		{plain, "Open - Not Contacted"},
	} {
		storage.ApplyProjectOrgShape(&org, step.features)
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		if got := result.Vars["status"].Text; got != step.want {
			t.Fatalf("features %v produced Lead.Status default %q, want %q", step.features, got, step.want)
		}
	}
}
