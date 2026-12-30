package gladecli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDBSchemaRefreshPreservesRuntimeFlowAndEmptyStandardObject(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[
		{"name":"FixtureLocal__c","records":[{"id":"a99000000000001"}]},
		{"name":"ContentNote","records":[]}
	]}`)
	run("seed", seed)

	store, org, err := openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	user := org.Objects["User"]
	user.Definition.FlowRules = append(user.Definition.FlowRules, storage.FlowRule{Name: "RuntimeOnly", Active: true})
	org.Objects["User"] = user
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeProjectWithWidgetField(t, root, "Added__c")
	run("inspect")
	store, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	refreshed, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := refreshed.Objects["Widget__c"].Definition.Fields["Added__c"]; !ok {
		t.Error("refresh omitted the new project field")
	}
	if _, ok := refreshed.Objects["FixtureLocal__c"].Records["a99000000000001"]; !ok {
		t.Error("refresh dropped the fixture-only row")
	}
	if note, ok := refreshed.Objects["ContentNote"]; !ok || len(note.Records) != 0 || len(note.Definition.Fields) == 0 {
		t.Error("refresh dropped the empty ContentNote definition")
	}
	if !slices.ContainsFunc(refreshed.Objects["User"].Definition.FlowRules, func(rule storage.FlowRule) bool {
		return rule.Name == "RuntimeOnly" && rule.Active
	}) {
		t.Error("refresh dropped the runtime User Flow")
	}
}

func TestDBRefreshRetainsSavedCustomAppWith18CharacterID(t *testing.T) {
	for _, mode := range []string{"capability", "schema"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			writeProjectWithWidgetField(t, root, "Original__c")
			config := filepath.Join(root, "glade.yml")
			writeTestFile(t, config, "org:\n  features: [AddCustomApps:1]\n")
			run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
			seed := filepath.Join(root, "seed.json")
			appID := storage.ID18("02u000000000002")
			menuID := storage.ID18("0DS000000000002")
			writeTestFile(t, seed, `{"objects":[
				{"name":"CustomApplication","records":[{"id":"`+appID+`","fields":{"Label":{"kind":"string","string":"Saved application"}}}]},
				{"name":"AppMenuItem","records":[{"id":"`+menuID+`","fields":{"Label":{"kind":"string","string":"Saved menu"}}}]}
			]}`)
			run("seed", seed)

			writeTestFile(t, config, "org:\n  features: [AddCustomApps:3]\n")
			if mode == "schema" {
				writeProjectWithWidgetField(t, root, "Added__c")
			}
			for _, tc := range []struct{ object, id, label string }{
				{"CustomApplication", appID, "Saved application"},
				{"AppMenuItem", menuID, "Saved menu"},
			} {
				var query struct {
					Records []struct {
						ID, Label string
					}
				}
				decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id, Label FROM "+tc.object), "db query", &query)
				if n := len(query.Records); n != 3 {
					t.Errorf("%s has %d rows for three configured slots", tc.object, n)
				}
				if !slices.ContainsFunc(query.Records, func(record struct{ ID, Label string }) bool {
					return record.ID == tc.id && record.Label == tc.label
				}) {
					t.Errorf("%s lost the saved slot or label", tc.object)
				}
			}
		})
	}
}

func TestDBSchemaRefreshPreservesBusinessLicenseApplicationRuntimeFlow(t *testing.T) {
	const name = "BusinessLicenseApplication"
	root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
	path := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	object := org.Objects[name]
	object.Definition.FlowRules = []storage.FlowRule{{Name: "ApplicationRuntimeFlow", Active: true}}
	org.Objects[name] = object
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [HealthCloudAddOn]\n")
	dbUpgradeRunner(t, root, path)("inspect")

	store, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	refreshed, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	rules := refreshed.Objects[name].Definition.FlowRules
	if len(rules) != 1 || rules[0].Name != "ApplicationRuntimeFlow" || !rules[0].Active || rules[0].ProjectSourceOwned {
		t.Fatalf("refresh lost the database-owned Flow: %+v", rules)
	}
	if refreshed.AllowsStandardObject(name) {
		t.Fatal("database-owned Flow made the application available")
	}
}

func TestDBSchemaRefreshPreservesBusinessLicenseApplicationRuntimeDuplicateRule(t *testing.T) {
	const name = "BusinessLicenseApplication"
	const id = "0f0000000000001"
	for _, withRow := range []bool{false, true} {
		label := "rule only"
		if withRow {
			label = "rule and row"
		}
		t.Run(label, func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
			path := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, path)
			projectRule := filepath.Join(root, "force-app/main/default/duplicateRules", name+".ProjectRule.duplicateRule-meta.xml")
			writeTestFile(t, projectRule, `<DuplicateRule xmlns="http://soap.sforce.com/2006/04/metadata"><isActive>true</isActive><actionOnInsert>Block</actionOnInsert></DuplicateRule>`)
			if withRow {
				seed := filepath.Join(root, "seed.json")
				writeTestFile(t, seed, `{"objects":[{"name":"`+name+`","records":[{"id":"`+id+`"}]}]}`)
				run("seed", seed)
			}
			store, org, err := openDBStore(nil, path, root)
			if err != nil {
				t.Fatal(err)
			}
			object := org.Objects[name]
			if len(object.Definition.DuplicateRules) != 1 || object.Definition.DuplicateRules[0].Name != "ProjectRule" {
				t.Fatalf("expected the project rule, got %+v", object.Definition.DuplicateRules)
			}
			object.Definition.DuplicateRules = append(object.Definition.DuplicateRules, storage.DuplicateRule{
				Object: name, Name: "ApplicationRuntimeDuplicate", Active: true, ActionOnInsert: "Block",
			})
			org.Objects[name] = object
			if err := store.Save(org); err != nil {
				store.Close()
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(projectRule); err != nil {
				t.Fatal(err)
			}

			writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [HealthCloudAddOn]\n")
			run("inspect")

			store, err = storage.OpenSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			refreshed, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			carrier := refreshed.Objects[name]
			if _, hasRow := carrier.Records[id]; hasRow != withRow {
				t.Fatalf("saved application row present = %t, want %t", hasRow, withRow)
			}
			rules := carrier.Definition.DuplicateRules
			if len(rules) != 1 || rules[0].Name != "ApplicationRuntimeDuplicate" ||
				!rules[0].Active || rules[0].ActionOnInsert != "Block" {
				t.Fatalf("refresh did not retain just the database-owned duplicate rule: %+v", rules)
			}
			if refreshed.AllowsStandardObject(name) {
				t.Fatal("database-owned duplicate rule made the application available")
			}
		})
	}
}

func TestDBPublicSectorStoresBusinessLicenseApplicationUnderCanonicalKey(t *testing.T) {
	const name = "BusinessLicenseApplication"
	const projectName = "businesslicenseapplication"
	const id = "0f0000000000001"
	for _, route := range []string{"project field", "duplicate rule", "seed"} {
		t.Run(route, func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
			writeTestFile(t, filepath.Join(root, "force-app/main/default/objects", projectName, "fields/ProjectNote__c.field-meta.xml"),
				`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`)
			db := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, db)
			switch route {
			case "duplicate rule":
				writeTestFile(t, filepath.Join(root, "force-app/main/default/duplicateRules", name+".ApplicationRule.duplicateRule-meta.xml"),
					`<DuplicateRule xmlns="http://soap.sforce.com/2006/04/metadata"><isActive>true</isActive><actionOnInsert>Block</actionOnInsert></DuplicateRule>`)
			case "seed":
				seed := filepath.Join(root, "seed.json")
				writeTestFile(t, seed, `{"objects":[{"name":"`+name+`","records":[
					{"id":"`+id+`","fields":{"ProjectNote__c":{"kind":"string","string":"Saved note"}}}
				]}]}`)
				run("seed", seed)
			}
			for range 2 {
				var result struct {
					Records []struct {
						ID   string
						Note string `json:"ProjectNote__c"`
					}
				}
				decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id, ProjectNote__c FROM "+name), "db query", &result)
				if route == "seed" && (len(result.Records) != 1 || result.Records[0].ID != id || result.Records[0].Note != "Saved note") {
					t.Fatalf("query lost the seeded project field: %+v", result)
				}
			}
			store, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			org, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			if _, exists := org.Objects[projectName]; exists {
				t.Fatal("database keeps a second key for the installed application")
			}
			if _, installed := org.Objects[name].Definition.Fields["ProjectNote__c"]; !installed {
				t.Fatal("database lost the installed application schema")
			}
			if route == "duplicate rule" {
				rules := org.Objects[name].Definition.DuplicateRules
				if len(rules) != 1 || rules[0].Name != "ApplicationRule" || !rules[0].Active {
					t.Fatalf("project rule was not attached to the installed application: %+v", rules)
				}
			}
		})
	}
}

func TestDBSchemaRefreshDropsDeletedLegacyBusinessLicenseApplicationDuplicateRule(t *testing.T) {
	const name = "BusinessLicenseApplication"
	root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
	projectRule := filepath.Join(root, "force-app/main/default/duplicateRules", name+".LegacyRule.duplicateRule-meta.xml")
	writeTestFile(t, projectRule, `<DuplicateRule xmlns="http://soap.sforce.com/2006/04/metadata"><isActive>true</isActive><actionOnInsert>Block</actionOnInsert></DuplicateRule>`)
	path := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	application := org.Objects[name]
	rules := application.Definition.DuplicateRules
	if len(rules) != 1 || rules[0].ID == "" {
		t.Fatalf("project rule must have its setup record ID: %+v", rules)
	}
	rules[0].ProjectSourceOwned = false
	org.Objects[name] = application
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(projectRule); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/Added__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Added__c</fullName><label>Added</label><type>Text</type><length>80</length></CustomField>`)

	store, org, err = openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if rules := org.Objects[name].Definition.DuplicateRules; len(rules) != 0 {
		t.Fatalf("refresh retained the deleted legacy rule: %+v", rules)
	}
}

func TestDBRefreshCatalogEquivalentBusinessLicenseApplicationDeclaration(t *testing.T) {
	const name = "BusinessLicenseApplication"
	root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
	source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	flow := strings.Replace(string(source), "<object>Account</object>", "<object>"+name+"</object>", 1)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Application_Check.flow-meta.xml"), flow)
	path := filepath.Join(root, "org.sqlite")
	checkVisibility := func(want bool) {
		t.Helper()
		store, org, err := openDBStore(nil, path, root)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if got := org.AllowsStandardObject(name); got != want {
			t.Fatalf("reopened application availability = %t, want %t", got, want)
		}
		saved, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if got := saved.AllowsStandardObject(name); got != want {
			t.Fatalf("persisted application availability = %t, want %t", got, want)
		}
		if len(saved.Objects[name].Definition.FlowRules) == 0 {
			t.Fatal("refresh discarded the Flow on the application")
		}
	}
	checkVisibility(false)
	_, before, _, err := projectOrgAndDBBinding(root)
	if err != nil {
		t.Fatal(err)
	}
	declaration := filepath.Join(root, "force-app/main/default/objects", name, name+".object-meta.xml")
	writeTestFile(t, declaration, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"/>`)
	_, after, _, err := projectOrgAndDBBinding(root)
	if err != nil {
		t.Fatal(err)
	}
	if before.SchemaFingerprint != after.SchemaFingerprint {
		t.Fatal("fixture declaration changed the structural schema fingerprint")
	}
	checkVisibility(true)
	if err := os.Remove(declaration); err != nil {
		t.Fatal(err)
	}
	checkVisibility(false)
}

func TestDBSchemaRefreshPreservesToolingWritesAndPurgedIDs(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	writes := []storage.SavedToolingRecord{
		{Object: "ApexClass", Name: "SavedClass", ID: "01p000000000001", Body: []byte("public class SavedClass {}"), APIVersion: "67.0"},
		{Object: "StaticResource", Name: "SavedResource", ID: "081000000000001", Body: []byte("saved\x00bytes"), ContentType: "application/octet-stream", CacheControl: "Private"},
	}
	org.Metadata.ToolingRecords = writes
	resource.ApplySavedStaticResources(&org, writes)
	widget := org.Objects["Widget__c"]
	generator := storage.NewRuntimeIDGeneratorForOrg(&org)
	purged, err := generator.Next("Widget__c")
	if err != nil {
		t.Fatal(err)
	}
	widget.SetPurgedID(purged, true)
	org.Objects["Widget__c"] = widget
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeProjectWithWidgetField(t, root, "Added__c")
	run := dbUpgradeRunner(t, root, path)
	checkSaved := func() {
		t.Helper()
		reopened, err := storage.LoadSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		object := reopened.Objects["Widget__c"]
		if _, ok := object.Definition.Fields["Added__c"]; !ok {
			t.Error("schema refresh omitted the added field")
		}
		if !object.PurgedIDs[storage.IDIdentityKey(purged)] || len(object.Records) != 0 {
			t.Error("schema refresh changed the purged record")
		}
		if !reflect.DeepEqual(reopened.Metadata.ToolingRecords, writes) {
			t.Error("schema refresh changed acknowledged Tooling writes")
		}
		if !slices.ContainsFunc(reopened.Metadata.StaticResources, func(r storage.StaticResourceMetadata) bool {
			return r.Name == "SavedResource" && r.Content == string(writes[1].Body) && r.ContentType == writes[1].ContentType
		}) {
			t.Error("schema refresh lost the deployed static resource")
		}
	}
	for range 2 {
		run("inspect")
		checkSaved()
	}
	// A tombstone is the only remaining record state on this object.
	dir := filepath.Join(root, "force-app/main/default/objects/Widget__c")
	if err := os.Rename(dir, filepath.Join(root, "withdrawn-object")); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"db", "inspect", "--project", root, "--db", path}, &out, &stderr); code == 0 ||
		!strings.Contains(stderr.String(), "schema refresh would drop purged record IDs") || !strings.Contains(stderr.String(), "Widget__c") {
		t.Fatalf("removing the object with purge history: exit %d, error %s", code, stderr.String())
	}
	checkSaved()
}

func TestDBRefreshRetainsFlowWhenOnlyComponentVersionChanges(t *testing.T) {
	root := t.TempDir()
	const fixture = "../dml/testdata/conformance/flow_value_boundaries/project"
	const objects = "force-app/main/default/objects"
	const flow = "force-app/main/default/flows/ValueIntegerWholeTrigger.flow-meta.xml"
	if err := os.CopyFS(filepath.Join(root, objects), os.DirFS(filepath.Join(fixture, objects))); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(fixture, flow))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	check := func(t *testing.T, db, root, version string) {
		t.Helper()
		store, org, err := openDBStore(nil, db, root)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		rules := org.Objects["FlowValueRecord__c"].Definition.FlowRules
		if len(rules) != 1 || !rules[0].ProjectSourceOwned || rules[0].APIVersion != version {
			t.Fatalf("expected a saved project Flow with component API %s, got %+v", version, rules)
		}
	}
	for _, route := range []string{"explicit_project", "stored_binding"} {
		t.Run(route, func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "org.sqlite")
			writeTestFile(t, filepath.Join(root, flow), string(body))
			check(t, db, root, "62.0")
			writeTestFile(t, filepath.Join(root, flow), strings.Replace(string(body), "<apiVersion>62.0</apiVersion>", "<apiVersion>50.0</apiVersion>", 1))
			if route == "stored_binding" {
				t.Chdir(t.TempDir())
				check(t, db, ".", "50.0")
			} else {
				check(t, db, root, "50.0")
			}
		})
	}
}

func TestDBRefreshToleratesUnrelatedFlowDiagnostics(t *testing.T) {
	root := t.TempDir()
	const fixture = "../dml/testdata/conformance/flow_value_boundaries"
	const objects = "force-app/main/default/objects"
	if err := os.CopyFS(filepath.Join(root, objects), os.DirFS(filepath.Join(fixture, "project", objects))); err != nil {
		t.Fatal(err)
	}
	const sibling = "force-app/main/default/flows/ValueParentRecordUpdateTrigger.flow-meta.xml"
	valid, err := os.ReadFile(filepath.Join(fixture, "project", sibling))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, sibling), string(valid))
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	db := filepath.Join(t.TempDir(), "org.sqlite")
	store, _, err := openDBStore(nil, db, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	const invalid = "ValueInvalidNullUpdate.flow-meta.xml"
	body, err := os.ReadFile(filepath.Join(fixture, "rejected", invalid))
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct{ name, xml string }{
		{"semantic", string(body)},
		{"malformed", "<Flow><apiVersion>50.0</apiVersion><actionCalls><flowTransactionModel>"},
		{"malformed_tail", "<Flow><apiVersion>50.0</apiVersion><processType>AutoLaunchedFlow</processType><actionCalls><flowTransactionModel/></actionCalls></Flow><truncated>"},
	} {
		t.Run(input.name, func(t *testing.T) {
			path := filepath.Join(root, "force-app/main/default/flows", invalid)
			writeTestFile(t, path, input.xml)
			if input.name == "malformed" {
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				index, err := automation.LoadProject(p)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.ContainsFunc(index.Diagnostics, func(d diagnostic.Diagnostic) bool {
					return d.File == path && d.Code == "GLADEAUTO003" && d.Severity == diagnostic.Warning
				}) {
					t.Fatalf("expected a warning for the truncated Flow, got %v", index.Diagnostics)
				}
			}
			for _, route := range []string{"explicit_project", "stored_binding"} {
				t.Run(route, func(t *testing.T) {
					projectRoot := root
					if route == "stored_binding" {
						t.Chdir(t.TempDir())
						projectRoot = "."
					}
					store, org, err := openDBStore(nil, db, projectRoot)
					if err != nil {
						t.Fatal(err)
					}
					defer store.Close()
					if rules := org.Objects["FlowValueRecord__c"].Definition.FlowRules; len(rules) != 1 || !rules[0].ProjectSourceOwned {
						t.Fatalf("valid sibling Flow missing from saved project: %+v", rules)
					}
				})
			}
		})
	}
}

// standard_field_policy_combinations/org.tsv, API 62: orders-only and quotes-and-orders.
func TestDBRepairsSavedOrderQuoteReferences(t *testing.T) {
	for _, mode := range []string{"missing", "excess"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "org.sqlite")
			store, err := storage.OpenSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			org := storage.NewOrgState()
			features := []string{"Quotes"}
			if mode == "missing" {
				features = append(features, "OrdersEnabled")
			}
			storage.ApplyProjectOrgShape(&org, features)
			projectOrg := org.Clone()
			binding := storage.ProjectBinding{ProjectRoot: root, ProjectFeatures: org.Features}
			for object, field := range map[string]string{"Order": "QuoteId", "OrderItem": "QuoteLineItemId"} {
				storage.EnsureStandardObject(&org, object)
				saved := org.Objects[object]
				saved.Definition = saved.Definition.Clone()
				if mode == "missing" {
					delete(saved.Definition.Fields, field)
				} else {
					saved.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldReference}
				}
				id := storage.ID(saved.Definition.KeyPrefix + "000000000001")
				saved.PutRecord(id, storage.Record{ID: id, Object: object})
				org.Objects[object] = saved
			}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			if err := store.SetProjectBinding(binding); err != nil {
				t.Fatal(err)
			}
			if _, err := validateDBProjectBinding(store, path, root, binding, true, binding, org, projectOrg, false); err != nil {
				t.Fatal(err)
			}
			saved, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			for object, field := range map[string]string{"Order": "QuoteId", "OrderItem": "QuoteLineItemId"} {
				if _, exists := storage.ResolveFieldName(saved.Objects[object].Definition, "", field); exists != (mode == "missing") || len(saved.Objects[object].Records) != 1 {
					t.Errorf("%s.%s present = %t, saved rows = %d", object, field, exists, len(saved.Objects[object].Records))
				}
			}
		})
	}
}

// A fixture's Orders request survives a temporary project override.
func TestDBRefreshPreservesIndependentOrders(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "org.sqlite")
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"OrdersEnabled", "Quotes"})
	binding := storage.ProjectBinding{ProjectRoot: root, ProjectFeatures: slices.Clone(org.Features)}
	if err := storage.ApplyFixture(&org, storage.Fixture{Org: storage.FixtureOrg{Features: []string{"ordersenabled"}}}); err != nil {
		t.Fatal(err)
	}
	references := map[string]string{"Order": "QuoteId", "OrderItem": "QuoteLineItemId"}
	for object := range references {
		storage.EnsureStandardObject(&org, object)
		storage.EnsureChangeEventObject(&org, storage.ChangeEventAPIName(object))
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectBinding(binding); err != nil {
		t.Fatal(err)
	}
	for _, disabled := range []bool{true, false} {
		features := []string{"Quotes", project.UnspecifiedStandardFieldShape}
		if disabled {
			features = append(features, "__glade_orders_disabled")
		}
		projectOrg := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&projectOrg, features)
		expected := storage.ProjectBinding{ProjectRoot: root, ProjectFeatures: projectOrg.Features}
		if _, err := validateDBProjectBinding(store, path, root, binding, true, expected, org, projectOrg, false); err != nil {
			t.Fatal(err)
		}
		org, err = store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if got := org.HasFeatureReadOnly("OrdersEnabled"); got == disabled {
			t.Errorf("Orders after refresh %v = %t", features, got)
		}
		if exported := storage.FixtureFromOrg(org).Org.Features; !slices.Contains(exported, "OrdersEnabled") {
			t.Errorf("fixture capability lost during refresh %v: %v", features, exported)
		}
		for object, field := range references {
			for _, name := range []string{object, storage.ChangeEventAPIName(object)} {
				_, present := storage.ResolveFieldName(org.Objects[name].Definition, "", field)
				if present == disabled {
					t.Errorf("%s.%s after refresh %v present=%t", name, field, features, present)
				}
			}
		}
		binding = expected
	}
}
