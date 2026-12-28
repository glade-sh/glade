package gladecli

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestDBResetDropsFixtureResources(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	fixture := filepath.Join(root, "seed.json")
	writeTestFile(t, fixture, `{"version":"glade.storage.v1","objects":[{"name":"StaticResource","records":[{"alias":"data","fields":{"Name":{"kind":"string","string":"FixtureOnly"}}}]}]}`)
	db := filepath.Join(root, "data.db")
	run := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := runDB(t.Context(), append(args, "--db", db, "--project", root), &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	run("seed", fixture)
	if !strings.Contains(run("export"), "FixtureOnly") {
		t.Fatal("missing fixture before reset")
	}
	run("reset")
	if strings.Contains(run("export"), "FixtureOnly") {
		t.Fatal("export still contains the fixture resource")
	}
}
