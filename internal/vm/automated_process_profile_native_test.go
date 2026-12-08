package vm_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The profile and Lead observations include both anonymous and named-test transactions.
func TestAutomatedProcessProfileProjectionNativeConformance(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	data, err := os.ReadFile("../server/testdata/conformance/rest_api_version_routes/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	observed := 0
	for _, line := range strings.Split(string(data), "\n") {
		cells := strings.Split(line, "\t")
		if !strings.HasPrefix(cells[0], "R3G3-review-profile-lead_Apex") {
			continue
		}
		if len(cells) != 9 || cells[3] != "true" || cells[4] != "true" {
			t.Fatalf("invalid profile capture %q", line)
		}
		api, route := cells[1], cells[2]
		var want struct {
			HasProfileId, ProfileIsNull, IsUnreadByOwner bool
			Status, DefaultStatus                        string
			StoredStatusMatchesPicklistDefault           bool
		}
		if err := json.Unmarshal([]byte(cells[5]), &want); err != nil {
			t.Fatal(err)
		}
		observed++
		t.Run(route+"/"+api, func(t *testing.T) {
			source := fmt.Sprintf(`
User row = [SELECT ProfileId, Profile.Name FROM User WHERE UserType = 'AutomatedProcess' LIMIT 1];
System.assertEquals(%t, row.ProfileId != null, 'row.ProfileId != null');
System.assertEquals(%t, row.Profile == null, 'row.Profile == null');
Lead item = new Lead(LastName='Probe', Company='Probe');
insert item;
item = [SELECT Status, IsUnreadByOwner FROM Lead WHERE Id=:item.Id];
String defaultStatus;
for (Schema.PicklistEntry entry : Lead.Status.getDescribe().getPicklistValues()) {
    if (entry.isDefaultValue()) defaultStatus = entry.getValue();
}
System.assertEquals(%t, item.IsUnreadByOwner, 'item.IsUnreadByOwner');
`, want.HasProfileId, want.ProfileIsNull, want.IsUnreadByOwner)
			if route == "isTest" {
				if cells[6] != api {
					t.Fatalf("captured class API %s, want %s", cells[6], api)
				}
				source += fmt.Sprintf("System.assertEquals(%t, item.Status == defaultStatus, 'item.Status == defaultStatus');", want.StoredStatusMatchesPicklistDefault)
				const class = "AutomatedProcessProfileProbe"
				const path = "force-app/main/default/classes/" + class + ".cls"
				root := t.TempDir()
				if err := os.CopyFS(root, fstest.MapFS{
					"sfdx-project.json":               {Data: []byte(`{"sourceApiVersion":"` + api + `","packageDirectories":[{"path":"force-app","default":true}]}`)},
					"config/project-scratch-def.json": {Data: []byte(`{"edition":"Developer","features":[],"settings":{}}`)},
					path:                              {Data: []byte("@isTest private class " + class + " { @isTest static void probe() {" + source + "} }")},
					path + "-meta.xml":                {Data: []byte("<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>")},
				}); err != nil {
					t.Fatal(err)
				}
				index := typesys.Build(mustLoadProject(t, root), schema.Schema{})
				run := apextest.Run(index, apextest.Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					detail, _ := json.Marshal(run.Suites)
					t.Fatalf("named profile and Lead probe: %s", detail)
				}
				return
			}
			if route != "anonymous" || want.Status == "" || want.DefaultStatus == "" {
				t.Fatalf("invalid anonymous capture %q", line)
			}
			source += fmt.Sprintf("System.assertEquals('%s', item.Status); System.assertEquals('%s', defaultStatus);", apexQuote(want.Status), apexQuote(want.DefaultStatus))
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
			storage.EnsureStandardObject(&org, "Lead")
			storage.EnsureStandardObject(&org, "Profile")
			storage.EnsureStandardObject(&org, "User")
			const profileID = storage.ID("00e000000000005")
			const userID = storage.ID("005000000000003")
			org.Objects["Profile"].Records[profileID] = storage.Record{
				ID: profileID, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("Standard User")},
			}
			org.Objects["User"].Records[userID] = storage.Record{
				ID: userID, Object: "User", Fields: map[string]storage.Value{
					"UserType": storage.StringValue("AutomatedProcess"), "ProfileId": storage.IDValue(profileID),
				},
			}
			machine := vm.New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
	if observed != 32 {
		t.Fatalf("got %d native route/version pairs, want 32", observed)
	}
}
