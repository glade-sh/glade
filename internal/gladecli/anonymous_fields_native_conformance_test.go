package gladecli

import (
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnonymousUnboundedFieldsNativeConformance(t *testing.T) {
	checkAnonymousFieldsRows(t, "g2-34", 36)
}

func checkAnonymousFieldsRows(t *testing.T, probe string, count int) {
	t.Helper()
	const dir = "../apextest/testdata/conformance/api50_51_gates"
	file, err := os.Open(filepath.Join(dir, "neighbor-"+probe, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != count+1 {
		t.Fatalf("got %d oracle rows, want %d", len(rows)-1, count)
	}
	releaseStaleRuntimeCaches(t)
	for i, row := range rows[1:] {
		id, api, route, compiled, success, outcome := row[0], row[1], row[2], row[3], row[4], row[5]
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			t.Logf("NATIVE %s internal/apextest/testdata/conformance/api50_51_gates/neighbor-%s/org.tsv:%d %s %s", id, probe, i+2, route, api)
			if route != "anonymous-local" || compiled != "false" || success != "false" {
				t.Fatalf("unexpected native case %v", row)
			}
			parts := strings.Split(id, "_")
			if len(parts) != 9 {
				t.Fatalf("invalid native case ID %q", id)
			}
			body, err := os.ReadFile(filepath.Join(dir, "neighbor-g2-34", parts[3]+"-"+parts[4]+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			source := "class G2QueryBox {\n    public void verify() {\n        " + string(body) + "    }\n}\nnew G2QueryBox().verify();\n"
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			want := strings.ReplaceAll(strings.TrimPrefix(outcome, "compile error: "), " \\n ", "\n")
			err = runExec(context.Background(), []string{"--project", root, "--json", source}, io.Discard)
			if err == nil || strings.TrimPrefix(err.Error(), "GLADESEMA_QUERY_CONTRACT: ") != want {
				t.Errorf("compile error = %q, want %q", err, want)
			}
		})
	}
}

func TestAnonymousFieldsVersionExcerptNativeConformance(t *testing.T) {
	checkAnonymousFieldsRows(t, "g2-35", 2)
}
