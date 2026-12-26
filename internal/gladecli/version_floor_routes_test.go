package gladecli

import (
	"bytes"
	"context"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// docs/RELEASE_POLICY.md, Salesforce API versions: a declaration below 50.0
// keeps its number and runs at 50.0. Every route must give the answers of a
// project saved at 50.0: the first test run, a run from the disk cache,
// anonymous Apex and the debugger's runtime, built and restored.
func TestSourceBelowFloorAnswersAsFloorOnEveryRoute(t *testing.T) {
	restore := apextest.EnableDiskCacheForTesting()
	t.Cleanup(restore)
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	want := versionFloorRouteAnswers(t, "50.0")
	// 50.0 refuses this 15 character literal and an ungranted custom field.
	for _, answer := range []string{"literal=System.StringException", "trigger=System.StringException",
		"Contract Manager=false", "Solution Manager=false", "Standard Platform User=false"} {
		if !strings.Contains(want["first test run"], answer) {
			t.Fatalf("50.0 answers %q, want %s", want["first test run"], answer)
		}
	}
	// "": no sidecar, in a project at 50.0.
	for _, api := range []string{"30.0", "45.0", "49.0", ""} {
		t.Run("saved at "+api, func(t *testing.T) {
			got := versionFloorRouteAnswers(t, api)
			for route, answer := range want {
				if got[route] != answer {
					t.Errorf("%s: %q, want the 50.0 answer %q", route, got[route], answer)
				}
			}
		})
	}
}

var versionFloorAnswer = regexp.MustCompile(`ANSWER ([^|]*)\|`)

func versionFloorRouteAnswers(t *testing.T, api string) map[string]string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	projectAPI := "62.0"
	if api == "" {
		projectAPI = "50.0"
	}
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+projectAPI+`"}`)
	writeTestFile(t, filepath.Join(base, "objects/Account/fields/Note__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Note__c</fullName><label>Note</label><type>Text</type><length>40</length></CustomField>`)
	source := func(path, kind, body string) {
		writeTestFile(t, filepath.Join(base, path), body)
		if api == "" {
			return
		}
		writeTestFile(t, filepath.Join(base, path+"-meta.xml"), `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
	}
	source("classes/FloorHelper.cls", "ApexClass", `public class FloorHelper {
	public static String literal() {
		try { Id bad = '!!!!!!!!!!!!!!!'; return 'accepted'; } catch (Exception e) { return e.getTypeName(); }
	}
}`)
	source("triggers/FloorTrigger.trigger", "ApexTrigger", `trigger FloorTrigger on Account (before insert) {
	for (Account row : Trigger.new) row.Description = FloorHelper.literal();
}`)
	source("classes/FloorTest.cls", "ApexClass", `@IsTest private class FloorTest {
	static Boolean readable(String profile) {
		User u = new User(Username = 'floor' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid', LastName = 'F', Email = 'f@example.invalid',
			Alias = 'flr', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US',
			ProfileId = [SELECT Id FROM Profile WHERE Name = :profile].Id);
		Boolean seen;
		System.runAs(u) { seen = Account.Note__c.getDescribe().isAccessible(); }
		return seen;
	}
	@IsTest static void answers() {
		Account row = new Account(Name = 'Floor');
		insert row;
		String out = 'literal=' + FloorHelper.literal() + ';trigger=' + [SELECT Description FROM Account WHERE Id = :row.Id].Description;
		for (String profile : new List<String>{'Contract Manager', 'Solution Manager', 'Standard Platform User'})
			out += ';' + profile + '=' + readable(profile);
		System.assert(false, 'ANSWER ' + out + '|');
	}
}`)
	answers := make(map[string]string)
	run := func(route string, args ...string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		Run(context.Background(), args, &stdout, &stderr)
		match := versionFloorAnswer.FindStringSubmatch(stdout.String())
		if match == nil {
			t.Fatalf("%s at %s gave no answer: %s %s", route, api, &stdout, &stderr)
		}
		answers[route] = match[1]
	}
	testArgs := []string{"test", "--project", root, "--no-serve", "--no-progress", "--parallelism", "1", "--json"}
	run("first test run", testArgs...)
	apextest.InvalidateRuntimeCaches()
	run("test run from the disk cache", testArgs...)
	run("anonymous Apex", "exec", "--project", root, `Account row = new Account(Name = 'Floor'); insert row;
		System.debug('ANSWER literal=' + FloorHelper.literal() + ';trigger=' + [SELECT Description FROM Account WHERE Id = :row.Id].Description + '|');`)
	for _, route := range []string{"debugger", "debugger cache"} {
		_, runtime, _, err := loadDAPStartupState(root)
		if err != nil {
			t.Fatal(err)
		}
		var versions []string
		for _, class := range runtime.Classes {
			if !strings.HasPrefix(class.Name, "Floor") {
				continue // platform types have no source
			}
			if class.SavedAPIVersion != api {
				t.Errorf("%s: %s keeps saved version %q, want %s", route, class.Name, class.SavedAPIVersion, api)
			}
			versions = append(versions, class.Name+"="+class.APIVersion)
		}
		for _, trigger := range runtime.Triggers {
			versions = append(versions, trigger.Name+"="+trigger.APIVersion)
		}
		slices.Sort(versions)
		answers[route] = strings.Join(slices.Compact(versions), ";")
	}
	return answers
}

// The checker and the runtime take one version for a source, and a query reads
// the number the source was saved with.
func TestSourceBelowFloorKeepsSavedNumber(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	path := filepath.Join(base, "triggers/SavedNumber.trigger")
	writeTestFile(t, path, `trigger SavedNumber on Account (before insert) { }`)
	writeTestFile(t, path+"-meta.xml", `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>45.0</apiVersion><status>Active</status></ApexTrigger>`)
	test := filepath.Join(base, "classes/SavedNumberTest.cls")
	writeTestFile(t, test, `@IsTest private class SavedNumberTest { @IsTest static void reads() {
	System.assertEquals(45, [SELECT ApiVersion FROM ApexTrigger WHERE Name = 'SavedNumber'].ApiVersion);
	System.assertEquals(45, [SELECT ApiVersion FROM ApexClass WHERE Name = 'SavedNumberTest'].ApiVersion);
} }`)
	writeTestFile(t, test+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>45.0</apiVersion><status>Active</status></ApexClass>`)
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"test", "--project", root, "--no-serve", "--no-progress", "--no-cache", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s %s", code, &stdout, &stderr)
	}

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, schema.Schema{})
	runtime := apextest.CompileProjectRuntimeForRequest(index)
	seen := false
	for _, class := range runtime.Classes {
		seen = seen || class.Name == "SavedNumberTest"
		if class.Name == "SavedNumberTest" && (class.APIVersion != index.Types[0].EffectiveAPIVersion || class.APIVersion != "50.0") {
			t.Errorf("runtime runs the class at %q, the checker at %q, want 50.0", class.APIVersion, index.Types[0].EffectiveAPIVersion)
		}
	}
	if !seen {
		t.Error("the runtime has no SavedNumberTest")
	}
}
