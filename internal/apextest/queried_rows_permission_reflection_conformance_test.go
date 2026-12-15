package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

type savedObservation struct {
	class, method, route, stage, value, citation string
}

func TestSavedRowPermissionAndReflectionObservations(t *testing.T) {
	for _, family := range []string{"g2p_queried_datetime", "g2p_permission_inventory", "g2p_permission_tokens", "g2p_permission_queries", "g2p_any_reflection", "g2p_populated_permissions"} {
		dir := filepath.Join("testdata", "conformance", family)
		path := filepath.Join(dir, "org.tsv")
		byVersion := make(map[string][]savedObservation)
		for line, row := range tier2NativeRows(t, path) {
			if len(row) != 5 {
				t.Fatalf("invalid observation in %s, row %d", path, line+2)
			}
			if !strings.HasPrefix(row[2], "istest") && row[2] != "testsetup" {
				continue
			}
			class, method, _ := strings.Cut(row[0], ".")
			citation := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", row[0], path, line+2, row[2], row[1])
			byVersion[row[1]] = append(byVersion[row[1]], savedObservation{class, method, row[2], row[3], row[4], citation})
		}
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			rows := byVersion[api]
			if len(rows) == 0 {
				t.Fatalf("%s missing API %s", path, api)
			}
			t.Run(family+"/"+api, func(t *testing.T) {
				if family == "g2p_permission_queries" {
					for _, method := range []string{"orderByName", "orderByFlag", "orderByUnknown", "projectFlag"} {
						if !slices.ContainsFunc(rows, func(row savedObservation) bool {
							return row.class == "StandalonePermissionOrder" && row.method == method
						}) {
							t.Fatalf("%s has no native result for StandalonePermissionOrder.%s at %s", path, method, api)
						}
					}
				}
				replaySavedObservations(t, dir, api, rows)
			})
		}
	}
}

func replaySavedObservations(t *testing.T, dir, api string, rows []savedObservation) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	target := filepath.Join(root, "force-app/main/default")
	if _, err := os.Stat(filepath.Join(dir, "metadata")); err == nil {
		if err := os.CopyFS(target, os.DirFS(filepath.Join(dir, "metadata"))); err != nil {
			t.Fatal(err)
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	classes := tier2ProbeClasses(t, dir)
	if api != "68.0" {
		delete(classes, "InventoryDetails")
	}
	if filepath.Base(dir) == "g2p_permission_inventory" && api == "68.0" {
		// Native ran the inventory with the valid direct-token classes deployed.
		tokens := tier2ProbeClasses(t, filepath.Join(filepath.Dir(dir), "g2p_permission_tokens"))
		for _, name := range []string{"TokenProfileRetired", "TokenPermissionSetRetired"} {
			classes[name] = tokens[name]
		}
	}
	for name, source := range classes {
		path := filepath.Join(target, "classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	index := loadTestIndex(t, root)
	var selected []string
	checkDeploy := false
	selectedSet := map[string]bool{}
	for _, row := range rows {
		if row.stage == "deploy" {
			checkDeploy = true
			continue
		}
		if !selectedSet[row.class] {
			selectedSet[row.class] = true
			selected = append(selected, row.class)
		}
	}
	diagnostics := map[string][]string{}
	if checkDeploy {
		for _, diag := range sema.Analyze(index).Diagnostics {
			if string(diag.Severity) != "error" {
				continue
			}
			name := strings.TrimSuffix(filepath.Base(diag.File), ".cls")
			text := diag.NativeMessage
			if text == "" {
				text = diag.Message
			}
			diagnostics[name] = append(diagnostics[name], text)
		}
	}
	results := map[string]testreport.Case{}
	if len(selected) > 0 {
		run := Run(index, Options{SelectedClasses: selected, Parallelism: 1, NoDiskCache: true})
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				results[c.ClassName+"."+c.MethodName] = c
			}
		}
	}
	for _, row := range rows {
		t.Run(row.class+"."+row.method, func(t *testing.T) {
			t.Log(row.citation)
			if row.stage == "deploy" {
				got := strings.Join(diagnostics[row.class], " | ")
				if got != row.value {
					t.Errorf("deploy diagnostic = %q, want %q", got, row.value)
				}
				return
			}
			if errs := diagnostics[row.class]; len(errs) != 0 {
				t.Fatalf("accepted native class has deployment diagnostics: %v", errs)
			}
			if row.route == "testsetup" && row.method == "seed" {
				// The observer reads the record inserted by the setup method.
				observed := results[row.class+".observe"]
				if row.stage != "Pass" || observed.Problem == nil || !strings.Contains(observed.Problem.Message, "OBS|Profile=") {
					t.Error("setup did not produce the captured inventory")
				}
				return
			}
			c, ok := results[row.class+"."+row.method]
			if !ok {
				t.Fatal("saved method was not executed")
			}
			if row.stage == "assertion-payload" {
				if c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Status != testreport.StatusFail {
					t.Fatal("expected native assertion observation")
				}
				payload, ok := strings.CutPrefix(c.Problem.Message, "Assertion Failed: DETAIL|")
				if !ok || payload != row.value {
					t.Errorf("field values = %q, want %q", payload, row.value)
				}
				return
			}
			var msg string
			if c.Problem != nil {
				msg = c.Problem.Type + ": " + c.Problem.Message
			}
			nativeStatus, known := map[string]testreport.Status{"Pass": testreport.StatusPass, "Fail": testreport.StatusFail}[row.stage]
			if !known || c.Status != nativeStatus || msg != row.value {
				t.Errorf("saved result = %s %q, want %s %q", c.Status, msg, row.stage, row.value)
			}
		})
	}
}
