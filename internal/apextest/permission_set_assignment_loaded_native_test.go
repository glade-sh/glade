package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const permissionSetAssignmentLoadedFixture = "testdata/conformance/permission_set_assignment_loaded"

// permissionSetAssignmentLoadedRows returns the native assertion message of
// every PsaLoadedProbe method, keyed by source API and method.
func permissionSetAssignmentLoadedRows(t *testing.T) map[string]map[string]string {
	t.Helper()
	file, err := os.Open(filepath.Join(permissionSetAssignmentLoadedFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	method := regexp.MustCompile(`(?:^|; )(\w+)=Fail System\.AssertException: `)
	out := make(map[string]map[string]string)
	for _, row := range rows[1:] {
		if row[0] != "PsaLoadedProbe" {
			continue
		}
		if row[2] != "istest" || row[4] != "Failed" {
			t.Fatalf("unexpected native row %q", row[:5])
		}
		bounds := method.FindAllStringSubmatchIndex(row[5], -1)
		methods := make(map[string]string, len(bounds))
		for i, b := range bounds {
			end := len(row[5])
			if i+1 < len(bounds) {
				end = bounds[i+1][0]
			}
			methods[row[5][b[2]:b[3]]] = row[5][b[1]:end]
		}
		out[row[1]] = methods
	}
	return out
}

// runPermissionSetAssignmentLoadedProbe runs the captured class at api and
// returns each method's assertion message.
func runPermissionSetAssignmentLoadedProbe(t *testing.T, api, scratchDefinition string) map[string]string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(permissionSetAssignmentLoadedFixture, "force-app/main/default/classes/PsaLoadedProbeTest.cls"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratchDefinition)
	path := filepath.Join(root, "force-app/main/default/classes/PsaLoadedProbeTest.cls")
	writeFile(t, path, string(source))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	results := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	got := make(map[string]string)
	for _, suite := range results.Suites {
		for _, c := range suite.Cases {
			if c.Status != testreport.StatusFail || c.Problem == nil {
				got[c.MethodName] = "status " + string(c.Status)
				continue
			}
			got[c.MethodName] = strings.TrimSpace(c.Problem.Message)
		}
	}
	return got
}

// permissionSetAssignmentLoadedUnmodeled lists the native cells this replay
// does not compare. Each keeps its merge-base result.
var permissionSetAssignmentLoadedUnmodeled = map[string][]string{
	// The describe channel also reports the PermissionSet field count, the
	// PermissionSetGroup IsDeleted load and the API 50.0 assignment shape.
	// None of them is part of this change.
	"loadedDefaults": {"50.0", "62.0", "66.0", "67.0", "68.0"},
	// Rows that assign the org's two oldest permission sets fail natively on
	// license and profile rules for seeded sets. The local org does not model
	// those sets. At APIs 67.0 and 68.0 the loaded rows fail earlier, on the
	// loaded fields, and are compared.
	"typedNullExisting":  {"50.0", "62.0", "66.0", "67.0", "68.0"},
	"typedPartial":       {"50.0", "62.0", "66.0", "67.0", "68.0"},
	"loadedExistingOnly": {"50.0", "62.0", "66.0"},
	"loadedNullExisting": {"50.0", "62.0", "66.0"},
	"loadedPartial":      {"50.0", "62.0", "66.0"},
}

// NATIVE psa-loaded internal/apextest/testdata/conformance/permission_set_assignment_loaded/org.tsv:2-6 istest 50.0,62.0,66.0,67.0,68.0
// The capture org also enabled two scratch features. The replay runs on the
// plain Developer shape, where the loaded-default rules apply.
func TestPermissionSetAssignmentLoadedNative(t *testing.T) {
	native := permissionSetAssignmentLoadedRows(t)
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			want := native[api]
			if len(want) != 15 {
				t.Fatalf("expected 15 native methods, got %d", len(want))
			}
			got := runPermissionSetAssignmentLoadedProbe(t, api, `{"edition":"Developer"}`)
			names := make([]string, 0, len(want))
			for name := range want {
				names = append(names, name)
			}
			slices.Sort(names)
			compared := 0
			for _, name := range names {
				if slices.Contains(permissionSetAssignmentLoadedUnmodeled[name], api) {
					continue
				}
				compared++
				if got[name] != strings.TrimSpace(want[name]) {
					t.Errorf("%s:\n got    %q\n native %q", name, got[name], want[name])
				}
			}
			if compared < 9 {
				t.Fatalf("compared only %d native methods", compared)
			}
		})
	}
}
