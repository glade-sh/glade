package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNamedLocalGateNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/g2p_named_locals"
	const native = "internal/apextest/testdata/conformance/g2p_named_locals/org.tsv"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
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
	header := []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"}
	if len(rows) < 2 || !slices.Equal(rows[0], header) {
		t.Fatal("missing named deployment observations or unexpected columns")
	}

	// Supply the org's established schema separately from the class-only deployment.
	org, err := schema.LoadProject(project.Project{Root: dir, ObjectFiles: []string{filepath.Join(dir, "sources/G2PExisting__c.object-meta.xml")}})
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for i, row := range rows[1:] {
		id, api, route, want := row[0], row[1], row[2], row[5]
		key := id + "/" + api
		if seen[key] {
			t.Fatalf("duplicate row for %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", want, native, i+2, route, api)
			if route != "named deployment check-only" || row[6] != api {
				t.Fatalf("unexpected route or class version in %v", row)
			}
			path := filepath.Join(dir, "sources", id+".cls")
			p := project.Project{Root: dir, Namespace: "g2plocal", SourceAPIVersion: api, ApexFiles: []string{path}}
			idx := typesys.Build(p, org)
			if idx.HasErrors() || len(idx.Types) != 1 || idx.Types[0].EffectiveAPIVersion != api {
				t.Fatalf("failed to index %s at %s: %v", path, api, idx.Diagnostics)
			}
			got := "compiled"
			for _, d := range Analyze(idx).Diagnostics {
				if d.Severity == diagnostic.Error {
					if d.Range == nil {
						t.Fatalf("diagnostic has no position: %+v", d)
					}
					got = fmt.Sprintf("%s @ %d:%d", d.NativeMessage, d.Range.Start.Line, d.Range.Start.Column)
					break
				}
			}
			compiled := fmt.Sprint(got == "compiled")
			if got != want || row[3] != compiled || row[4] != compiled {
				t.Fatalf("first diagnostic = %q, compiled = %s; native row = %v", got, compiled, row)
			}
		})
	}
	for _, id := range []string{"LegacyMissing", "LegacyPresent", "NamespaceMissing", "NamespacePresent", "OrgMissing", "OrgPresent"} {
		for major := 50; major <= 68; major++ {
			key := id + "/" + strconv.Itoa(major) + ".0"
			if !seen[key] {
				t.Errorf("missing native row for %s", key)
			}
		}
	}
}
