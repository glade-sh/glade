package apextest

import (
	"fmt"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const analyticsIntegrationRowsProbe = `List<String> out = new List<String>();
for (ObjectPermissions r : [SELECT SobjectType, Parent.Name, Parent.IsOwnedByProfile, Parent.Profile.Name,
        PermissionsRead, PermissionsCreate, PermissionsEdit, PermissionsDelete, PermissionsViewAllRecords, PermissionsModifyAllRecords
        FROM ObjectPermissions WHERE SobjectType IN ('SynthFlsParent__c', 'SynthFlsChild__c', 'SynthRowsPrivate__c')]) {
    String key = r.Parent == null ? 'N' : (r.Parent.IsOwnedByProfile ? 'P:' + r.Parent.Profile.Name : 'S:' + r.Parent.Name);
    out.add('OP|' + key + '|' + r.SobjectType + '|' + (r.PermissionsRead ? '1' : '0') + (r.PermissionsCreate ? '1' : '0') +
        (r.PermissionsEdit ? '1' : '0') + (r.PermissionsDelete ? '1' : '0') + (r.PermissionsViewAllRecords ? '1' : '0') +
        (r.PermissionsModifyAllRecords ? '1' : '0'));
}
out.sort();
for (String s : out) System.debug('OBS ' + s);`

// analyticsIntegrationRowsProject deploys the grid's two custom objects, a
// ReadWrite parent and a ControlledByParent child, plus a Private object the
// grid did not capture.
func analyticsIntegrationRowsProject(t *testing.T, api string, test bool) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	object := func(name, sharing string) {
		writeFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
    <deploymentStatus>Deployed</deploymentStatus>
    <label>%[1]s</label>
    <pluralLabel>%[1]s</pluralLabel>
    <nameField><label>Name</label><type>Text</type></nameField>
    <sharingModel>%[2]s</sharingModel>
</CustomObject>`, strings.TrimSuffix(name, "__c"), sharing))
	}
	object("SynthFlsParent__c", "ReadWrite")
	object("SynthFlsChild__c", "ControlledByParent")
	object("SynthRowsPrivate__c", "Private")
	writeFile(t, filepath.Join(base, "objects/SynthFlsParent__c/fields/Optional__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Optional__c</fullName><label>Optional</label><length>80</length><required>false</required><type>Text</type></CustomField>`)
	writeFile(t, filepath.Join(base, "objects/SynthFlsParent__c/fields/Required__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Required__c</fullName><label>Required</label><length>80</length><required>true</required><type>Text</type></CustomField>`)
	writeFile(t, filepath.Join(base, "objects/SynthFlsChild__c/fields/Parent__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Parent__c</fullName><label>Parent</label><referenceTo>SynthFlsParent__c</referenceTo><relationshipLabel>SynthFlsChildren</relationshipLabel><relationshipName>SynthFlsChildren</relationshipName><type>MasterDetail</type></CustomField>`)
	if test {
		class := "@IsTest\nprivate class SynthAnalyticsRowsTest {\n    @IsTest\n    static void probe() {\n" + analyticsIntegrationRowsProbe + "\n    }\n}\n"
		writeFile(t, filepath.Join(base, "classes/SynthAnalyticsRowsTest.cls"), class)
		writeFile(t, filepath.Join(base, "classes/SynthAnalyticsRowsTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}
	return root
}

// The native org gives the Analytics Cloud Integration User profile-owned set
// a Read and View All row on each deployed custom object of the grid, a
// ReadWrite parent and a ControlledByParent detail, at every API from 50.0 to
// 68.0. No other set except the administrator's lists a row:
// NATIVE grid recapture-loose-07816ca8|50.0, 62.0, 63.0 and 68.0 (s2 objects),
// NATIVE grid recapture-loose-7d49ff43|50.0, 62.0, 63.0 and 68.0 (s0 objects).
// The grid captured no Private object; it keeps the merge-base rows, the
// administrator's only. The anonymous route reads the same deployed org.
func TestAnalyticsIntegrationCustomObjectRowsNative(t *testing.T) {
	want := []string{
		"OP|P:Analytics Cloud Integration User|SynthFlsChild__c|100010",
		"OP|P:Analytics Cloud Integration User|SynthFlsParent__c|100010",
		"OP|P:System Administrator|SynthFlsChild__c|111111",
		"OP|P:System Administrator|SynthFlsParent__c|111111",
		"OP|P:System Administrator|SynthRowsPrivate__c|111111",
	}
	for _, api := range []string{"50.0", "62.0", "63.0", "68.0"} {
		t.Run(api+"/test", func(t *testing.T) {
			var debug []string
			run := Run(loadTestIndex(t, analyticsIntegrationRowsProject(t, api, true)), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(class, method string, lines []string) {
				if class == "SynthAnalyticsRowsTest" && method == "probe" {
					debug = append([]string(nil), lines...)
				}
			}})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
				t.Fatalf("probe test did not pass: %+v", run.Suites)
			}
			if got := analyticsIntegrationRowsObserved(debug); !reflect.DeepEqual(got, want) {
				t.Fatalf("rows = %q; want %q", got, want)
			}
		})
		t.Run(api+"/anonymous", func(t *testing.T) {
			index := loadTestIndex(t, analyticsIntegrationRowsProject(t, api, false))
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(analyticsIntegrationRowsProbe, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := analyticsIntegrationRowsObserved(result.Debug); !reflect.DeepEqual(got, want) {
				t.Fatalf("rows = %q; want %q", got, want)
			}
		})
	}
	// No native row shows a project that deploys the profile itself. It keeps
	// the merge-base rows, the administrator's only.
	t.Run("deployed profile", func(t *testing.T) {
		root := analyticsIntegrationRowsProject(t, "68.0", true)
		writeFile(t, filepath.Join(root, "force-app/main/default/profiles/Analytics Cloud Integration User.profile-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<Profile xmlns="http://soap.sforce.com/2006/04/metadata"><custom>false</custom></Profile>`)
		var debug []string
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(class, method string, lines []string) {
			if class == "SynthAnalyticsRowsTest" && method == "probe" {
				debug = append([]string(nil), lines...)
			}
		}})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
			t.Fatalf("probe test did not pass: %+v", run.Suites)
		}
		if got := analyticsIntegrationRowsObserved(debug); !reflect.DeepEqual(got, want[2:]) {
			t.Fatalf("rows = %q; want %q", got, want[2:])
		}
	})
}

func analyticsIntegrationRowsObserved(debug []string) []string {
	var got []string
	for _, line := range debug {
		if rest, ok := strings.CutPrefix(line, "OBS "); ok {
			got = append(got, rest)
		}
	}
	sort.Strings(got)
	return got
}
