package resource

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestResolveLabelNamespaceCollision(t *testing.T) {
	for _, own := range []string{"", "workshop"} {
		local := storage.LabelMetadata{Name: "Title", Namespace: own, Value: "Local"}
		foreign := storage.LabelMetadata{Name: "Title", Namespace: "garden", Value: "Package"}
		for _, labels := range [][]storage.LabelMetadata{{foreign, local}, {local, foreign}} {
			registry := storage.MetadataRegistry{Labels: labels}
			for prefix, want := range map[string]string{"": "Local", "c": "Local", "GARDEN": "Package"} {
				if got, status := ResolveLabel(registry, own, prefix, "title"); status != LabelLookupResolved || got != want {
					t.Errorf("own=%q prefix=%q: got %q (%s), want %q", own, prefix, got, status, want)
				}
			}
		}
	}
}

// An artifact must not disable the fallback for an unrelated source stub.
func TestLabelSourceFallbackBesideArtifact(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "labels")
	writeFile(t, path, `{"namespace":"garden","labelNames":["garden__Notice"],"labelValues":{"garden__Notice":{"value":"Package"}}}`)
	registry, err := LoadProjectWithDependencies(project.Project{
		Root: root, ManagedPackageDependencies: []project.ManagedPackageDependency{
			{Status: "loaded", Namespace: "garden", ArtifactPath: path},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	registry.Labels = append(registry.Labels,
		storage.LabelMetadata{Name: "Local", Value: "Local text", File: "CustomLabels.labels"},
		storage.LabelMetadata{Name: "Notice", Namespace: "standin", Value: "Source text", File: "CustomLabels.labels"},
	)
	for _, tc := range []struct{ owner, name, want string }{
		// A name without a namespace never reads another package's label.
		{"", "Notice", ""},
		{"garden", "Notice", "Package"},
		{"garden", "Local", ""},
		{"standin", "Local", "Local text"},
		{"", "Local", "Local text"},
	} {
		got, ok := LookupLabel(registry, tc.owner, tc.name)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("lookup(%q, %q) = %q, %t, want %q", tc.owner, tc.name, got, ok, tc.want)
		}
	}
}
