package sema

import (
	"fmt"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"path/filepath"
	"strings"
	"testing"
)

func TestInlineSOQLFieldTriviaNativeConformance(t *testing.T) {
	index := neighborFieldIndex()
	queries := map[string]string{

		"alias":      "SELECT a." + neighborNamespacedField + " FROM Account a",
		"comment":    "SELECT /* G5 synthetic */ " + neighborNamespacedField + " FROM Account",
		"line-break": "SELECT\n    Account." + neighborNamespacedField + "\nFROM Contact",
	}
	for _, row := range readNeighborFieldRows(t, "41") {
		variant := strings.Split(row[0], "_")[1]
		t.Run(variant+"/"+row[1], func(t *testing.T) {
			result := AnalyzeAnonymous(index, "System.debug(["+queries[variant]+"]);", row[1])
			want, location, ok := strings.Cut(strings.TrimPrefix(row[5], "compile "), " at SOQL ")
			if !ok {
				t.Fatalf("no native query position in %q", row[5])
			}
			column := strings.TrimPrefix(location, "1:")
			for _, diagnostic := range result.Diagnostics {
				message := diagnostic.Message + " " + diagnostic.NativeMessage
				if strings.Contains(message, want) && strings.Contains(message, "Row:1:Column:"+column+" ") {

					return
				}
			}
			t.Fatalf("native %s; Glade diagnostics %#v", row[5], result.Diagnostics)
		})
	}
}

func TestInlineSOQLRelationshipDiagnosticSkipsIgnoredText(t *testing.T) {
	index := neighborFieldIndex()
	depth := strings.Repeat("Parent.", 6)
	const missing = "Parent.NoSuchField__c"
	const predicatePrefix = "SELECT Id FROM Account WHERE Name = '" + missing + "' AND "
	for _, tc := range []struct {
		name, prefix, path, suffix, code string
		column                           int
	}{
		{"ordinary depth", "SELECT /* " + depth + "Name */ ", depth + "Name", " FROM Account", "GLADESEMA_QUERY_RELATIONSHIP", 9},
		{"namespaced depth after comma", "SELECT Id, /* , " + depth + neighborNamespacedField + " */ ", depth + neighborNamespacedField, " FROM Account", "GLADESEMA_QUERY_RELATIONSHIP", 13},
		{"missing parent field", predicatePrefix, missing, " = null", "GLADESEMA_QUERY_FIELD", len(predicatePrefix) + 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const start = "System.debug(["
			source := start + tc.prefix + tc.path + tc.suffix + "]);"
			result := AnalyzeAnonymous(index, source, "67.0")
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic, got %v", result.Diagnostics)
			}
			got := result.Diagnostics[0]
			wantOffset := len(start) + len(tc.prefix)
			if got.Code != tc.code || got.Range == nil || got.Range.Start.Offset != wantOffset || got.Range.End.Offset != wantOffset+len(tc.path) {
				t.Errorf("expected %s at [%d,%d), got %s at %+v", tc.code, wantOffset, wantOffset+len(tc.path), got.Code, got.Range)
			}
			if !strings.Contains(got.Message, fmt.Sprintf("Row:1:Column:%d ", tc.column)) {
				t.Errorf("expected column %d, got %q", tc.column, got.Message)
			}
		})
	}
}

func TestInlineSOQLRepeatedAliasedClauseNativeConformance(t *testing.T) {
	const capture = "../apextest/testdata/conformance/namespaced_standard_field_soql/repeated-aliased-leaves/org.tsv"
	for _, row := range reviewedCompilerTSV(t, capture, 6) {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			field := row[2]
			projection, missing := "a."+field, "a.Account."+field
			query := map[string]string{
				"Order":  "SELECT " + projection + " FROM Contact a ORDER BY " + missing,
				"Group":  "SELECT " + projection + ", COUNT(Id) FROM Contact a GROUP BY " + projection + ", " + missing,
				"Having": "SELECT " + projection + ", COUNT(Id) FROM Contact a GROUP BY " + projection + " HAVING " + projection + " != null AND " + missing + " != null",
			}[row[0]]
			shape := neighborFieldSchema()
			for i := range shape.Objects {
				obj := &shape.Objects[i]
				obj.FieldsComplete, obj.CompleteSnapshot, obj.Partial = true, true, false
				if obj.Name == "Contact" {
					obj.Fields = append(obj.Fields, schema.Field{Name: field, Type: "Text"})
				}
			}
			root := t.TempDir()
			paths := []string{filepath.Join(root, "SavedQuery.cls"), filepath.Join(root, "TestQuery.cls")}
			prefixes := []string{"public class SavedQuery { public static void run() { System.debug([", "@IsTest private class TestQuery { @IsTest static void run() { System.debug([", "System.debug(["}
			for i, path := range paths {
				writeSemaFile(t, path, prefixes[i]+query+"]); } }")
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1], ApexFiles: paths}, shape)
			index.Project.PackageFieldsNarrow = true
			saved := Analyze(index)
			for i, prefix := range prefixes {
				var items []diagnostic.Diagnostic
				if i == 2 {
					items = AnalyzeAnonymous(index, prefix+query+"]);", row[1]).Diagnostics
				} else {
					for _, d := range saved.Diagnostics {
						if d.File == paths[i] {
							items = append(items, d)
						}
					}
				}
				offset := len(prefix) + strings.Index(query, missing)
				if len(items) != 1 {
					t.Errorf("route %d: expected exactly one missing Account field, got %v", i, items)
					continue
				}
				d := items[0]
				want := "Row:1:Column:" + row[3+i] + " No such column '" + field + "' on entity 'Account'"
				if d.Code != "GLADESEMA_QUERY_FIELD" || !strings.Contains(d.Message, want) || d.Range == nil || d.Range.Start.Offset != offset || d.Range.End.Offset != offset+len(missing) {
					t.Errorf("route %d: got %s at %+v, want %s over %s at %d", i, d.Message, d.Range, want, missing, offset)
				}
			}
		})
	}
}

func TestInlineSOQLHavingIgnoresUnrelatedCompleteSnapshot(t *testing.T) {
	const prefix = "System.debug(["
	const query = "SELECT Name, COUNT(Id) FROM Account a GROUP BY Name HAVING a.Probe__c != null"
	for _, completeLead := range []bool{false, true} {
		for _, present := range []bool{false, true} {
			index := neighborFieldIndex()
			acc := &index.Objects[0]
			acc.FieldsComplete, acc.CompleteSnapshot, acc.Partial = true, true, false
			if present {
				acc.Fields = append(acc.Fields, schema.Field{Name: "Probe__c", Type: "Text"})
			}
			if completeLead {
				index.Objects = append(index.Objects, schema.Object{Name: "Lead", FieldsComplete: true, CompleteSnapshot: true})
			}
			items := AnalyzeAnonymous(index, prefix+query+"]);", "67.0").Diagnostics
			if present {
				if len(items) != 0 {
					t.Errorf("present field, Lead=%t: %v", completeLead, items)
				}
			} else if len(items) != 1 || items[0].Code != "GLADESEMA_QUERY_FIELD" || items[0].Range == nil || items[0].Range.Start.Offset != len(prefix)+strings.Index(query, "a.Probe__c") || !strings.Contains(items[0].Message, "No such column 'Probe__c' on entity 'Account'") {
				t.Errorf("absent field, Lead=%t: expected one missing Account field at HAVING operand, got %v", completeLead, items)
			}
		}
	}
}
