package typesys

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

func TestBuildDataWeaveScriptResourceVisibilityAndOwnership(t *testing.T) {
	projectWithScript := func(namespace, version string, global string) project.Project {
		t.Helper()
		root := t.TempDir()
		script := filepath.Join(root, "force-app/main/default/dw/Transform.dwl")
		meta := script + "-meta.xml"
		writeFile(t, script, "%dw 2.0\noutput application/json\n---\n{}")
		writeFile(t, meta, `<DataWeaveResource><apiVersion>`+version+`</apiVersion>`+global+`</DataWeaveResource>`)
		return project.Project{
			Root: root, Namespace: namespace, SourceAPIVersion: "65.0",
			DataWeaveFiles: []string{script}, DataWeaveMetas: []string{meta},
		}
	}
	local := projectWithScript("subscriber", "50.0", "")
	provider := projectWithScript("oldProvider", "68.0", "<isGlobal>true</isGlobal>")
	provider.NamespaceRemaps = []namespaceremap.Rule{{From: "oldProvider", To: "provider"}}
	local.ManagedPackageDependencies = []project.ManagedPackageDependency{
		{Namespace: "provider", SourceRoot: provider.Root, Status: "loaded", Version: "1.0", Project: &provider},
	}
	index := Build(local, schema.Schema{})
	if index.HasErrors() {
		t.Fatalf("unexpected diagnostics: %#v", index.Diagnostics)
	}
	byNamespace := map[string]TypeSymbol{}
	for _, symbol := range index.Types {
		if symbol.IsDataWeaveScriptResource() {
			byNamespace[symbol.Namespace] = symbol
		}
	}
	if len(byNamespace) != 2 {
		t.Fatalf("same-name resources were discarded or lost their scopes: %+v", byNamespace)
	}
	for _, want := range []struct {
		owner      project.Project
		namespace  string
		visibility string
		api        string
		dependency bool
	}{
		{local, "subscriber", "public", "50.0", false},
		{provider, "provider", "global", "68.0", true},
	} {
		symbol := byNamespace[want.namespace]
		if symbol.Name != "DataWeaveScriptResource.Transform" || symbol.SourceRoot != want.owner.Root ||
			symbol.File != want.owner.DataWeaveFiles[0] || symbol.Dependency != want.dependency ||
			symbol.HasSourceSnapshot() || symbol.EffectiveAPIVersion != want.api ||
			!slices.Equal(symbol.Modifiers, []string{want.visibility}) || len(symbol.Members) != 2 ||
			!slices.Equal(symbol.Members[0].Modifiers, []string{want.visibility}) ||
			!slices.Contains(symbol.Members[1].Modifiers, want.visibility) {
			t.Errorf("%s generated resource = %+v", want.namespace, symbol)
		}
	}

	before := incrementalProjectIdentity(local)
	writeFile(t, provider.DataWeaveMetas[0], `<DataWeaveResource><isGlobal>false</isGlobal></DataWeaveResource>`)
	if before == incrementalProjectIdentity(local) {
		t.Fatal("dependency visibility edit did not invalidate the project index")
	}
}

func TestDataWeaveSourceInvalidatesCompileDiagnostic(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "script.dwl")
	p := project.Project{Root: root, SourceAPIVersion: "60.0", DataWeaveFiles: []string{path}}
	writeFile(t, path, "output application/json\n---\n1")
	before := incrementalProjectIdentity(p)
	writeFile(t, path, "import * from dw::module::Mime\noutput application/json\n---\nif (payload == null) 0 else fromString(\"text/plain\")")
	if before == incrementalProjectIdentity(p) {
		t.Fatal("resource content edit left a stale project identity")
	}
}
