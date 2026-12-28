package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestLabelMetadataSnapshot(t *testing.T) {
	host, provider := labelSubscriber(t, "../provider", "")
	writeNoticeLabel(t, host, "en_US", "Master")
	translation := filepath.Join(host, "force-app/main/default/translations/fr.translation-meta.xml")
	writeFile(t, translation, `<Translations><customLabels><name>MissingLabel</name><label>Traduit</label></customLabels></Translations>`)
	writeNoticeLabel(t, provider, "en_US", "Nested")
	buildNoticePackage(t, provider)
	p, err := project.Load(host)
	if err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(provider, "../garden.json")
	p.ManagedPackageDependencies = []project.ManagedPackageDependency{{Status: "loaded", Project: &project.Project{
		Root: t.TempDir(), ManagedPackageDependencies: []project.ManagedPackageDependency{{Status: "loaded", Namespace: "garden", ArtifactPath: artifact}},
	}}}
	sources := newSourceCache()
	sources.seedProjectSnapshot(&p)
	generation := runtimeMetadataGeneration{inputs: map[string]typesys.ApexMetadataInput{}}
	if err := sources.captureProjectRuntimeMetadata(typesys.Index{Project: typesys.ProjectInfo{Root: host}}, &generation); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{p.LabelFiles[0], translation, artifact} {
		if !generation.inputs[path].Present {
			t.Errorf("runtime key missed %s", filepath.Base(path))
		}
		writeFile(t, path, "replaced")
	}
	other := filepath.Join(provider, "../unrelated.json")
	writeFile(t, other, "{}")
	if _, err := readProjectMetadataFile(p, other); err == nil {
		t.Fatal("artifact exposed its parent directory")
	}
	org := storage.NewOrgState()
	if err := resource.ApplyProject(&org, p, sources.readCapturedProjectMetadata); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"en_US": "Master", "fr": "Traduit", "gardenen_US": "Nested"}
	for _, label := range org.Metadata.Labels {
		key := label.Namespace + label.Language
		if label.Value != want[key] {
			t.Errorf("snapshot text for %s = %q, want %q", key, label.Value, want[key])
		}
		delete(want, key)
	}
	if len(want) > 0 {
		t.Errorf("missing labels: %v", want)
	}
}
