package server

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestInstalledInvalidationAfterUnrelatedDiskEdit(t *testing.T) {
	const api = "62.0"
	root := t.TempDir()
	org := storage.NewOrgState()
	handler := New(&org)
	defer handler.Close()
	install := func(state string) {
		t.Helper()
		p := savedReferenceProject(t, root, api, state, "")
		source, err := NewSourceMetadataFromProject(p)
		if err != nil {
			t.Fatal(err)
		}
		index := typesys.Build(p, schema.Schema{})
		runtime, err := apextest.NewProjectRuntimeForRequest(index)
		if err != nil {
			t.Fatal(err)
		}
		handler.ReloadProjectState(source, index, runtime, nil)
	}
	literal := []byte("Type result = SdPalette.class;")
	install("valid")
	assertSavedReferenceValidity(t, handler, api, "valid")
	if got := toolingDeclarationResponse(t, handler, "tooling-rest", api, literal); got["compiled"] != "true" || got["success"] != "true" {
		t.Fatal(got)
	}
	install("changed")
	check := func(t *testing.T) {
		assertSavedReferenceValidity(t, handler, api, "changed")
		got := toolingDeclarationResponse(t, handler, "tooling-rest", api, literal)
		const problem = "Dependent class is invalid and needs recompilation:\n Class SdPalette : Method does not exist or incorrect signature: void put(String, Integer) from the type Map<SdKeys.Hue,Integer>"
		if got["compiled"] != "false" || got["success"] != "false" || got["compileProblem"] != problem || got["line"] != "4" || got["column"] != "17" {
			t.Fatal(got)
		}
	}
	t.Run("installed", check)
	writeServerTestFile(t, filepath.Join(root, "SdStandalone.cls"), "public class SdStandalone {}")
	t.Run("after unrelated edit", check)
	writeServerTestFile(t, filepath.Join(root, "SdStandalone.cls"), savedReferenceFixture(t, "sources/SdStandalone.cls"))
	writeServerTestFile(t, filepath.Join(root, "SdProvider.cls"), savedReferenceFixture(t, "sources/SdProvider-valid.cls"))
	t.Run("after referenced edit", check)
}
