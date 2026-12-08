package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

const neighborSourceDir = "testdata/saved_neighbor_routes"

type savedNeighborRow struct {
	profile, class, method, outcome, citation string
}

func readSavedNeighborRows(t *testing.T) []savedNeighborRow {
	t.Helper()
	tables := []struct {
		topic string
		rows  int
	}{
		{"type_lookup", 76}, {"describe_order", 57}, {"global_describe", 76},
		{"callout", 111}, {"list_alias", 19}, {"child_cast", 38}, {"user_field", 19},
		{"hash", 38}, {"delivery_state", 114},
	}
	var rows []savedNeighborRow
	for _, table := range tables {
		path := filepath.Join("testdata/conformance", "g2p_"+table.topic, "org.tsv")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(strings.NewReader(string(body)))
		reader.Comma = '\t'
		records, err := reader.ReadAll()
		if err != nil || len(records) != table.rows+1 || strings.Join(records[0], " ") != "ledger_row api profile route class method stage outcome" {
			t.Fatalf("%s: invalid native evidence: %v", path, err)
		}
		for i, record := range records[1:] {
			if record[6] != "test" {
				t.Fatalf("%s:%d: expected a saved and executed test", path, i+2)
			}
			rows = append(rows, savedNeighborRow{
				profile: record[2], class: record[4], method: record[5], outcome: record[7],
				citation: fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", record[5], path, i+2, record[3], record[1]),
			})
		}
	}
	return rows
}

func buildSavedNeighborProject(t *testing.T, profile string) string {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(neighborSourceDir, profile)
	metadata := filepath.Join(root, "force-app/main/default")
	copyFile := func(path, destination string) {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, destination, string(content))
	}
	copyTree := func(path, destination string) {
		if err := os.CopyFS(destination, os.DirFS(path)); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	copyFile(filepath.Join(source, "scratch.json"), filepath.Join(root, "config/project-scratch-def.json"))
	if profile == "plain" {
		copyTree(filepath.Join(source, "permissionsets"), filepath.Join(metadata, "permissionsets"))
		copyTree(filepath.Join(source, "objects"), filepath.Join(metadata, "objects"))
		for _, name := range []string{"Orchard__c", "AlphaBranch__c"} {
			copyTree(filepath.Join("testdata/conformance/native_behavior_matrix/project/force-app/main/default/objects", name), filepath.Join(metadata, "objects", name))
		}
	}
	writeClass := func(name, body string, api int) {
		path := filepath.Join(metadata, "classes", name+".cls")
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<ApexClass><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", api))
	}
	if profile == "plain" {
		body, err := os.ReadFile(filepath.Join(source, "EarlierScalarCast.cls"))
		if err != nil {
			t.Fatal(err)
		}
		writeClass("EarlierScalarCast", string(body), 49)
	}
	files, err := filepath.Glob(filepath.Join(source, "*.cls.in"))
	if err != nil || len(files) == 0 {
		t.Fatalf("missing source templates for %s: %v", profile, err)
	}
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".cls.in")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for version := 50; version <= 68; version++ {
			if name == "CalloutWindow" && version != 59 && version != 60 {
				continue
			}
			saved := version
			switch name {
			case "ReleaseStep":
				saved = 50 + (version-50+1)%10
			case "SendStep":
				saved = 50 + (version-50+2)%10
			}
			n := strconv.Itoa(version)
			writeClass(name+n, strings.ReplaceAll(string(body), "VERSION", n), saved)
		}
	}
	return root
}

func TestSavedNeighborNativeConformance(t *testing.T) {
	groups := map[string][]savedNeighborRow{}
	for _, row := range readSavedNeighborRows(t) {
		groups[row.profile] = append(groups[row.profile], row)
	}
	for _, profile := range []string{"plain", "optional", "knowledge", "commerce"} {
		rows := groups[profile]
		if len(rows) == 0 {
			t.Fatalf("no native rows for profile %s", profile)
		}
		t.Run(profile, func(t *testing.T) {
			index := loadTestIndex(t, buildSavedNeighborProject(t, profile))
			issues := map[string][]string{}
			for _, d := range append(index.Diagnostics, sema.Analyze(index).Diagnostics...) {
				if d.Severity != diagnostic.Error {
					continue
				}
				message := d.NativeMessage
				if message == "" {
					message = d.Message
				}
				name := strings.TrimSuffix(filepath.Base(d.File), ".cls")
				issues[name] = append(issues[name], message)
			}
			runnable := map[string]bool{}
			var names []string
			for _, row := range rows {
				if !runnable[row.class] {
					runnable[row.class] = true
					names = append(names, row.class)
				}
			}
			// The native deployment also compiled the saved application classes
			// and helpers that the observer methods invoke.
			for class, diags := range issues {
				if !runnable[class] {
					t.Errorf("%s: Salesforce saved %s; Glade reported %q", profile, class, diags)
				}
			}
			results := map[string]string{}
			report := Run(index, Options{SelectedClasses: names, NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					value := string(c.Status)
					if c.Problem != nil {
						value = c.Problem.Type + ": " + c.Problem.Message
					}
					results[c.ClassName+"."+c.MethodName] = value
				}
			}
			for _, row := range rows {
				t.Run(row.class+"."+row.method, func(t *testing.T) {
					t.Log(row.citation)
					if diags := issues[row.class]; len(diags) > 0 {
						t.Errorf("%s: Salesforce saved this class; Glade reported %q", row.citation, diags)
					}
					got, ok := results[row.class+"."+row.method]
					if !ok || got != row.outcome {
						t.Errorf("%s: got %q, want %q", row.citation, got, row.outcome)
					}
				})
			}
		})
	}
}
