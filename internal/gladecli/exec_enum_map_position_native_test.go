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
	for _, row := range testutil.EnumMapPutDiagnostics(t) {
		t.Run(row.API, func(t *testing.T) {
			checkExecEnumMapPosition(t, row, false)
		})
	}
}

func TestExecEnumMapPutDryRunNativeConformance(t *testing.T) {
	rows := testutil.ReceiverRows(t, "R3G3-5_string-key_anonymous", "anonymous", false,
		"62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0")
	for _, row := range rows {
		if row.API == "62.0" {
			t.Run(row.API, func(t *testing.T) {
				checkExecEnumMapPosition(t, row, true)
			})
			continue
		}
		// The org rejected an unrelated type before reaching the enum-key call.
		if row.Line != 1 || row.Column != 1 || row.Problem != "Invalid type: System.DisplayType" {
			t.Fatalf("%s: unexpected capture: %+v", row.Citation, row)
		}
	}
}

func checkExecEnumMapPosition(t *testing.T, row testutil.ReceiverDiagnosticRow, dryRun bool) {
	t.Helper()
	t.Log(row.Citation)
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
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
		`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.API))
	path := filepath.Join(root, "force-app/main/default/classes", class)
	writeTestFile(t, path, string(enum))
	if row.ClassAPI != "n/a" {
		writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row.ClassAPI+"</apiVersion></ApexClass>")
	}
	args := []string{"exec", "--project", root}
	if dryRun {
		args = append(args, "--dry-run")
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), append(args, string(source)), &stdout, &stderr)
	want := fmt.Sprintf("glade: GLADESEMA023: line %d, column %d: %s\n", row.Line, row.Column, row.Problem)
	if code == 0 || stderr.String() != want {
		t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr.String(), want)
	}
}
