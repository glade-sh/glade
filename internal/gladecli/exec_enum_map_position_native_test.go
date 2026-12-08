package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// Replay the Tooling Execute Anonymous body through exec with the deployed
// enum's class API independent of the anonymous request version.
func TestExecEnumMapPositionNativeConformance(t *testing.T) {
	const class = "NeighborG3EnumInput.cls"
	dir := filepath.Join(testutil.ReceiverFixture, "05")
	enum, err := os.ReadFile(filepath.Join(dir, class))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "string-key.anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range testutil.EnumMapPutDiagnostics(t) {
		t.Run(row.API, func(t *testing.T) {
			t.Log(row.Citation)
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.API))
			path := filepath.Join(root, "force-app/main/default/classes", class)
			writeTestFile(t, path, string(enum))
			writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row.ClassAPI+"</apiVersion></ApexClass>")
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
			want := fmt.Sprintf("glade: GLADESEMA023: line %d, column %d: %s\n", row.Line, row.Column, row.Problem)
			if code == 0 || stderr.String() != want {
				t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr.String(), want)
			}
		})
	}
}
