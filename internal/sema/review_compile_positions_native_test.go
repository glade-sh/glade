package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestReviewedIterableInstanceofNativeConformance(t *testing.T) {
	const base = "testdata/conformance/iterable-instanceof-diagnostic"
	const dir = base + "/review-positions"
	sources := reviewedCompilerSources(t, dir)
	support, err := os.ReadFile(filepath.Join(base, "anonymous-subtype-positions", "NeighborTypes.cls"))
	if err != nil {
		t.Fatal(err)
	}
	supportClasses := map[string]string{
		"NeighborTypes.cls":  string(support),
		"GladeDgTopBase.cls": "public virtual class GladeDgTopBase {}",
		"GladeDgTopLeaf.cls": "public class GladeDgTopLeaf extends GladeDgTopBase {}",
	}
	root := t.TempDir()
	var paths []string
	for name, contents := range supportClasses {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, contents)
		paths = append(paths, path)
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "60.0", ApexFiles: paths}, schema.Schema{})
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	savedSources := map[string]string{
		"Same": "same", "SameString": "same-string", "Compound": "compound",
		"CompoundSame": "compound-same", "OperandCall": "operand-call", "TopLevel": "top-level",
		"SameRecord": "same-sobject", "RecordObject": "record-object", "GenericRecord": "generic-record",
		"WidenObject": "widen-object", "WidenException": "widen-exception", "WidenNumber": "widen-number",
		"QualifiedIterable": "qualified-iterable", "Array": "array", "NestedList": "nested-list", "StringId": "string-id",
	}
	rows := reviewedCompilerTSV(t, filepath.Join(dir, "org.tsv"), 6)
	for _, row := range rows {
		// The CLI replay exercises request-local class preparation.
		if row[2] == "anonymous" && row[0] != "compound-transient" {
			t.Run(row[2]+"/"+row[1]+"/"+row[0], func(t *testing.T) {
				source := sources[row[0]]
				if source == "" {
					t.Fatal("missing anonymous source")
				}
				wantReviewedCompilerResult(t, row, AnalyzeAnonymous(index, source, row[1]).Diagnostics)
			})
		}
	}
	replayReviewedSavedCompiler(t, rows, supportClasses, func(t *testing.T, name, label string) string {
		body := sources[savedSources[label]]
		if body == "" {
			t.Fatalf("missing saved source for %s", label)
		}
		return reviewedTestClassSource(name, body)
	})
}

func TestSavedQueryWithBindsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/query-with-binds-overload-diagnostic/saved-overload-positions"
	sources := reviewedCompilerSources(t, dir)
	savedSources := map[string]string{
		"BindsEmpty": "binds-empty", "BindsEntry": "binds-variable-entry", "BindsMap": "binds-variable-map", "BindsPairs": "binds-pairs",
	}
	replayReviewedSavedCompiler(t, reviewedCompilerTSV(t, filepath.Join(dir, "org.tsv"), 6), nil, func(t *testing.T, name, label string) string {
		if label == "BindsReturn" {
			return "public class " + name + " {\n" +
				"    public List<SObject> run(String query, Map<String, Object> binds) {\n" +
				"        return Database.queryWithBinds(query, binds);\n    }\n}\n"
		}
		body := sources[savedSources[label]]
		if body == "" {
			t.Fatalf("missing saved source for %s", label)
		}
		return reviewedTestClassSource(name, body)
	})
}

func TestSavedQueryWithBindsKeepsSeparateOverloadError(t *testing.T) {
	const source = `@IsTest private class Probe {
  @IsTest static void probe() {
    List<Account> rows =
        Database.queryWithBinds('SELECT Id FROM Account WHERE Name = :name', new Map<String, Object>{'name' => 'glade-qwb'}); Database.queryWithBinds();
  }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "60.0")
	start := strings.Index(source, "queryWithBinds")
	wantRange := semaRange(source, start, start+len("queryWithBinds"))
	const native = "Method does not exist or incorrect signature: void queryWithBinds(String, Map<String,Object>) from the type Database"
	const zeroArgument = `method "probe" has invalid collection call "queryWithBinds" with 0 argument(s)`
	var nativeCount, zeroCount int
	for _, d := range result.Diagnostics {
		switch {
		case d.Code == "GLADESEMA023" && d.Message == native && d.NativeMessage == native &&
			d.Range != nil && *d.Range == *wantRange:
			nativeCount++
		case d.Code == "GLADESEMA023" && d.Message == zeroArgument && d.Range != nil &&
			d.Range.Start.Line == wantRange.Start.Line:
			zeroCount++
		default:
			t.Errorf("unexpected diagnostic: %+v", d)
		}
	}
	if nativeCount != 1 || zeroCount != 1 {
		t.Fatalf("native diagnostics=%d, zero argument diagnostics=%d, want one of each: %+v", nativeCount, zeroCount, result.Diagnostics)
	}
}

func reviewedTestClassSource(name, body string) string {
	return "@IsTest\nprivate class " + name + " {\n    @IsTest static void probe() {\n        " + body + "\n    }\n}\n"
}

func reviewedCompilerSources(t *testing.T, dir string) map[string]string {
	t.Helper()
	sources := make(map[string]string)
	for _, row := range reviewedCompilerTSV(t, filepath.Join(dir, "cases.tsv"), 2) {
		sources[row[0]] = strings.ReplaceAll(row[1], `\n`, "\n")
	}
	return sources
}

func reviewedCompilerTSV(t *testing.T, path string, columns int) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = columns
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("read %s: %d rows, %v", path, len(rows), err)
	}
	return rows[1:]
}

func replayReviewedSavedCompiler(t *testing.T, rows [][]string, support map[string]string, source func(t *testing.T, name, label string) string) {
	t.Helper()
	rowsByAPI := make(map[string][][]string)
	for _, row := range rows {
		if row[2] == "saved" {
			rowsByAPI[row[1]] = append(rowsByAPI[row[1]], row)
		}
	}
	for api, expected := range rowsByAPI {
		t.Run("saved/"+api, func(t *testing.T) {
			files := make(map[string]string)
			for name, contents := range support {
				files[name] = contents
			}
			classes := make(map[string][]string)
			for _, row := range expected {
				name := "GladeDg" + row[0] + "V" + strings.TrimSuffix(api, ".0")
				class := name + ".cls"
				if _, found := classes[class]; found {
					t.Fatalf("duplicate native row for %s", class)
				}
				files[class] = source(t, name, row[0])
				classes[class] = row
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			byFile := make(map[string][]diagnostic.Diagnostic)
			for _, d := range result.Diagnostics {
				file := filepath.Base(d.File)
				if _, ok := classes[file]; !ok && d.Severity == diagnostic.Error {
					t.Errorf("unexpected diagnostic: %+v", d)
				}
				byFile[file] = append(byFile[file], d)
			}
			for name, row := range classes {
				t.Run(row[0], func(t *testing.T) {
					wantReviewedCompilerResult(t, row, byFile[name])
				})
			}
		})
	}
}

func wantReviewedCompilerResult(t *testing.T, row []string, diagnostics []diagnostic.Diagnostic) {
	t.Helper()
	var got []string
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		if d.Range == nil || d.NativeMessage == "" {
			t.Fatalf("missing native diagnostic text or position: %+v", d)
		}
		got = append(got, fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, d.NativeMessage))
	}
	if row[5] == "compiled" {
		if len(got) != 0 {
			t.Fatalf("native compiled, got %q", got)
		}
		return
	}
	line, lineErr := strconv.Atoi(row[3])
	column, columnErr := strconv.Atoi(row[4])
	want := fmt.Sprintf("%d:%d %s", line, column, row[5])
	if lineErr != nil || columnErr != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("native %q, got %q", want, got)
	}
}
