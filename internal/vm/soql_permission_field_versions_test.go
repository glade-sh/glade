package vm

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestVersionedPermissionQueryPreservesExecutionCache(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureDeterministicPlatformData(&org)
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "68.0"}

	const subscriber = "PermissionsAccessSubscriber"
	if _, ok := storage.StandardAPI68DescribeFields("P0", "Profile", true)[subscriber]; !ok {
		t.Fatal("test requires a permission field supplied by the sidecar")
	}
	if _, ok := storage.ResolveFieldName(org.Objects["Profile"].Definition, org.Namespace, subscriber); ok {
		t.Fatal("test requires a sidecar field missing from the live Profile definition")
	}

	run := func(source string) {
		t.Helper()
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.ExecuteInClass(program, "PermissionQueryProbe"); err != nil {
			t.Fatal(err)
		}
	}

	machine.soqlExecutionCache = nil
	run(`
Id id = UserInfo.getProfileId();
List<Profile> rows = Database.query('SELECT Id FROM Profile WHERE Id = :id');
System.assertEquals(1, rows.size());
System.assertEquals(id, rows[0].Id);
`)
	if machine.soqlExecutionCache == nil {
		t.Fatal("Id-only query bypassed the live org's execution cache")
	}

	run(`
Id id = UserInfo.getProfileId();
List<Profile> rows = Database.query('SELECT Id FROM Profile WHERE Id = :id AND PermissionsAccessSubscriber = false');
System.assertEquals(1, rows.size());
rows = Database.query('SELECT PermissionsAccessSubscriber FROM Profile WHERE Id = :id');
System.assertEquals(false, rows[0].get('PermissionsAccessSubscriber'));
List<Profile> standardRows = Database.query('SELECT FIELDS(STANDARD) FROM Profile WHERE Id = :id');
System.assertEquals(1, standardRows.size());
System.assertEquals(rows[0].get('PermissionsAccessSubscriber'), standardRows[0].get('PermissionsAccessSubscriber'));
`)
	if _, ok := storage.ResolveFieldName(org.Objects["Profile"].Definition, org.Namespace, subscriber); ok {
		t.Fatal("query added a sidecar field to the live Profile definition")
	}
}

func TestVersionedPermissionQueryReplacesInferredField(t *testing.T) {
	const field = "PermissionsAcceptInboundBundling"
	inferred := strings.ToLower(field)
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
			storage.EnsureDeterministicPlatformData(&org)
			object := org.Objects["PermissionSet"]
			const sample = "0PS000000000901"
			object.PutRecord(sample, storage.Record{ID: sample, Object: "PermissionSet"})

			machine := savedPermissionTestMachine(t, api)
			machine.SetOrg(&org)
			machine.dynamicSOQLBindRoute = "Database.query"

			raw := "SELECT " + inferred + " FROM PermissionSet ORDER BY " + inferred
			query, err := machine.parseSOQLAt(raw)
			if err != nil {
				t.Fatal(err)
			}
			for _, live := range []storage.Field{
				{APIName: inferred, Label: inferred, Type: storage.FieldAny},
				{APIName: field, Label: "Accept Inbound Bundling", Type: storage.FieldBoolean},
			} {
				t.Run(string(live.Type), func(t *testing.T) {
					delete(object.Definition.Fields, field)
					delete(object.Definition.Fields, inferred)
					if live.Type == storage.FieldBoolean {
						object.Definition.Metadata = nil // Legacy stock checkbox without a provenance snapshot.
					}
					object.Definition.Fields[live.APIName] = live
					org.Objects["PermissionSet"] = object
					machine.SetOrg(&org)
					view := machine.orgWithVersionedPermissionQueryFields(&org, &query)
					definition := view.Objects["PermissionSet"].Definition
					resolved, _ := storage.ResolveFieldName(definition, view.Namespace, inferred)
					if resolved != field || definition.Fields[resolved].Type != storage.FieldBoolean {
						t.Fatalf("%s resolved to %s (%s), want %s (Boolean)", inferred, resolved, definition.Fields[resolved].Type, field)
					}
					if stored := org.Objects["PermissionSet"].Definition.Fields[live.APIName]; stored.Type != live.Type || stored.Sortable != nil {
						t.Fatal("projection changed the live field definition")
					}

					rows, err := machine.executeSOQLQuery("SELECT "+field+" FROM PermissionSet WHERE Id = '"+sample+"' AND "+field+" = false", &Result{})
					if err != nil || len(rows.List) != 1 || rows.List[0].Fields[field].Kind != ValueBool || rows.List[0].Fields[field].Bool {
						t.Errorf("filtered unset checkbox: rows = %v, err = %v", rows, err)
					}
					ordering := []string{inferred}
					if api != "67.0" && api != "68.0" {
						ordering = append(ordering, inferred+" DESC NULLS FIRST, Name")
					}
					for _, order := range ordering {
						_, err = machine.executeSOQL("SELECT Name FROM PermissionSet ORDER BY "+order, &Result{})
						var runtimeErr *RuntimeError
						want := "field '" + field + "' can not be sorted in a query call"
						if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.UnexpectedException" || runtimeErr.Message != want {
							t.Fatalf("ORDER BY %s error = %v, want System.UnexpectedException: %s", order, err, want)
						}
					}
				})
			}
			t.Run("configured", func(t *testing.T) {
				declared := storage.Field{APIName: field, Label: field, Type: storage.FieldAny, Sortable: storage.BoolFlag(true)}
				object.Definition = storage.ObjectDefinition{APIName: "PermissionSet", Fields: map[string]storage.Field{field: declared}}
				storage.EnsureStandardObjectFieldsForFeatures(&object.Definition, org.Features)
				object.Definition.Fields[field] = declared
				org.Objects["PermissionSet"] = object

				if view := machine.orgWithVersionedPermissionQueryFields(&org, &query); view.Objects["PermissionSet"].Definition.Fields[field].Type != storage.FieldAny {
					t.Error("projection replaced the configured ANY field")
				}
				if _, err := machine.executeSOQLQuery(raw, &Result{}); err != nil {
					t.Errorf("configured sortable field: %v", err)
				}

			})
		})
	}
}

// NATIVE saved_user_field_soql_dynamic/org.tsv:2-5 and
// saved_user_field_soql_static/org.tsv:2-5 cover the prospecting checkbox.
// A saved describe alone does not authorize adding a query column.
func TestSavedUserQueryRequiresQueryEvidence(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	storage.EnsureDeterministicPlatformData(&org)
	machine := savedPermissionTestMachine(t, "67.0")
	machine.currentMethod.ClassName = machine.currentClass
	machine.SetOrg(&org)
	machine.dynamicSOQLBindRoute = "Database.query"
	for _, name := range []string{"UserPermissionsJigsawProspectingUser", "JigsawImportLimitOverride", "UserPermissionsSiteforceContributorUser"} {
		if _, ok := storage.SavedDeveloperFieldDetail("User", name, "67.0"); !ok {
			t.Fatalf("missing describe control %s", name)
		}
		for _, from := range []string{"User", "Opportunity"} {
			projection := name
			if from == "Opportunity" {
				projection = "CreatedBy." + name
			}
			q, err := machine.parseSOQLAt("SELECT " + projection + " FROM " + from + " LIMIT 1")
			if err != nil {
				t.Fatal(err)
			}
			got, err := machine.orgWithSavedInventoryQueryFields(&org, &q, false)
			if err != nil {
				t.Fatal(err)
			}
			want := name == "UserPermissionsJigsawProspectingUser"
			if (got != &org) != want {
				t.Errorf("projection %s added a column = %v, want %v", projection, got != &org, want)
			}
		}
	}
}

// Only the plain projection has a native capture; child-query, security-mode
// and access-level variants of the same column are explicitly unsupported.
func TestSavedUserQueryRejectsUncapturedVariants(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	storage.EnsureDeterministicPlatformData(&org)
	machine := savedPermissionTestMachine(t, "67.0")
	machine.currentMethod.ClassName = machine.currentClass
	machine.SetOrg(&org)
	machine.dynamicSOQLBindRoute = "Database.query"
	const col = "UserPermissionsJigsawProspectingUser"
	for _, tc := range []struct {
		name, text string
		access     bool
	}{
		{"child query", "SELECT " + col + ", (SELECT Id FROM Opportunities) FROM User LIMIT 1", false},
		{"security mode", "SELECT " + col + " FROM User WITH USER_MODE LIMIT 1", false},
		{"access level", "SELECT " + col + " FROM User LIMIT 1", true},
	} {
		q, err := machine.parseSOQLAt(tc.text)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(q.Fields) != 1 || q.Where != nil {
			t.Fatalf("%s: parsed shape %v does not reach the capture gate", tc.name, q.Fields)
		}
		if _, err := machine.orgWithSavedInventoryQueryFields(&org, &q, tc.access); err == nil {
			t.Errorf("%s: want an unsupported error", tc.name)
		}
	}
}
