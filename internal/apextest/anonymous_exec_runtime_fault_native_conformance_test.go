package apextest_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/gladecli"
)

func TestExecAnonymousRuntimeFaultNativeConformance(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	for _, family := range []string{"reduction_order_draft_suffix", "visualforce_exception_test_routes"} {
		dir := filepath.Join("testdata", "conformance", family)
		for _, row := range apextest.ReadNativeRouteTSV(t, filepath.Join(dir, "org.tsv")) {
			if row["route"] != "anonymous" {
				continue
			}
			t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
				root := t.TempDir()
				apextest.CopyNativeRouteProject(t, filepath.Join(dir, "project"), root, row["api"])
				body, err := os.ReadFile(filepath.Join(dir, "anonymous", row["id"]+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				var stderr bytes.Buffer
				code := gladecli.Run(t.Context(), []string{"exec", "--project", root, string(body)}, io.Discard, &stderr)
				if want := "glade: " + row["outcome"] + "\n"; code != 1 || stderr.String() != want {
					t.Errorf("exit %d, stderr %q, want exit 1 and %q", code, &stderr, want)
				}
			})
		}
	}
}
