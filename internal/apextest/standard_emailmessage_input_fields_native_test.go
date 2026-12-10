package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

type emailMessageNativeRow struct {
	API, Case, Route, Source, Message string
	ClassName                         string `json:"class_name"`
	SourceSHA                         string `json:"source_sha256"`
	Compiled, Success                 bool
}

func TestStandardEmailMessageInputNativeProjectRoutes(t *testing.T) {
	const dir = "testdata/conformance/standard_emailmessage_input_fields"
	raw, err := os.ReadFile(filepath.Join(dir, "observations.json"))
	if err != nil {
		t.Fatal(err)
	}
	type observation = emailMessageNativeRow
	var rows []observation
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 30 {
		t.Fatalf("native route matrix=%d, want 30", len(rows))
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	table, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	baseRows := make(map[string]observation)
	templates := make(map[string]observation)
	for _, row := range rows {
		key := row.Case + "/" + row.Route
		baseRows[row.API+"/"+key] = row
		if row.API == "62.0" {
			templates[key] = row
		}
	}
	const firstAPI, lastAPI = 50, 68
	if want := (lastAPI-firstAPI+1)*len(templates) + 1; len(table) != want {
		t.Fatalf("native TSV has %d rows, want %d", len(table), want)
	}
	seen := make(map[string]bool)
	for _, cell := range table[1:] {
		api, caseID, route := cell[0], cell[1], cell[2]
		key := strings.Join(cell[:3], "/")
		version, ok := strings.CutSuffix(api, ".0")
		major, err := strconv.Atoi(version)
		if !ok || err != nil || major < firstAPI || major > lastAPI || seen[key] {
			t.Fatalf("unexpected native cell %s", key)
		}
		seen[key] = true
		if original, ok := baseRows[key]; ok {
			if cell[3] != strconv.FormatBool(original.Compiled) || cell[4] != strconv.FormatBool(original.Success) ||
				cell[5] != original.Message || cell[6] != original.SourceSHA {
				t.Fatalf("native TSV differs from original source evidence for %s", key)
			}
			continue
		}
		row, ok := templates[caseID+"/"+route]
		if !ok {
			t.Fatalf("missing source template for %s", key)
		}
		row.API, row.Message, row.SourceSHA = api, cell[5], cell[6]
		row.Compiled, err = strconv.ParseBool(cell[3])
		if err != nil {
			t.Fatal(err)
		}
		row.Success, err = strconv.ParseBool(cell[4])
		if err != nil {
			t.Fatal(err)
		}
		if row.ClassName != "" {
			name := strings.Replace(row.ClassName, "EmailInput62", "EmailInput"+version, 1)
			row.Source = strings.ReplaceAll(row.Source, row.ClassName, name)
			row.ClassName = name
		}
		rows = append(rows, row)
	}
	for _, row := range rows {
		t.Run(row.API+"/"+row.Route+"/"+row.Case, func(t *testing.T) {
			digest := sha256.Sum256([]byte(row.Source))
			if hex.EncodeToString(digest[:]) != row.SourceSHA {
				t.Fatal("native source changed")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row.API+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			if row.Route != "anonymous" {
				p := filepath.Join(root, "force-app/main/default/classes", row.ClassName+".cls")
				writeFile(t, p, row.Source)
				writeFile(t, p+"-meta.xml", "<ApexClass><apiVersion>"+row.API+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if row.Route == "anonymous" {
				analysis = sema.AnalyzeAnonymous(index, row.Source, row.API)
			}
			if got := !index.HasErrors() && !analysis.HasErrors(); got != row.Compiled {
				t.Fatalf("native compiled=%t; Glade=%t: %v %v", row.Compiled, got, index.Diagnostics, analysis.Diagnostics)
			}
			if !row.Compiled {
				return
			}
			if !row.Success {
				if (row.API != "67.0" && row.API != "68.0") || !strings.Contains(row.Message, "FIELD_INTEGRITY_EXCEPTION") {
					t.Fatal("unexpected native DML carry")
				}
			}
			if row.Route == "test-runner" {
				run := Run(index, Options{SelectedClasses: []string{row.ClassName}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one executed test; Glade %+v", run.Summary())
				}
				if !row.Success {
					if row.API == "68.0" {
						problem := run.Suites[0].Cases[0].Problem
						_, detail, _ := strings.Cut(row.Message, "FIELD_INTEGRITY_EXCEPTION, ")
						if problem == nil || detail == "" || !strings.Contains(problem.Message, detail) {
							t.Fatalf("native %q; Glade %v", row.Message, problem)
						}
					}
					t.Logf("native typed DML carry: %s; local runner problem=%v", row.Message, run.Suites[0].Cases[0].Problem)
					return
				}
				if run.Suites[0].Cases[0].Problem != nil {
					t.Fatalf("native pass; Glade %+v", run.Summary())
				}
				return
			}
			source := row.Source
			if row.Route == "named" {
				source = row.ClassName + ".sample();"
			}
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row.API})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			_, err = runner.execute(program)
			if !row.Success {
				if row.API == "68.0" {
					_, detail, _ := strings.Cut(row.Message, "FIELD_INTEGRITY_EXCEPTION, ")
					if err == nil || detail == "" || !strings.Contains(err.Error(), detail) {
						t.Fatalf("native %q; Glade %v", row.Message, err)
					}
				}
				t.Logf("native typed DML carry: %s; local execution error=%v", row.Message, err)
				return
			}
			if err != nil {
				t.Fatalf("native success; Glade %s", strings.TrimSpace(err.Error()))
			}
		})
	}
}

func TestStandardEmailMessageTypedDMLNativeVersions(t *testing.T) {
	const dir = "testdata/conformance/standard_emailmessage_input_fields/typed_dml_versions"
	raw, err := os.ReadFile(filepath.Join(dir, "observations.json"))
	if err != nil {
		t.Fatal(err)
	}
	var originals []emailMessageNativeRow
	if err := json.Unmarshal(raw, &originals); err != nil {
		t.Fatal(err)
	}
	templates := map[string]emailMessageNativeRow{}
	for _, row := range originals {
		if row.API == "62.0" {
			templates[row.Case+"/"+row.Route] = row
		}
	}
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, fields := range readObservationTable(t, filepath.Join(dir, "org.tsv")) {
		if len(fields) != 7 {
			t.Fatalf("invalid typed EmailMessage native row: %q", fields)
		}
		api, key := fields[0], fields[1]+"/"+fields[2]
		row, exists := templates[key]
		if !exists || seen[api+"/"+key] {
			t.Fatalf("invalid or repeated native cell %s/%s", api, key)
		}
		seen[api+"/"+key] = true
		counts[api]++
		if row.ClassName != "" {
			name := strings.Replace(row.ClassName, "62", strings.TrimSuffix(api, ".0"), 1)
			row.Source = strings.ReplaceAll(row.Source, row.ClassName, name)
			row.ClassName = name
		}
		row.API, row.Compiled, row.Success, row.Message, row.SourceSHA = api, fields[3] == "true", fields[4] == "true", fields[5], fields[6]
		t.Run(api+"/"+key, func(t *testing.T) {
			replayEmailMessageNativeRow(t, row, true)
		})
	}
	for _, api := range conformanceAPIs50Through68() {
		want := 9
		if api >= "63.0" && api <= "66.0" {
			want = 4
		}
		if counts[api] != want {
			t.Errorf("API %s: %d native cells, want %d", api, counts[api], want)
		}
	}
}

func replayEmailMessageNativeRow(t *testing.T, row emailMessageNativeRow, strict bool) {
	t.Helper()
	digest := sha256.Sum256([]byte(row.Source))
	if hex.EncodeToString(digest[:]) != row.SourceSHA {
		t.Fatal("native source changed")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row.API+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	if row.Route != "anonymous" {
		p := filepath.Join(root, "force-app/main/default/classes", row.ClassName+".cls")
		writeFile(t, p, row.Source)
		writeFile(t, p+"-meta.xml", "<ApexClass><apiVersion>"+row.API+"</apiVersion></ApexClass>")
	}
	index := loadTestIndex(t, root)
	analysis := sema.Analyze(index)
	if row.Route == "anonymous" {
		analysis = sema.AnalyzeAnonymous(index, row.Source, row.API)
	}
	if got := !index.HasErrors() && !analysis.HasErrors(); got != row.Compiled {
		t.Fatalf("native compiled=%t; Glade=%t: %v %v", row.Compiled, got, index.Diagnostics, analysis.Diagnostics)
	}
	if !row.Compiled {
		return
	}
	if !row.Success && !strict {
		if row.API != "67.0" || !strings.Contains(row.Message, "FIELD_INTEGRITY_EXCEPTION") {
			t.Fatal("unexpected native DML carry")
		}
	}
	if row.Route == "test-runner" {
		run := Run(index, Options{SelectedClasses: []string{row.ClassName}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("expected one executed test; Glade %+v", run.Summary())
		}
		if !row.Success {
			problem := run.Suites[0].Cases[0].Problem
			if !strict {
				t.Logf("native typed DML carry: %s; local runner problem=%v", row.Message, problem)
			} else if problem == nil || flowRefsExceptionType(problem.Type)+": "+problem.Message != row.Message {
				t.Fatalf("native failure %q; Glade %+v", row.Message, problem)
			}
			return
		}
		if run.Suites[0].Cases[0].Problem != nil {
			t.Fatalf("native pass; Glade %+v", run.Summary())
		}
		return
	}
	source := row.Source
	if row.Route == "named" {
		source = row.ClassName + ".sample();"
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row.API})
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	_, err = runner.execute(program)
	if !row.Success {
		var runtimeErr *vm.RuntimeError
		if !strict {
			t.Logf("native typed DML carry: %s; local execution error=%v", row.Message, err)
		} else if !errors.As(err, &runtimeErr) || flowRefsExceptionType(runtimeErr.Type)+": "+runtimeErr.ExceptionMessage() != row.Message {
			t.Fatalf("native failure %q; Glade %v", row.Message, err)
		}
		return
	}
	if err != nil {
		t.Fatalf("native success; Glade %s", strings.TrimSpace(err.Error()))
	}
}
