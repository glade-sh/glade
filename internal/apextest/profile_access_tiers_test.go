package apextest

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE custom_setting_access/org.tsv:2-10, shipped_profile_access/org.tsv:69-71,
// deployed_profile_object_access/org.tsv:2-5 istest 50.0-68.0.
// Exercise both sides of the describe and DML boundaries in both engines.
func TestProfileAccessTiers(t *testing.T) {
	for _, row := range []struct{ family, class, method, apis, facts string }{
		{"custom_setting_access", "SeHier", "h02", "50.0 57.0 58.0 59.0", "object insertUser updateUser deleteUser userMode insertSystem"},
		{"custom_setting_access", "SeHier", "h00", "50.0 53.0 54.0", "object userMode enforced stripRead stripCreate updateUser get"},
		{"shipped_profile_access", "PfObj", "p07", "50.0 62.0 67.0 68.0", "quicktext servicecontract asset account task"},
		{"shipped_profile_access", "PfObj", "p01", "62.0", "campaignmember orderitem opportunitylineitem pricebookentry solution"},
		{"shipped_profile_access", "PfDml", "p01", "50.0 58.0 59.0", "case.deleteUser campaign.insertUser product2.insertUser pricebook2.deleteUser account.insertUser"},
		{"deployed_profile_object_access", "OvAcc", "o0", "50.0 62.0 67.0 68.0", "object.product2 product2.updateUser"},
		{"deployed_profile_object_access", "OvAcc", "o2", "62.0", "object.product2 product2.updateUser"},
	} {
		dir := filepath.Join("testdata", "conformance", row.family)
		rows, _ := readAccessRows(t, filepath.Join(dir, "org.tsv"))
		facts := entityAccessFacts
		if row.family == "shipped_profile_access" {
			facts = shippedProfileFacts
		}
		for _, api := range strings.Fields(row.apis) {
			index := loadTestIndex(t, profileAccessProject(t, dir, "", api))
			want := facts(rows[accessKey{api, row.class, row.method}])
			for _, tier := range []string{"interpreter", "bound"} {
				t.Run(row.class+"/"+row.method+"/"+api+"/"+tier, func(t *testing.T) {
					defer vm.SetBoundTier(tier == "bound")()
					report := Run(index, Options{SelectedClasses: []string{row.class}, SelectedMethod: row.method, Parallelism: 1, NoDiskCache: true})
					if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("missing capture: %+v", report.Summary())
					}
					got := facts(strings.TrimPrefix(report.Suites[0].Cases[0].Problem.Message, "Assertion Failed: "))
					for _, key := range strings.Fields(row.facts) {
						expected, ok := want[key]
						actual, found := got[key]
						if !ok || !found || actual != expected {
							t.Errorf("%s got %q want %q", key, actual, expected)
						}
					}
				})
			}
		}
	}
}

// A loaded project shares schema with the seed. Reloading with no permission
// files must drop the marker without changing either earlier schema.
func TestProjectPermissionMetadataIsolation(t *testing.T) {
	for _, input := range []project.Project{
		{ProfileFiles: []string{"Example.profile-meta.xml"}},
		{PermissionSetFiles: []string{"Example.permissionset-meta.xml"}},
	} {
		seed := storage.ObjectState{}
		seed.Definition.Metadata = map[string]string{"existing": "kept"}
		org := storage.OrgState{Objects: map[string]storage.ObjectState{"PermissionSet": seed}}
		markProjectPermissions(&org, input)
		configured := org.Objects["PermissionSet"].Definition.Metadata
		markProjectPermissions(&org, project.Project{})
		plain := org.Objects["PermissionSet"].Definition.Metadata
		if seed.Definition.Metadata[storage.ProjectPermissionFiles] != "" || configured[storage.ProjectPermissionFiles] != "true" || plain[storage.ProjectPermissionFiles] != "" || plain["existing"] != "kept" {
			t.Fatalf("seed %v configured %v plain %v", seed.Definition.Metadata, configured, plain)
		}
	}
}

// NATIVE limited_profile_baseline_access/org.tsv, R2AccMin and R2AccCus.
// A partial insert reports an inaccessible or read-only object on its row.
func TestPartialInsertPermissionTiers(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "limited_profile_baseline_access")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		index := loadTestIndex(t, profileAccessProject(t, dir, "", api))
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				actual := map[string]string{}
				for _, suite := range Run(index, Options{SelectedClasses: []string{"R2AccMin", "R2AccCus"}, NoDiskCache: true, Parallelism: 1}).Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							actual[c.ClassName+"."+c.MethodName] = strings.TrimPrefix(c.Problem.ResultMessage(), "Assertion Failed: R2|")
						}
					}
				}
				compared := 0
				for _, row := range rows {
					if row["shape"] != "developer" || row["api"] != api || row["class"] != "R2AccMin" && row["class"] != "R2AccCus" {
						continue
					}
					switch row["method"] {
					case "kAccount", "kLead", "kTask", "kHoliday", "kProfile", "kOrganization":
					default:
						continue
					}
					key := row["class"] + "." + row["method"]
					var want, got map[string]any
					if json.Unmarshal([]byte(row["observation_json"]), &want) != nil || json.Unmarshal([]byte(actual[key]), &got) != nil || want["iu"] == nil || got["iu"] != want["iu"] {
						t.Errorf("%s got %v want %v", key, got["iu"], want["iu"])
					}
					compared++
				}
				if compared != 12 {
					t.Fatalf("compared %d rows", compared)
				}
			})
		}
	}
}
