package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestExecObjectReceiverPositionNativeConformance(t *testing.T) {
	for _, row := range testutil.ObjectAddDaysDiagnostics(t) {
		t.Run(row.API, func(t *testing.T) {
			t.Log(row.Citation)
			code, stderr := runNeighborAnonymous(t, row.API, testutil.ReceiverFixture, filepath.Join("08", "two-calls.anonymous.apex"), "")
			want := fmt.Sprintf("glade: GLADESEMA008: %d:%d %s\n", row.Line, row.Column, row.Problem)
			if code == 0 || stderr != want {
				t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr, want)
			}
		})
	}
}

func TestCheckSavedObjectCallPositionNativeConformance(t *testing.T) {
	const class = "NeighborReceiverProbe"
	body, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, "08", "two-calls.named.apex"))
	if err != nil {
		t.Fatal(err)
	}
	source := "public class " + class + " {\n    public static void runProbe() {\n        " +
		strings.ReplaceAll(strings.TrimSuffix(string(body), "\n"), "\n", "\n        ") + "\n    }\n}\n"
	rows := testutil.ReceiverRows(t, "R3G3-8_two-calls_named", "named", false, "50.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0")
	for _, row := range rows {
		t.Run(row.API, func(t *testing.T) {
			t.Log(row.Citation)
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.API))
			writeNeighborOverrideClass(t, root, class, row.ClassAPI, source)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache"}, &stdout, &stderr)
			want := fmt.Sprintf("%s.cls:%d:%d\nerror GLADESEMA008 %s\n", class, row.Line, row.Column, row.Problem)
			if code == 0 || !strings.Contains(stdout.String(), want) {
				t.Fatalf("check exit=%d output=%q stderr=%q, want %q", code, stdout.String(), stderr.String(), want)
			}
		})
	}
}

func TestExecObjectFieldPositionNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/g2p_object_diagnostics"
	// NATIVE SafeMember ../apextest/testdata/conformance/g2p_object_diagnostics/org.tsv:496 anonymous 62.0
	row := readSemaNativeTSV(t, dir, "org.tsv")[495]
	if row[1] != "SafeMember" || row[2] != "62.0" || row[3] != "anonymous" {
		t.Fatalf("unexpected native observation: %q", row)
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "run.apex"), "Object holder = new Account();\nObject result = holder?.Name;")
	code, stderr := runNeighborAnonymous(t, row[2], root, "run.apex", "")
	want := fmt.Sprintf("glade: GLADESEMA027: %s:%s %s\n", row[7], row[8], row[6])
	if code == 0 || stderr != want {
		t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr, want)
	}
}
