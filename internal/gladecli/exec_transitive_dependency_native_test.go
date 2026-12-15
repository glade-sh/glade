package gladecli

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecTransitiveDependencyNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/compile_diagnostics/neighbor_r3g3/transitive"
	capture, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()
	reader := csv.NewReader(capture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 || strings.Join(rows[0], ",") != "id,api,route,compiled,success,outcome,class_api,trigger_api,residue" {
		t.Fatalf("invalid transitive dependency matrix: %d rows, %v", len(rows), err)
	}

	source, err := os.ReadFile(filepath.Join(fixture, "transitive.anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range rows[1:] {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE transitive saved-class diagnostic internal/apextest/testdata/conformance/compile_diagnostics/neighbor_r3g3/transitive/org.tsv:%d %s %s", i+2, row[2], api)
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			for _, name := range []string{"NeighborG3Mid", "NeighborG3Root", "NeighborG3Top"} {
				body, err := os.ReadFile(filepath.Join(fixture, name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeTestFile(t, path, string(body))
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")
			}
			err := runExec(context.Background(), []string{"--project", root, "--dry-run", string(source)}, io.Discard)
			if err == nil {
				t.Fatalf("expected native compile error %q", row[5])
			}
			got := "compile " + strings.Join(strings.Fields(err.Error()), " ")
			if got != row[5] {
				t.Fatalf("Glade %q; native %q", got, row[5])
			}
		})
	}
}

func TestExecQualifiedClassLiteralNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_saved_references"
	// NATIVE qualified valid, API 62.0, g2p_saved_references/org.tsv:272.
	row := readSemaNativeTSV(t, fixture, "org.tsv")[271]
	if row[1] != "qualified" || row[2] != "62.0" || row[3] != "valid" || row[4] != "anonymous" {
		t.Fatalf("unexpected native observation %q", row)
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixture, "sources", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	tc := savedCompileCase{
		Route: row[4], Source: read("qualified.apex"), DependencyAPI: row[2],
		Classes: map[string]string{
			"SdKeys": read("SdKeys.cls"), "SdProvider": read("SdProvider-valid.cls"), "SdPalette": read("SdPalette.cls"),
		},
	}
	want := fmt.Sprintf("compile %s:%s %s", row[8], row[9], row[7])
	if got := replaySavedCompilation(t, tc, row[2], want); got != want {
		t.Fatalf("glade exec %q, native %q", got, want)
	}
}
