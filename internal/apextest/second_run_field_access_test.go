package apextest

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const profileFieldAccess = `@IsTest
private class FieldAccessTest {
    private static String ask(String profile) {
        Profile p = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1];
        User u = new User(LastName = 'x', Alias = 'x', Email = 'x@example.com', Username = 'fa' + profile.replaceAll('[^A-Za-z]', '') + '@example.com.fa', ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        String out = '';
        System.runAs(u) {
            for (String path : new List<String>{ 'Account.pkg__Extra__c', 'Contact.pkg__Extra__c', 'Account.Extra__c', 'Account.Phone' }) {
                List<String> parts = path.split('\\.');
                Schema.DescribeFieldResult d = Schema.getGlobalDescribe().get(parts[0]).getDescribe().fields.getMap().get(parts[1]).getDescribe();
                out += (d.isAccessible() ? '1' : '0') + (d.isCreateable() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + ' ';
            }
            try {
                Database.query('SELECT pkg__Extra__c FROM Account WITH SECURITY_ENFORCED');
                out += 'read';
            } catch (Exception e) {
                out += 'refused';
            }
        }
        return out;
    }
    @IsTest static void contractManager() { System.assert(false, 'R|' + ask('Contract Manager')); }
    @IsTest static void solutionManager() { System.assert(false, 'R|' + ask('Solution Manager')); }
    @IsTest static void platformUser() { System.assert(false, 'R|' + ask('Standard Platform User')); }
    @IsTest static void marketingUser() { System.assert(false, 'R|' + ask('Marketing User')); }
    @IsTest static void standardUser() { System.assert(false, 'R|' + ask('Standard User')); }
}
`

// A run that takes the project from the disk cache answers like the one that
// built it. The tables of a restored org had no write counter, and a question
// about a field of an installed package, which nothing grants, took that for a
// no. The test does not say which answer is right, only that there is one, and
// that every table of the restored org has its counter. It runs the project as
// glade test does, with the files of the build.
func TestSecondRunGivesTheFieldAccessOfTheFirst(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	InvalidateRuntimeCaches()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for _, field := range []string{"Account/pkg__Extra__c", "Contact/pkg__Extra__c", "Account/Extra__c"} {
		object, name, _ := strings.Cut(field, "/")
		writeFile(t, filepath.Join(root, "force-app/main/default/objects", object, "fields", name+".field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>`+name+`</fullName><label>Extra</label><type>Text</type><length>20</length></CustomField>`)
	}
	class := filepath.Join(root, "force-app/main/default/classes/FieldAccessTest.cls")
	writeFile(t, class, profileFieldAccess)
	writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema)
	run := func() map[string]string {
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		answers := map[string]string{}
		for _, suite := range Run(index, Options{BuildArtifacts: &artifacts, SourceDigests: artifacts.SourceDigests, Parallelism: 1, PerfCounters: true}).Suites {
			for _, test := range suite.Cases {
				if test.Problem == nil || !strings.Contains(test.Problem.Message, "R|") {
					t.Fatalf("%s gave no answer: %v", test.MethodName, test.Problem)
				}
				answers[test.MethodName] = test.Problem.Message
			}
		}
		if len(answers) != 5 {
			t.Fatalf("%d answers, want 5", len(answers))
		}
		return answers
	}
	first := run()
	if hits := SnapshotPerfCounters().Phases.DiskCacheHits; hits != 0 {
		t.Fatalf("the first run found the project in the disk cache %d times", hits)
	}
	second := run()
	if SnapshotPerfCounters().Phases.DiskCacheHits == 0 {
		t.Fatal("the second run did not use the disk cache")
	}
	tables := 0
	runtimeCacheMu.RLock()
	for _, entry := range runtimeCache {
		for name, state := range entry.restored.CloneOrg().Objects {
			if len(state.Records) == 0 {
				continue
			}
			tables++
			if _, ok := state.RecordsToken(); !ok {
				t.Errorf("%s of the restored org has no write counter", name)
			}
		}
	}
	runtimeCacheMu.RUnlock()
	if tables == 0 {
		t.Fatal("the restored org has no rows")
	}
	for _, name := range slices.Sorted(maps.Keys(first)) {
		if second[name] != first[name] {
			t.Errorf("%s: %s in the second run, %s in the first", name, second[name], first[name])
		}
	}
}
