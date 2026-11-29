package resource

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func networkOrg() storage.OrgState {
	org := storage.NewOrgState()
	org.Features = []string{"NetworksEnabled"}
	storage.EnsureStandardObject(&org, "Network")
	return org
}

func TestApplyProjectNetworksNoopCases(t *testing.T) {
	if err := ApplyProjectNetworks(nil, project.Project{NetworkFiles: []string{"a.network-meta.xml"}}); err != nil {
		t.Fatalf("nil org: %v", err)
	}
	org := storage.NewOrgState()
	if err := ApplyProjectNetworks(&org, project.Project{NetworkFiles: []string{"a.network-meta.xml"}}); err != nil {
		t.Fatalf("feature off: %v", err)
	}
	if _, ok := org.Objects["Network"]; ok {
		t.Fatal("feature-gated network projection created rows")
	}
	enabled := networkOrg()
	if err := ApplyProjectNetworks(&enabled, project.Project{}); err != nil {
		t.Fatalf("no files: %v", err)
	}
}

func TestApplyProjectNetworksMaterializesRows(t *testing.T) {
	files := map[string]string{
		"networks/Partners.network-meta.xml": `<Network xmlns="http://soap.sforce.com/2006/04/metadata"><status> Live </status><urlPathPrefix> partners </urlPathPrefix></Network>`,
		"networks/Legacy.network":            `<Network><status>UnderConstruction</status></Network>`,
		"networks/partners.NETWORK-META.XML": `<Network><status>Live</status></Network>`,
	}
	read := func(path string) ([]byte, error) { return []byte(files[path]), nil }
	p := project.Project{NetworkFiles: []string{"networks/Partners.network-meta.xml", "networks/Legacy.network", "networks/partners.NETWORK-META.XML"}}
	org := networkOrg()
	if err := ApplyProjectNetworks(&org, p, read); err != nil {
		t.Fatal(err)
	}
	rows := map[string]storage.Record{}
	for _, r := range org.Objects["Network"].Records {
		rows[r.Fields["Name"].String] = r
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %v; case-insensitive duplicate must be skipped", rows)
	}
	partners := rows["Partners"]
	if partners.Fields["Status"].String != "Live" || partners.Fields["UrlPathPrefix"].String != "partners" || partners.Fields["OptionsGuestChatterEnabled"].Boolean {
		t.Fatalf("partners = %+v", partners.Fields)
	}
	if got := rows["Legacy"].Fields["Status"].String; got != "UnderConstruction" {
		t.Fatalf("legacy status = %q", got)
	}
	if org.IDSequences["Network"] != 2 {
		t.Fatalf("sequence = %v", org.IDSequences)
	}
	// A second pass finds the existing rows by name and adds nothing.
	if err := ApplyProjectNetworks(&org, p, read); err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["Network"].Records) != 2 {
		t.Fatalf("reapply added rows: %d", len(org.Objects["Network"].Records))
	}
}

func TestApplyProjectNetworksErrors(t *testing.T) {
	p := project.Project{NetworkFiles: []string{"x.network-meta.xml"}}
	org := networkOrg()
	if err := ApplyProjectNetworks(&org, p, func(string) ([]byte, error) { return nil, errors.New("unreadable") }); err == nil || err.Error() != "unreadable" {
		t.Fatalf("read error = %v", err)
	}
	err := ApplyProjectNetworks(&org, p, func(string) ([]byte, error) { return []byte("<Network>"), nil })
	if err == nil || !strings.Contains(err.Error(), "Network metadata x.network-meta.xml") {
		t.Fatalf("xml error = %v", err)
	}
}
