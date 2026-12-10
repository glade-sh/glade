package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// standard_platform_child_fields/api-axis used this global lookup for each
// version. The profile captures also contain the API 62 and 67 key sets.
func TestDeveloperGlobalStagedRecordVersion(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	storage.EnsureStandardObject(&org, "ExtlRecShrStagedRecord")
	machine := New(nil)
	machine.SetOrg(&org)
	for _, api := range []string{"67.0", "66.0", "65.0", "64.0", "63.0", "62.0", "67.0"} {
		probe, err := CompileAnonymousWithOptions("System.debug(Schema.getGlobalDescribe().get('ExtlRecShrStagedRecord') != null);", CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		got, err := machine.Execute(probe)
		want := "false"
		if api == "67.0" {
			want = "true"
		}
		if err != nil || len(got.Debug) != 1 || got.Debug[0] != want {
			t.Errorf("API %s got %v (%v), want %s", api, got.Debug, err, want)
		}
	}
}
