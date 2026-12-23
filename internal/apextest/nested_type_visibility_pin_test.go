package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// TestHiddenTypeAnonymousNativeRows runs the scripts of hidden_type_anonymous.
// The org reports the first problem of a script. TestDeployedComponentsNativeRows
// holds the same uses in saved Apex.
func TestHiddenTypeAnonymousNativeRows(t *testing.T) {
	testAnonymousNativeRows(t, "testdata/conformance/hidden_type_anonymous", "UpcHost", 54)
}

// TestAnonymousMissingMethodNativeRows calls missing methods of project and
// local classes from anonymous Apex.
func TestAnonymousMissingMethodNativeRows(t *testing.T) {
	testAnonymousNativeRows(t, "testdata/conformance/anonymous_missing_methods", "UpeHost", 51)
}

// testAnonymousNativeRows compares the first error of each script in dir with
// the row of the org.
func testAnonymousNativeRows(t *testing.T, dir, host string, count int) {
	t.Helper()
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:]
	if len(rows) != count {
		t.Fatalf("org.tsv has %d rows, want %d", len(rows), count)
	}
	for _, row := range rows {
		cells := strings.Split(row, "\t")
		t.Run(cells[0]+"/"+cells[1], func(t *testing.T) {
			index := nestedVisibilityProject(t, "plain", cells[0], map[string]string{host: read(host + ".cls")})
			want := ""
			if cells[2] == "False" {
				want = cells[3] + ":" + cells[4] + " " + cells[5]
			}
			got, first := "", -1
			for _, d := range sema.AnalyzeAnonymous(index, read(filepath.Join("scripts", cells[1])), cells[0]).Diagnostics {
				if d.Severity != diagnostic.Error || d.Range == nil || first >= 0 && d.Range.Start.Offset >= first {
					continue
				}
				first = d.Range.Start.Offset
				at := d.Range.Start
				if d.NativePosition != nil {
					at = *d.NativePosition
				}
				got = fmt.Sprintf("%d:%d %s", at.Line, at.Column, nativeDiagnosticText(d))
			}
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

// TestSObjectQueryOfAbsentObjectReportsOnlyTheObject assigns a static query of
// an object the org does not have. Salesforce reports the object and no
// mismatched assignment (rows PinCustomUndeclared* and PinReferenceOnlyInteger of
// testdata/conformance/absent_type_uses, APIs 50.0 to 68.0).
func TestSObjectQueryOfAbsentObjectReportsOnlyTheObject(t *testing.T) {
	cases := []struct{ name, body string }{
		{"custom_undeclared_integer", "Integer n = [SELECT Id FROM Ghost__c];"},
		{"custom_undeclared_account", "Account a = [SELECT Id FROM Ghost__c LIMIT 1];"},
		{"reference_only_integer", "Integer n = [SELECT Id FROM AccountPlanObjectiveCategory];"},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, c := range cases {
			t.Run(api+"/"+c.name, func(t *testing.T) {
				source := "public class ProbeUse {\n static void m() {\n  " + c.body + "\n }\n}\n"
				classes := map[string]string{"V035Vis": nestedVisibilityFixture(t, "classes/V035Vis.cls"), "ProbeUse": source}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				// A declared custom object makes the project establish which objects exist.
				writeFile(t, filepath.Join(root, "force-app/main/default/objects/Other__c/Other__c.object-meta.xml"),
					`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Other</label><pluralLabel>Others</pluralLabel><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel><nameField><label>Name</label><type>Text</type></nameField></CustomObject>`)
				meta := "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>"
				for name, code := range classes {
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), code)
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"), meta)
				}
				var invalid, assignment bool
				for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if d.Severity == diagnostic.Error && strings.HasSuffix(d.File, "ProbeUse.cls") {
						invalid = invalid || strings.HasPrefix(nativeDiagnosticText(d), "Invalid type: Schema.")
						assignment = assignment || d.Code == "GLADESEMA018"
					}
				}
				if !invalid || assignment {
					t.Errorf("want Invalid type alone, got invalid=%v assignment=%v", invalid, assignment)
				}
			})
		}
	}
}

// TestNamespacedHiddenTypeNamedPositions pins every named row of
// namespace_anonymous_owner/org.tsv (namespaced owner, hidden or invalid type)
// to its native line and column (org.tsv column minus one, see below), API 62.0 and 67.0. The a13 class also repeats
// the hidden-type error at its later `valueOf(v != null)` mention, col 121 by
// the deploy receipt of the six V035OwnProbeT probes (outside oracle run, not a
// committed row); losing that repeat reopened those probes.
func TestNamespacedHiddenTypeNamedPositions(t *testing.T) {
	previous := nestedVisibilityDir
	nestedVisibilityDir = "testdata/conformance/namespace_anonymous_owner"
	defer func() { nestedVisibilityDir = previous }()
	classes := map[string]string{}
	entries, err := os.ReadDir(filepath.Join(nestedVisibilityDir, "classes"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".cls") {
			classes[strings.TrimSuffix(e.Name(), ".cls")] = nestedVisibilityFixture(t, "classes/"+e.Name())
		}
	}
	for _, row := range readNestedVisibilityRows(t) {
		if row.Route != "named" || row.Compile != "COMPILE_ERROR" || (row.API != "62.0" && row.API != "67.0") {
			continue
		}
		t.Run(row.API+"/"+row.Case, func(t *testing.T) {
			name := strings.TrimSuffix(filepath.Base(row.Source), ".cls")
			all := map[string]string{name: nestedVisibilityFixture(t, row.Source)}
			for k, v := range classes {
				all[k] = v
			}
			// The org.tsv named columns are one greater than the deploy receipts
			// and Glade's (a13 first error: org.tsv col 57, receipt and Glade 56).
			m := nestedVisibilityPattern.FindStringSubmatch(row.Observed)
			column, _ := strconv.Atoi(m[2])
			want := fmt.Sprintf("line %s col %d: %s", m[1], column-1, m[3])
			var got []string
			for _, d := range sema.Analyze(nestedVisibilityProject(t, "ns", row.API, all)).Diagnostics {
				if d.Severity == diagnostic.Error && d.Range != nil && strings.HasSuffix(d.File, name+".cls") {
					got = append(got, fmt.Sprintf("line %d col %d: %s", d.Range.Start.Line, d.Range.Start.Column, nativeDiagnosticText(d)))
				}
			}
			if !slices.Contains(got, want) {
				t.Errorf("Glade %q lacks native %q", got, want)
			}
			if row.Case == "a13" {
				repeat := "line 1 col 121: Type is not visible: gladens004.V035OwnPub.Pv"
				if !slices.Contains(got, repeat) {
					t.Errorf("a13: Glade %q lacks the later-mention repeat %q", got, repeat)
				}
			}
		})
	}
}
