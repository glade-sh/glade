package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// b5b9_probe/org.tsv contains Customer from 53.0 and ProductSellingModelId
// from 55.0 in P10. Reversing source versions also exercises warmed describes.
func TestCommerceDescribeWarmVersions(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"})
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "Customer")
	storage.EnsureStandardObject(&org, "PricebookEntry")
	machine := New(nil)
	machine.SetOrg(&org)
	const source = `Map<String, Schema.SObjectType> all = Schema.getGlobalDescribe();
System.debug(String.valueOf(all.containsKey('Customer')) + '|' +
    String.valueOf(all.get('PricebookEntry').getDescribe().fields.getMap().containsKey('ProductSellingModelId')));`
	for _, tc := range []struct{ api, want string }{
		{"52.0", "false|false"},
		{"53.0", "true|false"},
		{"55.0", "true|true"},
		{"54.0", "true|false"},
		{"52.0", "false|false"},
	} {
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: tc.api})
		if err != nil {
			t.Fatal(err)
		}
		machine.ResetLimits()
		got, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Debug) != 1 || got.Debug[0] != tc.want {
			t.Errorf("API %s describe = %q, native = %q (features %v)", tc.api, got.Debug, tc.want, org.ResolvedFeaturesReadOnly())
		}
	}
}

// A full Name sort follows the labels. A dynamic or anonymous window of one row
// follows the stored names, where System Administrator is first
// (internal/soql/testdata/profile_stored_name_order/org.tsv).
func TestCommunitiesProfileWindowRoutes(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"})
	storage.EnsureDeterministicPlatformData(&org)
	machine := namesOnlyProbeVM(&org, false, false)
	const api = "68.0"
	for _, tc := range []struct {
		name  string
		query string
		named bool
		want  string
	}{
		{"full-name-sort", "[SELECT Name, UserLicense.Name FROM Profile ORDER BY Name]", true, "Analytics Cloud Integration User"},
		{"dynamic-window", "Database.query('SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1')", true, "System Administrator"},
		{"direct-anonymous-window", "[SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1]", false, "System Administrator"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "List<Profile> records = " + tc.query + "; return records[0].Name;"
			if !tc.named {
				source = "List<Profile> records = " + tc.query + "; System.debug(records[0].Name);"
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine.ResetLimits()
			var got string
			if tc.named {
				got = executeNamesOnlyProbe(machine, program, api, namesOnlyCallers[0], true)
			} else {
				result, err := machine.Execute(program)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("anonymous Profile window result = %q, error = %v", result.Debug, err)
				}
				got = result.Debug[0]
			}
			if got != tc.want {
				t.Errorf("first Profile = %q, want %q", got, tc.want)
			}
		})
	}
}
