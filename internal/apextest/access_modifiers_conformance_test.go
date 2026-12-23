package apextest

import (
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestAccessModifiersNativeConformance compares every error of the access
// words of a member, and that all other combinations deploy.
//
// NATIVE access words testdata/conformance/access_modifiers/rows.tsv:2-471 deploy 50.0, 58.0, 62.0, 67.0, 68.0
// NATIVE access words testdata/conformance/access_modifiers/org.tsv:2-19 deploy 50.0, 58.0, 62.0, 67.0, 68.0
func TestAccessModifiersNativeConformance(t *testing.T) {
	const dir = "access_modifiers"
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "conformance", dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	capture := readDeployCaptures(t, dir)["modifiers"]
	for _, api := range []string{"50.0", "58.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			want := maps.Clone(capture.rows)
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
				f := strings.Split(line, "\t")
				if len(f) != 6 {
					t.Fatalf("bad row %q", line)
				}
				if f[0] != api {
					continue
				}
				var at [3]int
				for i := range at {
					if at[i], err = strconv.Atoi(f[i+2]); err != nil {
						t.Fatal(err)
					}
				}
				want[deployRow{f[1], at[0], at[1], f[5]}] = at[2]
			}
			got := deployRows(t, absentTypeUsesIndex(t, api, developerOrg, capture.classes))
			if matched := compareDeployRows(t, want, got, func(deployRow) bool { return true }); matched == 0 {
				t.Fatal("no native error matched")
			}
		})
	}
}

// TestAccessModifiersInnerNativeConformance covers protected statics in plain
// classes, members of inner classes, and inner enums and interfaces.
//
// NATIVE access words of inner declarations testdata/conformance/access_modifiers_inner/rows.tsv:2-28 deploy 50.0, 62.0, 67.0, 68.0
func TestAccessModifiersInnerNativeConformance(t *testing.T) {
	capture := readDeployCaptures(t, "access_modifiers_inner")["modifiers"]
	// Salesforce repeats the access error of an enum; Glade reports it once.
	want := maps.Clone(capture.rows)
	for row := range want {
		if strings.HasPrefix(row.Class, "MfEn") {
			want[row] = 1
		}
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			got := deployRows(t, absentTypeUsesIndex(t, api, developerOrg, capture.classes))
			if matched := compareDeployRows(t, want, got, func(deployRow) bool { return true }); matched == 0 {
				t.Fatal("no native error matched")
			}
		})
	}
}
