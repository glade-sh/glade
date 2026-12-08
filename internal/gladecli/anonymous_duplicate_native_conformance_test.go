package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dap"
)

func TestAnonymousDuplicateDeclarationNativeConformance(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	dir := "testdata/conformance/anonymous_declarations"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("invalid native matrix (%d rows): %v", len(rows), err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "28-duplicate.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			if row[2] != "anonymous" || row[3] != "false" || row[4] != "false" {
				t.Fatalf("invalid capture: %v", row)
			}
			want := strings.TrimPrefix(row[5], "compile error: ")
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+row[1]+`"}`)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
			if code != 1 || strings.TrimSpace(stderr.String()) != "glade: "+want {
				t.Errorf("anonymous exit=%d stdout=%q stderr=%q, want %q", code, stdout.String(), stderr.String(), want)
			}

			// DAP reuses the anonymous compiler. Native Execute Anonymous is the
			// reference for the launch rejection.
			handler := dap.NewHandler(dap.Snapshot{})
			err := handleDAPLaunch(context.Background(), handler, dap.LaunchRequest{Source: string(source)}, root, "", false)
			if err == nil || err.Error() != want {
				t.Errorf("DAP launch error = %v, want %q", err, want)
			}
		})
	}
}
