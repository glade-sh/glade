package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestQueryWithBindsDiagnosticNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/query_with_binds_diagnostic"
	oracle, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer oracle.Close()
	reader := csv.NewReader(oracle)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("read G2-24 native rows: %v, %v", rows, err)
	}
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(dir, "24-expanded.apex"))
			if err != nil {
				t.Fatal(err)
			}
			checkQueryWithBindsDiagnostic(t, row[1], string(body), strings.TrimPrefix(row[5], "compile error: "))
		})
	}
	t.Run("inner call without wrapper", func(t *testing.T) {
		body, err := os.ReadFile(filepath.Join(dir, "24-inner.apex"))
		if err != nil {
			t.Fatal(err)
		}
		checkQueryWithBindsDiagnostic(t, "68.0", string(body), "3:138 Method does not exist or incorrect signature: void queryWithBinds(String, Map<String,Object>) from the type Database")
	})
}

func checkQueryWithBindsDiagnostic(t *testing.T, api, body, want string) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "BindDiagnostic.cls")
	source := "@IsTest private class BindDiagnostic {\n    @IsTest static void verify() {\n"
	for _, line := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		source += "        " + line + "\n"
	}
	writeSemaFile(t, path, source+"    }\n}\n")
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
	result := Analyze(index)
	var got []string
	for _, item := range result.Diagnostics {
		if item.Severity != diagnostic.Error {
			continue
		}
		message := item.NativeMessage
		if message == "" {
			message = item.Message
		}
		got = append(got, fmt.Sprintf("%d:%d %s", item.Range.Start.Line, item.Range.Start.Column, message))
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("compile errors = %q, want %q", got, want)
	}
}
