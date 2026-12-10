package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecContactFieldVisibilityPreservesSourceOnlySchemaInference(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"Probe","edition":"Developer"}`)
	run := func(source string) (int, string) {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"exec", "--project", root, source}, &stdout, &stderr)
		return code, stdout.String() + stderr.String()
	}
	for _, suffix := range []string{"", " // DoNotCall"} {
		const unknown = "if (false) { List<Contact> records = [SELECT HasNeverExisted FROM Contact]; }"
		if code, output := run(unknown + suffix); code == 0 || !strings.Contains(output, "HasNeverExisted") {
			t.Fatalf("unknown Contact field (suffix %q) exited %d: %s", suffix, code, output)
		}
		const valid = "if (false) { List<Contact> records = [SELECT LastName FROM Contact]; }"
		if code, output := run(valid + suffix); code != 0 {
			t.Fatalf("valid Contact field (suffix %q) exited %d: %s", suffix, code, output)
		}
	}

	class := filepath.Join(root, "force-app/main/default/classes", "ParcelSource.cls")
	writeTestFile(t, class, "public class ParcelSource { public static void load() { List<Parcel__c> records = [SELECT Id FROM Parcel__c]; } }")
	writeTestFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)

	query := "if (false) { System.debug([SELECT Id FROM Parcel__c]); }"
	if code, output := run(query); code != 0 {
		t.Fatalf("query against source-only schema exited %d: %s", code, output)
	}
	if code, output := run(query + " // DoNotCall"); code != 0 {
		t.Fatalf("field name in comment changed query compilation (exit %d): %s", code, output)
	}
	if code, output := run(query + " Contact c = new Contact(); Boolean value = c.DoNotCall;"); code == 0 ||
		!strings.Contains(output, "Variable does not exist: DoNotCall") {
		t.Fatalf("expected the withheld field diagnostic (exit %d): %s", code, output)
	}
}

func TestExecContactMaskPreservesInferredContactSchema(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"Probe","edition":"Developer"}`)
	class := filepath.Join(root, "force-app/main/default/classes", "ContactSource.cls")
	writeTestFile(t, class, "public class ContactSource { public static void load() { List<Contact> records = [SELECT Id FROM Contact]; } }")
	writeTestFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	const query = "if (false) { List<Contact> records = [SELECT HasNeverExisted FROM Contact]; }"
	checkQueries := func(t *testing.T) {
		for _, suffix := range []string{"", " // DoNotCall"} {
			var stdout, stderr bytes.Buffer
			if code := Run(t.Context(), []string{"exec", "--project", root, query + suffix}, &stdout, &stderr); code != 0 {
				t.Errorf("partial Contact query (suffix %q) exited %d: %s", suffix, code, &stderr)
			}
		}
	}
	t.Run("source only", checkQueries)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/DepthProbe__c/DepthProbe__c.object-meta.xml"),
		`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Depth Probe</label><pluralLabel>Depth Probes</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeTestFile(t, class, "public class ContactSource { public static Contact make() { return new Contact(LastName = 'Probe'); } }")
	t.Run("other object declared", checkQueries)
	const read = "Contact person = new Contact(LastName = 'Probe');\nBoolean flag = person.DoNotCall;"
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"exec", "--project", root, read}, &stdout, &stderr); code != 1 || stderr.String() != "glade: GLADESEMA021: 2:23 Variable does not exist: DoNotCall\n" {
		t.Errorf("withheld Contact field exited %d: %s", code, &stderr)
	}
}

func TestExecContactVisibilityWithRetrievedField(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "contact_preference_fields_ungranted")
	root := copyLocalDependencyFixture(t, filepath.Join(fixture, "project"))
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Contact/fields/DoNotCall.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>DoNotCall</fullName><label>Do Not Call</label><type>Checkbox</type></CustomField>`)
	for _, api := range []string{"62.0", "67.0"} {
		writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		db := filepath.Join(t.TempDir(), "assigned.sqlite")
		runExecRecordTypeProbe(t, root, db, `PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name = 'CapContactPreferenceR2'];
			insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = ps.Id);`)
		for _, tc := range []struct {
			id   string
			code int
			want string
		}{
			{"fls_control_read", 0, ""},
			{"fls_optout_read", 1, "glade: GLADESEMA021: 2:23 Variable does not exist: HasOptedOutOfEmail\n"},
			{"fls_donotcall_read", 1, "glade: GLADESEMA021: 2:23 Variable does not exist: DoNotCall\n"},
			{"fls_optout_write", 1, "glade: GLADESEMA021: 2:8 Variable does not exist: HasOptedOutOfEmail\n"},
			{"fls_donotcall_ctor", 1, "glade: GLADESEMA027: 1:18 Field does not exist: DoNotCall on Contact\n"},
			{"fls_optout_soql", 1, "glade: 1:24\nSELECT Id, HasOptedOutOfEmail FROM Contact\n           ^\nERROR at Row:1:Column:12\nNo such column 'HasOptedOutOfEmail' on entity 'Contact'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.\n"},
			{"fls_donotcall_soql", 1, "glade: 1:24\nSELECT Id, DoNotCall FROM Contact WHERE DoNotCall\n           ^\nERROR at Row:1:Column:12\nNo such column 'DoNotCall' on entity 'Contact'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.\n"},
		} {
			t.Run(api+"/"+tc.id, func(t *testing.T) {
				source, err := os.ReadFile(filepath.Join(fixture, "anonymous", tc.id+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				var stdout, stderr bytes.Buffer
				code := Run(context.Background(), []string{"exec", "--project", root, string(source)}, &stdout, &stderr)
				if code != tc.code || stderr.String() != tc.want {
					t.Fatalf("exit %d, stderr %q, want %q", code, &stderr, tc.want)
				}
				runExecRecordTypeProbe(t, root, db, string(source))
				if strings.HasPrefix(tc.id, "fls_donotcall_") {
					stderr.Reset()
					code = Run(context.Background(), []string{"exec", "--project", root, "if (false) {\n" + string(source) + "\n}"}, &stdout, &stderr)
					if code == 0 || !strings.Contains(stderr.String(), "DoNotCall") {
						t.Fatalf("unreachable field reference exited %d: %s", code, &stderr)
					}
				}
			})
		}
	}
}

func TestExecContactDescribeCacheCallOrder(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"Probe","edition":"Developer"}`)
	const membership = "Schema.SObjectType.Contact.fields.getMap().containsKey('donotcall')"
	path := filepath.Join(root, "force-app/main/default/classes/ContactProbe.cls")
	writeTestFile(t, path, "public class ContactProbe { public static Boolean present() { return "+membership+"; } }")
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
	const anonymous = "System.assertEquals(false, " + membership + ");"
	const saved = "System.assertEquals(true, ContactProbe.present());"
	for _, tc := range []struct{ name, source string }{
		{"anonymous only", anonymous},
		{"saved first", saved + anonymous},
		{"anonymous first", anonymous + saved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"exec", "--project", root, tc.source}, &stdout, &stderr); code != 0 {
				t.Fatalf("exec exited %d: %s%s", code, &stdout, &stderr)
			}
		})
	}
}

func TestExecContactFieldDescribeCacheCallOrder(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := copyLocalDependencyFixture(t, "../apextest/testdata/conformance/contact_preference_fields_ungranted/project")
	path := filepath.Join(root, "force-app/main/default/classes/ContactProbe.cls")
	const describe = "Schema.DescribeFieldResult d = ContactProbe.token().getDescribe();"
	writeTestFile(t, path, `public class ContactProbe {
		public static Schema.SObjectField token() { return Contact.DoNotCall; }
		public static Boolean accessible() { `+describe+` return d.isAccessible(); }
	}`)
	const anonymous = describe + "System.assertEquals(false, d.isAccessible());"
	const saved = "System.assertEquals(true, ContactProbe.accessible());"
	for _, api := range []string{"62.0", "67.0"} {
		writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		t.Run(api+"/anonymous_first", func(t *testing.T) { runExecRecordTypeProbe(t, root, "", anonymous+saved) })
		t.Run(api+"/saved_first", func(t *testing.T) { runExecRecordTypeProbe(t, root, "", saved+anonymous) })
	}
}
