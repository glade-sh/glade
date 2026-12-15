package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestR6FlowAssignmentActiveNativeCompileBoundary(t *testing.T) {
	const fixture = "../dml/testdata/r6flow_assignment_active"
	table, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer table.Close()
	reader := csv.NewReader(table)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	anonymous, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	testClass, err := os.ReadFile(filepath.Join(fixture, "test.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rejected := make(map[[2]string]bool)
	for _, row := range rows[1:] {
		// The whole source compiles or fails before any of its three cases run.
		// A saved test class reports its compile failure as DEPLOY_ERROR.
		rejected[[2]string{row[0], row[1]}] = row[3] == "COMPILE_ERROR" || row[3] == "DEPLOY_ERROR"
	}
	for key, wantError := range rejected {
		api, route := key[0], key[1]
		t.Run(strings.Join(key[:], "/"), func(t *testing.T) {
			root := t.TempDir()
			writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			dir := filepath.Join(root, "force-app/main/default/classes")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if route == "isTest" {
				writeSemaFile(t, filepath.Join(dir, "R6ActiveTest.cls"), string(testClass))
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			idx := typesys.Build(p, s)
			var result Result
			switch route {
			case "anonymous":
				result = AnalyzeAnonymous(idx, string(anonymous), api)
			case "isTest":
				result = Analyze(idx)
			default:
				t.Fatalf("unknown native route %q", route)
			}
			if (idx.HasErrors() || result.HasErrors()) != wantError {
				t.Fatalf("native compile rejected=%t; Glade index=%v diagnostics=%v", wantError, idx.Diagnostics, result.Diagnostics)
			}
		})
	}
}
