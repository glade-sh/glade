package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

var dependentPermissions = regexp.MustCompile(`(set=\w+)\+[\w+]+`)

// A custom profile without grants reads Organization and Profile only with View
// Setup and Configuration, Holiday always, and Asset and Contract never.
//
// NATIVE organization_view_setup/org.tsv OrgCapT istest 50.0, 62.0, 67.0, 68.0
func TestOrganizationNeedsViewSetupNative(t *testing.T) {
	const dir = "testdata/conformance/organization_view_setup"
	want := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		methods := map[string]string{}
		for _, outcome := range strings.Split(row["outcome"], "; ") {
			method, message, ok := strings.Cut(outcome, "=Fail System.AssertException: ")
			if !ok {
				t.Fatalf("no outcome in %q", outcome)
			}
			// Salesforce wants the permissions that a permission depends on and the
			// class adds them; Glade takes the permission alone.
			methods[method] = dependentPermissions.ReplaceAllString(message, "$1")
		}
		if len(methods) != 10 {
			t.Fatalf("%s %s has %d methods", row["run"], row["api"], len(methods))
		}
		if known := want[row["api"]]; known != nil {
			compareMessages(t, methods, known)
		}
		want[row["api"]] = methods
	}
	for api, methods := range want {
		root := t.TempDir()
		base := filepath.Join(root, "force-app/main/default")
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
		for from, to := range map[string]string{"OrgCapT.cls": "classes/OrgCapT.cls", "OrgCapBare.profile-meta.xml": "profiles/OrgCapBare.profile-meta.xml"} {
			source, err := os.ReadFile(filepath.Join(dir, from))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(base, to), string(source))
		}
		writeFile(t, filepath.Join(base, "classes/OrgCapT.cls-meta.xml"), `<ApexClass `+parentTypesMetadata+`><apiVersion>`+api+`</apiVersion></ApexClass>`)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := deployedProfileMessages(t, root)
				for method := range methods {
					got[method] = "Assertion Failed: " + got[method]
				}
				compareMessages(t, got, methods)
			})
		}
	}
}
