package server

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestToolingAndMetadataWritesSurviveReloadAndRestart(t *testing.T) {
	source := testSourceMetadata(t)
	root := source.Project.Root
	fresh := func() (SourceMetadata, typesys.Index) {
		t.Helper()
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		freshSource, err := NewSourceMetadataFromProject(p)
		if err != nil {
			t.Fatal(err)
		}
		objects, err := schema.LoadProject(p)
		if err != nil {
			t.Fatal(err)
		}
		return freshSource, typesys.Build(p, objects)
	}

	db := filepath.Join(t.TempDir(), "tooling.sqlite")
	store, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	org := testOrg()
	s := &gatePageState{server: NewWithStoreAndSource(&org, store, source)}
	defer func() { _ = s.server.Close() }()
	otherOrg := testOrg()
	other := &gatePageState{server: NewWithSource(&otherOrg, source)}
	defer other.server.Close()
	base := gateBase("67")
	const rawResource = "saved\x00\xff"
	create := func(path string, body []byte, headers map[string]string) any {
		t.Helper()
		r := s.send("POST", path, body, headers)
		if r.code != http.StatusCreated || gateObject(r.data)["id"] == nil {
			t.Fatalf("create %s returned %d %s", path, r.code, r.raw)
		}
		return gateObject(r.data)["id"]
	}
	classID := create(gateBase("65")+"tooling/sobjects/ApexClass", []byte(`{"Body":"public class PersistedApiClass { public static Integer value() { return 17; } }"}`), nil)
	containerID := create(base+"tooling/sobjects/MetadataContainer", []byte(`{"Name":"PersistedContainer"}`), nil)
	create(base+"metadata/deployRequest", gateMetaBodyContent(t, "PersistedResource", "67.0", "", rawResource), map[string]string{"Content-Type": "multipart/form-data; boundary=G2Bound"})

	row := func(query string) map[string]any {
		t.Helper()
		r := s.send("GET", base+"tooling/query?q="+url.QueryEscape(query), nil, nil)
		records, _ := gateObject(r.data)["records"].([]any)
		if r.code != http.StatusOK || len(records) != 1 {
			t.Errorf("query %s returned %d %s", query, r.code, r.raw)
			return nil
		}
		return gateObject(records[0])
	}
	resourceID := row("SELECT Id FROM StaticResource WHERE Name='PersistedResource'")["Id"]
	check := func() {
		t.Helper()
		if record := row("SELECT Id, ApiVersion FROM ApexClass WHERE Name='PersistedApiClass'"); record["Id"] != classID || record["ApiVersion"] != float64(65) {
			t.Errorf("saved class readback %v, want ID %v and API 65", record, classID)
		}
		if record := row("SELECT Id FROM MetadataContainer WHERE Name='PersistedContainer'"); record["Id"] != containerID {
			t.Errorf("saved container readback %v, want ID %v", record, containerID)
		}
		if record := row("SELECT Id FROM StaticResource WHERE Name='PersistedResource'"); record["Id"] != resourceID {
			t.Errorf("saved resource readback %v, want ID %v", record, resourceID)
		}
		resource, found := resourceForName(s.server.Org.Metadata.StaticResources, "PersistedResource")
		if !found || resource.Content != rawResource {
			t.Errorf("saved registry resource has bytes %q", resource.Content)
		}
		r := s.send("GET", "/resource/PersistedResource", nil, nil)
		if r.code != http.StatusOK || string(r.raw) != rawResource {
			t.Errorf("saved resource bytes returned %d %q", r.code, r.raw)
		}
		r = s.send("GET", base+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape("System.assertEquals(17, PersistedApiClass.value());"), nil, nil)
		if r.code != http.StatusOK || gateObject(r.data)["success"] != true {
			t.Errorf("saved class execution returned %d %s", r.code, r.raw)
		}
	}
	t.Run("initial", func(t *testing.T) { check() })
	for object, name := range map[string]string{
		"ApexClass": "PersistedApiClass", "MetadataContainer": "PersistedContainer", "StaticResource": "PersistedResource",
	} {
		if count := other.count(t, object, name); count != float64(0) {
			t.Errorf("separate org sharing the project sees %v saved %s rows, want zero", count, object)
		}
	}
	// Adding a file shifts the discovering project's synthetic IDs. The
	// database ID must still address the saved class without hiding a file.
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	root = testSourceMetadata(t).Project.Root
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/AInserted.cls"), "public class AInserted {}")
	freshSource, index := fresh()
	machine, err := apextest.NewProjectRuntimeForRequest(index)
	if err != nil {
		t.Fatal(err)
	}
	s.server.ReloadProjectState(freshSource, index, machine, nil)
	t.Run("reload into new root", func(t *testing.T) { check() })
	s.server.ReloadProjectState(freshSource, index, machine, nil)
	t.Run("reload same root", func(t *testing.T) { check() })
	if record := row("SELECT Id FROM ApexClass WHERE Name='LocalTwo'"); record["Id"] == classID {
		t.Error("project class and saved class share an ID")
	}

	restart := func() {
		t.Helper()
		if err := s.server.Close(); err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		store, err = storage.OpenSQLite(db)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		freshSource, index = fresh()
		s.server = NewWithStoreAndSource(&loaded, store, freshSource)
		s.server.SetProjectIndex(index)
	}
	restart()
	t.Run("restart", func(t *testing.T) { check() })

	t.Run("project class takes precedence after restart", func(t *testing.T) {
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/PersistedApiClass.cls"),
			"public class PersistedApiClass { public static Integer value() { return 23; } }")
		restart()
		r := s.send("GET", base+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape("System.assertEquals(23, PersistedApiClass.value());"), nil, nil)
		if r.code != http.StatusOK || gateObject(r.data)["success"] != true {
			t.Fatalf("project class execution returned %d %s", r.code, r.raw)
		}
	})
}

func TestFailedToolingMetadataSaveDoesNotPublish(t *testing.T) {
	org := testOrg()
	s := &gatePageState{server: NewWithStoreAndSource(&org, &failingStore{}, testSourceMetadata(t))}
	defer s.server.Close()
	base := gateBase("67")
	for _, tc := range []struct {
		path, object string
		body         []byte
		headers      map[string]string
	}{
		{"tooling/sobjects/ApexClass", "ApexClass", []byte(`{"Body":"public class UnsavedApiClass {}"}`), nil},
		{"tooling/sobjects/MetadataContainer", "MetadataContainer", []byte(`{"Name":"UnsavedContainer"}`), nil},
		{"metadata/deployRequest", "StaticResource", gateMetaBody(t, "UnsavedResource", "67.0", ""), map[string]string{"Content-Type": "multipart/form-data; boundary=G2Bound"}},
	} {
		t.Run(tc.object, func(t *testing.T) {
			before := len(s.server.Source.ToolingOrg.Objects[tc.object].Records)
			components := len(s.server.Source.Components)
			r := s.send("POST", base+tc.path, tc.body, tc.headers)
			if r.code != http.StatusInternalServerError {
				t.Errorf("failed save returned %d %s", r.code, r.raw)
			}
			if len(s.server.Source.ToolingOrg.Objects[tc.object].Records) != before || len(s.server.Source.Components) != components || len(s.server.metadataJobs) != 0 || s.server.runtime != nil {
				t.Error("failed save published records, components, a job or a runtime")
			}
		})
	}
}
