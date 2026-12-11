package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSiteDetailQualifiedDurableIDFilter(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"Sites"})
	storage.SeedInitialProjectVisualforceSite(&org, "SyntheticRoot", "Synthetic Root", "", true)
	sites := org.Objects["Site"].Records
	if len(sites) != 1 {
		t.Fatalf("got %d deployed sites, want one", len(sites))
	}
	for id := range sites {
		fullKey := storage.ID18(string(id))
		for _, predicate := range []string{"= '" + fullKey + "'", "IN ('" + fullKey + "')"} {
			result, err := ParseAndExecute(org, "SELECT Id FROM SiteDetail WHERE SiteDetail.DurableId "+predicate)
			if err != nil || result.Rows != 1 {
				t.Fatalf("qualified DurableId filter returned %d rows, err=%v", result.Rows, err)
			}
		}
	}
}

func TestSiteDetailCanQueryEitherStoredOverride(t *testing.T) {
	org := storage.NewOrgState()
	storage.SeedProjectVisualforceSite(&org, "Root", "Root", "", true, false, false, nil, "")
	const durable = "0DM000000000001"
	const low, high = "0GV000000000001", "0GV000000000002"
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{{Name: "SiteDetail", Records: []storage.FixtureRecord{
		{ID: low, Fields: map[string]storage.Value{"DurableId": storage.StringValue(durable)}},
		{ID: high, Fields: map[string]storage.Value{
			"DurableId": storage.StringValue(durable), "SecureUrl": storage.StringValue("https://fixture.example.invalid/"),
		}},
	}}}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	prefix := "SELECT Id, SecureUrl FROM SiteDetail WHERE DurableId = '" + durable + "'"
	for _, tc := range []struct {
		predicate string
		id        storage.ID
		url       string
	}{
		{" AND SecureUrl = 'https://local.glade.example/'", low, "https://local.glade.example/"},
		{" AND SecureUrl = 'https://fixture.example.invalid/'", high, "https://fixture.example.invalid/"},
		{" AND Id = '" + high + "'", high, "https://fixture.example.invalid/"},
		{" AND Id IN ('" + high + "')", high, "https://fixture.example.invalid/"},
		{" AND Id = '0GV000000000003'", "", ""},
	} {
		result, err := ParseAndExecute(org, prefix+tc.predicate)
		if err != nil {
			t.Fatal(err)
		}
		if tc.id == "" {
			if len(result.Records) != 0 {
				t.Fatal("unmatched record ID selected a detail")
			}
			continue
		}
		if len(result.Records) != 1 || result.Records[0].ID != tc.id || result.Records[0].Fields["SecureUrl"].String != tc.url {
			t.Errorf("query %q did not return the expected detail", tc.predicate)
		}
	}
}
