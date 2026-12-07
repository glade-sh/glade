package storage

import (
	"bytes"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestFixtureRoundTripKeepsSiteSeedPolicy(t *testing.T) {
	for _, tc := range []struct {
		name     string
		features []string
		want     int
	}{
		{name: "capability only", features: []string{"Sites", "Communities", project.SiteCapabilityOnly}},
		{name: "seeded", features: []string{"Sites", "Communities"}, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := NewOrgState()
			ApplyOrgShape(&source, tc.features)
			if got := len(source.Objects["Site"].Records); got != tc.want {
				t.Fatalf("source Site records = %d, want %d", got, tc.want)
			}
			var encoded bytes.Buffer
			if err := WriteFixture(&encoded, FixtureFromOrg(source)); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(encoded.String(), project.SiteCapabilityOnly) {
				t.Fatalf("fixture features expose the seed marker:\n%s", encoded.String())
			}
			fixture, err := ReadFixture(&encoded)
			if err != nil {
				t.Fatal(err)
			}
			target := NewOrgState()
			if err := ApplyFixture(&target, fixture); err != nil {
				t.Fatal(err)
			}
			if _, ok := target.Objects["Site"]; !ok {
				t.Fatal("imported org lost the Site object")
			}
			if got := len(target.Objects["Site"].Records); got != tc.want {
				t.Fatalf("imported Site records = %d, want %d", got, tc.want)
			}
			if !target.HasFeature("Sites") || target.HasFeature(project.SiteCapabilityOnly) {
				t.Fatalf("imported features = %v", target.Features)
			}
			again := FixtureFromOrg(target)
			if again.Org.SiteCapabilityOnly != (tc.want == 0) {
				t.Fatalf("re-exported capability-only = %t", again.Org.SiteCapabilityOnly)
			}
		})
	}
}

func TestFixtureRestoresSiteWithLongIDOnce(t *testing.T) {
	source := NewOrgState()
	ApplyOrgShape(&source, []string{"Sites", project.SiteCapabilityOnly})
	id := ID(ID18(string(localSiteID)))
	sites := source.Objects["Site"]
	sites.SetRecords(map[ID]Record{id: {ID: id, Object: "Site", Fields: map[string]Value{"Name": StringValue("Imported")}}})
	source.Objects["Site"] = sites

	target := NewOrgState()
	if err := ApplyFixture(&target, FixtureFromOrg(source)); err != nil {
		t.Fatal(err)
	}
	records := target.Objects["Site"].Records
	if len(records) != 1 || records[id].Fields["Name"].String != "Imported" {
		t.Fatalf("restored %d Site rows, want the single imported Site", len(records))
	}
}
