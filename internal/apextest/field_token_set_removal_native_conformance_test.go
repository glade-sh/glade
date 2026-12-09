package apextest

import (
	"path/filepath"
	"testing"
)

func TestFieldTokenSetRemovalNativeConformance(t *testing.T) {
	const family = "field_token_set_removal"
	dir := filepath.Join("testdata", "conformance", family)
	apis := append([]string{"49.0"}, conformanceAPIs50Through68()...)
	rows := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	if len(rows) != 4 {
		t.Fatalf("expected four saved methods, got %d", len(rows))
	}
	want := make(map[[2]string]bool)
	for _, row := range rows {
		for _, api := range apis {
			want[[2]string{row["id"], api}] = true
		}
	}
	if len(want) != len(rows)*len(apis) {
		t.Fatal("duplicate method in cases.tsv")
	}
	for _, row := range readVMCoreNativeTSV(t, dir, "org.tsv")[1:] {
		key := [2]string{row[0], row[1]}
		if !want[key] {
			t.Fatalf("unexpected or duplicate native row %v", key)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing native rows: %v", want)
	}
	replaySavedProjectNativeRows(t, family)
}
