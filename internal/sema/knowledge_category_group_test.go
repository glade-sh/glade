package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestKnowledgeCategoryFiltersMissingGroupNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/knowledge_publishing/project"
	p, err := project.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(p.Root, "force-app/main/default/classes/B4CategoryBoundary.cls")
	p.ApexFiles = []string{path}
	index := typesys.Build(p, schema.Schema{})

	// The Knowledge-enabled capture ran the filters with Guides installed.
	if got := CheckProjectKnowledgeDataCategories(index, p, AnalyzeOptions{}); len(got) != 0 {
		t.Fatalf("installed Guides group: %+v", got)
	}

	// The fold11 deployment capture (remaining-05efe2c5bfc432972ec47d02,
	// API 62) rejected each of the eight filters when Guides was missing.
	p.DataCategoryGroupFiles = nil
	got := CheckProjectKnowledgeDataCategories(index, p, AnalyzeOptions{})
	const want = "Invalid data category group name provided: Guides. There is no category group matching the provided data category group developer name."
	if len(got) != 8 {
		t.Fatalf("got %d diagnostics, want 8: %+v", len(got), got)
	}
	for i, d := range got {
		line := 3 + i
		if d.Severity != diagnostic.Error || d.NativeMessage != want || d.File != path || d.Range == nil ||
			d.Range.Start.Line != line || d.Range.Start.Column != 24 {
			t.Errorf("expected %q at %s:%d:24, got %+v (%+v)", want, path, line, d, d.Range)
		}
	}
}
