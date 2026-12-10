package gladecli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDBReseedKeepsNetworkWithDeveloperShape(t *testing.T) {
	rows := readDeveloperNativeObservations(t, "testdata/conformance/developer-network-reseed")
	for _, api := range []string{"50.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			plain, enabled := rows[api]["plain-network"], rows[api]["setting-network"]
			if len(plain) != 2 || len(enabled) != 7 {
				t.Fatalf("incomplete native Network observations: plain %v, enabled %v", plain, enabled)
			}
			testDBReseedKeepsNetworkWithDeveloperShape(t, api, plain, enabled)
		})
	}
}

func testDBReseedKeepsNetworkWithDeveloperShape(t *testing.T, api string, plain, enabled map[string]any) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	store, org, err := openDBStore(nil, filepath.Join(root, "saved.sqlite"), root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if !org.HasFeature(project.PlainDeveloperObjectShape) || org.AllowsStandardObject("Network") {
		t.Fatal("expected the initial plain Developer project to exclude Network")
	}

	for _, object := range []string{"Network", "NetworkMember"} {
		if got := org.AllowsStandardObject(object); got != plain[object+".available"] {
			t.Errorf("plain %s available = %t, want %v", object, got, plain[object+".available"])
		}
	}

	const id storage.ID = "0DB000000000099"
	fixture := storage.NewFixture()
	fixture.Org.Features = []string{"NetworksEnabled"}
	fixture.Org.SiteCapabilityOnly = true
	fixture.Objects = []storage.FixtureObject{
		{Name: "Network", Records: []storage.FixtureRecord{{
			ID: id,
			Fields: map[string]storage.Value{
				"Name": storage.StringValue("Synthetic Portal"), "Status": storage.StringValue("UnderConstruction"),
				"UrlPathPrefix": storage.StringValue("synthetic"),
			},
		}}},
		{Name: "NetworkMember", Records: []storage.FixtureRecord{{Fields: map[string]storage.Value{
			"NetworkId": storage.IDValue(id), "MemberId": storage.IDValue("005000000000001"),
		}}}},
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	fixture.Objects = nil
	if err := storage.ApplyFixture(&saved, fixture); err != nil {
		t.Fatal(err)
	}
	if !saved.HasFeature(project.PlainDeveloperObjectShape) || !saved.HasFeature("NetworksEnabled") {
		t.Error("reseed changed the effective feature profile")
	}
	for _, object := range []string{"Network", "NetworkMember"} {
		if got := saved.AllowsStandardObject(object); !got || got != enabled[object+".available"] {
			t.Errorf("reseeded %s available = %t, want %v", object, got, enabled[object+".available"])
		}
		if got := saved.Objects[object].Definition.KeyPrefix; got != enabled[object+".keyPrefix"] {
			t.Errorf("reseeded %s key prefix = %q, want %v", object, got, enabled[object+".keyPrefix"])
		}
	}
	member := saved.Objects["NetworkMember"]
	if _, exists := member.Records["0DO000000000001"]; !exists || member.Definition.KeyPrefix != "0DO" {
		t.Errorf("NetworkMember allocation did not use the catalog prefix, got %q", member.Definition.KeyPrefix)
	}
	network := saved.Objects["Network"]
	field, exists := network.Definition.Fields["SelfRegProfileId"]
	var relationship any
	if field.RelationshipName != "" {
		relationship = field.RelationshipName
	}
	if !exists || exists != enabled["Network.SelfRegProfileId.present"] ||
		field.RelationshipName != "" || relationship != enabled["Network.SelfRegProfileId.relationshipName"] {
		t.Errorf("Network.SelfRegProfileId has unexpected relationship name %q (field present: %t)", field.RelationshipName, exists)
	}
	row, exists := network.Records[id]
	if !exists || row.Fields["UrlPathPrefix"].String != "synthetic" {
		t.Error("reseed lost the deployed Network")
	}
}

func readDeveloperNativeObservations(t *testing.T, fixture string) map[string]map[string]map[string]any {
	t.Helper()
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 2 || !slices.Equal(records[0], []string{"source_api", "phase", "route", "observation"}) {
		t.Fatal("invalid native observation table")
	}
	rows := make(map[string]map[string]map[string]any)
	for _, row := range records[1:] {
		api, phase, route := row[0], row[1], row[2]
		var observation map[string]any
		if route != "anonymous" || json.Unmarshal([]byte(row[3]), &observation) != nil {
			t.Fatalf("invalid native observation: %v", row)
		}
		if rows[api] == nil {
			rows[api] = make(map[string]map[string]any)
		}
		if _, exists := rows[api][phase]; exists {
			t.Fatalf("duplicate native observation: %s/%s", api, phase)
		}
		rows[api][phase] = observation
	}
	return rows
}
