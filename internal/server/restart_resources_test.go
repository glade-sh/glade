package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestRestartToolingResources(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	if err := os.Mkdir(filepath.Join(root, "force-app"), 0700); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(t.TempDir(), "saved.sqlite")
	peer, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	org := testOrg()
	org.Metadata.ToolingRecords = []storage.SavedToolingRecord{{
		Object: "ApexClass", Name: "Stored", ID: "01p000000000902", APIVersion: "65.0",
		Body: []byte("public class Stored { public static Integer value() { return 1; } }"),
	}}
	if err := peer.Save(org); err != nil {
		t.Fatal(err)
	}
	starts := 0
	h, err := NewRestartingServer(func() (*Server, error) {
		starts++
		store, err := storage.OpenSQLite(db)
		if err != nil {
			return nil, err
		}
		loaded, _, _, err := store.LoadWithProjectBinding()
		if err != nil {
			store.Close()
			return nil, err
		}
		s := NewWithStoreAndSource(&loaded, store, source)
		s.OnClose = store.Close
		if err := s.SetProjectIndex(typesys.Index{}); err != nil {
			s.Close()
			return nil, err
		}
		if s.runtimeErr != nil {
			s.Close()
			return nil, s.runtimeErr
		}
		return s, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	sample := func() (int, int, int64) {
		runtime.GC()
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		files := 0
		err := filepath.WalkDir(root, func(_ string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				files++
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return runtime.NumGoroutine(), files, int64(stats.HeapAlloc)
	}
	paths := map[string]bool{}
	restart := func() {
		org.IDSequences["Account"]++
		if err := peer.Save(org); err != nil {
			t.Fatal(err)
		}
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/services/data/", nil))
		files := h.current.Source.Project.ApexFiles
		if len(files) != 1 || h.current.runtime == nil {
			t.Fatal("saved class not compiled")
		}
		paths[files[0]] = true
	}
	for range 10 {
		restart()
	}
	g, f, m := sample()
	for range 200 {
		restart()
	}
	g2, f2, m2 := sample()
	t.Logf("200 restarts: goroutines %d -> %d, files %d -> %d, live heap %d -> %d bytes, paths %d", g, g2, f, f2, m, m2, len(paths))
	if starts != 211 || g2 > g+2 || f2 != f || m2 > m+4<<20 || len(paths) != 1 {
		t.Errorf("resource growth or missed restart (%d starts)", starts)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	for path := range paths {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("staged file left on close")
		}
	}
}
