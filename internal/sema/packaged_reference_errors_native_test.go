package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const packagedReferenceDir = "../apextest/testdata/conformance/packaged_reference_errors"

// packagedReferenceDeployed renders a diagnostic the way a deployment reports
// it: the native message and caret when sema records them.
func packagedReferenceDeployed(d diagnostic.Diagnostic) (string, int, int) {
	message := d.NativeMessage
	if message == "" {
		message = d.Message
	}
	line, column := 0, 0
	if d.Range != nil {
		line, column = d.Range.Start.Line, d.Range.Start.Column
	}
	if d.NativePosition != nil {
		line, column = d.NativePosition.Line, d.NativePosition.Column
	}
	return message, line, column
}

// packagedReferenceAnalyze builds one project from named sources at one API
// and returns its deployment failures as component|line:column|message rows.
func packagedReferenceAnalyze(t *testing.T, api string, sources map[string]string) (map[string]int, []diagnostic.Diagnostic) {
	t.Helper()
	root := t.TempDir()
	var paths []string
	for name, source := range sources {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, source)
		paths = append(paths, path)
	}
	sort.Strings(paths)
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: paths}, schema.Schema{Objects: []schema.Object{{Name: "Account"}}})
	result := Analyze(index)
	got := map[string]int{}
	var errors []diagnostic.Diagnostic
	for _, d := range append(append([]diagnostic.Diagnostic(nil), index.Diagnostics...), result.Diagnostics...) {
		if d.Severity != diagnostic.Error {
			continue
		}
		errors = append(errors, d)
		message, line, column := packagedReferenceDeployed(d)
		component := strings.TrimSuffix(filepath.Base(d.File), ".cls")
		got[fmt.Sprintf("%s|%d:%d|%s", component, line, column, message)]++
	}
	return got, errors
}

func packagedReferenceSources(t *testing.T, project string) map[string]string {
	t.Helper()
	dir := filepath.Join(packagedReferenceDir, project, "classes")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sources[entry.Name()] = string(data)
	}
	return sources
}

// Native deployment receipts for two projects in a Developer scratch org with
// no namespace. "pkgabsent1" is a qualifier the org does not know. The
// receipts list every component failure with its line, column and count, and
// they are identical at every API from 50.0 to 68.0. Each row is cited as
// NATIVE packaged-reference-errors <dir>/org.tsv:<line> deploy <api>.
//
// The rules the rows show, at 50.0-68.0, in a named class body:
//
//	static receiver: a call Q.T.m(...) where Q names no namespace, type or
//	  variable and T names an unnamespaced source class reports
//	  "Variable does not exist: Q.T" at Q, wherever the call sits in the
//	  statement (org.tsv rows for P_N05-P_N11, P_N19, P_N21, P_R05-P_R11,
//	  P_R19, P_R21, PrfOwnProbeT0 line 5).
//	constructor: new Q.T.U() outside a rejected declaration reports
//	  "Invalid type: Q.T.U" at its new token (P_R01, P_R16).
//	rejected declaration: a local declared with type Q.T or Q.T.U reports
//	  "Invalid type" at the type and nothing for its initializer; the local
//	  stays declared with the written type, so later
//	  - v.m() reports "Variable does not exist: v" at v (P_N01, P_N16,
//	    PrfOwnProbeT0 lines 3, 7, 9, 11, 21);
//	  - String.valueOf(v) reports "Method does not exist or incorrect
//	    signature: void valueOf(Q.T) from the type String" at valueOf
//	    (PrfOwnProbeT0 line 13);
//	  - T.U w = v reports "Illegal assignment from Q.T.U to T.U" at w
//	    (P_N18).
func TestPackagedReferenceErrorsNativeDeployRows(t *testing.T) {
	rows := readPackagedReferenceRows(t)
	byKey := map[[2]string]map[string]int{}
	cites := map[[2]string][]int{}
	for _, row := range rows {
		key := [2]string{row.project, row.api}
		if byKey[key] == nil {
			byKey[key] = map[string]int{}
		}
		byKey[key][row.key()] += row.count
		cites[key] = append(cites[key], row.line)
	}
	keys := make([][2]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i][0]+keys[i][1] < keys[j][0]+keys[j][1] })
	if len(keys) != 2*19 {
		t.Fatalf("native rows cover %d project/API pairs, want 38", len(keys))
	}
	sources := map[string]map[string]string{}
	for _, key := range keys {
		project, api := key[0], key[1]
		if sources[project] == nil {
			sources[project] = packagedReferenceSources(t, project)
		}
		t.Run(project+"/"+api, func(t *testing.T) {
			want := byKey[key]
			got, errors := packagedReferenceAnalyze(t, api, sources[project])
			lines := cites[key]
			cite := fmt.Sprintf("NATIVE packaged-reference-errors %s/org.tsv:%d-%d deploy %s", packagedReferenceDir, lines[0], lines[len(lines)-1], api)
			for k, n := range want {
				if got[k] != n {
					t.Errorf("%s\nnative %s x%d, Glade x%d", cite, k, n, got[k])
				}
			}
			for k, n := range got {
				if _, ok := want[k]; !ok {
					t.Errorf("%s\nGlade only %s x%d", cite, k, n)
				}
			}
			if t.Failed() {
				for _, d := range errors {
					t.Logf("%s %s %q native=%q range=%v native=%v", filepath.Base(d.File), d.Code, d.Message, d.NativeMessage, d.Range, d.NativePosition)
				}
			}
		})
	}
}

type packagedReferenceRow struct {
	line                      int
	project, api              string
	component, message        string
	rowLine, rowColumn, count int
}

func (r packagedReferenceRow) key() string {
	return fmt.Sprintf("%s|%d:%d|%s", r.component, r.rowLine, r.rowColumn, r.message)
}

func readPackagedReferenceRows(t *testing.T) []packagedReferenceRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(packagedReferenceDir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []packagedReferenceRow
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if i == 0 {
			if line != "project\tapi\troute\tcomponent\tline\tcolumn\tcount\tmessage" {
				t.Fatalf("org.tsv header %q", line)
			}
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 8 || f[2] != "deploy" {
			t.Fatalf("org.tsv:%d malformed %q", i+1, line)
		}
		row := packagedReferenceRow{line: i + 1, project: f[0], api: f[1], component: f[3], message: f[7]}
		if _, err := fmt.Sscan(f[4]+" "+f[5]+" "+f[6], &row.rowLine, &row.rowColumn, &row.count); err != nil {
			t.Fatalf("org.tsv:%d: %v", i+1, err)
		}
		rows = append(rows, row)
	}
	return rows
}
