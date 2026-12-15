package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAccountShareRowCauseNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/account_share_row_cause"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	apis := []string{"50.0", "62.0", "67.0", "68.0"}
	if err != nil || len(rows) != len(apis)+1 {
		t.Fatalf("expected %d native observations, got %d: %v", len(apis), len(rows)-1, err)
	}
	for i, api := range apis {
		row := rows[i+1]
		if row[0] != "accountRowCauses" || row[1] != api || row[2] != "istest" {
			t.Fatalf("unexpected native case %v", row[:3])
		}
		t.Run(api, func(t *testing.T) {
			replayAccountShareRowCause(t, dir, row)
		})
	}
}

func replayAccountShareRowCause(t *testing.T, dir string, row []string) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "project"))); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"sfdx-project.json", "force-app/main/default/classes/AccountShareRowCauseTest.cls-meta.xml"} {
		path := filepath.Join(root, rel)
		meta, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, strings.ReplaceAll(string(meta), "50.0", row[1]))
	}
	index := loadTestIndex(t, root)
	run := Run(index, Options{
		SelectedClasses: []string{"AccountShareRowCauseTest"},
		SelectedMethod:  row[0],
		NoDiskCache:     true,
		Parallelism:     1,
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one saved test case: %+v", run.Summary())
	}
	problem := run.Suites[0].Cases[0].Problem
	if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
		t.Fatalf("missing capture assertion: %+v", problem)
	}
	_, payload, ok := strings.Cut(problem.Message, "API50CAUSE|")
	if !ok {
		t.Fatalf("missing native case marker in %q", problem.Message)
	}
	var got, want []string
	if err := json.Unmarshal([]byte(payload), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != 3 || !slices.Equal(got, want) {
		t.Fatalf("native %q, Glade %q", want, got)
	}
}
