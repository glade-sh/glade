package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

// The same registry serves anonymous Apex, Visualforce and Lightning.
func TestPackageLabelOwners(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "dependency")
	if err := packageartifact.WriteJSON(path, packageartifact.Artifact{
		Namespace: "garden", LabelNames: []string{"garden__Notice"},
		LabelValues: map[string]packageartifact.LabelValue{"garden__Notice": {Language: "fr", Value: "Package"}},
	}); err != nil {
		t.Fatal(err)
	}
	for _, own := range []string{"", "workshop"} {
		org := storage.NewOrgState()
		org.Namespace = own
		registry, err := resource.LoadProjectWithDependencies(project.Project{
			Root: root, Namespace: own, ManagedPackageDependencies: []project.ManagedPackageDependency{
				{Namespace: "garden", ArtifactPath: path, Status: "loaded"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		registry.Labels = append(registry.Labels, storage.LabelMetadata{Namespace: own, Name: "LocalOnly", Value: "Local"})
		org.Metadata = registry
		machine := vm.New(nil)
		machine.SetOrg(&org)
		program, err := vm.CompileAnonymous(`
			System.assertEquals('Package', Label.garden.Notice);
			System.assertEquals('Local', Label.LocalOnly);
			try { System.Label.get('', 'Notice', 'fr'); System.assert(false, 'package text leaked'); }
			catch (System.InvalidParameterValueException e) {
				System.assertEquals('Invalid or non-existent label: Notice', e.getMessage());
			}`)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Errorf("anonymous, namespace %q: %v", own, err)
		}

		ctx := &visualforce.ExpressionContext{VM: machine}
		if got, err := visualforce.EvaluateExpression("$Label['Notice']", ctx); err == nil || err.Error() != "Field $Label.Notice does not exist. Check spelling" {
			t.Errorf("dynamic label, namespace %q: %q, %v", own, got, err)
		}
		if got, err := visualforce.EvaluateExpression("$Label.garden.Notice", ctx); err != nil || got != "Package" {
			t.Errorf("qualified label, namespace %q: %q, %v", own, got, err)
		}

		handler := New(&org)
		for name, want := range map[string]string{
			"c.LocalOnly": "Local", "garden.Notice": "Package", "GARDEN.garden__Notice": "Package",
			"c.Notice": "", "garden.LocalOnly": "", "garden.other__Notice": "",
		} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lightning/shims/label/"+name+".js", nil))
			if want == "" {
				if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "unknown label") {
					t.Errorf("namespace %q: %s returned %d, want unknown label", own, name, rec.Code)
				}
			} else if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "export default \""+want+"\"") {
				t.Errorf("namespace %q: %s returned %d, want %q", own, name, rec.Code, want)
			}
		}
	}
}
