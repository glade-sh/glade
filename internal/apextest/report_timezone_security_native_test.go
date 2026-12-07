package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/vm"
)

// The no-share Standard User observations at API 50 are catalog-timezone-security/org.tsv:30-31.
func TestReportTimezoneSecurityNative(t *testing.T) {
	const dir = "../resource/testdata/report_rows_capture/catalog-timezone-security"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	for _, name := range []string{"reports", "permissionsets"} {
		if err := os.CopyFS(filepath.Join(root, "force-app/main/default", name), os.DirFS(filepath.Join(dir, name))); err != nil {
			t.Fatal(err)
		}
	}
	// Reproduce the native deployment prerequisites recorded in RUN-FACTS.txt.
	permPath := filepath.Join(root, "force-app/main/default/permissionsets/B6ReportRunner.permissionset-meta.xml")
	permSource, err := os.ReadFile(permPath)
	if err != nil {
		t.Fatal(err)
	}
	var prerequisites strings.Builder
	for _, name := range []string{"ViewRoles", "ViewDataLeakageEvents", "ViewEventLogFiles", "ViewPlatformEvents", "ViewPublicDashboards"} {
		prerequisites.WriteString("<userPermissions><enabled>true</enabled><name>" + name + "</name></userPermissions>")
	}
	writeFile(t, permPath, strings.Replace(string(permSource), "</PermissionSet>", prerequisites.String()+"</PermissionSet>", 1))
	writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets/PublicReportsOnly.permissionset-meta.xml"), `<PermissionSet><label>View public reports</label><userPermissions><enabled>true</enabled><name>ViewPublicReports</name></userPermissions></PermissionSet>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	base := storage.NewOrgState()
	for _, name := range []string{"Account", "Contact", "Opportunity"} {
		storage.EnsureStandardObject(&base, name)
	}
	storage.EnsureDeterministicPlatformData(&base)
	if err := resource.ApplyProject(&base, p); err != nil {
		t.Fatal(err)
	}
	ApplyProjectPermissionSets(&base, p)
	set, ok := recordFieldID(base.Objects["PermissionSet"], "Name", "B6ReportRunner")
	if !ok {
		t.Fatal("missing report runner permission set")
	}
	publicOnly, ok := recordFieldID(base.Objects["PermissionSet"], "Name", "PublicReportsOnly")
	if !ok {
		t.Fatal("missing public reports control permission set")
	}
	profile, ok := recordFieldID(base.Objects["Profile"], "Name", "Standard User")
	if !ok {
		t.Fatal("missing Standard User profile")
	}
	users := base.Objects["User"]
	admin := users.Records[storage.ID(storage.DefaultUserID)]
	standard := storage.Record{ID: "005000000000099", Object: "User", Fields: map[string]storage.Value{"Id": storage.IDValue("005000000000099"), "ProfileId": storage.IDValue(profile)}}
	for _, user := range []storage.Record{admin, standard} {
		user.Fields["TimeZoneSidKey"] = storage.StringValue("Pacific/Kiritimati")
		user.Fields["LocaleSidKey"] = storage.StringValue("en_US")
		user.Fields["LanguageLocaleKey"] = storage.StringValue("en_US")
		users.PutRecord(user.ID, user)
	}
	base.Objects["User"] = users
	assignments := base.Objects["PermissionSetAssignment"]
	assignment := storage.Record{ID: "0Pa000000000099", Object: "PermissionSetAssignment", Fields: map[string]storage.Value{"AssigneeId": storage.IDValue(standard.ID), "PermissionSetId": storage.IDValue(set)}}
	assignments.PutRecord(assignment.ID, assignment)
	base.Objects["PermissionSetAssignment"] = assignments

	run := func(t *testing.T, org storage.OrgState, api, route, probe string, user storage.Record, want string) {
		t.Helper()
		org.APIVersion = api
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetCurrentUser(user)
		if route == "seealldata" {
			machine.EnableTestContext()
			machine.SetTestSeeAllData(true)
		}

		source, err := os.ReadFile(filepath.Join(dir, probe+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		out, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		prefix, lines := "B6CATSUM|", 2
		if probe == "security" {
			prefix, lines = "B6SEC|", 1
		}
		if len(out.Debug) != lines {
			t.Fatalf("got %d debug lines, want %d", len(out.Debug), lines)
		}
		if out.Debug[0] != prefix+want {
			t.Fatalf("got %s, native %s", out.Debug[0], want)
		}
	}

	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	if strings.Join(rows[0], ",") != "api,route,case,result" {
		t.Fatal("invalid report capture header")
	}
	probes := map[string]string{"timezone-catalog-account": "Account", "timezone-catalog-contact": "Contact", "timezone-catalog-opportunity": "Opportunity", "security-admin": "security", "security-standard": "security"}
	expected := map[[3]string]bool{}
	for _, api := range testutil.ApexCaptureAPIs() {
		for _, route := range []string{"anonymous", "seealldata"} {
			for name := range probes {
				expected[[3]string{api, route, name}] = true
			}
		}
	}
	for _, row := range rows[1:] {
		api, route, name := row[0], row[1], row[2]
		key := [3]string{api, route, name}
		if !expected[key] {
			t.Fatal("unknown or duplicate report row", key)
		}
		delete(expected, key)
		t.Run(strings.Join(key[:], "/"), func(t *testing.T) {
			user := admin
			if name == "security-standard" {
				user = standard
			}
			run(t, base.CloneRuntime(), api, route, probes[name], user, row[3])
		})
	}
	if len(expected) != 0 {
		t.Errorf("missing %d native report rows", len(expected))
	}
	// These controls isolate the permission responsible for the security rows.
	facts, err := os.ReadFile(filepath.Join(dir, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	controls := 0
	for _, line := range strings.Split(string(facts), "\n") {
		if !strings.HasPrefix(line, "permission-control\t") {
			continue
		}
		row := strings.Split(line, "\t")
		if len(row) != 5 {
			t.Fatalf("invalid permission control %q", line)
		}
		controls++
		t.Run(strings.Join(row[1:4], "/"), func(t *testing.T) {
			org := base.CloneRuntime()
			assignments := org.Objects["PermissionSetAssignment"]
			switch row[3] {
			case "plain":
				assignments.DeleteRecord(assignment.ID)
			case "view-public":
				control := assignment.Clone()
				control.Fields["PermissionSetId"] = storage.IDValue(publicOnly)
				assignments.PutRecord(control.ID, control)
			default:
				t.Fatal("unknown permission control", row[3])
			}
			org.Objects["PermissionSetAssignment"] = assignments
			run(t, org, row[1], row[2], "security", standard, row[4])
		})
	}
	if controls != 8 {
		t.Fatalf("got %d permission controls, want 8", controls)
	}
}
