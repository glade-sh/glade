package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestPlainDeveloperPicklistsNativeGrid(t *testing.T) {
	const fixture = "testdata/conformance/plain_global_describe"
	rows := readNativeTSV(t, filepath.Join(fixture, "picklists_grid.tsv"))
	if len(rows) != 38 {
		t.Fatalf("expected two classes at 19 versions, got %d rows", len(rows))
	}
	for _, row := range rows {
		api, class := row["api"], row["class"]
		t.Run(api+"/"+class, func(t *testing.T) {
			checkPlainDeveloperAssertion(t, api, class, "picks", row["message"])
		})
	}
}

func TestPlainDeveloperNullOrderNativeGrid(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(plainGlobalDescribeFixture, "null_order_grid.tsv"))
	apis := nativeAPIs50Through68()
	if len(rows) != len(apis) {
		t.Fatalf("expected one sort observation at each of %d versions, got %d", len(apis), len(rows))
	}
	for i, api := range apis {
		row := rows[i]
		if row["api"] != api {
			t.Fatalf("expected native sort observation for %s, got %s", api, row["api"])
		}
		t.Run(api, func(t *testing.T) {
			checkPlainDeveloperAssertion(t, api, "LaneHProbe67Test", "nullOrder0", row["message"])
		})
	}
}

func checkPlainDeveloperAssertion(t *testing.T, api, class, method, wantMessage string) {
	t.Helper()
	root := t.TempDir()
	copyTreePlain(t, filepath.Join(plainGlobalDescribeFixture, "project"), root)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	for _, name := range []string{class, "LaneHProbe"} {
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"),
			"<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("missing observation: %+v", run.Summary())
	}
	c := run.Suites[0].Cases[0]
	if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != wantMessage {
		t.Fatalf("expected %s; got %+v", wantMessage, c.Problem)
	}
}

func TestContactLookupSortNativeGrid(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(plainGlobalDescribeFixture, "contact_lookup_sort_grid.tsv"))
	classes := []string{"LaneHProbe62Test", "LaneHProbe67Test"}
	apis := nativeAPIs50Through68()
	if len(rows) != len(classes)*len(apis) {
		t.Fatalf("expected two native lookup sort observations per version, got %d", len(rows))
	}
	for i, api := range apis {
		for j, class := range classes {
			row := rows[i*len(classes)+j]
			if row["api"] != api || row["class"] != class {
				t.Fatalf("expected lookup sort observation for %s at %s, got %s at %s", class, api, row["class"], row["api"])
			}
			t.Run(api+"/"+class, func(t *testing.T) {
				checkPlainDeveloperAssertion(t, api, class, "nullOrder2", row["message"])
			})
		}
	}
}
