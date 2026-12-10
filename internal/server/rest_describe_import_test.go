package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/gladecli"
	"github.com/glade-sh/glade/internal/orgdescribe"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

func restDescribeProfileOrg(t *testing.T, profile string) storage.OrgState {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "config")
	if err := os.Mkdir(config, 0o755); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/standard_describe_profiles/profiles", profile+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "project-scratch-def.json"), source, 0o600); err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, project.StandardFieldPolicyFeatures(project.Project{Root: root}))
	return org
}

func reloadRESTDescribeOrg(t *testing.T, org storage.OrgState) storage.OrgState {
	t.Helper()
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Save(org); err != nil {
		t.Fatal(err)
	}
	saved, err := db.Load()
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func importRESTDescribeFields(t *testing.T, org *storage.OrgState, api, object string) map[string]schema.Field {
	t.Helper()
	var payload json.RawMessage
	readRESTDescribe(t, org, api, object, &payload)
	path := filepath.Join(t.TempDir(), "describe.json")
	if err := os.WriteFile(path, fmt.Appendf(nil, `{"objects":[%s]}`, payload), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := gladecli.Run(t.Context(), []string{"schema", "import", "describe", "--input", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("schema import describe: exit %d: %s", code, &stderr)
	}
	var imported schema.Schema
	if err := json.Unmarshal(stdout.Bytes(), &imported); err != nil {
		t.Fatal(err)
	}
	if len(imported.Objects) != 1 || imported.Objects[0].Name != object {
		t.Fatalf("schema import describe did not return %s", object)
	}
	fields := make(map[string]schema.Field)
	for _, field := range imported.Objects[0].Fields {
		fields[field.Name] = field
	}
	return fields
}

func TestRESTDescribeImportPreservesDeclaredTypes(t *testing.T) {
	for _, tc := range []struct {
		profile, object, nativeTypeOrField string
		count                              int
		declared                           storage.FieldType
		want                               string
	}{
		{"P0", "EmailTemplate", "picklist", 5, storage.FieldString, "Text"},
		{"PU", "Quote", "picklist", 14, storage.FieldString, "Text"},
		{"P0", "EmailTemplate", "LastUsedDate", 1, storage.FieldDate, "Date"},
		{"P0", "EmailTemplate", "TimesUsed", 1, storage.FieldString, "Text"},
		{"P0", "EmailTemplate", "FolderId", 1, storage.FieldString, "Text"},
		{"PU", "Quote", "ExpirationDate", 1, storage.FieldDateTime, "DateTime"},
	} {
		for _, api := range []string{"62", "67"} {
			t.Run(tc.profile+"/"+api+"/"+tc.object, func(t *testing.T) {
				var native orgdescribe.SObject
				readNativeRESTDescribe(t, tc.profile, api, tc.object, &native)
				targets := slices.DeleteFunc(native.Fields, func(f orgdescribe.Field) bool {
					return f.Type != tc.nativeTypeOrField && f.Name != tc.nativeTypeOrField
				})
				if len(targets) != tc.count {
					t.Fatalf("native %s fields = %d, want %d", tc.nativeTypeOrField, len(targets), tc.count)
				}
				org := restDescribeProfileOrg(t, tc.profile)
				check := func(saved storage.OrgState, want string) {
					t.Helper()
					fields := importRESTDescribeFields(t, &saved, api, tc.object)
					for _, f := range targets {
						expected := want
						if expected == "" {
							expected = f.ToSchemaField("").Type
						}
						if got := fields[f.Name].Type; got != expected {
							t.Errorf("%s.%s imported as %q, want %s", tc.object, f.Name, got, expected)
						}
					}
				}
				storage.EnsureStandardObject(&org, tc.object)
				check(reloadRESTDescribeOrg(t, org), "")
				state := org.Objects[tc.object]
				state.Definition = state.Definition.Clone()
				for _, f := range targets {
					field := state.Definition.Fields[f.Name]
					field.Label = "Edited label"
					state.Definition.Fields[f.Name] = field
				}
				org.Objects[tc.object] = state
				check(reloadRESTDescribeOrg(t, org), "")
				declared := make(map[string]storage.Field)
				for _, f := range targets {
					declared[f.Name] = storage.Field{APIName: f.Name, Type: tc.declared}
				}
				org.Objects[tc.object] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: tc.object, Fields: declared}}
				saved := reloadRESTDescribeOrg(t, org)
				check(saved, tc.want)
				storage.EnsureStandardObject(&saved, tc.object)
				check(reloadRESTDescribeOrg(t, saved), tc.want)
				delete(saved.Objects[tc.object].Definition.Metadata, "__glade_standard_configured_policy_fields")
				check(reloadRESTDescribeOrg(t, saved), tc.want)

				for name, f := range declared {
					f.DisplayType = tc.want
					declared[name] = f
				}
				saved = reloadRESTDescribeOrg(t, org)
				storage.EnsureStandardObject(&saved, tc.object)
				check(saved, tc.want)
			})
		}
	}
}

func TestRESTDescribeImportPreservesOutgoingEmailDeclarations(t *testing.T) {
	const object = "OutgoingEmailRelation"
	catalog, ok := storage.StandardObjectDefinition(object)
	if !ok {
		t.Fatal("missing OutgoingEmailRelation catalog")
	}
	types := map[string]string{
		"CreatedById": "Lookup", "LastModifiedById": "Lookup", "OutgoingEmailId": "Lookup",
		"CreatedDate": "DateTime", "LastModifiedDate": "DateTime", "SystemModstamp": "DateTime",
	}
	for _, profile := range []string{"P0", "PU"} {
		for _, api := range []string{"62", "67"} {
			t.Run(profile+"/"+api, func(t *testing.T) {
				org := restDescribeProfileOrg(t, profile)
				storage.EnsureStandardObject(&org, object)
				preloaded := org.Objects[object]
				var native orgdescribe.SObject
				readNativeRESTDescribe(t, profile, api, object, &native)
				checkNative := func(org storage.OrgState) {
					t.Helper()
					fields := importRESTDescribeFields(t, &org, api, object)
					if len(fields) != len(native.Fields) {
						t.Errorf("imported %d catalog fields, native %d", len(fields), len(native.Fields))
					}
					for _, f := range native.Fields {
						if got, want := fields[f.Name].Type, f.ToSchemaField("").Type; got != want {
							t.Errorf("catalog %s imported as %q, native %s", f.Name, got, want)
						}
					}
				}
				saved := reloadRESTDescribeOrg(t, org)
				storage.EnsureStandardObject(&saved, object)
				checkNative(saved)

				declared := make(map[string]storage.Field)
				for name := range types {
					declared[name] = catalog.Fields[name]
				}
				author := declared["CreatedById"]
				author.RelationshipName = "MessageAuthor"
				declared["CreatedById"] = author
				date := declared["CreatedDate"]
				date.InlineHelpText = "Message creation time"
				declared["CreatedDate"] = date
				lookup := declared["OutgoingEmailId"]
				lookup.RelationshipName = "SentMessage"
				lookup.Unique = true
				declared["OutgoingEmailId"] = lookup

				check := func(saved storage.OrgState, want map[string]storage.Field) {
					t.Helper()
					fields := importRESTDescribeFields(t, &saved, api, object)
					for name, f := range want {
						got, typ := fields[name], types[name]
						if got.Type != typ || got.Label != f.Label || got.Unique != f.Unique ||
							got.RelationshipName != f.RelationshipName ||
							!slices.Equal(got.ReferenceTo, f.ReferenceTo) {
							t.Errorf("%s imported as %s (%q, %q, %v, unique=%t), want %s (%q, %q, %v, unique=%t)",
								name, got.Type, got.Label, got.RelationshipName, got.ReferenceTo, got.Unique,
								typ, f.Label, f.RelationshipName, f.ReferenceTo, f.Unique)
						}
					}
				}
				org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: object, Fields: declared}}
				saved = reloadRESTDescribeOrg(t, org)
				check(saved, map[string]storage.Field{"CreatedById": author, "CreatedDate": date, "OutgoingEmailId": lookup})
				storage.EnsureStandardObject(&saved, object)
				saved = reloadRESTDescribeOrg(t, saved)
				// Declarations identical to the catalog carry no origin record,
				// so a refresh projects them as it did before this change.
				check(saved, map[string]storage.Field{"CreatedById": author, "CreatedDate": date, "OutgoingEmailId": lookup})
				var described restDescribeFields
				readRESTDescribe(t, &saved, api, object, &described)
				if got := string(described.field(t, "CreatedDate")["inlineHelpText"]); got != `"Message creation time"` {
					t.Errorf("CreatedDate help = %s", got)
				}

				edited := preloaded
				edited.Definition = edited.Definition.Clone()
				edits := map[string]storage.Field{}
				for _, name := range []string{"CreatedById", "CreatedDate", "LastModifiedById", "LastModifiedDate", "SystemModstamp", "OutgoingEmailId"} {
					f := edited.Definition.Fields[name]
					switch name {
					case "CreatedById", "CreatedDate":
						f.Createable = storage.BoolFlag(true)
					case "LastModifiedById", "SystemModstamp":
						f.Filterable = storage.BoolFlag(!storage.FieldFlagValue(f.Filterable, true))
					case "LastModifiedDate":
						f.Sortable = storage.BoolFlag(!storage.FieldFlagValue(f.Sortable, true))
					case "OutgoingEmailId":
						f.Required = true
						f.Nillable = storage.BoolFlag(false)
						f.ChildRelationshipName = "SentMessageRecipients"
					}
					edits[name], edited.Definition.Fields[name] = f, f
				}
				org.Objects[object] = edited
				check(reloadRESTDescribeOrg(t, org), edits)

				// Legacy writers lacked field origins. The base catalog comparison
				// retains fields that differ from the generated definition.
				preloaded.Definition = preloaded.Definition.Clone()
				delete(preloaded.Definition.Metadata, "__glade_standard_configured_policy_fields")
				delete(preloaded.Definition.Metadata, "__glade_standard_configured_policy_fields_label_provenance")
				for _, writer := range []string{"unmarked", "September", "July"} {
					t.Run(writer, func(t *testing.T) {
						legacy := make(map[string]storage.Field, len(types))
						for name := range types {
							f := catalog.Fields[name]
							if writer != "unmarked" {
								if name == "OutgoingEmailId" {
									f.Createable = storage.BoolFlag(writer == "September")
								} else {
									f.Createable, f.Updateable = nil, nil
								}
							}
							legacy[name], preloaded.Definition.Fields[name] = f, f
						}
						org.Objects[object] = preloaded
						saved := reloadRESTDescribeOrg(t, org)
						storage.EnsureStandardObject(&saved, object)
						saved = reloadRESTDescribeOrg(t, saved)
						switch writer {
						case "unmarked":
							checkNative(saved)
							return
						case "September":
							if got := importRESTDescribeFields(t, &saved, api, object)["OutgoingEmailId"].Type; got != "Text" {
								t.Errorf("OutgoingEmailId imported as %q, want Text", got)
							}
							delete(legacy, "OutgoingEmailId")
						}
						check(saved, legacy)
					})
				}
			})
		}
	}
}

func TestRESTSiteTypeImportNativeConformance(t *testing.T) {
	org := restDescribeProfileOrg(t, "PU")
	storage.EnsureStandardObject(&org, "Site")
	saved := reloadRESTDescribeOrg(t, org)
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			var native restDescribeFields
			readNativeRESTDescribe(t, "PU", api, "Site", &native)
			if got := string(native.field(t, "SiteType")["type"]); got != `"picklist"` {
				t.Fatalf("native Site.SiteType = %s, want picklist", got)
			}
			fields := importRESTDescribeFields(t, &saved, api, "Site")
			if got := fields["SiteType"].Type; got != "Picklist" {
				t.Errorf("Site.SiteType imported as %q, want Picklist", got)
			}
		})
	}
}
