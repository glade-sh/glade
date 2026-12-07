package compile

import (
	"encoding/csv"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native rows for the LWC bundle-compile boundary pairs
// (bundle_compile_boundaries/org.tsv, one bundle deployed alone per row,
// captured 2026-11-23): the css58/css59, sp59/sp60, gcb61/gcb62 and
// hs61/hs62 pairs deploy at BOTH versions of their boundary, and the
// ih58/ih59 invalid-HTML pair rejects at BOTH with LWC1078. None of the
// five release-note behaviors is a bundle-compile acceptance boundary;
// their observable effects are render/runtime artifacts a deploy cannot
// record. The replay compiles every bundle through the vendored compiler
// with the capture's project sourceApiVersion (62.0); each bundle keeps
// its own .js-meta.xml apiVersion.
func TestBundleCompileBoundariesNativeConformance(t *testing.T) {
	requireLWCCompilerToolchain(t)
	dir := filepath.Join("testdata", "bundle_compile_boundaries")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	// Succeeded rows lose their trailing empty-error column to the
	// whitespace strip, so rows may carry two or three fields.
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 || strings.Join(rows[0], ",") != "variant,deploy_status,first_error" {
		t.Fatalf("invalid native table: rows=%d err=%v", len(rows), err)
	}
	if len(rows)-1 != 10 {
		t.Fatalf("incomplete native matrix: %d variants", len(rows)-1)
	}
	variants := make([]string, len(rows)-1)
	for index, row := range rows[1:] {
		variants[index] = row[0]
	}
	bundles := filepath.Join(dir, "bundles")
	compiled := compileConformanceBatch(t, "62.0", len(variants), func(root string, index int) {
		variant := variants[index]
		source := filepath.Join(bundles, variant)
		target := filepath.Join(root, "force-app", "main", "default", "lwc", variant)
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			body, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			return os.WriteFile(filepath.Join(target, entry.Name()), body, 0o644)
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	for index, row := range rows[1:] {
		variant, status, firstError := row[0], row[1], ""
		if len(row) > 2 {
			firstError = row[2]
		}
		t.Run(variant, func(t *testing.T) {
			result := compiled[index]
			if status == "Succeeded" {
				if result.Err != nil {
					t.Fatalf("native deployed %s; Glade compile error: %v diagnostics=%v", variant, result.Err, result.Diagnostics)
				}
				return
			}
			if result.Err == nil {
				t.Fatalf("native rejected %s with %q; Glade compiled the bundle", variant, firstError)
			}
			text := result.Err.Error()
			for _, diagnostic := range result.Diagnostics {
				text += "\n" + diagnostic.Message
			}
			if !strings.Contains(text, "LWC1078") && !strings.Contains(text, "has no matching closing tag") {
				t.Fatalf("native rejected %s with %q; Glade error: %v diagnostics=%v", variant, firstError, result.Err, result.Diagnostics)
			}
		})
	}
}
