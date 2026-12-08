package vm_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSiteGuestUserContractNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "guest_user_contract", "site_guest")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 19 {
		t.Fatalf("native observations = %d, want 18", len(rows)-1)
	}

	root := t.TempDir()
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(
		`{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
		t.Fatal(err)
	}
	scratch, err := os.ReadFile(filepath.Join(dir, "project-scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config", "project-scratch-def.json"), scratch, 0644); err != nil {
		t.Fatal(err)
	}
	for _, subdir := range []string{"classes", "pages", "sites"} {
		if err := os.CopyFS(filepath.Join(root, "force-app", "main", "default", subdir), os.DirFS(filepath.Join(dir, subdir))); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	body, err := os.ReadFile(filepath.Join(dir, "anonymous", "adminRead.apex"))
	if err != nil {
		t.Fatal(err)
	}

	const assertion = "Assertion Failed: "
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			expected := make(map[string]bool)
			for _, row := range rows[1:] {
				if row[1] != api {
					continue
				}
				marker := strings.Join([]string{"OBS", row[0], row[4], row[5], row[6]}, "|")
				if expected[marker] {
					t.Fatalf("duplicate native row %s", marker)
				}
				expected[marker] = true
			}
			if len(expected) != 9 {
				t.Fatalf("native observations = %d, want 9", len(expected))
			}
			check := func(label, marker string) {
				t.Helper()
				if !expected[marker] {
					t.Errorf("%s: unexpected observation %q", label, marker)
					return
				}
				delete(expected, marker)
			}

			class := "SiteGuestReadProbe" + strings.TrimSuffix(api, ".0")
			report := apextest.Run(index, apextest.Options{
				SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1,
			})
			if report.Summary().Total != 8 {
				t.Fatalf("test observations = %d, want 8", report.Summary().Total)
			}
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil || !strings.HasSuffix(c.Problem.Type, "AssertException") {
						t.Errorf("%s: missing terminal assertion: %+v", c.MethodName, c.Problem)
						continue
					}
					check(c.MethodName, strings.TrimPrefix(c.Problem.Message, assertion))
				}
			}

			org := apextest.OrgFromIndex(index)
			if api == "67.0" {
				t.Run("setup inventory", func(t *testing.T) { checkSiteGuestPermissionInventory(t, org, dir) })
			}
			handler := server.New(&org)
			t.Cleanup(func() { handler.Close() })
			handler.SetProjectIndex(index)
			query := url.Values{"anonymousBody": {string(body)}}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil))
			var response struct {
				Compiled         bool
				Success          bool
				ExceptionMessage string
			}
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || !response.Compiled || response.Success {
				t.Fatalf("anonymous assertion transport: status=%d response=%+v", rec.Code, response)
			}
			check("anonymous", strings.TrimPrefix(response.ExceptionMessage, "System.AssertException: "+assertion))
			for marker := range expected {
				t.Errorf("missing native observation %s", marker)
			}
		})
	}
}

func checkSiteGuestPermissionInventory(t *testing.T, org storage.OrgState, dir string) {
	t.Helper()
	query := func(text string) []storage.Record {
		t.Helper()
		result, err := soql.ParseAndExecute(org, text)
		if err != nil {
			t.Fatal(err)
		}
		return result.Records
	}
	one := func(text string) storage.Record {
		t.Helper()
		records := query(text)
		if len(records) != 1 {
			t.Fatalf("query %s returned %d records, want 1", text, len(records))
		}
		return records[0]
	}
	site := one("SELECT GuestUserId FROM Site WHERE Name = 'ProbeGuestSite'")
	guest := one("SELECT ProfileId FROM User WHERE Id = '" + string(site.Fields["GuestUserId"].ID) + "'")
	set := one("SELECT Id FROM PermissionSet WHERE IsOwnedByProfile = true AND ProfileId = '" + string(guest.Fields["ProfileId"].ID) + "'")
	assignment := one("SELECT PermissionSetId, PermissionSetGroupId FROM PermissionSetAssignment WHERE AssigneeId = '" + string(guest.ID) + "'")
	if !storage.IDsEqual(assignment.Fields["PermissionSetId"].ID, set.ID) || assignment.Fields["PermissionSetGroupId"].ID != "" {
		t.Fatal("guest assignment must link directly to the profile-owned permission set")
	}
	const objects = " AND SobjectType IN ('Account', 'Contact', 'User')"
	where := " WHERE ParentId = '" + string(set.ID) + "'" + objects
	if rows := query("SELECT Id FROM ObjectPermissions" + where); len(rows) != 0 {
		t.Fatalf("guest ObjectPermissions rows = %d, want 0", len(rows))
	}

	file, err := os.Open(filepath.Join(dir, "field-grants.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, row := range rows[1:] {
		want[row[0]] = strings.Join(row[1:], "/")
	}
	grants := query("SELECT Field, PermissionsRead, PermissionsEdit FROM FieldPermissions" + where)
	for _, grant := range grants {
		field := grant.Fields["Field"].String
		got := fmt.Sprintf("%t/%t", grant.Fields["PermissionsRead"].Boolean, grant.Fields["PermissionsEdit"].Boolean)
		if flags, ok := want[field]; !ok || flags != got {
			t.Errorf("guest grant %s = %s, want %s", field, got, flags)
		}
		delete(want, field)
	}
	if len(want) != 0 {
		t.Errorf("missing guest grants: %v", want)
	}
}
