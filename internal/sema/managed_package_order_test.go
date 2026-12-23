package sema

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestManagedPackageAccessDiagnosticOrderAcrossRuns(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "Consumer.cls")
	writeSemaFile(t, file, "public class Consumer { zulu.Service first; alpha.Service second; }")
	index := typesys.Build(project.Project{Root: root, ApexFiles: []string{file}}, schema.Schema{})
	for _, namespace := range []string{"zulu", "alpha"} {
		index.Dependencies = append(index.Dependencies, typesys.DependencyInfo{Namespace: namespace, Status: "loaded"})
		index.Types = append(index.Types, typesys.TypeSymbol{
			Kind: apexast.DeclarationClass, Name: "Service", Namespace: namespace,
			Modifiers: []string{"public"}, Dependency: true, Artifact: true,
		})
	}
	want := []diagnostic.Diagnostic{
		{Severity: diagnostic.Error, Code: "dependency_access_denied", File: file, Message: "managed package dependency alpha type \"Service\" is not global"},
		{Severity: diagnostic.Error, Code: "dependency_access_denied", File: file, Message: "managed package dependency zulu type \"Service\" is not global"},
	}
	for run := range 20 {
		got := new(Analyzer).checkManagedPackageAccess(index, nil)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d diagnostics = %+v, want %+v", run+1, got, want)
		}
	}
}
