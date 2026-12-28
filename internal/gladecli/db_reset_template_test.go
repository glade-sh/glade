package gladecli

import (
	"io"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDBResetRemovesSeededTemplateWithProjectDisplayName(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	template := filepath.Join(root, "force-app/main/default/email/unfiled$public/ProjectWelcome.email")
	writeTestFile(t, template, "welcome")
	writeTestFile(t, template+"-meta.xml", `<EmailTemplate><available>true</available><name>Welcome</name><type>text</type><subject>Welcome</subject></EmailTemplate>`)
	fixture := filepath.Join(root, "seed.json")
	writeTestFile(t, fixture, `{"version":"glade.storage.v1","objects":[{"name":"EmailTemplate","records":[{"alias":"seeded","fields":{"Name":{"kind":"string","string":"Welcome"},"DeveloperName":{"kind":"string","string":"SeededWelcome"}}}]}]}`)
	db := filepath.Join(root, "test.db")
	run := func(args ...string) {
		t.Helper()
		if err := runDB(t.Context(), append(args, "--db", db, "--project", root), io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	count := func(want int) {
		t.Helper()
		org, err := storage.LoadSQLite(db)
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, r := range org.Objects["EmailTemplate"].Records {
			if r.Fields["DeveloperName"].String == "SeededWelcome" {
				got++
			}
		}
		if got != want {
			t.Fatalf("seeded templates = %d, want %d", got, want)
		}
	}
	run("seed", fixture)
	count(1)
	run("reset")
	count(0)
	run("inspect")
	count(0)
}
