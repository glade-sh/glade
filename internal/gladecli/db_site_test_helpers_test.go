package gladecli

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func requireSiteTestSuccess(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func queryOneSiteDBRow(t *testing.T, org storage.OrgState, query string) storage.Record {
	t.Helper()
	result, err := soql.ParseAndExecute(org, query)
	requireSiteTestSuccess(t, err)
	if len(result.Records) != 1 {
		t.Fatalf("%s returned %d rows, want one", query, len(result.Records))
	}
	return result.Records[0]
}

func applySiteTestFixture(t *testing.T, org *storage.OrgState, objects ...storage.FixtureObject) {
	t.Helper()
	fixture := storage.NewFixture()
	fixture.Objects = objects
	requireSiteTestSuccess(t, storage.ApplyFixture(org, fixture))
}

func writeSiteTestPrefix(t *testing.T, root, prefix string) {
	t.Helper()
	if prefix != "" {
		prefix = "<urlPathPrefix>" + prefix + "</urlPathPrefix>"
	}
	path := filepath.Join(root, "force-app/main/default/sites/SyntheticSite.site-meta.xml")
	writeTestFile(t, path, "<CustomSite><active>true</active><masterLabel>Synthetic Site</masterLabel><siteType>Visualforce</siteType>"+prefix+"</CustomSite>")
}
