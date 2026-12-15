package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestUpsertDuplicateNamedNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/upsert_duplicate_native"
	const class = "Case197Probe"
	const header = "api,case,status,created,count"
	native := readReleaseGateTSV(t, filepath.Join(fixture, "versioned-istest.tsv"), header)
	independent := readReleaseGateTSV(t, filepath.Join(fixture, "versioned.tsv"), header)
	apis := nativeAPIs50Through68()
	for _, row := range independent {
		if !slices.Contains(apis, row[0]) {
			t.Fatalf("unexpected independent capture API %q", row[0])
		}
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range native {
				if row[0] != api {
					continue
				}
				if row[1] == "" || want[row[1]] != "" {
					t.Fatalf("empty or duplicate case: %v", row)
				}
				want[row[1]] = "Assertion Failed: OBSERVED|" + strings.Join(row[1:], "|")
			}
			if len(want) != 24 {
				t.Fatalf("native API %s has %d cases; want 24", api, len(want))
			}
			checked := map[string]bool{}
			for _, row := range independent {
				if row[0] != api {
					continue
				}
				expected := "Assertion Failed: OBSERVED|" + strings.Join(row[1:], "|")
				if checked[row[1]] || want[row[1]] != expected {
					t.Fatalf("independent upsert captures differ or repeat at %s/%s", api, row[1])
				}
				checked[row[1]] = true
			}
			if len(checked) != 24 {
				t.Fatalf("independent API %s has %d cases; want 24", api, len(checked))
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			base := filepath.Join(root, "force-app/main/default")
			for _, rel := range []string{
				"classes/Case197Probe.cls",
				"permissionsets/Case197Probe.permissionset-meta.xml",
				"matchingRules/Contact.matchingRule-meta.xml",
				"duplicateRules/Contact.Synthetic_Alert.duplicateRule-meta.xml",
				"duplicateRules/Contact.Synthetic_Block.duplicateRule-meta.xml",
				"objects/Contact/fields/RouteKey__c.field-meta.xml",
			} {
				dir := filepath.Join(fixture, "metadata")
				if strings.HasSuffix(rel, ".cls") {
					dir = fixture
				}
				data, err := os.ReadFile(filepath.Join(dir, filepath.Base(rel)))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(base, rel), string(data))
			}
			writeFile(t, filepath.Join(base, "classes", class+".cls-meta.xml"), "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			writeCapturedAssignments(t, root, class)
			index := loadTestIndex(t, root)
			if a := sema.Analyze(index); index.HasErrors() || a.HasErrors() {
				t.Fatalf("native project accepted: %v %v", index.Diagnostics, a.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 24 {
				t.Fatalf("named case selection: %+v", run.Summary())
			}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					expected, ok := want[c.MethodName]
					if !ok {
						t.Fatalf("unexpected or duplicate named case %q", c.MethodName)
					}
					delete(want, c.MethodName)
					if c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != expected {
						t.Errorf("%s: native %q; Glade %+v", c.MethodName, expected, c.Problem)
					}
				}
			}
			if len(want) != 0 {
				t.Fatalf("unexecuted native cases: %v", want)
			}
		})
	}
}
