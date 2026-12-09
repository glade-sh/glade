package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestReceiverChainNativeConformance(t *testing.T) {
	const table = "../apextest/testdata/conformance/g2p_receiver_chains/org.tsv"
	const provenance = "internal/apextest/testdata/conformance/g2p_receiver_chains/org.tsv"
	file, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := []string{"case", "api", "route", "source", "compiled", "line", "column", "diagnostic"}
	if len(rows) == 0 || !slices.Equal(rows[0], header) {
		t.Fatal("receiver chain oracle has an invalid header")
	}
	expected := make(map[[3]string]bool)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, probe := range []string{"DateTimeFirst", "DateTimeStandalone", "ObjectFirst", "ObjectStandalone"} {
			for _, route := range []string{"anonymous", "named", "istest"} {
				expected[[3]string{probe, api, route}] = true
			}
		}
	}
	for i, row := range rows[1:] {
		probe, api, route := row[0], row[1], row[2]
		key := [3]string{probe, api, route}
		if !expected[key] {
			t.Fatalf("duplicate or unexpected row %q at %s:%d", key, table, i+2)
		}
		delete(expected, key)
		t.Run(strings.Join(key[:], "/"), func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", probe, provenance, i+2, route, api)
			dir := filepath.Dir(table)
			path := filepath.Join(dir, row[3])
			var result Result
			if route == "anonymous" {
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				result = AnalyzeAnonymous(typesys.Index{}, string(body), api)
			} else {
				idx := typesys.Build(project.Project{Root: dir, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				if idx.HasErrors() {
					t.Fatalf("index failed: %+v", idx.Diagnostics)
				}
				result = Analyze(idx)
			}
			var errors []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			switch row[4] {
			case "true":
				if len(errors) != 0 || row[5] != "" || row[6] != "" || row[7] != "" {
					t.Fatalf("native accepted, local errors %v, captured diagnostic fields %q", errors, row[5:])
				}
			case "false":
				if len(errors) != 1 || !errors[0].HasNativeTokenRange || errors[0].Range == nil || errors[0].NativeMessage != row[7] || row[7] == "" {
					t.Fatalf("want one native diagnostic %q at %s:%s, got %+v", row[7], row[5], row[6], errors)
				}
				pos := errors[0].Range.Start
				if strconv.Itoa(pos.Line) != row[5] || strconv.Itoa(pos.Column) != row[6] {
					t.Fatalf("diagnostic at %d:%d, native at %s:%s", pos.Line, pos.Column, row[5], row[6])
				}
			default:
				t.Fatalf("unexpected native compile flag %q", row[4])
			}
		})
	}
	if len(expected) != 0 {
		t.Fatalf("missing native receiver observations: %v", expected)
	}
}

func TestObjectFieldAssignmentPointsToRejectedToken(t *testing.T) {
	const declaration = "Account account = new Account(Name = 'A');\n"
	for _, probe := range []struct {
		name        string
		body        string
		firstColumn int
	}{
		{"statement", "((Object) account.Name).Name = 'B';", 25},
		{"expression", "String value = (((Object) account.Name).Name = 'B');", 41},
	} {
		t.Run(probe.name, func(t *testing.T) {
			result := AnalyzeAnonymous(typesys.Index{}, declaration+probe.body, "62.0")
			if len(result.Diagnostics) != 1 {
				t.Fatalf("want one diagnostic, got %+v", result.Diagnostics)
			}
			d := result.Diagnostics[0]
			if d.Severity != diagnostic.Error || d.NativeMessage != "Variable does not exist: Name" ||
				!d.HasNativeTokenRange || d.Range == nil || d.Range.Start.Line != 2 ||
				d.Range.Start.Column != probe.firstColumn || d.Range.End.Column != probe.firstColumn+len("Name") {
				t.Fatalf("want the rejected Name at 2:%d, got %+v (range %+v)", probe.firstColumn, d, d.Range)
			}
		})
		t.Run(probe.name+"/accepted", func(t *testing.T) {
			body := strings.Replace(probe.body, "(Object) account.Name", "(Account) account", 1)
			result := AnalyzeAnonymous(typesys.Index{}, declaration+body, "62.0")
			if len(result.Diagnostics) != 0 {
				t.Fatalf("want the Account field assignment accepted, got %+v", result.Diagnostics)
			}
		})
	}
}
