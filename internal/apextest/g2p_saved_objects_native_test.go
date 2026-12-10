package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

type g244Observation struct {
	Diagnostics []struct {
		Problem      string
		Line, Column int
	}
	Value            json.RawMessage
	Outcome, Message string
}

type g244ObjectRow struct {
	class, method, route, citation string
	want                           g244Observation
}

func TestG244SavedObjectNativeConformance(t *testing.T) {
	t.Run("commerce-declaration-ledger", func(t *testing.T) {
		for file, classColumn := range map[string]int{"cases.tsv": 4, "org.tsv": 3} {
			data, err := os.ReadFile(filepath.Join("testdata/conformance/g2p_commerce_objects", file))
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				cols := strings.Split(line, "\t")
				if len(cols) > classColumn && strings.HasPrefix(cols[classColumn], "G244CartDecl") {
					count++
					if cols[0] != "1176" {
						t.Errorf("%s:%d: %s has ledger row %s, want 1176", file, i+1, cols[classColumn], cols[0])
					}
				}
			}
			if count != 3*19 {
				t.Errorf("%s: got %d Commerce declarations and controls, want 57", file, count)
			}
		}
	})
	dirs, err := filepath.Glob("testdata/conformance/g2p_*_objects")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("object conformance directories: %v %v", dirs, err)
	}
	for _, dir := range dirs {
		file := filepath.Join(dir, "org.tsv")
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var sources map[string]string
		templates, err := os.ReadFile(filepath.Join(dir, "sources.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(templates, &sources); err != nil {
			t.Fatal(err)
		}
		shape, err := os.ReadFile(filepath.Join(dir, "shape.json"))
		if err != nil {
			t.Fatal(err)
		}
		byVersion := make(map[string][]g244ObjectRow)
		for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
			if i == 0 {
				continue
			}
			cols := strings.Split(line, "\t")
			if len(cols) != 6 {
				t.Fatalf("%s:%d columns=%d", file, i+1, len(cols))
			}
			row := g244ObjectRow{class: cols[3], method: cols[4], route: cols[2]}
			row.citation = fmt.Sprintf("NATIVE %s%s internal/apextest/%s:%d %s %s", row.class, row.method, file, i+1, row.route, cols[1])
			if err := json.Unmarshal([]byte(cols[5]), &row.want); err != nil {
				t.Fatalf("%s: %v", row.citation, err)
			}
			byVersion[cols[1]] = append(byVersion[cols[1]], row)
		}
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			rows := byVersion[api]
			if len(rows) == 0 {
				t.Fatalf("%s: missing API %s", file, api)
			}
			t.Run(filepath.Base(dir)+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
				writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), string(shape))
				classes := filepath.Join(root, "force-app/main/default/classes")
				var selected []string
				for _, row := range rows {
					switch row.route {
					case "saved-compile":
						key := strings.TrimSuffix(strings.TrimPrefix(row.class, "G244"), fmt.Sprint(major))
						source, found := sources[key]
						if !found {
							t.Fatalf("%s: missing source", row.citation)
						}
						path := filepath.Join(classes, row.class+".cls")
						writeFile(t, path, strings.ReplaceAll(source, "{CLASS}", row.class))
						writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
					case "named-test":
						if !slices.Contains(selected, row.class) {
							selected = append(selected, row.class)
						}
					default:
						t.Fatalf("%s: unknown route", row.citation)
					}
				}
				index := loadTestIndex(t, root)
				byClass := map[string][]testreport.CompileProblem{}
				for _, d := range sema.Analyze(index).Diagnostics {
					if d.Severity != diagnostic.Error {
						continue
					}
					class := strings.TrimSuffix(filepath.Base(d.File), ".cls")
					msg := d.NativeMessage
					if msg == "" {
						msg = d.Message
					}
					var pos diagnostic.Position
					if d.Range != nil {
						pos = d.Range.Start
					}
					if d.NativePosition != nil {
						pos = *d.NativePosition
					}
					if d.NativeLine != nil {
						pos.Line = *d.NativeLine
					}
					byClass[class] = append(byClass[class], testreport.CompileProblem{Line: pos.Line, Column: pos.Column, Message: msg})
				}
				cases := make(map[string]testreport.Case)
				if len(selected) > 0 {
					run := Run(index, Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
					for _, suite := range run.Suites {
						for _, c := range suite.Cases {
							cases[c.ClassName+"."+c.MethodName] = c
						}
					}
				}
				for _, row := range rows {
					if row.route == "saved-compile" {
						var want []testreport.CompileProblem
						for _, d := range row.want.Diagnostics {
							want = append(want, testreport.CompileProblem{Line: d.Line, Column: d.Column, Message: d.Problem})
						}
						if got := byClass[row.class]; !slices.Equal(want, got) {
							t.Errorf("%s\n native %v\n Glade  %v", row.citation, want, got)
						}
						continue
					}
					c, ok := cases[row.class+"."+row.method]
					if !ok {
						t.Errorf("%s: missing named result", row.citation)
						continue
					}
					message := ""
					if c.Problem != nil {
						message = c.Problem.Type + ": " + c.Problem.NativeResultMessage()
					}
					if row.want.Value == nil {
						status := "Fail"
						if c.Status == testreport.StatusPass {
							status = "Pass"
						}
						if status != row.want.Outcome || message != row.want.Message {
							t.Errorf("%s: native %q %q; Glade %q %q", row.citation, row.want.Outcome, row.want.Message, status, message)
						}
						continue
					}
					var got, want any
					const prefix = "System.AssertException: Assertion Failed: G244OBS="
					payload, ok := strings.CutPrefix(message, prefix)
					if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal(row.want.Value, &want) != nil || !reflect.DeepEqual(got, want) {
						t.Errorf("%s: native %s; Glade %q", row.citation, row.want.Value, message)
					}
				}
			})
		}
	}
}

func TestPrivacyFieldTokenSpellings(t *testing.T) {
	for _, expr := range []string{
		"PrivacyRTBFRequest.%s.getDescribe()",
		"SObjectType.PrivacyRTBFRequest.fields.%s",
		"Schema.PrivacyRTBFRequest.%s",
		"Schema.SObjectType.PrivacyRTBFRequest.fields.%s.getName()",
		"SObjectType.PrivacyRTBFRequest.fields.%s.getName()",
	} {
		t.Run(expr, func(t *testing.T) {
			source := "@IsTest private class PrivacyProbe { @IsTest static void probe() {\nObject present = " +
				fmt.Sprintf(expr, "PolicyNameId") + ";\nObject absent = " + fmt.Sprintf(expr, "RecordTypeId") + ";\n} }"
			index := standardObjectShapeProject(t, "67.0", []string{}, map[string]string{"PrivacyProbe": source})
			var errors []diagnostic.Diagnostic
			for _, d := range sema.Analyze(index).Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if len(errors) != 1 || errors[0].NativeMessage != "Variable does not exist: RecordTypeId" ||
				errors[0].Range == nil || errors[0].Range.Start.Line != 3 {
				t.Fatalf("expected one missing-field diagnostic on line 3, got %v", errors)
			}
		})
	}
}
