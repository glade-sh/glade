package apextest_test

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/gladecli"
)

// Rule T1 in docs/api68/api68-query-proj-typeof-system.md keeps the merge-base
// order under runAs, in anonymous Apex and in a trigger: no native row shows
// any of these entries (every row has trigger_api=n/a).

func TestSystemTypeofRunAsKeepsMergeBaseOrder(t *testing.T) {
	const class = "DootSoqlQ7TestB1031"
	const project = "testdata/conformance/soql_identity_c14/project"
	const query = "Database.query(\x27SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE\x27)"
	root := t.TempDir()
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`))
	c12WriteFile(t, path, c12Read(t, filepath.Join(project, "force-app/main/default/classes", class+".cls")))
	c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>"))
	replaceProjectionTestSource(t, path, "o.put(\x27rows\x27,compact("+query+"));",
		"System.runAs(new User(Id=UserInfo.getUserId())){o.put(\x27rows\x27,compact("+query+"));}")
	assertTypeofOrder(t, runProjectionScopeTest(t, root, class, "valid", "Q7.valid"), "Phone", false)
}

func TestSystemTypeofAnonymousKeepsMergeBaseOrder(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	root := t.TempDir()
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`))
	body := "Account a=new Account(Name=\x27Q7\x27,Phone=\x27555\x27);insert a;Task t=new Task(Subject=\x27Q7\x27,WhatId=a.Id);insert t;Id tid=t.Id;" +
		"System.assertEquals(1,Database.query('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:t WITH SYSTEM_MODE').size());" +
		"System.assertEquals(1,Database.query('SELECT Id,FORMAT(convertTimezone(CreatedDate)),TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE').size());" +
		"SObject row=Database.query(\x27SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE\x27)[0];" +
		"System.debug(\x27ORDER|\x27+String.join(new List<String>(row.getPopulatedFieldsAsMap().keySet()),\x27,\x27)+\x27|\x27+" +
		"String.join(new List<String>(row.getSObject(\x27What\x27).getPopulatedFieldsAsMap().keySet()),\x27,\x27));"
	var stdout, stderr bytes.Buffer
	if code := gladecli.Run(t.Context(), []string{"exec", "--project", root, body}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, &stderr)
	}
	_, order, found := strings.Cut(stdout.String(), "ORDER|")
	if !found {
		t.Fatalf("no ORDER debug line in %q", &stdout)
	}
	// Merge base: Id, What, WhatId on Task and the selected field before Id on
	// What. The native saved-test order (What, WhatId, ..., Id) must not apply.
	if got, want := strings.SplitN(order, "\n", 2)[0], "Id,What,WhatId|Phone,Id"; got != want {
		t.Fatalf("expected the merge-base order %s, got %s", want, got)
	}
}

// An after-insert Task trigger runs the native-shape query inside the saved
// test's insert. The trigger frame keeps the merge-base order.
func TestSystemTypeofTriggerKeepsMergeBaseOrder(t *testing.T) {
	const class = "DootSoqlQ7TestB1031"
	const project = "testdata/conformance/soql_identity_c14/project"
	const query = "Database.query(\x27SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE\x27)"
	root := t.TempDir()
	classes := filepath.Join(root, "force-app/main/default/classes")
	triggers := filepath.Join(root, "force-app/main/default/triggers")
	path := filepath.Join(classes, class+".cls")
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`))
	c12WriteFile(t, path, c12Read(t, filepath.Join(project, "force-app/main/default/classes", class+".cls")))
	c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>"))
	c12WriteFile(t, filepath.Join(classes, "ProjectionTriggerRows.cls"), []byte("public class ProjectionTriggerRows { public static List<SObject> rows; }"))
	c12WriteFile(t, filepath.Join(classes, "ProjectionTriggerRows.cls-meta.xml"), []byte("<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>"))
	c12WriteFile(t, filepath.Join(triggers, "ProjectionTaskAfter.trigger"), []byte("trigger ProjectionTaskAfter on Task (after insert) { Id tid=Trigger.new[0].Id; ProjectionTriggerRows.rows="+query+"; }"))
	c12WriteFile(t, filepath.Join(triggers, "ProjectionTaskAfter.trigger-meta.xml"), []byte("<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>"))
	replaceProjectionTestSource(t, path, "o.put(\x27rows\x27,compact("+query+"));", "o.put(\x27rows\x27,compact(ProjectionTriggerRows.rows));")
	assertTypeofOrder(t, runProjectionScopeTest(t, root, class, "valid", "Q7.valid"), "Phone", false)
}

// The Task map serializes in reverse key order. Its nested Account is an
// SObject, distinct from serializing the Account populated map on its own.
// NATIVE order-baseline query_projection_typeof/org.tsv:58 istest 68.0
// NATIVE task-and-parent-keys query_projection_typeof_maps/org.tsv:4 istest 68.0
func TestSystemTypeofSerializedAndKeySetOrder(t *testing.T) {
	const class = "DootSoqlQ7TestB1031"
	const project = "testdata/conformance/soql_identity_c14/project"
	const query = "Database.query(\x27SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE\x27)"
	root := t.TempDir()
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`))
	c12WriteFile(t, path, c12Read(t, filepath.Join(project, "force-app/main/default/classes", class+".cls")))
	c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>"))
	replaceProjectionTestSource(t, path, "o.put(\x27rows\x27,compact("+query+"));",
		"SObject r="+query+"[0];Map<String,Object> m=r.getPopulatedFieldsAsMap();"+
			"o.put(\x27keys\x27,String.join(new List<String>(m.keySet()),\x27,\x27));"+
			"o.put(\x27nested\x27,String.join(new List<String>(r.getSObject(\x27What\x27).getPopulatedFieldsAsMap().keySet()),\x27,\x27));"+
			"o.put(\x27serialized\x27,JSON.serialize(m));o.put(\x27status\x27,\x27observed\x27);")
	raw := runProjectionScopeTest(t, root, class, "valid", "Q7.valid")
	var capture struct{ Keys, Nested, Serialized string }
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	outer, nested, err := typeofKeyOrder([]byte(capture.Serialized))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(outer, ",") != "What,WhatId,Id" || strings.Join(nested, ",") != "attributes,Id,Phone" {
		t.Fatalf("expected the native serialized order What,WhatId,Id and attributes,Id,Phone (org.tsv:58 pop=), got %s", capture.Serialized)
	}
	if capture.Keys != "Id,WhatId,What" || capture.Nested != "Id,Phone" {
		t.Fatalf("expected the native keySet order Id,WhatId,What and Id,Phone, got %s and %s", capture.Keys, capture.Nested)
	}
}

// Both probes have the same source, field name, extra package and config
// directory. The schema distinguishes a custom Phone from a Text namesake.
// NATIVE custom-phone query_projection_typeof_maps/org.tsv:13 istest 68.0
func TestSystemTypeofPhoneMetadata(t *testing.T) {
	const class = "FieldReaderTest"
	const project = "testdata/conformance/soql_identity_c14/project"
	const fixture = "force-app/main/default/classes/DootSoqlQ7TestB1031.cls"
	for _, fieldType := range []string{"Phone", "Text"} {
		t.Run(fieldType, func(t *testing.T) {
			root := t.TempDir()
			c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"sourceApiVersion":"68.0","packageDirectories":[{"path":"app","default":true},{"path":"extra"}]}`))
			c12WriteFile(t, filepath.Join(root, "config/project-scratch-def.json"), []byte(`{"edition":"Developer"}`))
			path := filepath.Join(root, "app/main/default/classes", class+".cls")
			source := strings.ReplaceAll(string(c12Read(t, filepath.Join(project, fixture))), "DootSoqlQ7TestB1031", class)
			source = strings.ReplaceAll(source, "Phone", "Alternate__c")
			c12WriteFile(t, path, []byte("// FORMAT(convertTimezone(CreatedDate)) and WHERE Id=:t are only comments.\n"+source))
			c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>"))
			field := "<CustomField><fullName>Alternate__c</fullName><label>Phone</label><type>" + fieldType + "</type></CustomField>"
			c12WriteFile(t, filepath.Join(root, "extra/main/default/objects/Account/fields/Alternate__c.field-meta.xml"), []byte(field))
			assertTypeofOrder(t, runProjectionScopeTest(t, root, class, "valid", "Q7.valid"), "Alternate__c", fieldType == "Phone")
		})
	}
}
