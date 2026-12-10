package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestGlobalDescribeKeySetOrderNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/global_describe_keyset_order/"
	source, err := os.ReadFile(dir + "probe.apex")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 || strings.Join(rows[0], " ") != "source_api route keyset_before removed account_present_after live_keyset_after fresh_keyset_after" {
		t.Fatal("incomplete native key-set matrix")
	}
	seen := make(map[string]bool)
	for _, row := range rows[1:] {
		api, route := row[0], row[1]
		cell := api + "/" + route
		if seen[cell] || (api != "62.0" && api != "67.0") || (route != "anonymous" && route != "isTest") {
			t.Fatalf("unexpected native key-set cell %s", cell)
		}
		seen[cell] = true
		t.Run(cell, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"first","default":true},{"path":"second"},{"path":"last"}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			const customObject = "<nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>"
			for _, object := range []struct{ pkg, name, metadata string }{
				{"first", "ZebraReview__c", customObject},
				{"second", "AlphaReview__c", customObject},
				{"last", "Cfg__mdt", "<visibility>Public</visibility>"},
			} {
				writeFile(t, filepath.Join(root, object.pkg, "objects", object.name, object.name+".object-meta.xml"),
					"<CustomObject><label>"+object.name+"</label><pluralLabel>"+object.name+"</pluralLabel>"+object.metadata+"</CustomObject>")
			}
			const class = "KeyReviewTest"
			if route == "isTest" {
				path := filepath.Join(root, "first/classes", class+".cls")
				writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void observe() {\n"+string(source)+"\n} }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			var debug []string
			if route == "isTest" {
				run := Run(index, Options{
					SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1,
					debugSink: func(_, _ string, lines []string) {
						debug = append(debug, lines...)
					},
				})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("saved native route: %+v, %s", summary, firstRunProblem(run))
				}
			} else {
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := capturedFixtureOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				debug = result.Debug
			}
			var got []string
			for _, line := range debug {
				if payload, ok := strings.CutPrefix(line, "KEY_REVIEW|"); ok {
					got = append(got, payload)
				}
			}
			want := []string{"keyset_0|" + row[2], "remove|" + row[3] + "|" + row[4], "keyset_1|" + row[5], "keyset_2|" + row[6]}
			if !slices.Equal(got, want) {
				t.Fatalf("native %q; Glade %q", want, got)
			}
		})
	}
}
