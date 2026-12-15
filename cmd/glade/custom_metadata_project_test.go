package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

type metadataLookupProject struct {
	name, namespace, prefix string
	peer, field, value      string
}

// These are project-loading regressions. A Salesforce deploy of an invalid
// peer and an Apex read of already-installed metadata are separate operations.
func TestCustomMetadataProjectLookup(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []metadataLookupProject{
		{name: "control"},
		{name: "unknown field", peer: "Other.Bad", field: "Missing__c", value: "Unexpected"},
		{name: "restricted picklist", peer: "Other.Bad", field: "Mode__c", value: "Unexpected"},
		{name: "absent type", peer: "Absent.Bad"},
		{name: "underscore and space label", peer: "Trigger_Handler.Case_Route", field: "Active__c", value: "true"},
		{name: "space in filename", peer: "Trigger_Handler.Case Route", field: "Active__c", value: "true"},
		{name: "namespace implicit", namespace: "probe"},
		{name: "namespace explicit", namespace: "probe", prefix: "probe__"},
		{name: "unmanaged subscriber", prefix: "probe__"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			tc.writeProject(t, root)

			cmd := exec.CommandContext(t.Context(), executable, coldStartChildArg, "test", "--read-only", "--json")
			cmd.Dir = root
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("glade test: %v\n%s%s", err, stderr.String(), out)
			}
			var report struct{ Summary testreport.Summary }
			if err := json.Unmarshal(out, &report); err != nil {
				t.Fatal(err)
			}
			// Asynchronous runs count the passing @TestSetup seed alongside the
			// three test methods, as the sf-SetupPass rows in
			// TestAsyncNamedSetupResultNative record (APIs 62 and 67).
			if report.Summary.Total != 4 || report.Summary.Passed != 4 {
				t.Fatalf("expected seed and all three LookupTest methods to pass: %+v", report.Summary)
			}
		})
	}
}

func (tc metadataLookupProject) writeProject(t *testing.T, root string) {
	t.Helper()
	write := func(path, body string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	manifest := func(namespace string) string {
		return fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":%q,"sourceApiVersion":"67.0"}`, namespace)
	}
	write("sfdx-project.json", manifest(tc.namespace))
	const base = "force-app/main/default/"
	metadataBase := base
	subscriber := tc.namespace == "" && tc.prefix != ""
	if subscriber {
		write("glade.yml", "project:\n  managedPackageDependencies: [\"probe:provider\"]\n")
		write("provider/sfdx-project.json", manifest("probe"))
		metadataBase = "provider/" + base
	}
	const xmlNS = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	object := func(name string) {
		write(metadataBase+"objects/"+name+"__mdt/"+name+"__mdt.object-meta.xml", fmt.Sprintf(
			`<CustomObject %s><label>%s</label><pluralLabel>%s Records</pluralLabel><visibility>Public</visibility></CustomObject>`, xmlNS, name, name))
	}
	record := func(fullName, label, field, value string) {
		body := ""
		if field != "" {
			kind := "string"
			if field == "Active__c" {
				kind = "boolean"
			}
			body = fmt.Sprintf(`<values><field>%s</field><value xsi:type="xsd:%s">%s</value></values>`, field, kind, value)
		}
		write(metadataBase+"customMetadata/"+fullName+".md-meta.xml", fmt.Sprintf(
			`<CustomMetadata %s xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"><label>%s</label><protected>false</protected>%s</CustomMetadata>`, xmlNS, label, body))
	}
	object("Trigger_Handler")
	write(metadataBase+"objects/Trigger_Handler__mdt/fields/Active__c.field-meta.xml", `<CustomField `+xmlNS+`>
		<fullName>Active__c</fullName><defaultValue>false</defaultValue><fieldManageability>DeveloperControlled</fieldManageability><label>Active</label><type>Checkbox</type>
	</CustomField>`)
	record("Trigger_Handler.Case", "Case", "Active__c", "true")
	if strings.HasPrefix(tc.peer, "Other.") {
		object("Other")
		write(metadataBase+"objects/Other__mdt/fields/Mode__c.field-meta.xml", `<CustomField `+xmlNS+`>
			<fullName>Mode__c</fullName><fieldManageability>DeveloperControlled</fieldManageability><label>Mode</label><type>Picklist</type>
			<valueSet><restricted>true</restricted><valueSetDefinition><sorted>false</sorted><value><fullName>Known</fullName><default>false</default><label>Known</label></value></valueSetDefinition></valueSet>
		</CustomField>`)
	}
	if tc.peer != "" {
		record(tc.peer, "Case Route", tc.field, tc.value)
	}

	// Inline the two reads in each caller, so each runs in that caller's namespace and context.
	mdt := tc.prefix + "Trigger_Handler__mdt"
	check := fmt.Sprintf(`
		System.assertEquals(true, %[1]s.getInstance('Case').%[2]sActive__c);
		System.assertEquals(true, %[1]s.getAll().get('Case').%[2]sActive__c);
		System.assertEquals('Case', %[1]s.getAll().get('Case').DeveloperName);
		System.assertEquals(%[1]s.getAll().get('Case').Id, %[1]s.getInstance('Case').Id);
	`, mdt, tc.prefix)
	if subscriber {
		// custom_metadata_namespace R016–R022 use bare developer names for installed records.
		check += fmt.Sprintf(`
			System.assertEquals(null, %[1]s.getInstance('probe__Case'));
			System.assertEquals(null, %[1]s.getAll().get('probe__Case'));
		`, mdt)
	}
	extra := ""
	if tc.peer == "Trigger_Handler.Case_Route" {
		extra = `
			System.assertEquals('Case Route', Trigger_Handler__mdt.getInstance('Case_Route').MasterLabel);
			System.assertEquals(true, Trigger_Handler__mdt.getAll().get('Case_Route').Active__c);
			System.assertEquals(null, Trigger_Handler__mdt.getInstance('Case Route'));
			System.assertEquals(null, Trigger_Handler__mdt.getAll().get('Case Route'));
		`
	}
	if tc.peer == "Trigger_Handler.Case Route" {
		// Native deployment of a literal space in the full name needs capture.
		// Check that each accessor exposes the same record as the project query.
		extra = `
			List<Trigger_Handler__mdt> rows = [SELECT Id FROM Trigger_Handler__mdt WHERE DeveloperName = 'Case Route'];
			Id recordId = rows.isEmpty() ? null : rows[0].Id;
			System.assertEquals(recordId, Trigger_Handler__mdt.getInstance('Case Route')?.Id);
			System.assertEquals(recordId, Trigger_Handler__mdt.getAll().get('Case Route')?.Id);
		`
	}
	apex := func(path, kind, source string) {
		write(base+path, source)
		write(base+path+"-meta.xml", fmt.Sprintf(`<%[1]s %[2]s><apiVersion>67.0</apiVersion><status>Active</status></%[1]s>`, kind, xmlNS))
	}
	apex("classes/CaseHandler.cls", "ApexClass", `public class CaseHandler {
		public static void beforeInsert(Case row) {`+check+`
			row.Subject = 'handler ran';
		}
	}`)
	apex("triggers/CaseLookup.trigger", "ApexTrigger", `trigger CaseLookup on Case (before insert) {
		for (Case row : Trigger.new) {
			if (row.Subject == 'direct') {`+check+`
				row.Subject = 'trigger ran';
			} else if (row.Subject == 'handler') {
				CaseHandler.beforeInsert(row);
			}
		}
	}`)
	apex("classes/LookupTest.cls", "ApexClass", `@IsTest private class LookupTest {
		@TestSetup static void seed() {`+check+`
			insert new Case(Subject='setup ran', Status='New', Origin='Phone');
		}
		@IsTest static void fromTestMethod() {`+check+extra+`
			System.assertEquals(1, [SELECT COUNT() FROM Case WHERE Subject='setup ran']);
		}
		@IsTest static void fromTrigger() {
			System.assertEquals('trigger ran', insertedSubject('direct'));
		}
		@IsTest static void fromHandler() {
			System.assertEquals('handler ran', insertedSubject('handler'));
		}
		private static String insertedSubject(String subject) {
			Case row = new Case(Subject=subject, Status='New', Origin='Phone');
			insert row;
			return [SELECT Subject FROM Case WHERE Id = :row.Id].Subject;
		}
	}`)
}
