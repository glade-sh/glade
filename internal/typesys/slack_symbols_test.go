package typesys

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

func TestSlackCatalogFrontendSnapshot(t *testing.T) {
	root := t.TempDir()
	appPath := filepath.Join(root, "slackapps", "TestApp.slackapp")
	writeFile(t, appPath, "description: First app\n")
	p := project.Project{Root: root, SlackAppFiles: []string{appPath}}
	s := schema.Schema{}
	index, artifacts := BuildWithArtifacts(p, s)
	data, err := EncodeFrontendSnapshot(index, &artifacts)
	if err != nil {
		t.Fatal(err)
	}
	restored, _, err := RestoreFrontendSnapshot(p, s, data)
	if err != nil {
		t.Fatal(err)
	}
	app, found := restored.SlackCatalog().App("TestApp")
	if !found || app.Description != "First app" {
		t.Fatalf("restored app = %+v", app)
	}
	writeFile(t, appPath, "description: Other app\n")
	if _, _, err := RestoreFrontendSnapshot(p, s, data); err == nil {
		t.Fatal("restored a snapshot with changed Slack metadata")
	}
}
