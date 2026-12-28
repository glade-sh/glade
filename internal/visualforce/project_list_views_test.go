package visualforce

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectListViewsReuseUnchangedSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Account/listViews/Local.listView-meta.xml")
	writeFile(t, path, `<ListView><fullName>Local</fullName><label>Original</label></ListView>`)
	var views ProjectListViews
	org := storage.NewOrgState()
	use := func() func() {
		t.Helper()
		restore, err := views.Stage(&org, []string{path})
		if err != nil {
			t.Fatal(err)
		}
		return restore
	}
	restore := use()
	var id storage.ID
	for key := range org.Objects["ListView"].Records {
		id = key
	}
	if id == "" {
		t.Fatal("missing project view")
	}
	// A caller that edits its copy must not change the next request.
	rows, _ := storage.EnsureMutableObjectRecords(&org, "ListView")
	rows.DeleteRecord(id)
	restore()
	org = storage.NewOrgState()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	restore = use()
	if row := org.Objects["ListView"].Records[id]; row.Fields["Name"].String != "Original" {
		t.Fatal("request changed the shared project view")
	}
	restore()
	views.Invalidate()
	if _, err := views.Stage(&org, []string{path}); !os.IsNotExist(err) {
		t.Fatalf("source change did not cause a fresh read: %v", err)
	}
}
