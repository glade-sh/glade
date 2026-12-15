package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestPermissionTokenDoesNotHideLexicalEnum(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "TokenProbe.cls")
	writeSemaFile(t, path, `@IsTest
private class TokenProbe {
    private enum Profile { PermissionsUnknownProbe }

    @IsTest static void observe() {
        System.assertEquals('PermissionsUnknownProbe', Profile.PermissionsUnknownProbe.name());
    }
}`)
	proj := project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}
	index := typesys.Build(proj, schema.Schema{})
	index.OrgShapeFeatures = []string{project.StandardFieldEditionDeveloper}
	if result := Analyze(index); result.HasErrors() {
		t.Fatalf("lexical enum did not compile: %v", result.Diagnostics)
	}

	writeSemaFile(t, path, `@IsTest
private class TokenProbe {
    @IsTest static void observe() {
        Schema.SObjectField token = Profile.PermissionsUnknownProbe;
    }
}`)
	index = typesys.Build(proj, schema.Schema{})
	index.OrgShapeFeatures = []string{project.StandardFieldEditionDeveloper}
	result := Analyze(index)
	const want = "Variable does not exist: Profile.PermissionsUnknownProbe"
	if !result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != want {
		t.Fatalf("stock Profile diagnostics = %v, want %q", result.Diagnostics, want)
	}
}
