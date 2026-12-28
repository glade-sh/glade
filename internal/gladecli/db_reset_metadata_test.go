package gladecli

import (
	"io"
	"path/filepath"
	"sort"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A reset removes data. Rows that stand for metadata (from project files or a
// deployment) are not data: a command-line reset must leave them queryable.
func TestDBResetKeepsMetadataRows(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	app := filepath.Join(root, "force-app", "main", "default")
	const ns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	writeTestFile(t, filepath.Join(app, "staticresources", "Banner.resource"), "hello")
	writeTestFile(t, filepath.Join(app, "documents", "Assets.documentFolder-meta.xml"), `<DocumentFolder><name>Assets</name></DocumentFolder>`)
	writeTestFile(t, filepath.Join(app, "documents", "Assets", "Logo.document-meta.xml"), `<Document><name>Logo</name><public>true</public></Document>`)
	writeTestFile(t, filepath.Join(app, "documents", "Assets", "Logo.png"), "image bytes")
	writeTestFile(t, filepath.Join(app, "staticresources", "Banner.resource-meta.xml"), `<StaticResource `+ns+`><cacheControl>Private</cacheControl><contentType>text/plain</contentType></StaticResource>`)
	writeTestFile(t, filepath.Join(app, "objects", "Cfg__mdt", "Cfg__mdt.object-meta.xml"), `<CustomObject `+ns+`><label>Cfg</label><pluralLabel>Cfgs</pluralLabel></CustomObject>`)
	writeTestFile(t, filepath.Join(app, "customMetadata", "Cfg.One.md-meta.xml"), `<CustomMetadata `+ns+`><label>One</label><protected>false</protected></CustomMetadata>`)
	writeTestFile(t, filepath.Join(app, "pages", "Home.page"), "<apex:page/>")
	writeTestFile(t, filepath.Join(app, "pages", "Home.page-meta.xml"), `<ApexPage `+ns+`><apiVersion>67.0</apiVersion><label>Home</label></ApexPage>`)
	writeTestFile(t, filepath.Join(app, "classes", "Kept.cls"), "public class Kept {}")
	writeTestFile(t, filepath.Join(app, "classes", "Kept.cls-meta.xml"), `<ApexClass `+ns+`><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeTestFile(t, filepath.Join(app, "email", "unfiled$public", "Hi.email"), "body")
	writeTestFile(t, filepath.Join(app, "email", "unfiled$public", "Hi.email-meta.xml"), `<EmailTemplate `+ns+`><available>true</available><name>Hi</name><type>text</type><style>none</style><subject>Hi</subject></EmailTemplate>`)
	fixture := filepath.Join(root, "seed.json")
	writeTestFile(t, fixture, `{"version":"glade.storage.v1","objects":[{"name":"Account","records":[{"alias":"a","fields":{"Name":{"kind":"string","string":"Acme"}}}]}]}`)
	db := filepath.Join(root, "glade.db")
	run := func(args ...string) {
		t.Helper()
		if err := runDB(t.Context(), append(args, "--db", db, "--project", root), io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	counts := func() map[string]int {
		t.Helper()
		org, err := storage.LoadSQLite(db)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for name, object := range org.Objects {
			if len(object.Records) != 0 {
				out[name] = len(object.Records)
			}
		}
		return out
	}
	run("seed", fixture)
	before := counts()
	run("reset")
	after := counts()
	// Reopening must not differ either.
	run("inspect")
	reopened := counts()
	var names []string
	for name := range before {
		names = append(names, name)
	}
	sort.Strings(names)
	t.Logf("rows before reset: %v", before)
	for _, name := range names {
		if name == "Account" {
			continue
		}
		if after[name] != before[name] || reopened[name] != before[name] {
			t.Errorf("%s rows: %d before reset, %d after, %d reopened", name, before[name], after[name], reopened[name])
		}
	}
	if after["Account"] != 0 || reopened["Account"] != 0 {
		t.Errorf("Account rows survived reset: %d, %d", after["Account"], reopened["Account"])
	}
	for _, name := range []string{"StaticResource", "Cfg__mdt", "ApexPage", "Document", "Folder"} {
		if before[name] == 0 {
			t.Errorf("fixture has no %s row", name)
		}
	}
}
