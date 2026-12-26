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
					if err != nil || len(rows.Coll.GetList()) != 1 || rows.Coll.GetList()[0].Fields[field].Kind != ValueBool || rows.Coll.GetList()[0].Fields[field].Bool {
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

// A query on User, or on a path to it, gets the columns that a saved test
// describes in its source version and no others. The retirement checkbox left
// the describe at 58.0.
//
// NATIVE described_user_field_queries internal/apextest/testdata/conformance/described_user_field_queries/org.tsv:2-20 istest 50.0-68.0
func TestSavedUserQueryColumnsFollowDescribe(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	storage.EnsureDeterministicPlatformData(&org)
	for _, api := range []string{"57.0", "67.0"} {
		machine := savedPermissionTestMachine(t, api)
		machine.currentMethod.ClassName = machine.currentClass
		machine.SetOrg(&org)
		for name, want := range map[string]bool{
			"UserPermissionsJigsawProspectingUser":     true,
			"JigsawImportLimitOverride":                true,
			"UserPermissionsSiteforceContributorUser":  true,
			"UserPreferencesHideLegacyRetirementModal": api == "57.0",
			"UserPermissionsNoSuchThing":               false,
			"Name":                                     false,
		} {
			for _, text := range []string{
				"SELECT Id, " + name + " FROM User LIMIT 1",
				"SELECT Id FROM User WHERE " + name + " = null",
				"SELECT Id, CreatedBy." + name + " FROM Opportunity LIMIT 1",
				"SELECT Id, (SELECT Id, CreatedBy." + name + " FROM Contacts) FROM Account LIMIT 1",
			} {
				query, err := machine.parseSOQLAt(text)
				if err != nil {
					t.Fatal(err)
				}
				if got := machine.orgWithDescribedUserFields(&org, &query) != &org; got != want {
					t.Errorf("%s %s: added a column = %v, want %v", api, text, got, want)
				}
			}
		}
	}
}
