package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRunDBFixtureKeepsSiteSeedPolicyAfterReopen(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Sites","Communities"]}`)

	runDB := func(args ...string) []byte {
		t.Helper()
		code, stdout, stderr := runPerfCLI(t, context.Background(), append([]string{"db"}, args...)...)
		if code != 0 {
			t.Fatalf("db %s exit code = %d: %s", args[0], code, stderr)
		}
		return stdout
	}

	source := filepath.Join(root, "source.db")
	query := runDB("query", "--project", root, "--db", source, "--json", "SELECT Id FROM Site")
	var result struct {
		Data struct {
			TotalSize *int `json:"totalSize"`
		} `json:"data"`
	}
	if err := json.Unmarshal(query, &result); err != nil {
		t.Fatal(err)
	}
	if result.Data.TotalSize == nil || *result.Data.TotalSize != 0 {
		t.Fatalf("source should have zero Site rows: %s", query)
	}

	exported := runDB("export", "--project", root, "--db", source)
	fixture, err := storage.ReadFixture(bytes.NewReader(exported))
	if err != nil {
		t.Fatal(err)
	}
	if !fixture.Org.SiteCapabilityOnly {
		t.Error("reopened database fixture omitted siteCapabilityOnly")
	}

	targetRoot := t.TempDir()
	writeProjectWithWidgetField(t, targetRoot, "Original__c")
	targetDB := filepath.Join(targetRoot, "target.db")
	fixturePath := filepath.Join(targetRoot, "fixture.json")
	writeTestFile(t, fixturePath, string(exported))
	seed := runDB("seed", "--project", targetRoot, "--db", targetDB, "--json", fixturePath)
	var imported storage.InspectSummary
	if err := json.Unmarshal(seed, &imported); err != nil {
		t.Fatal(err)
	}
	if got, ok := imported.ByObject["Site"]; !ok || got != 0 {
		t.Errorf("imported Site rows = %d (queryable = %t), want zero rows and a queryable object", got, ok)
	}

	writeProjectWithWidgetField(t, targetRoot, "Updated__c")
	reopened, err := storage.ReadFixture(bytes.NewReader(runDB("export", "--project", targetRoot, "--db", targetDB)))
	if err != nil {
		t.Fatal(err)
	}
	if !reopened.Org.SiteCapabilityOnly {
		t.Fatal("schema refresh lost the imported Site seed policy")
	}
}
