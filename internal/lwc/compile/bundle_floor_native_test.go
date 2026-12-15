package compile

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestBundleFloorNativeConformance replays the captured quick-action bundle
// deploys at their declared versions, through the batch compiler route.
func TestBundleFloorNativeConformance(t *testing.T) {
	requireLWCCompilerToolchain(t)
	file, err := os.Open(filepath.Join("testdata", "conformance", "bundle_floor", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 21 || strings.Join(rows[0], ",") != "variant,api,route,deploy_status" {
		t.Fatalf("invalid native table: rows=%d err=%v", len(rows), err)
	}
	for _, row := range rows[1:] {
		if row[0] != "floor"+strings.TrimSuffix(row[1], ".0") || row[2] != "deploy" || row[3] != "Succeeded" {
			t.Fatalf("unexpected native result: %v", row)
		}
		version, err := strconv.Atoi(strings.TrimSuffix(row[1], ".0"))
		if err != nil {
			t.Fatal(err)
		}
		t.Run(row[0], func(t *testing.T) {
			fixture := row[0]
			switch version {
			case 49, 50, 53, 54:
			default:
				fixture = "floor50"
			}
			name, p := stageLWCSweepBundle(t, filepath.Join("conformance", "bundle_floor", "bundles", fixture), version)
			bundles, err := CompileBatch(p, Options{OutDir: filepath.Join(p.Root, "dist"), Namespace: "c"})
			if err != nil {
				t.Fatal(err)
			}
			result, ok := bundles["force-app/main/default/lwc/"+name]
			if !ok || result.Err != nil || len(result.Diagnostics) != 0 {
				t.Fatalf("native deployed API %s bundle %s; Glade result = %+v (present %t)", row[1], name, result, ok)
			}
		})
	}
}
