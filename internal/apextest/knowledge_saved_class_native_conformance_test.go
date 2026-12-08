package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestKnowledgeSavedClassNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/knowledge_saved_class"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != 56 {
		t.Fatalf("expected 55 native saved class rows, got %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		class, api := row[0], row[1]
		t.Run(class+"/"+api, func(t *testing.T) {
			if row[2] != "istest" || row[6] != api {
				t.Fatalf("unexpected native route or class API: %v", row)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "project-scratch-def.json")))
			writeVMCoreNeighborClass(t, root, filepath.Join(dir, "source"), class+".cls", api)
			switch row[3] {
			case "false":
				want, ok := strings.CutPrefix(row[5], class+": ")
				if !ok || row[4] != "false" {
					t.Fatalf("unexpected deployment failure: %v", row)
				}
				analysis := sema.Analyze(loadTestIndex(t, root))
				want = strings.ReplaceAll(want, `\n`, "\n")
				if len(analysis.Diagnostics) != 1 || !matchesCapturedCompileDiagnostic(analysis.Diagnostics[0], want) {
					t.Fatalf("native rejection %q; Glade %v", want, analysis.Diagnostics)
				}
			case "true":
				want, ok := strings.CutPrefix(row[5], "probe=Fail System.AssertException: Assertion Failed: ")
				if !ok || row[4] != "Failed" {
					t.Fatalf("unexpected saved test observation: %v", row)
				}
				assertVMCoreSavedTest(t, root, class, vmCoreNeighborAssert("probe", "", want))
			default:
				t.Fatalf("unexpected compilation result: %v", row)
			}
		})
	}
}
