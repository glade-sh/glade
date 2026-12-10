package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestPaginationQualifiedCallsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/pagination_and_override_versions/G3-26"
	classes := map[string]string{
		"G3-26-binds":        "NbG3P26Binds",
		"G3-26-cursor-count": "NbG3P26CursorCount",
		"G3-26-row-count":    "NbG3P26RowCount",
		"G3-26-string":       "NbG3P26String",
	}
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), neighborProbeNativeHeader)
	if len(rows) != 76 {
		t.Fatalf("expected 76 native rows, got %d", len(rows))
	}
	for i, row := range rows {
		id, api, want := row[0], row[1], "G3OUT="+row[5]
		t.Run(id+"/"+api, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", id, dir, i+2, row[2], api)
			class, ok := classes[id]
			if !ok {
				t.Fatalf("unexpected probe %q", id)
			}
			file := class + ".cls"
			source, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", file)
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); analysis.HasErrors() {
				t.Fatalf("native compiled; Glade diagnostics=%v", analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			driver := "System.debug(LoggingLevel.ERROR, 'G3OUT=' + " + class + ".probe());"
			result, err := runAnonymousObservation(t, runner, index, driver, "67.0")
			if err != nil || len(result.Debug) != 1 || result.Debug[0] != want {
				t.Fatalf("native=%q; Glade=%q, error=%v", want, result.Debug, err)
			}
		})
	}
}
