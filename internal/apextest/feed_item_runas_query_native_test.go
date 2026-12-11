package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE g2p_runas_query_feed/org.tsv:2-5 saved Apex, API 50.0, 62.0, 67.0, 68.0.
func TestFeedItemRunAsQueryNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_runas_query_feed"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("got %d TSV rows, want the header and four native observations", len(rows))
	}

	for _, row := range rows[1:] {
		api, method := row[6], row[0]
		t.Run(api, func(t *testing.T) {
			_, want, ok := strings.Cut(row[5], "CAPFEED|")
			if !ok || want == "" {
				t.Fatal("missing native CAPFEED observation")
			}

			major, _, _ := strings.Cut(api, ".")
			class := "FeedItemProbe_" + major
			source, err := os.ReadFile(filepath.Join(fixture, "project/copies", major, "main/default/classes", class+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			_, problem := runTier2SavedProbe(t, api, map[string]string{class: string(source)}, class, method)
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("expected the probe's assertion, got %v", problem)
			}
			if _, got, ok := strings.Cut(problem.Message, "CAPFEED|"); !ok || got != want {
				t.Fatalf("native = %s; Glade = %s", want, problem.Message)
			}
		})
	}
}

// NATIVE g2p_runas_query_fls/org.tsv:2-4 saved Apex, API 66.0 through 68.0 (ledger 2504).
func TestFeedItemRunAsFieldGrantNative(t *testing.T) {
	const base = "testdata/conformance"
	const fixture = base + "/g2p_runas_query"
	const class = "G2pRaFeedTest"
	const method = "observe"

	rows := readNativeTSV(t, base+"/g2p_runas_query_fls/org.tsv")
	if len(rows) != 3 {
		t.Fatalf("got %d native observations, want 3", len(rows))
	}
	for _, row := range rows {
		api := row["class_api"]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			metadata := filepath.Join(root, "force-app", "main", "default")
			if err := os.CopyFS(metadata, os.DirFS(fixture+"/metadata")); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"G2pRaData", class} {
				path := filepath.Join(metadata, "classes", name+".cls")
				writeFile(t, path, readCapturedApex(t, fixture+"/"+name+".cls"))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			copyTree(t, fixture+"/glade.yml", filepath.Join(root, "glade.yml"), api)
			writeCapturedAssignments(t, root, "G2pRaRead")

			index := loadTestIndex(t, root)
			// Salesforce generates this view from enableFeeds. The captured
			// exception precedes both queries against it.
			index.Objects = append(index.Objects, schema.Object{
				Name:   "G2pRaPriv__Feed",
				Fields: []schema.Field{{Name: "Body", Type: "TextArea"}},
			})
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result for %s.%s: %+v", class, method, run.ExcludedClasses)
			}
			result := run.Suites[0].Cases[0]
			if result.ClassName != class || result.MethodName != method || result.Status != testreport.StatusFail || result.Problem == nil {
				t.Fatalf("expected the native query exception from %s.%s, got %s: %+v", class, method, result.Status, result.Problem)
			}
			got := method + "=Fail " + result.Problem.Type + ": " + result.Problem.ResultMessage()
			if want := row["outcome"]; got != want {
				t.Fatalf("native = %s; Glade = %s", want, got)
			}
		})
	}
}
