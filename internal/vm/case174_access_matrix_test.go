package vm

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func case174AccessMatrixRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open("../apextest/testdata/conformance/case174_access_matrix/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows[1:]
}

func TestCase174AccessMatrix(t *testing.T) {
	checked := make(map[string]bool)
	for _, r := range case174AccessMatrixRows(t) {
		if !strings.HasPrefix(r[1], "istest") || (r[4] != "restricted" && r[4] != "admin") || r[3] == "-" || r[6] != "relationship" {
			continue
		}
		checked[r[0]] = true
		row := r
		t.Run(strings.Join(row[:7], "/"), func(t *testing.T) {
			t.Parallel()
			var want []any
			if err := json.Unmarshal([]byte(row[7]), &want); err != nil || len(want) != 6 {
				t.Fatalf("bad observation %v %v", want, err)
			}
			org := recordAccessPlatformSeed().Clone()
			storage.EnsureStandardObject(&org, row[2])
			org.APIVersion = row[0]
			var profile storage.ID
			for id, p := range org.Objects["Profile"].Records {
				if p.Fields["Name"].String == "Minimum Access - Salesforce" {
					profile = id
					break
				}
			}
			if profile == "" {
				t.Fatal("missing minimum profile")
			}
			const actor storage.ID = "005000000000099"
			const perm storage.ID = "0PS000000000099"
			fixture := storage.NewFixture()
			fixture.Objects = []storage.FixtureObject{
				{Name: "User", Records: []storage.FixtureRecord{{ID: actor, Fields: map[string]storage.Value{"Username": storage.StringValue("matrix@example.invalid"), "ProfileId": storage.IDValue(profile), "LastName": storage.StringValue("Matrix")}}}},
				{Name: "PermissionSet", Records: []storage.FixtureRecord{{ID: perm, Fields: map[string]storage.Value{"Name": storage.StringValue("Matrix"), "Label": storage.StringValue("Matrix")}}}},
				{Name: "ObjectPermissions", Records: []storage.FixtureRecord{{Fields: map[string]storage.Value{"ParentId": storage.IDValue(perm), "SObjectType": storage.StringValue(row[2]), "PermissionsRead": storage.BooleanValue(true), "PermissionsCreate": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(row[3] != "read"), "PermissionsDelete": storage.BooleanValue(row[3] == "delete")}}}},
				{Name: "PermissionSetAssignment", Records: []storage.FixtureRecord{{Fields: map[string]storage.Value{"AssigneeId": storage.IDValue(actor), "PermissionSetId": storage.IDValue(perm)}}}},
			}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			// Model the captured other-record visibility and edit access.
			object := org.Objects[row[2]]
			object.Definition.SharingModel = "ReadWrite"
			id := storage.ID(object.Definition.KeyPrefix + "000000000001")
			current := actor
			other := storage.ID(storage.DefaultUserID)
			if row[4] == "admin" {
				current, other = storage.ID(storage.DefaultUserID), actor
			}
			owner := other
			if row[5] == "own" {
				owner = current
			}
			if row[2] == "Pricebook2" {
				owner = "" // The native price book has no owner field.
			}
			object.Records = map[storage.ID]storage.Record{id: {ID: id, Object: row[2], Fields: map[string]storage.Value{}, System: storage.SystemFields{OwnerID: owner}}}
			org.Objects[row[2]] = object
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetCurrentUser(org.Objects["User"].Records[current])
			machine.EnableTestContext()
			if err := machine.RegisterClass(Class{Name: "Case174Matrix", APIVersion: row[0], Modifiers: []string{"isTest"}}); err != nil {
				t.Fatal(err)
			}
			fields := []string{"HasReadAccess", "HasEditAccess", "HasDeleteAccess", "HasTransferAccess", "HasAllAccess", "MaxAccessLevel"}
			var src strings.Builder
			mode := ""
			if row[1] == "istest-user" {
				mode = " WITH USER_MODE"
			}
			if row[1] == "istest-system" {
				mode = " WITH SYSTEM_MODE"
			}
			fmt.Fprintf(&src, "List<SObject> rows=Database.query('SELECT %s FROM %s WHERE Id=\\'%s\\'%s');System.assertEquals(1,rows.size());SObject access=rows[0].getSObject('UserRecordAccess');", "UserRecordAccess."+strings.Join(fields, ",UserRecordAccess."), row[2], id, mode)
			for i, field := range fields {
				var value string
				if b, ok := want[i].(bool); ok {
					value = fmt.Sprint(b)
				} else {
					value = fmt.Sprintf("'%s'", want[i])
				}
				fmt.Fprintf(&src, "System.assertEquals(%s,access.get('%s'));", value, field)
			}
			prog, err := CompileAnonymousWithOptions(src.String(), CompileOptions{APIVersion: row[0]})
			if err != nil {
				t.Fatal(err)
			}
			for pass := 0; pass < 2; pass++ {
				if _, err = machine.ExecuteInClass(prog, "Case174Matrix"); err != nil {
					t.Fatalf("pass %d, native %s: %v", pass, row[7], err)
				}
			}
		})
	}
	for api := 50; api <= 68; api++ {
		if !checked[fmt.Sprintf("%d.0", api)] {
			t.Errorf("missing native matrix rows for API %d.0", api)
		}
	}
}

func TestCase174AnonymousAccessMatrix(t *testing.T) {
	source, err := os.ReadFile("../apextest/testdata/conformance/case174_review_capture/probe.apex")
	if err != nil {
		t.Fatal(err)
	}
	expected := make(map[string]map[string]string)
	for _, row := range case174AccessMatrixRows(t) {
		if row[1] != "anonymous" || row[6] != "relationship" {
			continue
		}
		version, object := row[0], row[2]
		if expected[version] == nil {
			expected[version] = make(map[string]string)
		}
		if _, exists := expected[version][object]; exists {
			t.Fatalf("duplicate native observation for API %s %s", version, object)
		}
		expected[version][object] = row[7]
	}
	// APIs 64–66 have only named-test captures.
	for _, api := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 67, 68} {
		if expected[fmt.Sprintf("%d.0", api)] == nil {
			t.Errorf("missing native anonymous projections for API %d.0", api)
		}
	}
	for version, want := range expected {
		t.Run(version, func(t *testing.T) {
			if len(want) != 8 {
				t.Fatalf("captured %d of 8 anonymous projections", len(want))
			}
			org := storage.NewOrgState()
			org.APIVersion = version
			for _, object := range []string{"Account", "Lead", "Campaign", "Product2", "Asset", "Pricebook2", "Contract", "Order", "PricebookEntry", "Opportunity", "OpportunityLineItem"} {
				storage.EnsureStandardObject(&org, object)
			}
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetCurrentUser(org.Objects["User"].Records[storage.DefaultUserID])
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			got := make(map[string]string)
			for _, line := range result.Debug {
				observation, ok := strings.CutPrefix(line, "CASE174R|projection|")
				if !ok {
					continue
				}
				fields := strings.SplitN(observation, "|", 3)
				if len(fields) != 3 {
					t.Fatalf("malformed projection %q", observation)
				}
				object, status, value := fields[0], fields[1], fields[2]
				if _, exists := got[object]; exists {
					t.Fatalf("duplicate local observation for %s", object)
				}
				switch status {
				case "ok":
					got[object] = value
				case "reject":
					got[object] = "reject:" + value
				default:
					t.Fatalf("unexpected projection status %q", status)
				}
			}
			if !maps.Equal(got, want) {
				t.Errorf("anonymous projections = %v, want native %v", got, want)
			}
		})
	}
}
