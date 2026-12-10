package vm

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDataWeaveDynamicNamespaceVisibility(t *testing.T) {
	org := storage.NewOrgState()
	org.Metadata.DataWeaveResources = []storage.DataWeaveResourceMetadata{
		{Name: "hidden", Namespace: "provider", ContentPath: "hidden.dwl", Content: "provider private", APIVersion: "50.0"},
		{Name: "visible", Namespace: "provider", ContentPath: "visible.dwl", Content: "provider global", APIVersion: "68.0", IsGlobal: true},
		{Name: "hidden", Namespace: "consumer", ContentPath: "hidden.dwl", Content: "consumer private", APIVersion: "68.0"},
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, row := range []struct {
		label, caller, namespace, name, wantContent string
	}{
		{"owner implicit", "provider", "", "hidden", "provider private"},
		{"owner explicit", "PROVIDER", "provider", "HIDDEN", "provider private"},
		{"external implicit", "consumer", "", "hidden", "consumer private"},
		{"external global", "consumer", "PROVIDER", "VISIBLE", "provider global"},
		{"external private", "consumer", "provider", "hidden", ""},
		{"missing", "consumer", "provider", "missing", ""},
	} {
		t.Run(row.label, func(t *testing.T) {
			machine.SetCurrentNamespace(row.caller)
			args := []Value{String(row.name)}
			if row.namespace != "" {
				args = []Value{String(row.namespace), String(row.name)}
			}
			script, err := machine.dataWeaveCreateScript(args)
			if row.wantContent == "" {
				var thrown *apexThrowError
				if !errors.As(err, &thrown) || thrown.value.Type != "NoDataFoundException" ||
					thrown.value.Fields["message"].Text != "Could not find DataWeave script "+row.name {
					t.Fatalf("createScript error = %v, want NoDataFoundException for %s", err, row.name)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// An authorized handle retains its source after it leaves the owner.
			machine.SetCurrentNamespace("unrelated")
			source, err := machine.dataWeaveExecutionResource(script)
			if err != nil || source.Content != row.wantContent {
				t.Fatalf("bound script = %+v, %v, want content %q", source, err, row.wantContent)
			}
		})
	}
}

func TestDataWeaveGeneratedNamespaceBinding(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	org := storage.NewOrgState()
	org.Metadata.DataWeaveResources = []storage.DataWeaveResourceMetadata{{
		Name: "visible", Namespace: "provider", ContentPath: "visible.dwl",
		Content: "%dw 2.0\noutput text/plain\n---\n'provider'", APIVersion: "68.0", IsGlobal: true,
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentNamespace("consumer")
	const class = "DataWeaveScriptResource.visible"
	if err := machine.RegisterClass(Class{
		Name: class, Namespace: "provider", Access: "global", SuperClass: "DataWeave.Script",
		Constructors: []Method{{Name: "visible", IsConstructor: true, Access: "global"}},
		Methods: map[string]Method{"execute": {
			Name: class + ".execute", Access: "global", ReturnType: "DataWeave.Result",
			Modifiers: []string{"passive-generated"}, Params: []Param{{Name: "inputs", Type: "Map<String,Object>"}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`new PROVIDER.DataWeaveScriptResource.VISIBLE().execute(new Map<String,Object>());`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" ||
		!strings.Contains(err.Error(), "glade toolchain install dataweave --engine-from") {
		t.Fatalf("generated script did not reach the declaring provider's resource: %v", err)
	}
}
