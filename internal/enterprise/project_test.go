package enterprise

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestLoadContextBuildsProjectSummary(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "local-tests", "enterprise-composed")
	ctx, err := LoadContext(root)
	if err != nil {
		t.Fatalf("LoadContext: %v", err)
	}
	if ctx.Project.Root == "" {
		t.Fatalf("project root missing")
	}
	summary := ctx.Summary()
	if summary.ApexClasses == 0 {
		t.Fatalf("expected Apex classes in summary: %#v", summary)
	}
	if summary.MetadataFiles == 0 {
		t.Fatalf("expected metadata files in summary: %#v", summary)
	}
}

func TestCountSlackMetadataFiles(t *testing.T) {
	p := project.Project{
		SlackAppFiles:  []string{"Fixture.slackapp"},
		SlackAppMetas:  []string{"Fixture.slackapp-meta.xml"},
		SlackViewFiles: []string{"Fixture.view"},
		SlackViewMetas: []string{"Fixture.view-meta.xml"},
	}
	if got := CountMetadataFiles(p); got != 4 {
		t.Fatalf("Slack metadata files = %d, want 4", got)
	}
}
