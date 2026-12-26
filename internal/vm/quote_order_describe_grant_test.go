package vm

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// P5's default and granted apex-fields.tsv are anonymous field maps.
func TestQuoteOrderAnonymousDescribeGrantTransition(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "OrdersEnabled", "Quotes"})
			fields := map[string]string{"Order": "QuoteId", "OrderItem": "QuoteLineItemId"}
			for _, name := range []string{"Order", "OrderItem", "PermissionSet", "PermissionSetAssignment", "FieldPermissions"} {
				storage.EnsureStandardObject(&org, name)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: api + ".0", SourceContextBound: true}
			machine.executionUser = Object("User")
			const actor = "005000000000998"
			const set = "0PS000000000998"
			const assignment = "0Pa000000000998"
			machine.executionUser.Fields["Id"] = String(actor)
			check := func(grant string) {
				t.Helper()
				path := filepath.Join("../apextest/testdata/conformance/standard_describe_profiles/P5", "api"+api, grant, "apex-fields.tsv")
				rows := testutil.ReadCaptureTSV(t, path)
				for object, field := range fields {
					var member, hasID bool
					for _, row := range rows[1:] {
						if row[0] == object && row[2] == "true" {
							member = member || row[1] == field
							hasID = hasID || row[1] == "Id"
						}
					}
					if !hasID || member != (grant == "granted") {
						t.Fatalf("invalid native %s capture for %s.%s", grant, object, field)
					}
					got := fieldMapGet(t, machine, fieldMapWrapper(t, machine, object))
					if _, present := got.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]; present != member {
						t.Fatalf("%s %s.%s visible=%t, native=%t", grant, object, field, present, member)
					}
				}
				// Named Apex keeps both tokens with and without a grant.
				machine.currentClass = "QuoteReferenceProbe"
				for object, field := range fields {
					named := fieldMapGet(t, machine, fieldMapWrapper(t, machine, object))
					if _, present := named.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]; !present {
						t.Fatalf("%s named %s.%s missing", grant, object, field)
					}
					desc, err := machine.describeFieldValue(object, field)
					if err != nil {
						t.Fatal(err)
					}
					want := []string{object, field, "true", fmt.Sprint(desc.Fields["accessible"].Bool), fmt.Sprint(desc.Fields["permissionable"].Bool), "false"}
					for _, profile := range []string{"P5", "PU"} {
						path := filepath.Join("../apextest/testdata/conformance/standard_describe_profiles", profile, "api"+api, grant, "named-fields.tsv")
						rows := testutil.ReadCaptureTSV(t, path)
						if !slices.ContainsFunc(rows[1:], func(row []string) bool { return slices.Equal(row, want) }) {
							t.Errorf("%s %s named describe: no native row matches %v", profile, grant, want)
						}
					}
				}
				machine.currentClass = ""
			}
			check("default")
			permissionIdentityPut(machine, "PermissionSet", set, map[string]storage.Value{"Name": storage.StringValue("QuoteReferenceRead")})
			for i, object := range []string{"Order", "OrderItem"} {
				id := fmt.Sprintf("0FP%012d", i+1)
				permissionIdentityPut(machine, "FieldPermissions", id, map[string]storage.Value{
					"ParentId": storage.IDValue(set), "SObjectType": storage.StringValue(object),
					"Field": storage.StringValue(object + "." + fields[object]), "PermissionsRead": storage.BooleanValue(true),
				})
			}
			permissionIdentityPut(machine, "PermissionSetAssignment", assignment, map[string]storage.Value{
				"AssigneeId": storage.IDValue(actor), "PermissionSetId": storage.IDValue(set),
			})
			check("granted")
			machine.executionUser.Fields["Id"] = String("005000000000997")
			check("default")
			machine.executionUser.Fields["Id"] = String(actor)
			check("granted")
			setRead := func(read bool) {
				rows, _ := storage.EnsureMutableObjectRecords(&org, "FieldPermissions")
				for id, stored := range rows.Records {
					record := stored.Clone()
					record.Fields["PermissionsRead"] = storage.BooleanValue(read)
					rows.PutRecord(id, record)
				}
				org.Objects["FieldPermissions"] = *rows
			}
			setRead(false)
			check("default")
			setRead(true)
			check("granted")
			delete(org.Objects["PermissionSetAssignment"].Records, assignment)
			check("default")
		})
	}
}

func TestOrderQuoteConfiguredReferenceKeepsAnonymousToken(t *testing.T) {
	org := storage.NewOrgState()
	features := []string{project.StandardFieldEditionDeveloper, "OrdersEnabled", "Quotes"}
	storage.ApplyProjectOrgShape(&org, features)
	storage.EnsureStandardObject(&org, "Order")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "67.0", SourceContextBound: true}
	fieldMapGet(t, machine, fieldMapWrapper(t, machine, "Order"))
	definition := storage.ObjectDefinition{APIName: "Order", Fields: map[string]storage.Field{
		"QuoteId": {APIName: "QuoteId", Type: storage.FieldReference, ReferenceTo: []string{"Quote"}},
	}}
	storage.EnsureStandardObjectFieldsForFeatures(&definition, features)
	if !storage.StandardFieldPolicyPreservesConfiguredField(definition, "QuoteId") {
		t.Fatal("fixture did not preserve project field provenance")
	}
	org.Objects["Order"] = storage.ProjectObjectState(definition)
	machine.SetOrg(&org)
	got := fieldMapGet(t, machine, fieldMapWrapper(t, machine, "Order"))
	if _, exists := got.Coll.GetMap()[mapKey(String("quoteid"))]; !exists {
		t.Fatal("field policy hid the project-configured QuoteId token")
	}
}
