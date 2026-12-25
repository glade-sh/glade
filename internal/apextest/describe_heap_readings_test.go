package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// describeHeapProbe holds describe results in a static, a list and a map, and
// texts read from them beside them. The heap model counts a text once for each
// place its bytes lie at, so every reading says how many holders share a text.
const describeHeapProbe = `public class Probe {
  public static Schema.DescribeFieldResult held;
  public static List<Schema.DescribeFieldResult> listed = new List<Schema.DescribeFieldResult>();
  public static Map<String, Schema.DescribeFieldResult> mapped = new Map<String, Schema.DescribeFieldResult>();
  public static List<String> texts = new List<String>();
  public static List<Schema.PicklistEntry> entries;
  static List<Integer> sizes = new List<Integer>();
  static void note() { sizes.add(Limits.getHeapSize()); }
  public static String read() {
    note();
    held = HeapThing__c.Status__c.getDescribe(); note();
    listed.add(HeapThing__c.Status__c.getDescribe()); note();
    listed.add(HeapThing__c.Owner__c.getDescribe()); note();
    listed.add(Account.Name.getDescribe()); note();
    for (Schema.DescribeFieldResult d : listed) { mapped.put(d.getName(), d); }
    note();
    texts.add(held.getLabel()); note();
    texts.add(listed[0].getLabel()); note();
    texts.add(held.getName()); texts.add(held.getLocalName()); note();
    entries = held.getPicklistValues(); note();
    texts.add(entries[0].getValue()); texts.add(entries[0].getLabel()); note();
    texts.add(listed[1].getRelationshipName()); note();
    Schema.DescribeFieldResult local = HeapThing__c.Note__c.getDescribe(); note();
    texts.add(local.getInlineHelpText()); note();
    Map<String, Schema.SObjectField> fields = Schema.SObjectType.HeapThing__c.fields.getMap(); note();
    for (Schema.SObjectField token : fields.values()) { texts.add(token.getDescribe().getLabel()); }
    note();
    return steps();
  }
  // around describes one field again for the same user in a runAs block and after
  // a permission set was inserted, which makes later describes read the grants.
  public static String around() {
    note();
    held = HeapThing__c.Status__c.getDescribe(); note();
    System.runAs(new User(Id = UserInfo.getUserId())) { listed.add(HeapThing__c.Status__c.getDescribe()); }
    note();
    texts.add(listed[0].getName()); texts.add(listed[0].getLabel()); note();
    insert new PermissionSet(Name = 'HeapProbe', Label = 'Heap probe'); note();
    listed.add(HeapThing__c.Status__c.getDescribe()); note();
    texts.add(listed[1].getName()); texts.add(listed[1].getLabel()); note();
    texts.add(held.getName()); texts.add(held.getLabel()); note();
    return steps();
  }
  static String steps() {
    List<String> out = new List<String>();
    for (Integer i = 0; i < sizes.size(); i++) { out.add(String.valueOf(i == 0 ? 0 : sizes[i] - sizes[i - 1])); }
    return String.join(out, ' ');
  }
}`

// describeHeapReadings runs a method of the probe in three tests, one after
// another, and returns what each read.
func describeHeapReadings(t *testing.T, api, namespace, method string) []string {
	t.Helper()
	field := func(name, definition string) string {
		return `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + name + `</fullName>` + definition + `</CustomField>`
	}
	const object = "objects/HeapThing__c/"
	files := map[string]string{
		object + "HeapThing__c.object-meta.xml": gapObject("Heap Thing", ""),
		object + "fields/Status__c.field-meta.xml": field("Status__c", `<label>State of the thing</label><type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted>`+
			`<value><fullName>Open</fullName><default>true</default><label>Still open</label></value><value><fullName>Closed</fullName><default>false</default><label>Closed</label></value></valueSetDefinition></valueSet>`),
		object + "fields/Owner__c.field-meta.xml": field("Owner__c", `<label>Owning account</label><type>Lookup</type><referenceTo>Account</referenceTo><relationshipName>HeapThings</relationshipName>`),
		object + "fields/Note__c.field-meta.xml":  field("Note__c", `<label>Note of the thing</label><type>Text</type><length>80</length><inlineHelpText>What is there to say about it</inlineHelpText>`),
		"classes/Probe.cls":                       describeHeapProbe,
		"classes/Probe.cls-meta.xml":              gapClassMeta(api),
		"classes/ProbeTest.cls": `@IsTest private class ProbeTest {
  @IsTest static void a() { System.assert(false, 'heap ' + Probe.` + method + `()); }
  @IsTest static void b() { System.assert(false, 'heap ' + Probe.` + method + `()); }
  @IsTest static void c() { System.assert(false, 'heap ' + Probe.` + method + `()); }
}`,
		"classes/ProbeTest.cls-meta.xml": gapClassMeta(api),
	}
	root := gapNeighborProject(t, api, files)
	if namespace != "" {
		writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":%q,"sourceApiVersion":%q}`, namespace, api))
	}
	report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ProbeTest"}, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict})
	var readings []string
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			_, reading, ok := strings.Cut(c.Problem.Message, "heap ")
			if !ok {
				t.Fatalf("API %s namespace %q, %s: %s", api, namespace, c.MethodName, c.Problem.Message)
			}
			readings = append(readings, reading)
		}
	}
	if len(readings) != 3 {
		t.Fatalf("API %s namespace %q: %d readings", api, namespace, len(readings))
	}
	return readings
}
