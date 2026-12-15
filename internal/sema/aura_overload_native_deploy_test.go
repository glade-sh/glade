package sema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuraOverloadConversionNativeDeploy(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "aura_overload_conversion")
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(fixture, "project", "force-app", "main", "default", "classes", "CaptureConvert54.cls"))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 5)
		if len(row) != 5 {
			t.Fatalf("invalid native row %q", line)
		}
		if row[3] == "metadata-deploy" {
			count++
			t.Run(row[0], func(t *testing.T) {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"CaptureConvert54.cls": string(source)}, row[0])
				var observed []string
				for _, diagnostic := range result.Diagnostics {
					if diagnostic.Code == "GLADESEMA032" {
						observed = append(observed, diagnostic.NativeMessage)
					}
				}
				if len(observed) != 2 || observed[0] != row[4] || observed[1] != row[4] {
					t.Fatalf("native deploy diagnostic %q; Glade %q", row[4], observed)
				}
			})
		}
	}
	if count != 14 {
		t.Fatalf("expected 14 native deployment observations, got %d", count)
	}
}
