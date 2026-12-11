package gladecli

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestDAPSlackCatalogSurvivesRepeatedStartupAndOverlay(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	writeTestFile(t, filepath.Join(root, "force-app", "main", "slackapps", "Example.slackapp"), "description: Debuggable app\n")
	overlay := apextest.PreparedAnonymousSource{Runtime: apextest.CompiledProjectRuntime{
		Classes: []vm.Class{{Name: "DebugOverlay"}},
	}}
	for attempt := 1; attempt <= 2; attempt++ {
		_, runtime, _, _, err := loadDAPStartupStateWithIndex(context.Background(), root)
		if err != nil {
			t.Fatalf("startup %d: %v", attempt, err)
		}
		machine := vm.New(nil)
		if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
			t.Fatal(err)
		}
		if err := overlay.RegisterRuntime(machine); err != nil {
			t.Fatal(err)
		}
		apps := machine.LocalSlackApps()
		if len(apps) != 1 || apps[0].Name != "Example" {
			t.Fatalf("startup %d after anonymous overlay: local Slack apps = %v", attempt, apps)
		}
	}
}

func TestLoadDAPStartupStateCachesReusesAndInvalidates(t *testing.T) {
	if testing.Short() {
		t.Skip("infrastructure test; full suite runs in acceptance lanes")
	}

	t.Parallel()

	root := t.TempDir()
	writeTestProject(t, root)

	cachePath := filepath.Join(root, ".glade", "dap", "startup.json")

	_, runtimeOne, _, err := loadDAPStartupState(root)
	if err != nil {
		t.Fatalf("first load: %v", err)
	}
	if len(runtimeOne.Methods) == 0 {
		t.Fatalf("expected methods in first cached runtime")
	}

	parsedOne := readDAPCacheEntry(t, cachePath)
	if parsedOne.BuiltAt == "" {
		t.Fatal("cache did not record builtAt")
	}
	if len(parsedOne.Runtime.Methods) == 0 {
		t.Fatal("expected compiled runtime methods persisted in DAP cache")
	}

	time.Sleep(2 * time.Millisecond)
	_, runtimeTwo, _, err := loadDAPStartupState(root)
	if err != nil {
		t.Fatalf("second load: %v", err)
	}
	if len(runtimeTwo.Methods) == 0 {
		t.Fatal("expected methods in reused cached runtime")
	}
	parsedTwo := readDAPCacheEntry(t, cachePath)

	if parsedOne.BuiltAt != parsedTwo.BuiltAt {
		t.Fatalf("cache was rebuilt unexpectedly (builtAt changed from %s to %s)", parsedOne.BuiltAt, parsedTwo.BuiltAt)
	}

	source := filepath.Join(root, "force-app", "main", "classes", "MathUtil.cls")
	contents, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("read source before edit: %v", err)
	}
	if err := os.WriteFile(source, append(contents, []byte("\n// touch for dap cache invalidation\n")...), 0o644); err != nil {
		t.Fatalf("edit source for invalidation: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	_, runtimeThree, _, err := loadDAPStartupState(root)
	if err != nil {
		t.Fatalf("reload after edit: %v", err)
	}
	if len(runtimeThree.Methods) == 0 {
		t.Fatal("expected methods in rebuilt cached runtime")
	}
	parsedThree := readDAPCacheEntry(t, cachePath)
	if parsedThree.BuiltAt == "" {
		t.Fatal("rebuilt cache did not record builtAt")
	}
	if len(parsedThree.Runtime.Methods) == 0 {
		t.Fatal("expected compiled runtime methods persisted in rebuilt DAP cache")
	}
	if parsedOne.BuiltAt == parsedThree.BuiltAt || parsedTwo.BuiltAt == parsedThree.BuiltAt {
		t.Fatalf("cache was not rebuilt after source change")
	}
}

func TestDAPCacheKeyIncludesSourceAPIVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("infrastructure test; full suite runs in acceptance lanes")
	}

	root := t.TempDir()
	writeTestProject(t, root)
	projectFile := filepath.Join(root, "sfdx-project.json")
	writeTestFile(t, projectFile, `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)

	_, _, firstVersion, err := loadDAPStartupState(root)
	if err != nil {
		t.Fatal(err)
	}
	first := readDAPCacheEntry(t, filepath.Join(root, ".glade", "dap", "startup.json"))

	time.Sleep(2 * time.Millisecond)
	writeTestFile(t, projectFile, `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"66.0"}`)
	_, _, secondVersion, err := loadDAPStartupState(root)
	if err != nil {
		t.Fatal(err)
	}
	second := readDAPCacheEntry(t, filepath.Join(root, ".glade", "dap", "startup.json"))

	if firstVersion != "65.0" || secondVersion != "66.0" || first.BuiltAt == second.BuiltAt {
		t.Fatalf("versions = %q, %q; builtAt = %q, %q", firstVersion, secondVersion, first.BuiltAt, second.BuiltAt)
	}
}

func readDAPCacheEntry(t *testing.T, path string) startupcache.Entry {
	t.Helper()

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read DAP cache entry: %v", err)
	}
	var entry startupcache.Entry
	if err := json.Unmarshal(contents, &entry); err != nil {
		t.Fatalf("parse DAP cache entry: %v", err)
	}
	return entry
}

func TestDAPRebuildsSnapshotWithoutDeploymentOrdinals(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"first","default":true},{"path":"second"}],"sourceApiVersion":"67.0"}`)
	names := []string{"ZebraReview__c", "AlphaReview__c"}
	for i, pkg := range []string{"first", "second"} {
		name := names[i]
		writeTestFile(t, filepath.Join(root, pkg, "main/default/objects", name, name+".object-meta.xml"),
			`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Example</label><pluralLabel>Examples</pluralLabel></CustomObject>`)
	}
	if _, _, _, err := loadDAPStartupState(root); err != nil {
		t.Fatal(err)
	}
	entry := readDAPCacheEntry(t, filepath.Join(root, ".glade/dap/startup.json"))
	for i, name := range names {
		obj := entry.Org.Objects[name]
		if got := obj.Definition.DeploymentOrdinal; got != i+1 {
			t.Fatalf("cold %s ordinal = %d, want %d", name, got, i+1)
		}
		obj.Definition.DeploymentOrdinal = 0
		entry.Org.Objects[name] = obj
	}
	// Version 31 used the same snapshot layout without deployment ordinals.
	entry.Version = 31
	if err := startupcache.Write(&entry, startupcache.SubdirDAP); err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymous(`
		List<String> names = new List<String>();
		for (String key : Schema.getGlobalDescribe().keySet()) {
			if (key == 'zebrareview__c' || key == 'alphareview__c') names.add(key);
		}
		System.assertEquals('zebrareview__c,alphareview__c', String.join(names, ','));
	`)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"legacy", "warm"} {
		org, _, _, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
		if err != nil {
			t.Fatal(err)
		}
		for i, name := range names {
			if got := org.Objects[name].Definition.DeploymentOrdinal; got != i+1 {
				t.Fatalf("%s %s ordinal = %d, want %d", phase, name, got, i+1)
			}
		}
		if (index == nil) != (phase == "warm") {
			t.Fatalf("%s cache hit = %t", phase, index == nil)
		}
		machine := vm.New(nil)
		machine.SetOrg(&org)
		if _, err := machine.Execute(program); err != nil {
			t.Fatalf("%s global describe: %v", phase, err)
		}
	}
}

func TestDAPRejectsPriorCacheVersions(t *testing.T) {
	if testing.Short() {
		t.Skip("infrastructure test; full suite runs in acceptance lanes")
	}

	// Share the project within this invocation, including under -count.
	root := t.TempDir()
	writeTestProject(t, root)
	const field = "ProbeEmail__c"
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Contact/fields/ProbeEmail__c.field-meta.xml"), `<CustomField><fullName>ProbeEmail__c</fullName><label>Probe Email</label><type>Email</type></CustomField>`)
	cold, _, _, err := loadDAPStartupState(root)
	if err != nil {
		t.Fatal(err)
	}
	expected, ok := cold.Objects["Contact"].Definition.Fields[field]
	if !ok {
		t.Fatal("cold project is missing the custom Email field")
	}
	for _, version := range []int{4, 5, 6, 18, 19, 20, 23, 24, 25, 27, 28, 29, 30, 31, 32, 37, 38, 39, 40, 41} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			if _, _, _, err := loadDAPStartupState(root); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, ".glade", "dap", "startup.json")
			old := readDAPCacheEntry(t, path)
			old.Version = version
			stale := expected
			stale.Length = 80
			old.Org.Objects["Contact"].Definition.Fields[field] = stale
			old.Runtime.Methods = nil
			delete(old.Org.Objects, "TaskStatus")
			if err := startupcache.Write(&old, startupcache.SubdirDAP); err != nil {
				t.Fatal(err)
			}
			org, rebuilt, _, err := loadDAPStartupState(root)
			if err != nil || len(rebuilt.Methods) == 0 {
				t.Fatalf("old cache reused: methods=%d err=%v", len(rebuilt.Methods), err)
			}
			if got, ok := org.Objects["Contact"].Definition.Fields[field]; !ok || got.Length != expected.Length {
				t.Fatalf("restored Email length %d, want cold length %d", got.Length, expected.Length)
			}
			if len(org.Objects["TaskStatus"].Records) != 5 {
				t.Fatalf("TaskStatus-free cache reused: rows=%d", len(org.Objects["TaskStatus"].Records))
			}
			if got := readDAPCacheEntry(t, path); got.Version != dapCacheVersion {
				t.Fatalf("cache version=%d want=%d", got.Version, dapCacheVersion)
			}

		})
	}
}

func TestDAPLaunchRejectsMissingNamespacedFieldAfterCacheUpgrade(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	const snapshot = `{"objects":[{"name":"Contact","fieldsComplete":true,"fields":[{"name":"LastName","type":"Text"}]}]}`
	writeTestFile(t, filepath.Join(root, "snapshot.json"), snapshot)
	writeTestFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\n", sha256.Sum256([]byte(snapshot))))
	cachePath := filepath.Join(root, ".glade", "dap", "startup.json")
	const field = "pkgone__NoSuchField__c"
	const body = "List<Contact> rows = [SELECT " + field + " FROM Contact];"
	want := soql.MissingColumnMessage(field, "Contact")

	for _, state := range []string{"cold", "upgrade v23", "warm"} {
		t.Run(state, func(t *testing.T) {
			if state == "upgrade v23" {
				old := readDAPCacheEntry(t, cachePath)
				old.Version = 23
				contact := old.Org.Objects["Contact"]
				if !contact.Definition.CompleteFieldSnapshot {
					t.Fatal("cold launch did not cache the complete Contact snapshot")
				}
				contact.Definition.CompleteFieldSnapshot = false
				old.Org.Objects["Contact"] = contact
				if err := startupcache.Write(&old, startupcache.SubdirDAP); err != nil {
					t.Fatal(err)
				}
			}
			request := dap.LaunchRequest{AnonymousBody: body}
			err := handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), request, root, "", false)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("DAP launch error = %v, want %q", err, want)
			}
		})
	}
}

func TestDAPStartupRebuildsSnapshotFromBeforeUsedLicensesSeed(t *testing.T) {
	const api = "68.0"
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	program, err := vm.CompileAnonymousWithOptions(`
List<UserLicense> licenses = [SELECT TotalLicenses, UsedLicenses FROM UserLicense WHERE Name = 'Salesforce'];
Assert.areEqual(1, licenses.size());
Assert.areEqual(2, licenses[0].TotalLicenses);
Assert.areEqual(1, licenses[0].UsedLicenses);
`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	runQuery := func(wantRebuild bool) {
		t.Helper()
		org, _, version, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
		if err != nil || version != api {
			t.Fatalf("load DAP startup: version=%q err=%v", version, err)
		}
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetToolingExecuteAnonymous(true)
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		if rebuilt := index != nil; rebuilt != wantRebuild {
			t.Fatalf("rebuilt startup state = %t, want %t", rebuilt, wantRebuild)
		}
	}

	runQuery(true)
	old := readDAPCacheEntry(t, filepath.Join(root, ".glade", "dap", "startup.json"))
	// DAP used version 27 when the shared cache version was 16.
	old.Version = 27
	if err := startupcache.Write(&old, startupcache.SubdirDAP); err != nil {
		t.Fatal(err)
	}
	runQuery(true)
	runQuery(false)
}

func TestDAPCacheRejectsV23SOSL(t *testing.T) {
	const api = "50.0"
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"50.0"}`)
	source := filepath.Join(root, "force-app", "main", "classes", "SavedSOSLHelper.cls")
	writeTestFile(t, source, `
public class SavedSOSLHelper {
  public static List<List<SObject>> findContacts() {
    return [FIND 'Synthetic' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];
  }
}
`)
	writeTestFile(t, source+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	if _, _, _, err := loadDAPStartupState(root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".glade", "dap", "startup.json")
	old := readDAPCacheEntry(t, path)
	old.Version = 23
	// Reproduce the old compiler output while preserving the source manifest.
	replaced := false
	replaceProjection := func(method vm.Method) {
		for i := range method.Program.Instructions {
			expr := &method.Program.Instructions[i].Expr
			if strings.Contains(expr.Value, "Account.Name") {
				expr.Value = strings.Replace(expr.Value, "Account.Name", "Account . Name", 1)
				replaced = true
			}
		}
	}
	for _, method := range old.Runtime.Methods {
		replaceProjection(method)
	}
	for _, class := range old.Runtime.Classes {
		if class.Name == "SavedSOSLHelper" {
			for _, method := range class.Methods {
				replaceProjection(method)
			}
		}
	}
	if !replaced {
		t.Fatal("compiled SOSL projection was not found")
	}
	if err := startupcache.Write(&old, startupcache.SubdirDAP); err != nil {
		t.Fatal(err)
	}

	program, err := vm.CompileAnonymousWithOptions(`
Account account = new Account(Name='Synthetic');
insert account;
Contact contact = new Contact(LastName='Synthetic', AccountId=account.Id);
insert contact;
Test.setFixedSearchResults(new Id[]{contact.Id});
List<List<SObject>> results = SavedSOSLHelper.findContacts();
System.assertEquals(1, results.size());
System.assertEquals(1, results[0].size());
`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range []struct {
		name    string
		rebuilt bool
	}{
		{"after v23 cache", true},
		{"warm", false},
	} {
		t.Run(stage.name, func(t *testing.T) {
			org, runtime, version, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
			if err != nil || version != api {
				t.Fatalf("load DAP startup: version=%q err=%v", version, err)
			}
			machine := vm.New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if (index != nil) != stage.rebuilt {
				t.Fatalf("rebuilt startup state = %t, want %t", index != nil, stage.rebuilt)
			}
		})
	}
	if got := readDAPCacheEntry(t, path); got.Version != dapCacheVersion {
		t.Fatalf("cache version=%d, want new version %d", got.Version, dapCacheVersion)
	}
}

func TestDAPCacheRejectsV26FlooredTriggerVersion(t *testing.T) {
	root := t.TempDir()
	const api = "67.0"
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app", "main", "default")
	writeTestFile(t, filepath.Join(base, "objects", "DemoSetting__c", "DemoSetting__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
    <customSettingsType>Hierarchy</customSettingsType>
    <label>Demo Setting</label>
    <visibility>Public</visibility>
</CustomObject>`)
	triggerPath := filepath.Join(base, "triggers", "LegacyOrgDefault.trigger")
	writeTestFile(t, triggerPath, `trigger LegacyOrgDefault on Account (before insert) {
    for (Account row : Trigger.new) {
        row.Description = String.valueOf(DemoSetting__c.getOrgDefaults() == null);
    }
}`)
	writeTestFile(t, triggerPath+"-meta.xml", `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>20.0</apiVersion><status>Active</status></ApexTrigger>`)

	program, err := vm.CompileAnonymousWithOptions(`
Account row = new Account(Name = 'Probe');
insert row;
System.assertEquals('true', [SELECT Description FROM Account WHERE Id = :row.Id].Description);
`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}

	cachePath := filepath.Join(root, startupcache.SubdirDAP, "startup.json")
	for _, stage := range []struct {
		name    string
		rebuilt bool
	}{
		{"cold", true},
		{"upgrade v26", true},
		{"warm", false},
	} {
		t.Run(stage.name, func(t *testing.T) {
			if stage.name == "upgrade v26" {
				old := readDAPCacheEntry(t, cachePath)
				if len(old.Runtime.Triggers) != 1 {
					t.Fatalf("cached triggers = %d, want 1", len(old.Runtime.Triggers))
				}
				old.Version = 26
				// V26 stored only the floored API, without the saved API.
				old.Runtime.Triggers[0].APIVersion = "50.0"
				old.Runtime.Triggers[0].SavedAPIVersion = ""
				if err := startupcache.Write(&old, startupcache.SubdirDAP); err != nil {
					t.Fatal(err)
				}
			}
			org, runtime, version, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
			if err != nil || version != api {
				t.Fatalf("load DAP startup: version=%q err=%v", version, err)
			}
			machine := vm.New(nil)
			machine.SetOrg(&org)
			if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if (index != nil) != stage.rebuilt {
				t.Fatalf("rebuilt startup state = %t, want %t", index != nil, stage.rebuilt)
			}
		})
	}
}

func TestDAPCacheRejectsV28MissingClassSavedAPIVersion(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes/LegacyChild.cls")
	writeTestFile(t, filepath.Join(filepath.Dir(path), "Parent.cls"), "public virtual class Parent {}")
	writeTestFile(t, path, "public class LegacyChild extends Parent {}")
	writeTestFile(t, path+"-meta.xml", `<ApexClass><apiVersion>21.0</apiVersion><status>Active</status></ApexClass>`)
	load := func(wantRebuild bool) {
		t.Helper()
		_, runtime, _, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
		if err != nil {
			t.Fatal(err)
		}
		if (index != nil) != wantRebuild {
			t.Fatalf("rebuilt DAP state = %t, want %t", index != nil, wantRebuild)
		}
		for _, class := range runtime.Classes {
			if class.Name == "LegacyChild" {
				if class.SavedAPIVersion != "21.0" {
					t.Fatalf("child saved API version = %q, want 21.0", class.SavedAPIVersion)
				}
				return
			}
		}
		t.Fatal("missing LegacyChild")
	}

	load(true)
	old := readDAPCacheEntry(t, filepath.Join(root, startupcache.SubdirDAP, "startup.json"))
	old.Version = 28
	for i := range old.Runtime.Classes {
		old.Runtime.Classes[i].SavedAPIVersion = ""
	}
	if err := startupcache.Write(&old, startupcache.SubdirDAP); err != nil {
		t.Fatal(err)
	}
	load(true)
	load(false)
}

func TestPrefixedMetadataExecutionAPI(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	versions := map[string]string{"Prefixed": "v67.0", "Numeric": "67.0", "Current": "68.0"}
	for name, api := range versions {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeTestFile(t, path, "public class "+name+" { public static Boolean visible() { return Schema.getGlobalDescribe().containsKey('AssociatedLocationHistory'); } }")
		writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	// P0-new-objects/org.tsv records named Developer-org membership at 67 and 68.
	program, err := vm.CompileAnonymous(`
		System.assertEquals(false, Prefixed.visible(), 'v67.0');
		System.assertEquals(false, Numeric.visible(), '67.0');
		System.assertEquals(true, Current.visible(), '68.0');`)
	if err != nil {
		t.Fatal(err)
	}
	_, dapRuntime, _, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
	if err != nil || index == nil {
		t.Fatalf("cold DAP load: index present=%t, err=%v", index != nil, err)
	}
	org := storage.NewOrgState()
	org.APIVersion = "68.0"
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureStandardObject(&org, "AssociatedLocationHistory")
	liveRuntime, err := apextest.CompileProjectRuntimeForRequestWithSourceDigests(*index, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, runtime := range map[string]apextest.CompiledProjectRuntime{"DAP": dapRuntime, "live": liveRuntime} {
		t.Run(name, func(t *testing.T) {
			machine := vm.New(nil)
			machine.SetOrg(&org)
			if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Error(err)
			}
			for _, method := range runtime.Methods {
				want := versions[method.ClassName]
				if method.SavedAPIVersion != want || method.APIVersion != strings.TrimPrefix(want, "v") {
					t.Errorf("%s: saved=%q execution=%q, declared %q", method.Name, method.SavedAPIVersion, method.APIVersion, want)
				}
			}
		})
	}
}

func TestDAPCacheUpgradeScratchOrgSettings(t *testing.T) {
	for _, tc := range []struct {
		name, definition, old, want string
		fields                      []string
	}{
		{"country", `{"edition":"Developer","country":"CA"}`, "US", "CA", []string{"Country", "SignupCountryIsoCode"}},
		{"language", `{"edition":"Developer","language":"fr"}`, "en_US", "fr", []string{"LanguageLocaleKey"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.definition)
			load := func(wantRebuild bool) {
				t.Helper()
				org, _, _, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
				if err != nil {
					t.Fatal(err)
				}
				record := org.Objects["Organization"].Records[storage.DefaultOrgID]
				for _, field := range tc.fields {
					if got := record.Fields[field].String; got != tc.want {
						t.Errorf("Organization.%s = %q, want %q", field, got, tc.want)
					}
				}
				if (index != nil) != wantRebuild {
					t.Errorf("cache rebuilt = %t, want %t", index != nil, wantRebuild)
				}
			}
			load(true)
			entry := readDAPCacheEntry(t, filepath.Join(root, startupcache.SubdirDAP, "startup.json"))
			entry.Version = 31 // Last generation with the Fold28 org seed.
			record := entry.Org.Objects["Organization"].Records[storage.DefaultOrgID]
			for _, field := range tc.fields {
				record.Fields[field] = storage.StringValue(tc.old)
			}
			if err := startupcache.Write(&entry, startupcache.SubdirDAP); err != nil {
				t.Fatal(err)
			}
			load(true)
			load(false)
		})
	}
}

func TestDAPCachedHelperHeap(t *testing.T) {
	const api = "67.0"
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"67.0"}`)
	path := filepath.Join(root, "force-app", "main", "classes", "HeapHelper.cls")
	writeTestFile(t, path, `public class HeapHelper {
public static void touch() {}
public static void second() {}
public static void third() {}
}`)
	writeTestFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	const body = `
HeapHelper.touch();
HeapHelper.touch();
Integer bytes = Limits.getHeapSize();`
	source, err := launchSource(dap.LaunchRequest{Program: body})
	if err != nil || source != body {
		t.Fatalf("inline source = %q, want %q; err = %v", source, body, err)
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	for _, cold := range []bool{true, false} {
		_, runtime, _, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
		if err != nil || (index != nil) != cold {
			t.Fatalf("load DAP (cold=%t): index present=%t err=%v", cold, index != nil, err)
		}
		machine := vm.New(nil)
		machine.SetToolingExecuteAnonymous(true)
		if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if got := result.Vars["bytes"].Int; err != nil || got != 184 {
			t.Errorf("cold=%t: sampled %d bytes, want 184; err=%v", cold, got, err)
		}
	}
}

func TestDAPInsertUsesVerifiedProjectSnapshot(t *testing.T) {
	const accountFactory = "public class Factory { public static Account build() { return new Account(Name='Snapshot'); } }"
	const providerFactory = "public class Factory { public static AuthProvider build() { return new AuthProvider(); } }"
	const body = "insert Factory.build();"
	t.Run("accept", func(t *testing.T) { testDAPInsertSnapshot(t, accountFactory, providerFactory, body, false) })
	t.Run("reject", func(t *testing.T) { testDAPInsertSnapshot(t, providerFactory, accountFactory, body, true) })
}

func TestDAPInsertUsesVerifiedClassBody(t *testing.T) {
	const factory = "public class Factory { public static void hint() { %s link; Snapshot__c row = new Snapshot__c(Link__c = link.Id); } }"
	account := fmt.Sprintf(factory, "Account")
	provider := fmt.Sprintf(factory, "AuthProvider")
	const body = "Snapshot__c row = null; if (false) { insert row.Link__r; }"
	t.Run("accept", func(t *testing.T) { testDAPInsertSnapshot(t, account, provider, body, false) })
	t.Run("reject", func(t *testing.T) { testDAPInsertSnapshot(t, provider, account, body, true) })
}

func testDAPInsertSnapshot(t *testing.T, before, after, body string, reject bool) {
	t.Helper()

	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	class := filepath.Join(root, "force-app/main/classes/Factory.cls")
	writeTestFile(t, class, before)
	if _, _, _, err := loadDAPStartupState(root); err != nil {
		t.Fatal(err)
	}
	previous := dapStartupLoader
	dapStartupLoader = func(ctx context.Context, root string, launch *dap.LaunchRequest) dapStartup {
		state := previous(ctx, root, launch)
		if state.err == nil {
			state.err = os.WriteFile(class, []byte(after), 0o600)
		}
		return state
	}
	t.Cleanup(func() { dapStartupLoader = previous })

	launch := dap.LaunchRequest{AnonymousBody: body + " System.debug('snapshot inserted');"}
	output, err := runDAPLaunchForTest(t, root, launch)
	if reject {
		if err == nil || !strings.Contains(err.Error(), "DML operation Insert not allowed on AuthProvider") {
			t.Fatalf("launch error = %v, want AuthProvider compile error", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(output, "USER_DEBUG|snapshot inserted\n") {
		t.Fatal("verified Account factory did not execute")
	}
}

// Return startup errors to callers that assert compile-time rejection. Once the
// session starts, any execution error is a test failure.
func runDAPLaunchForTest(t *testing.T, root string, launch dap.LaunchRequest) ([]string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), dapTestTimeout)
	defer cancel()
	handler := dap.NewHandler(dap.Snapshot{})
	if err := handleDAPLaunch(ctx, handler, launch, root, "", true); err != nil {
		return nil, err
	}
	handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
	var output []string
	for {
		select {
		case event := <-handler.Events():
			switch event.Event {
			case "output":
				body := event.Body.(map[string]any)
				if body["category"] == "stderr" {
					t.Fatalf("execution error: %v", body["output"])
				}
				output = append(output, body["output"].(string))
			case "terminated":
				return output, nil
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
