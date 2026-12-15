package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestPermissionTokenDirectExpressionAvailability(t *testing.T) {
	const missing = "Variable does not exist: PermissionSet.PermissionsHeadlessPlatformInteractions"
	for _, tc := range []struct {
		api  string
		want string
	}{
		{"67.0", missing},
		{"68.0", ""},
	} {
		t.Run(tc.api, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "TokenProbe.cls")
			writeSemaFile(t, path, `@IsTest
private class TokenProbe {
    @IsTest static void observe() {
        Schema.SObjectField token = PermissionSet.PermissionsHeadlessPlatformInteractions;
    }
}`)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: tc.api, ApexFiles: []string{path}}, schema.Schema{})
			index.OrgShapeFeatures = []string{project.StandardFieldEditionDeveloper}
			result := Analyze(index)
			if tc.want == "" && !result.HasErrors() {
				return
			}
			for _, d := range result.Diagnostics {
				if tc.want != "" && d.NativeMessage == tc.want {
					return
				}
			}
			t.Fatalf("expected diagnostic %q, got %v", tc.want, result.Diagnostics)
		})
	}
}
