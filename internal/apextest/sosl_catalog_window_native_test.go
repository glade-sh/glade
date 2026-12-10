package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestEntityDefinitionCatalogWindows(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "g2p_sosl_catalog")
	read := func(name, header string) []string {
		t.Helper()
		source, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(string(source), "\n"), "\n")
		if lines[0] != header {
			t.Fatalf("%s header %q", name, lines[0])
		}
		return lines[1:]
	}
	type apexCase struct{ route, source string }
	cases := map[string]apexCase{}
	for _, line := range read("cases.tsv", "case\tledger\troute\tbody") {
		c := strings.SplitN(line, "\t", 4)
		if len(c) != 4 || c[0] == "" || cases[c[0]].source != "" {
			t.Fatal("invalid catalog case")
		}
		switch c[2] {
		case "Search.query", "Search.find", "inline-anonymous":
		default:
			t.Fatalf("unexpected native route %s", c[2])
		}
		cases[c[0]] = apexCase{c[2], "Object r;try{" + c[3] + "}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();}System.debug('G2P|'+r);"}
	}
	if len(cases) != 86 {
		t.Fatalf("got %d catalog cases, want 86", len(cases))
	}
	type row struct {
		name, expected string
		line           int
	}
	rows := map[string][]row{}
	for i, line := range read("org.tsv", "api\troute\tcase\tobservation") {
		c := strings.SplitN(line, "\t", 4)
		if len(c) != 4 || cases[c[2]].source == "" || cases[c[2]].route != c[1] {
			t.Fatalf("invalid native row %d", i+2)
		}
		rows[c[0]] = append(rows[c[0]], row{c[2], c[3], i + 2})
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), "{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":\"68.0\"}")
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), "{\"edition\":\"Developer\",\"features\":[\"Communities\"],\"settings\":{\"communitiesSettings\":{\"enableNetworksEnabled\":true},\"quoteSettings\":{\"enableQuote\":true}}}")
	meta, err := os.ReadFile("testdata/conformance/g2p_sosl/sources/Probe__c.object-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Probe__c/Probe__c.object-meta.xml"), string(meta))
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	org := orgFromIndex(index)
	// The native fixture contains an existing Account. Materialize its standard
	// schema before adding the corresponding record to the lazy test org.
	storage.EnsureStandardObject(&org, "Account")
	accounts := org.Objects["Account"]
	if _, ok := accounts.Definition.Fields["Name"]; !ok {
		t.Fatal("seed Account is missing its native Name field")
	}
	const sampleID storage.ID = "001000000000101"
	accounts.PutRecord(sampleID, storage.Record{ID: sampleID, Object: "Account", System: storage.SystemFields{OwnerID: storage.DefaultUserID}, Fields: map[string]storage.Value{"Name": storage.StringValue("Sample Account for Entitlements")}})
	org.Objects["Account"] = accounts
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		t.Run(api, func(t *testing.T) {
			machine := runner.newMachine()
			machine.Org.APIVersion = api
			seen := map[string]bool{}
			for _, r := range rows[api] {
				if seen[r.name] {
					t.Fatalf("duplicate native case %s", r.name)
				}
				seen[r.name] = true
				t.Run(r.name, func(t *testing.T) {
					c := cases[r.name]
					cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", r.name, dir, r.line, c.route, api)
					t.Log(cite)
					got := soslNeighborAnonymous(t, index, machine, api, c.source)
					if message, uncaught := strings.CutPrefix(got, "UNCAUGHT|"); uncaught {
						got = "UNHANDLED|" + message
					}
					if got != r.expected {
						t.Errorf("%s\nGlade: %s\nSalesforce: %s", cite, got, r.expected)
					}
				})
			}
			for name := range cases {
				if !seen[name] {
					t.Errorf("unexpected or missing %s capture at %s", name, api)
				}
			}
		})
		delete(rows, api)
	}
	if len(rows) > 0 {
		t.Fatal("unexpected source API in native evidence")
	}
}
