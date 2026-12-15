package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	diagnosticpkg "github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// Native rows for the 65->66 "class removed" claims from the Apex Reference
// Guide signature diff (symbol_reference_65_66/org.tsv, captured at 65.0 and
// 66.0): the API 65 guide documents a top-level Database.DeleteFilter enum
// and the Salesforce_Backup.SalesforceBackupIntegrationUtil class, and the
// API 66/67/68 guides drop both names. The capture shows neither name is a
// referenceable Apex type at EITHER version, so the doc change is not a
// 66.0 behavior gate. Every probe class is saved per version; SymControl
// is the deploy-path control.
// A rejection matches the native text on Message or NativeMessage, the
// convention the commerce_extension_shapes family uses for platform
// rejections whose local diagnostic shape differs from the native text.
func TestSymbolReference65To66NativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "symbol_reference_65_66")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 32 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	probeClass := map[string]string{
		"df-filter": "DfProbe",
		"sb-class":  "SbProbe",
	}
	for _, row := range rows {
		id, api, compiled, outcome := row[0], row[1], row[3], row[5]
		class, ok := probeClass[id]
		if !ok || row[2] != "istest" || compiled != "false" || row[4] != "false" || !strings.HasPrefix(outcome, class+": ") {
			t.Fatalf("unexpected native row %q", row)
		}
		want := strings.TrimPrefix(outcome, class+": ")
		t.Run(id+"@"+api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			err := filepath.WalkDir(project, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, readErr := os.ReadFile(path)
				if readErr != nil {
					return readErr
				}
				name, relErr := filepath.Rel(project, path)
				if relErr != nil {
					return relErr
				}
				writeFile(t, filepath.Join(root, name), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, suffix := range []string{".cls", ".cls-meta.xml"} {
				body, err := os.ReadFile(filepath.Join(dir, "project", "force-app", "main", "default", "classes", class+suffix))
				if err != nil {
					t.Fatal(err)
				}
				meta := string(body)
				if suffix == ".cls-meta.xml" {
					meta = strings.Replace(meta, "65.0", api, 1)
				}
				writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", class+suffix), meta)
			}
			index := loadTestIndex(t, root)
			diagnostics := slices.Concat(index.Diagnostics, sema.Analyze(index).Diagnostics)
			for _, diagnostic := range diagnostics {
				if filepath.Base(diagnostic.File) == class+".cls" && diagnostic.Severity == diagnosticpkg.Error &&
					(diagnostic.Message == want || diagnostic.NativeMessage == want) {
					return
				}
			}
			t.Fatalf("native rejects %s @%s with %q; Glade diagnostics: %v", class, api, want, diagnostics)
		})
	}
}
