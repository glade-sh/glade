package apextest

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestStandardFieldSupplementRouteCaptureIntegrity(t *testing.T) {
	const dir = "testdata/conformance/standard_field_supplement_routes"
	receipt, err := os.ReadFile(filepath.Join(dir, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"query.apex", "Case251Query62.cls", "Case251Query67.cls", "Case251Page59.page", "Case251Page67.page", "Case251Access.permissionset-meta.xml"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(receipt), fmt.Sprintf("%s %x\n", name, sha256.Sum256(data))) {
			t.Errorf("native capture source changed: %s", name)
		}
	}

	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	seen := map[[2]string]bool{}
	for _, row := range rows[1:] {
		key := [2]string{row[0], row[1]}
		if seen[key] || row[2] == "" {
			t.Fatalf("duplicate or empty observation for %v", key)
		}
		seen[key] = true
	}
	for _, version := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 61, 63, 64, 65} {
		for _, route := range []string{"anonymous", "istest", "ui-object-info", "ui-rejection", "visualforce",
			"istest-inline-order", "istest-inline-where", "istest-inline-systemmode", "istest-inline-usermode",
			"istest-inline-explicitgrant", "anonymous-bind-helper", "istest-bind-helper", "anonymous-direct-helper", "istest-direct-helper"} {
			if !seen[[2]string{fmt.Sprintf("%d.0", version), route}] {
				t.Fatalf("missing API %d route %s", version, route)
			}
		}
	}
}
