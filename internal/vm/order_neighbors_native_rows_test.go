package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

func TestG2POrderNeighbors(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_order_neighbors")
	native := filepath.Join(dir, "org.tsv")
	f, err := os.Open(native)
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
	if len(rows) < 2 || strings.Join(rows[0], " ") != "id api route compiled success outcome class_api trigger_api residue" {
		t.Fatal("missing native order observations")
	}
	enabled := g2pEnabledOrderState(t, filepath.Join(dir, "22-enabled-project"))
	seen := make(map[string]bool)
	for i, row := range rows[1:] {
		id, api, route, want := row[0], row[1], row[2], row[5]
		number := strings.TrimPrefix(id, "R5G2-")
		fixture := number + ".apex"
		if number == "22" && strings.HasPrefix(want, "category|") {
			fixture = "22-renamed.apex"
		}
		key := fixture + "/" + api
		if seen[key] {
			t.Fatalf("duplicate %s at %s:%d", key, native, i+2)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", id, "internal/apextest/testdata/conformance/g2p_order_neighbors/org.tsv", i+2, route, api)
			t.Log(citation)
			if route != "anonymous" || row[3] != "true" || row[4] != "true" {
				t.Fatalf("%s: unexpected native execution status", citation)
			}
			source, err := os.ReadFile(filepath.Join(dir, fixture))
			if err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatalf("%s: %v", citation, err)
			}
			org := storage.NewOrgState()
			if fixture == "22-renamed.apex" || fixture == "23.apex" {
				org = enabled.Clone()
			}
			org.APIVersion = api
			storage.EnsureDeterministicPlatformData(&org)
			org.EnableLazyStandardSpread()
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatalf("%s: %v", citation, err)
			}
			var observations []string
			for _, entry := range result.Debug {
				if _, value, found := strings.Cut(entry, "R5G2|"+number+"|"); found {
					observations = append(observations, value)
				}
			}
			if got := strings.Join(observations, "; "); got != want {
				t.Errorf("%s\nGlade %q\nSalesforce %q", citation, got, want)
			}
		})
	}
	for version := 50; version <= 68; version++ {
		for _, fixture := range []string{"21.apex", "22.apex", "22-renamed.apex", "23.apex"} {
			key := fmt.Sprintf("%s/%d.0", fixture, version)
			if !seen[key] {
				t.Errorf("missing native row %s", key)
			}
		}
	}
}

func g2pEnabledOrderState(t *testing.T, root string) storage.OrgState {
	t.Helper()
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := schema.LoadProject(loaded)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	for name, describe := range sobject.BuildDescribeRegistry(metadata).Objects {
		org.Objects[name] = storage.ObjectState{
			Definition: sobject.ToObjectDefinition(describe),
			Records:    make(map[storage.ID]storage.Record),
		}
	}
	storage.ApplyProjectOrgShape(&org, project.StandardFieldPolicyFeatures(loaded))
	return org
}
