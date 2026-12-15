package gladecli

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE the named reader sees 0, 1, 0 records and has a present false,
// true, false UserRecordAccess row after real commits. See
// manual_read_lifecycle/org.tsv (mutations at API 67.0 and at API 62.0).
func TestManualReadCommittedNativeConformance(t *testing.T) {
	base := filepath.Join(criteriaSharingFixtures, "manual_read_lifecycle")
	rows := readCriteriaTSV(t, filepath.Join(base, "org.tsv"))
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		replay := func(t *testing.T, mutationAPI, prefix string) {
			root := t.TempDir()
			source := filepath.Join(base, "project")
			if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				writeTestFile(t, filepath.Join(root, "force-app/main/default", rel), strings.ReplaceAll(string(b), "67.0", api))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(filepath.Join(base, "project-scratch-def.json"))
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(b))
			setSourceAPI := func(version string) {
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+version+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			}
			db := filepath.Join(root, "state.sqlite")
			act := func(name string) {
				t.Helper()
				script, err := os.ReadFile(filepath.Join(base, name+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				setSourceAPI(mutationAPI)
				runCriteriaExec(t, root, db, string(script)+"\nSystem.debug('OBS|done');")
			}
			observe := func() string {
				t.Helper()
				store, org, err := openDBStore(nil, db, root)
				if err != nil {
					t.Fatal(err)
				}
				if err := store.Close(); err != nil {
					t.Fatal(err)
				}
				state, err := awaitDAPStartup(context.Background(), root, nil)
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				machine.SetCurrentNamespace(org.Namespace)
				machine.EnableTestContext()
				if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, state.runtime); err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(`
User u=[SELECT Id FROM User WHERE Alias='shr' LIMIT 1];
ShareProbe__c r=[SELECT Id FROM ShareProbe__c WHERE Name='commit-control' LIMIT 1];
List<UserRecordAccess> a=[SELECT RecordId,HasReadAccess FROM UserRecordAccess WHERE UserId=:u.Id AND RecordId=:r.Id];
Integer visible; System.runAs(u) { visible=ShareProbeReader.countRows(r.Id); }
System.debug('row='+a.size()+':read='+(a.isEmpty() ? 'missing' : String.valueOf(a[0].HasReadAccess))+':query='+visible);`, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Debug) != 1 {
					t.Fatalf("expected one observation, got %v", result.Debug)
				}
				return result.Debug[0]
			}
			const query = `
User u=[SELECT Id FROM User WHERE Alias='shr' LIMIT 1];
ShareProbe__c r=[SELECT Id FROM ShareProbe__c WHERE Name='commit-control' LIMIT 1];
List<UserRecordAccess> a=[SELECT RecordId,HasReadAccess FROM UserRecordAccess WHERE UserId=:u.Id AND RecordId=:r.Id];
System.debug('OBS|row='+a.size()+':read='+(a.isEmpty() ? 'missing' : String.valueOf(a[0].HasReadAccess)));`
			check := func(id, got string) {
				t.Helper()
				for _, row := range rows {
					if row["id"] == prefix+id && row["api"] == api {
						_, want, _ := strings.Cut(row["outcome"], "Assertion Failed: ")
						if want == "" || got != want {
							t.Errorf("%s: Glade=%q native=%q", id, got, want)
						}
						return
					}
				}
				t.Fatalf("missing native row for %s%s at %s", prefix, id, api)
			}
			act("setup")
			act("insert")
			for _, phase := range []string{"denied", "granted", "revoked"} {
				if phase == "granted" {
					act("grant")
				}
				if phase == "revoked" {
					act("revoke")
				}
				setSourceAPI(api)
				check("committed_"+phase, observe())
				check("anonymous_"+phase, runCriteriaExec(t, root, db, query))
			}
		}
		t.Run(api+"/mutation-67.0", func(t *testing.T) {
			replay(t, "67.0", "manual_read_")
		})
		t.Run(api+"/mutation-62.0", func(t *testing.T) {
			replay(t, "62.0", "manual_read_api62_")
		})
	}
}

// NATIVE projection_controls/org.tsv records anonymous APIs 50.0 through 68.0.
// Other projections preserve their pre-existing empty named projection.
func TestManualReadUncapturedProjection(t *testing.T) {
	rows := readCriteriaTSV(t, filepath.Join(criteriaSharingFixtures, "custom_manual_share_lifecycle", "projection_controls", "org.tsv"))
	type projectionControl struct{ name, api, model, rowID string }
	controls := []projectionControl{
		{"api68", "68.0", "Private", "api68_projection"},
		{"api68-granted", "68.0", "Private", "api68_granted_projection"},
		{"public", "67.0", "ReadWrite", ""},
		{"extra-field", "67.0", "Private", "api67_extra_field"},
		{"extra-field-granted", "67.0", "Private", ""},
		{"view-all", "67.0", "Private", ""},
		{"role", "67.0", "Private", ""},
	}
	for _, row := range rows {
		if row["id"] == "api68_projection" || row["id"] == "api68_granted_projection" || row["id"] == "api67_extra_field" {
			continue
		}
		controls = append(controls, projectionControl{
			"extra-field-" + row["api"], row["api"], "Private", row["id"],
		})
	}
	for _, tc := range controls {
		t.Run(tc.name, func(t *testing.T) {
			base := filepath.Join(criteriaSharingFixtures, "manual_read_lifecycle")
			root := t.TempDir()
			source := filepath.Join(base, "project")
			if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				content := strings.ReplaceAll(string(b), "67.0", tc.api)
				content = strings.ReplaceAll(content, "<sharingModel>Private</sharingModel>", "<sharingModel>"+tc.model+"</sharingModel>")
				if tc.name == "view-all" {
					content = strings.ReplaceAll(content, "<viewAllRecords>false</viewAllRecords>", "<viewAllRecords>true</viewAllRecords>")
				}
				writeTestFile(t, filepath.Join(root, "force-app/main/default", rel), content)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(filepath.Join(base, "project-scratch-def.json"))
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(b))
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+tc.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			db := filepath.Join(root, "state.sqlite")
			for _, name := range []string{"setup", "insert"} {
				script, err := os.ReadFile(filepath.Join(base, name+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				setup := string(script)
				if tc.name == "role" && name == "setup" {
					setup = strings.Replace(setup, "User u=new User(", "UserRole role=new UserRole(Name='Reader Role'); insert role; User u=new User(", 1)
					setup = strings.Replace(setup, "ProfileId=p.Id,", "ProfileId=p.Id,UserRoleId=role.Id,", 1)
				}
				runCriteriaExec(t, root, db, setup+"\nSystem.debug('OBS|done');")
			}
			if strings.HasSuffix(tc.name, "-granted") {
				script, err := os.ReadFile(filepath.Join(base, "grant.apex"))
				if err != nil {
					t.Fatal(err)
				}
				runCriteriaExec(t, root, db, string(script)+"\nSystem.debug('OBS|done');")
			}
			query := `
User u=[SELECT Id FROM User WHERE Alias='shr' LIMIT 1];
ShareProbe__c r=[SELECT Id FROM ShareProbe__c WHERE Name='commit-control' LIMIT 1];
List<UserRecordAccess> a=[SELECT RecordId,HasReadAccess FROM UserRecordAccess WHERE UserId=:u.Id AND RecordId=:r.Id];
System.debug('OBS|row='+a.size()+':read='+(a.isEmpty() ? 'missing' : String.valueOf(a[0].HasReadAccess)));`
			if strings.HasPrefix(tc.name, "extra-field") {
				query = strings.Replace(query, "RecordId,HasReadAccess FROM", "RecordId,HasReadAccess,HasEditAccess FROM", 1)
			}
			got := runCriteriaExec(t, root, db, query)
			want := "row=0:read=missing"
			if rowID := tc.rowID; rowID != "" {
				want = ""
				for _, row := range rows {
					if row["id"] == rowID && row["api"] == tc.api {
						want = row["outcome"]
					}
				}
				if want == "" {
					t.Fatalf("missing native row for %s", rowID)
				}
			}
			if got != want {
				t.Fatalf("projection: got %s, want %s", got, want)
			}
		})
	}
}
