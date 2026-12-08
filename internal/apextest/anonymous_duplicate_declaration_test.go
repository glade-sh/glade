package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestAnonymousDuplicateTypeNameNative(t *testing.T) {
	const dir = "../gladecli/testdata/conformance/anonymous_declarations"
	source, err := os.ReadFile(filepath.Join(dir, "28-duplicate.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 19 {
		t.Fatalf("got %d native rows, want API versions 50 through 68", len(rows))
	}
	for _, row := range rows {
		t.Run(row[1], func(t *testing.T) {
			if row[2] != "anonymous" || row[3] != "false" || row[4] != "false" {
				t.Fatalf("unexpected duplicate declaration capture: %v", row)
			}
			index := typesys.Index{Project: typesys.ProjectInfo{SourceAPIVersion: row[1]}}
			prepared, err := PrepareAnonymousSource(string(source), index, row[1])
			defer prepared.Close()
			var compileError *AnonymousDeclarationCompileError
			if !errors.As(err, &compileError) || "compile error: "+compileError.Error() != row[5] {
				t.Fatalf("duplicate declaration: got %v, want %q", err, row[5])
			}
		})
	}
}
