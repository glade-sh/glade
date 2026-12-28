package gladecli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE pending_batch_catalog/org.tsv:2-5 anonymous 50.0, 62.0, 67.0, 68.0
func TestPendingBatchCatalog(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/pending_batch_catalog", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	class := read("force-app/main/default/classes/CatalogBatch.cls")
	source := read("anonymous/catalog.apex")
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")
	if len(rows) != 5 {
		t.Fatalf("got %d catalog rows", len(rows)-1)
	}
	for _, line := range rows[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 9 || fields[3] != "True" || fields[4] != "False" || fields[6] != fields[1] || fields[8] != "0" {
			t.Fatal("incomplete catalog observation")
		}
		t.Run(fields[1], func(t *testing.T) {
			root := ownedOverloadSourceProject(t, class, "CatalogBatch", fields[1])
			want := strings.ReplaceAll(fields[5], `\n`, "\n")
			for _, db := range []string{"", filepath.Join(root, "state.sqlite")} {
				// The bare database installs the async catalog on first use.
				if db != "" {
					store, org, err := openDBStore(nil, db, root)
					if err != nil {
						t.Fatal(err)
					}
					defer store.Close()
					storage.EnsureStandardObject(&org, "AsyncApexJob")
					if err := store.Save(org); err != nil {
						t.Fatal(err)
					}
					if err := store.Close(); err != nil {
						t.Fatal(err)
					}
				}
				code, out := runExecFutureProbe(t, root, db, source)
				if code == 0 || !strings.Contains(out, want) {
					t.Errorf("database=%t: want %s, got %s", db != "", want, out)
				}
			}
		})
	}
}
