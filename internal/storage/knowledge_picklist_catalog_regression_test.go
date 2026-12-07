package storage

import (
	"os"
	"strings"
	"testing"
)

func knowledgePicklistCatalogBaseline(t *testing.T) [][3]string {
	t.Helper()
	data, err := os.ReadFile("testdata/knowledge_entity_picklists/catalog-baseline.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	baseline := make([][3]string, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) != 5 {
			t.Fatalf("invalid Knowledge catalog row %q", line)
		}
		baseline = append(baseline, [3]string(parts[:3]))
	}
	return baseline
}

func TestKnowledgePicklistCatalogValuesSurviveFiltering(t *testing.T) {
	for _, row := range knowledgePicklistCatalogBaseline(t) {
		object, field, want := row[0], row[1], row[2]
		if got, ok := StandardPicklistValue(object, field, want); !ok || got != want {
			t.Errorf("%s.%s: resolved %q, want %q", object, field, got, want)
		}
	}
}
