package vm

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPlainDeveloperPicklistPreservesConfiguredValues(t *testing.T) {
	field := storage.Field{APIName: "Type", PicklistValuesConfigured: true, PicklistValues: []storage.PicklistValue{{Value: "Project", Active: true}}}
	if values, ok := plainDeveloperPicklist("Account", field); ok || values != nil {
		t.Fatal("overrode configured value set")
	}
	field.PicklistValuesConfigured = false
	values, ok := plainDeveloperPicklist("Account", field)
	if !ok || len(values) != 7 || values[0].Value != "Prospect" {
		t.Fatalf("captured values %v", values)
	}
	if values, ok := plainDeveloperPicklist("Opportunity", field); ok || !reflect.DeepEqual(values, []storage.PicklistValue(nil)) {
		t.Fatal("changed an unrelated field")
	}
}

func TestPlainDeveloperDescribeScope(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperDescribeShape}
	machine := New(nil)
	machine.SetOrg(&org)
	user := Object("User")
	profile := Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	user.Fields["LocaleSidKey"] = String("en_US")
	user.Fields["LanguageLocaleKey"] = String("en_US")
	machine.executionUser = user
	for _, version := range []string{"50.0", "62.0", "63.0", "68.0"} {
		machine.currentMethod.APIVersion = version
		if !machine.plainDeveloperDescribe("Account") {
			t.Fatalf("captured context not selected at %s", version)
		}
	}
	for _, version := range []string{"49.0", "69.0"} {
		machine.currentMethod.APIVersion = version
		if machine.plainDeveloperDescribe("Account") {
			t.Fatalf("uncaptured API %s selected", version)
		}
	}
	// NATIVE internal/apextest/testdata/standard_plain_developer_describe/org.tsv,
	// account_pickA, API 63.0, anonymous and named test routes.
	for major := 50; major <= 68; major++ {
		version := strconv.Itoa(major) + ".0"
		machine.currentMethod.APIVersion = version
		machine.executionUser.Fields["LanguageLocaleKey"] = String("fr")
		if machine.plainDeveloperDescribe("Account") {
			t.Fatalf("uncaptured language selected at %s", version)
		}
		machine.executionUser.Fields["LanguageLocaleKey"] = String("en_US")
		if !machine.plainDeveloperDescribe("Account") {
			t.Fatalf("English context not restored at %s", version)
		}
	}
	machine.currentMethod.APIVersion = "62.0"
	machine.executionUser.Fields["LocaleSidKey"] = String("fr_FR")
	if machine.plainDeveloperDescribe("Account") {
		t.Fatal("uncaptured locale selected")
	}
	machine.executionUser.Fields["LocaleSidKey"] = String("en_US")
	machine.executionUser.Fields["Profile"].Fields["Name"] = String("Standard User")
	if machine.plainDeveloperDescribe("Account") {
		t.Fatal("uncaptured profile selected")
	}
	machine.executionUser.Fields["Profile"].Fields["Name"] = String("System Administrator")
	org.Features = nil
	if machine.plainDeveloperDescribe("Account") {
		t.Fatal("unspecified shape selected")
	}
}

func TestDescribeAfterOrgEditionSwitch(t *testing.T) {
	developer := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}
	enterprise := []string{project.StandardFieldEditionEnterprise}
	// standard_plain_developer_describe_supplement and standard_describe_profiles/P11
	// capture portal membership and the named Account.Tier descriptor at both APIs.
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			// Resolve this token by name independently of the field map's token.
			machine.Globals["tierByName"] = sObjectFieldToken("Account", "Tier")
			probe, err := CompileAnonymousWithOptions(`
Map<String, Schema.SObjectField> fields = Account.SObjectType.getDescribe().fields.getMap();
System.assertEquals(wantPortal, fields.containsKey('IsCustomerPortal'), 'IsCustomerPortal membership');
System.assertEquals(wantTier, fields.containsKey('Tier'), 'Tier membership');
if (wantTier) {
	System.assertEquals(false, tierByName.getDescribe().isAccessible());
	System.assertEquals(false, fields.get('Tier').getDescribe().isAccessible());
}`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterClass(Class{Name: "AccountDescribe", APIVersion: api}); err != nil {
				t.Fatal(err)
			}
			assertFields := func(t *testing.T, state *storage.OrgState, wantPortal bool) {
				t.Helper()
				machine.SetOrg(state)
				machine.Globals["wantPortal"] = Bool(wantPortal)
				for _, class := range []string{"", "AccountDescribe"} {
					machine.Globals["wantTier"] = Bool(class != "")
					if _, err := machine.ExecuteInClass(probe, class); err != nil {
						t.Errorf("class %q: %v", class, err)
					}
				}
			}
			checkEdition := func(t *testing.T, wantPortal bool) {
				t.Run("in-memory", func(t *testing.T) { assertFields(t, &org, wantPortal) })
				t.Run("reopened", func(t *testing.T) {
					path := filepath.Join(t.TempDir(), "org.db")
					db, err := storage.OpenSQLite(path)
					if err != nil {
						t.Fatal(err)
					}
					if err := errors.Join(db.Save(org), db.Close()); err != nil {
						t.Fatal(err)
					}
					db, err = storage.OpenSQLite(path)
					if err != nil {
						t.Fatal(err)
					}
					defer db.Close()
					loaded, err := db.Load()
					if err != nil {
						t.Fatal(err)
					}
					assertFields(t, &loaded, wantPortal)
				})
			}
			storage.ApplyProjectOrgShape(&org, developer)
			t.Run("initial-developer", func(t *testing.T) { assertFields(t, &org, false) })
			t.Run("communities", func(t *testing.T) {
				next := org.Clone()
				storage.ApplyProjectOrgShape(&next, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"})
				assertFields(t, &next, true)
			})
			storage.ApplyProjectOrgShape(&org, enterprise)
			t.Run("enterprise", func(t *testing.T) { checkEdition(t, true) })
			t.Run("developer", func(t *testing.T) {
				if slices.Contains(org.Features, project.PlainDeveloperDescribeShape) {
					t.Error("Enterprise retained the Developer describe shape before switching back")
				}
				storage.ApplyProjectOrgShape(&org, developer)
				checkEdition(t, false)
			})
		})
	}
}

func TestPlainDeveloperTokenDoesNotWarmOrdinaryFieldCache(t *testing.T) {
	for _, language := range []string{"en_US", "fr"} {
		t.Run(language, func(t *testing.T) {
			org := testDataOrg()
			org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperDescribeShape}
			machine := New(nil)
			machine.SetOrg(&org)
			user := Object("User")
			profile := Object("Profile")
			profile.Fields["Name"] = String("System Administrator")
			user.Fields["Profile"] = profile
			user.Fields["LocaleSidKey"] = String("en_US")
			user.Fields["LanguageLocaleKey"] = String(language)
			machine.executionUser = user
			machine.currentMethod = Method{APIVersion: "62.0"}
			if _, err := machine.describeFieldValue("Account", "Tier"); err == nil {
				t.Fatal("cold ordinary lookup unexpectedly succeeded")
			}
			token := machine.sObjectFieldTokenFromField("Account", plainDeveloperTierField())
			token.Fields["__plainDeveloperTier"] = Bool(true)
			if _, _, _, _, err := machine.callSObjectFieldDescribe(token, nil, nil, false); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.describeFieldValue("Account", "Tier"); err == nil {
				t.Fatal("token warmed ordinary field cache")
			}
		})
	}
}

func TestPlainDeveloperDescribePreservesConfiguredMaster(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{project.PlainDeveloperObjectShape}
	machine := New(nil)
	machine.SetOrg(&org)
	master := storage.RecordTypeInfo{ID: "012000000000007AAA", DeveloperName: "Master", Active: true}
	for _, name := range []string{"Idea", "Solution"} {
		desc := machine.describeSObjectValue(name, storage.ObjectDefinition{APIName: name, RecordTypes: []storage.RecordTypeInfo{master}})
		info := desc.Fields["recordTypeInfosByDeveloperName"].Coll.GetMap()[mapKey(String("Master"))]
		if got, _ := idTextFromValue(info.Fields["recordTypeId"]); got != string(master.ID) {
			t.Errorf("%s Master ID = %q, want %q", name, got, master.ID)
		}
	}
}

func TestCatalogOnlyIdeaRecordTypeFieldLookup(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`Map<String, Schema.SObjectField> fields = Idea.SObjectType.getDescribe().fields.getMap();
		System.assert(fields.containsKey('RecordTypeId'));
		System.assertNotEquals(null, fields.get('RecordTypeId'));`, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestSavedDeveloperPicklistMetadata(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, mode := range []string{"legacy", "legacy lowercase", "marked", "stored", "configured catalog"} {
			t.Run(api+"/"+mode, func(t *testing.T) {
				machine := newFinanceOrderProbeVM(api)
				machine.Org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}
				machine.EnableTestContext()
				machine.currentMethod = Method{ClassName: "PicklistProbe", APIVersion: api}
				const sources = "Web|Phone Inquiry|Partner Referral|Purchased List|Other"
				want := map[string]string{
					"Account.AccountSource": sources, "Contact.LeadSource": sources, "Opportunity.LeadSource": sources,
					"Case.Origin": "Phone|Email|Web", "Case.Type": "Mechanical|Electrical|Electronic|Structural|Other",
					"Case.Reason":             "Installation|Equipment Complexity|Performance|Breakdown|Equipment Design|Feedback|Other",
					"Contact.BuyerAttributes": "",
				}
				for key := range want {
					object, name, _ := strings.Cut(key, ".")
					storage.EnsureStandardObject(machine.Org, object)
					fields := machine.Org.Objects[object].Definition.Fields
					field := fields[name]
					field.PicklistValues = slices.Clone(field.PicklistValues)
					var entries []string
					for i, entry := range field.PicklistValues {
						field.PicklistValues[i].CatalogSynthesized = mode == "marked"
						entries = append(entries, entry.Value)
					}
					switch mode {
					case "legacy lowercase":
						field.APIName = strings.ToLower(name)
					case "stored":
						field.PicklistValues = []storage.PicklistValue{{Value: "Stored", Active: true}}
						field.RestrictedPicklist, field.RestrictedPicklistFromCatalog = true, false
						want[key] = "Stored"
					case "configured catalog":
						field.PicklistValuesConfigured = true
						want[key] = strings.Join(entries, "|")
					}
					fields[name] = field
				}
				data, err := json.Marshal(machine.Org)
				if err != nil {
					t.Fatal(err)
				}
				var restored storage.OrgState
				if err := json.Unmarshal(data, &restored); err != nil {
					t.Fatal(err)
				}
				machine.SetOrg(&restored)
				for key, expected := range want {
					object, name, _ := strings.Cut(key, ".")
					desc, err := machine.describeFieldValue(object, name)
					if err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, entry := range desc.Fields["picklistValues"].Coll.GetList() {
						got = append(got, entry.Fields["value"].Text)
					}
					if strings.Join(got, "|") != expected {
						t.Errorf("%s choices %q, want %q", key, got, expected)
					}
					if mode == "stored" && !desc.Fields["restrictedPicklist"].Bool {
						t.Errorf("%s lost its stored restriction", key)
					}
				}
			})
		}
	}
}
