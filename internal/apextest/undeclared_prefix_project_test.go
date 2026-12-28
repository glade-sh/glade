package apextest_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/typesys"
)

// prefixedProject writes every reference to its own names with pkg__: trigger,
// lookup, validation rule, formulas, workflow, record flow and classes.
func prefixedProject(t *testing.T, namespace, config string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	meta := func(kind, body string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
	}
	write("sfdx-project.json", `{`+namespace+`"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	if config != "" {
		write("glade.yml", config)
	}
	app := "force-app/main/default/"
	object := meta("CustomObject", "<label>O</label><pluralLabel>Os</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>")
	field := func(object, name, body string) {
		write(app+"objects/"+object+"/fields/"+name+".field-meta.xml", meta("CustomField", "<fullName>"+name+"</fullName><label>L</label>"+body))
	}
	const text = "<type>Text</type><length>40</length>"
	write(app+"objects/Parent__c/Parent__c.object-meta.xml", object)
	write(app+"objects/Child__c/Child__c.object-meta.xml", object)
	field("Parent__c", "Size__c", text)
	for _, name := range []string{"Tag__c", "Stamp__c", "Flowed__c", "Worked__c"} {
		field("Child__c", name, text)
	}
	field("Child__c", "Amount__c", "<type>Number</type><precision>10</precision><scale>0</scale>")
	field("Child__c", "Double__c", "<type>Number</type><precision>12</precision><scale>0</scale><formula>pkg__Amount__c * 2</formula>")
	field("Child__c", "ParentSize__c", "<type>Text</type><formula>pkg__Parent__r.pkg__Size__c</formula>")
	field("Child__c", "Parent__c", "<type>Lookup</type><referenceTo>pkg__Parent__c</referenceTo><relationshipName>Children</relationshipName><deleteConstraint>SetNull</deleteConstraint>")
	write(app+"objects/Child__c/validationRules/NotBad.validationRule-meta.xml", meta("ValidationRule", "<fullName>NotBad</fullName><active>true</active><errorConditionFormula>pkg__Tag__c = 'bad'</errorConditionFormula><errorMessage>bad tag</errorMessage>"))
	write(app+"workflows/Child__c.workflow-meta.xml", meta("Workflow", "<fieldUpdates><fullName>Mark</fullName><field>pkg__Worked__c</field><literalValue>worked</literalValue><name>Mark</name><notifyAssignee>false</notifyAssignee><operation>Literal</operation><protected>false</protected></fieldUpdates>"+
		"<rules><fullName>Work</fullName><actions><name>Mark</name><type>FieldUpdate</type></actions><active>true</active><criteriaItems><field>pkg__Child__c.pkg__Tag__c</field><operation>equals</operation><value>work</value></criteriaItems><triggerType>onCreateOnly</triggerType></rules>"))
	write(app+"flows/Before.flow-meta.xml", meta("Flow", "<apiVersion>62.0</apiVersion><assignments><name>SetIt</name><label>Set</label><locationX>0</locationX><locationY>0</locationY><assignmentItems><assignToReference>$Record.pkg__Flowed__c</assignToReference><operator>Assign</operator><value><stringValue>flowed</stringValue></value></assignmentItems></assignments><environments>Default</environments><interviewLabel>Before</interviewLabel><label>Before</label><processType>AutoLaunchedFlow</processType>"+
		"<start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>SetIt</targetReference></connector><filterLogic>and</filterLogic><filters><field>pkg__Tag__c</field><operator>EqualTo</operator><value><stringValue>flow</stringValue></value></filters><object>pkg__Child__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordBeforeSave</triggerType></start><status>Active</status>"))
	write(app+"triggers/Stamp.trigger", "trigger Stamp on pkg__Child__c (before insert) {\n for (SObject row : Trigger.new) row.put('pkg__Stamp__c', 'stamped');\n}")
	write(app+"triggers/Stamp.trigger-meta.xml", meta("ApexTrigger", "<apiVersion>62.0</apiVersion><status>Active</status>"))
	for name, body := range map[string]string{
		"Reader": "public class Reader {\n public static List<pkg__Child__c> all() { return [SELECT Name, pkg__Stamp__c FROM pkg__Child__c ORDER BY Name]; }\n}",
		"PrefixedTest": `@IsTest private class PrefixedTest {
 static SObject made(String tag) {
  SObject parent = (SObject) Type.forName('pkg__Parent__c').newInstance();
  parent.put('pkg__Size__c', 'large');
  insert parent;
  SObject row = (SObject) Type.forName('pkg__Child__c').newInstance();
  row.put('pkg__Tag__c', tag); row.put('pkg__Amount__c', 21); row.put('pkg__Parent__c', parent.Id);
  insert row;
  return Database.query('SELECT pkg__Stamp__c, pkg__Double__c, pkg__ParentSize__c, pkg__Worked__c, pkg__Flowed__c FROM pkg__Child__c WHERE Id = \'' + row.Id + '\'');
 }
 @IsTest static void ran() { System.assertEquals('stamped', made('x').get('pkg__Stamp__c')); }
 @IsTest static void formula() { System.assertEquals(42, made('x').get('pkg__Double__c')); }
 @IsTest static void parentFormula() { System.assertEquals('large', made('x').get('pkg__ParentSize__c')); }
 @IsTest static void workflow() { System.assertEquals('worked', made('work').get('pkg__Worked__c')); System.assertEquals(null, made('x').get('pkg__Worked__c')); }
 @IsTest static void flow() { System.assertEquals('flowed', made('flow').get('pkg__Flowed__c')); System.assertEquals(null, made('x').get('pkg__Flowed__c')); }
 @IsTest static void rule() {
  try { made('bad'); System.assert(false, 'saved'); } catch (DmlException e) { System.assert(e.getMessage().contains('bad tag'), e.getMessage()); }
 }
 @IsTest static void returned() { made('x'); System.assertEquals(1, Reader.all().size()); }
}`,
	} {
		write(app+"classes/"+name+".cls", body)
		write(app+"classes/"+name+".cls-meta.xml", meta("ApexClass", "<apiVersion>62.0</apiVersion><status>Active</status>"))
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	return typesys.Build(p, shape)
}

// prefixedOutcomes lists what each part of the project does, by name.
func prefixedOutcomes(t *testing.T, index typesys.Index) map[string]string {
	t.Helper()
	out := map[string]string{}
	var refused []string
	for _, item := range sema.Analyze(index).Diagnostics {
		if item.Severity == diagnostic.Error {
			refused = append(refused, filepath.Base(item.File)+": "+strings.TrimSpace(strings.ReplaceAll(item.Message, "\n", " ")))
		}
	}
	sort.Strings(refused)
	out["check"] = strings.Join(refused, "; ")
	for _, suite := range apextest.Run(index, apextest.Options{NoDiskCache: true, Parallelism: 1}).Suites {
		for _, test := range suite.Cases {
			out[test.MethodName] = "ok"
			if test.Problem != nil {
				out[test.MethodName] = test.Problem.Message
			}
		}
	}
	org := apextest.OrgFromIndex(index)
	org.APIVersion = "62.0"
	p, err := project.Load(index.Project.Root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := server.NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	handler := server.NewWithSource(&org, source)
	handler.SetProjectIndex(index)
	call := func(method, path, body string) string {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/services/data/v62.0"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(rec, req)
		return fmt.Sprintf("%d %s", rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	var made struct{ ID string }
	answer := call(http.MethodPost, "/sobjects/pkg__Child__c", `{"Name":"rest","pkg__Tag__c":"work","pkg__Amount__c":21}`)
	if _, body, ok := strings.Cut(answer, " "); ok && json.Unmarshal([]byte(body), &made) == nil && made.ID != "" {
		answer = call(http.MethodGet, "/query?q="+url.QueryEscape("SELECT Name, pkg__Tag__c, pkg__Double__c, pkg__Stamp__c, pkg__Worked__c FROM pkg__Child__c"), "")
		answer = strings.ReplaceAll(answer, made.ID, "ID")
	}
	out["REST insert"] = answer
	out["REST rule"] = call(http.MethodPost, "/sobjects/pkg__Child__c", `{"Name":"rest","pkg__Tag__c":"bad"}`)
	anonymous := func(code string) string {
		return call(http.MethodGet, "/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(code), "")
	}
	out["anonymous"] = anonymous("pkg__Child__c row = new pkg__Child__c(Name='anon'); insert row; System.assertEquals(1, [SELECT Id FROM pkg__Child__c WHERE Name = 'anon'].size());")
	return out
}

// The answers are those of v0.5.4, which read pkg__ as the project's own
// prefix. Declared as another package it reads nothing of the project.
func TestPrefixedProject(t *testing.T) {
	for _, shape := range []struct{ name, namespace, prefix string }{
		{"undeclared", "", ""},
		{"own", `"namespace":"pkg",`, "pkg__"},
	} {
		t.Run(shape.name, func(t *testing.T) {
			got := prefixedOutcomes(t, prefixedProject(t, shape.namespace, ""))
			want := map[string]string{"check": ""}
			for _, name := range []string{"ran", "formula", "parentFormula", "workflow", "flow", "rule", "returned"} {
				want[name] = "ok"
			}
			for name, answer := range want {
				if found, ran := got[name]; !ran || found != answer {
					t.Errorf("%s: %q %t, want %q", name, found, ran, answer)
				}
			}
			for name, parts := range map[string][]string{
				"REST insert": {`"totalSize":1`, `"type":"` + shape.prefix + `Child__c"`, shape.prefix + `Double__c":42`, shape.prefix + `Tag__c":"work"`, shape.prefix + `Worked__c":"worked"`},
				"REST rule":   {"400 ", "FIELD_CUSTOM_VALIDATION_EXCEPTION", "bad tag"},
				"anonymous":   {`"compiled":true`, `"success":true`},
			} {
				for _, part := range parts {
					if !strings.Contains(got[name], part) {
						t.Errorf("%s: no %s in %s", name, part, got[name])
					}
				}
			}
		})
	}
	t.Run("declared", func(t *testing.T) {
		got := prefixedOutcomes(t, prefixedProject(t, "", "project:\n  externalNamespaces: [\"pkg\"]\n"))
		if want := "Reader.cls: Invalid type: Schema.pkg__Child__c"; got["check"] != want {
			t.Errorf("check: %q, want %q", got["check"], want)
		}
		if strings.Contains(got["REST insert"], `"type":"Child__c"`) || !strings.Contains(got["REST insert"], "No such column 'pkg__Tag__c'") {
			t.Errorf("REST insert: %s", got["REST insert"])
		}
		if strings.Contains(got["REST rule"], "bad tag") {
			t.Errorf("the project's rule ran for the package's object: %s", got["REST rule"])
		}
		if !strings.Contains(got["anonymous"], `"compiled":false`) {
			t.Errorf("anonymous: %s", got["anonymous"])
		}
	})
}
