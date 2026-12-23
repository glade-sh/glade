package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestStandardFieldPolicyOrderManagementNativeConstructorRoutes(t *testing.T) {
	const dir = "testdata/conformance/standard_field_policy_combinations"
	raw, err := os.ReadFile(filepath.Join(dir, "observations.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		API, Profile, Route, Case, Source string
		ClassName                         string `json:"class_name"`
		SourceSHA                         string `json:"source_sha256"`
		Compiled                          bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, row := range rows {
		if row.Profile != "order-management" || row.Case == "fields" {
			continue
		}
		count++
		t.Run(row.API+"/"+row.Route+"/"+row.Case, func(t *testing.T) {
			digest := sha256.Sum256([]byte(row.Source))
			if hex.EncodeToString(digest[:]) != row.SourceSHA {
				t.Fatal("native source changed")
			}
			root := t.TempDir()
			definition, err := os.ReadFile(filepath.Join(dir, "order-management-definition.json"))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row.API+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			if row.Route != "anonymous" {
				path := filepath.Join(root, "force-app/main/default/classes", row.ClassName+".cls")
				writeFile(t, path, row.Source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row.API+"</apiVersion></ApexClass>")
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
			if row.Route == "test-runner" {
				run := Run(index, Options{SelectedClasses: []string{row.ClassName}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
					t.Fatalf("native constructor passed; Glade %+v", run.Summary())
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
			if _, err := runner.execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
	const want = 19 * 2 * 3
	if count != want {
		t.Fatalf("constructor route matrix=%d, want %d", count, want)
	}
}

func TestStandardFieldPolicyCombinationNativeEvidence(t *testing.T) {
	const dir = "testdata/conformance/standard_field_policy_combinations"
	raw, err := os.ReadFile(filepath.Join(dir, "observations.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		API, Profile, Route, Case, Source, Observation string
		Compiled                                       bool
		SourceSHA                                      string `json:"source_sha256"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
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
	const observations = 54 + 17*(4*3+9)
	if len(rows) != observations || len(table) != observations+1 {
		t.Fatalf("native observations=%d TSV rows=%d, want %d and header", len(rows), len(table), observations)
	}
	seen := map[string]bool{}
	for i, row := range rows {
		key := strings.Join([]string{row.Profile, row.API, row.Route, row.Case}, "/")
		if seen[key] {
			t.Fatalf("duplicate native route %s", key)
		}
		seen[key] = true
		digest := sha256.Sum256([]byte(row.Source))
		if hex.EncodeToString(digest[:]) != row.SourceSHA {
			t.Fatalf("native source changed: %s", key)
		}
		want := []string{row.API, row.Profile, row.Route, row.Case, strconv.FormatBool(row.Compiled), row.Observation, row.SourceSHA}
		if strings.Join(table[i+1], "\t") != strings.Join(want, "\t") {
			t.Fatalf("native TSV differs: %s", key)
		}
	}
	for _, profile := range []string{"order-management", "person-address", "health-cloud", "neither", "quotes-only", "orders-only", "quotes-and-orders"} {
		for version := 50; version <= 68; version++ {
			switch profile {
			case "person-address", "health-cloud":
				if version != 62 && version != 67 {
					continue
				}
			}
			api := fmt.Sprintf("%d.0", version)
			cases := []string{"fields"}
			if profile == "order-management" {
				cases = append(cases, "constructor", "missing-constructor")
			}
			for _, route := range []string{"anonymous", "named", "test-runner"} {
				for _, name := range cases {
					key := strings.Join([]string{profile, api, route, name}, "/")
					if !seen[key] {
						t.Fatalf("missing %s", key)
					}
				}
			}
		}
	}
}

func TestStandardFieldPolicyCombinationNativeFieldRoutes(t *testing.T) {
	const dir = "testdata/conformance/standard_field_policy_combinations"
	type observation struct {
		API, Profile, Route, Case, Source, Observation string
		Compiled                                       bool
		ClassName                                      string `json:"class_name"`
	}
	var rows []observation
	if err := json.Unmarshal([]byte(readTestFile(t, filepath.Join(dir, "observations.json"))), &rows); err != nil {
		t.Fatal(err)
	}
	type shape struct{ profile, api string }
	byShape := map[shape]map[string]observation{}
	for _, row := range rows {
		if row.Case != "fields" {
			continue
		}
		switch row.Profile {
		case "neither", "quotes-only", "orders-only", "quotes-and-orders", "order-management":
		default:
			continue
		}
		key := shape{row.Profile, row.API}
		if byShape[key] == nil {
			byShape[key] = map[string]observation{}
		}
		byShape[key][row.Route] = row
	}
	keys := make([]shape, 0, len(byShape))
	for key := range byShape {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b shape) int {
		if a.profile != b.profile {
			return strings.Compare(a.profile, b.profile)
		}
		return strings.Compare(a.api, b.api)
	})
	for _, key := range keys {
		routes := byShape[key]
		run := func(t *testing.T, root, scratchProfile string) {
			definition := readTestFile(t, filepath.Join(dir, scratchProfile+"-definition.json"))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+key.api+`"}`)
			for _, route := range []string{"named", "test-runner"} {
				row := routes[route]
				if row.ClassName == "" || !row.Compiled {
					t.Fatalf("expected a compiled native field probe for %s", route)
				}
				path := filepath.Join(root, "force-app/main/default/classes", row.ClassName+".cls")
				writeFile(t, path, row.Source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+key.api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			for _, route := range []string{"anonymous", "named", "test-runner"} {
				row := routes[route]
				t.Run(route, func(t *testing.T) {
					var msg string
					switch route {
					case "anonymous":
						msg = runAnonymousRouteProbe(t, index, key.api, row.Source)
					case "named":
						msg = runAnonymousRouteProbe(t, index, key.api, "System.assert(false,'OBSERVED|'+"+row.ClassName+".observe());")
					case "test-runner":
						msg = runIsTestRouteProbe(t, index, row.ClassName, "sample")
					}
					_, actual, found := strings.Cut(msg, "OBSERVED|")
					var got, want map[string]bool
					if !found || json.Unmarshal([]byte(actual), &got) != nil || json.Unmarshal([]byte(row.Observation), &want) != nil || !maps.Equal(got, want) {
						t.Fatalf("native %s, Glade %s", row.Observation, msg)
					}
				})
			}
		}
		t.Run(key.profile+"/"+key.api, func(t *testing.T) { run(t, t.TempDir(), key.profile) })
		if key != (shape{"quotes-and-orders", "62.0"}) {
			continue
		}
		t.Run(key.profile+"/"+key.api+"/deployed-enables", func(t *testing.T) {
			root := t.TempDir()
			for name, setting := range map[string]string{"Quote": "enableQuote", "Order": "enableOrders"} {
				file := filepath.Join("main/default/settings", name+".settings-meta.xml")
				set := func(source, value string) {
					writeFile(t, filepath.Join(root, source, file), "<"+name+"Settings><"+setting+">"+value+"</"+setting+"></"+name+"Settings>")
				}
				set("force-app", "true")
				set("zzz-examples", "false")
			}
			run(t, root, "neither")
		})
		for name, setting := range map[string]string{"Quote": "enableQuote", "Order": "enableOrders"} {
			for _, placement := range []string{"outside-package", "forceignored"} {
				t.Run(key.profile+"/"+key.api+"/"+name+"/"+placement, func(t *testing.T) {
					root := t.TempDir()
					source := "examples"
					if placement == "forceignored" {
						source = "force-app"
						writeFile(t, filepath.Join(root, ".forceignore"), name+".settings-meta.xml\n")
					}
					path := filepath.Join(root, source, "main/default/settings", name+".settings-meta.xml")
					writeFile(t, path, "<"+name+"Settings><"+setting+">false</"+setting+"></"+name+"Settings>")
					run(t, root, key.profile)
				})
			}
		}
	}
}
