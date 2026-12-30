package flowdrops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/project"
)

// A condition that the save cannot evaluate, and takes for one that does not fit, is
// listed. One that it can evaluate is not.
func TestListNamesConditionsThatCannotBeEvaluated(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sfdx-project.json", `{"packageDirectories":[{"path":"app","default":true}],"sourceApiVersion":"62.0"}`)
	write("app/objects/Widget__c/Widget__c.object-meta.xml", `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Widget</label><pluralLabel>Widgets</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	write("app/objects/Widget__c/fields/Stage__c.field-meta.xml", `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Stage__c</fullName><label>Stage</label><type>Picklist</type><valueSet><valueSetDefinition><value><fullName>Open</fullName><label>Open</label></value></valueSetDefinition></valueSet></CustomField>`)
	flow := func(name, trigger, start string) {
		write("app/flows/"+name+".flow-meta.xml", `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>Widget__c</object><triggerType>`+trigger+`</triggerType><recordTriggerType>Update</recordTriggerType>`+start+`<connector><targetReference>Mark</targetReference></connector></start>
<assignments><name>Mark</name><assignmentItems><assignToReference>$Record.Name</assignToReference><operator>Assign</operator><value><stringValue>marked</stringValue></value></assignmentItems></assignments></Flow>`)
	}
	filter := func(field, operator, value string) string {
		return `<filterLogic>and</filterLogic><filters><field>` + field + `</field><operator>` + operator + `</operator><value><stringValue>` + value + `</stringValue></value></filters>`
	}
	const changed = `<doesRequireRecordChangedToMeetCriteria>true</doesRequireRecordChangedToMeetCriteria>`
	flow("Reads_text", "RecordBeforeSave", filter("Name", "StartsWith", "a"))
	flow("Reads_picklist", "RecordBeforeSave", filter("Stage__c", "EqualTo", "Open"))
	flow("Reads_formula", "RecordBeforeSave", `<filterFormula>ISPICKVAL({!$Record.Stage__c}, "Open")</filterFormula>`)
	flow("Starts_on_picklist", "RecordBeforeSave", filter("Stage__c", "StartsWith", "O"))
	flow("Unknown_function", "RecordBeforeSave", `<filterFormula>NOSUCHFUNCTION({!$Record.Name})</filterFormula>`)
	flow("Changed_to_formula", "RecordBeforeSave", changed+`<filterFormula>ISPICKVAL({!$Record.Stage__c}, "Open")</filterFormula>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := automation.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]string)
	for _, part := range List(idx) {
		if part.Effect != automation.DropFlow {
			t.Errorf("%s: effect %s", part.Flow, part.Effect)
		}
		got[part.Flow] += part.Reason
	}
	for name, want := range map[string]string{"Starts_on_picklist": "entry condition", "Unknown_function": "entry formula", "Changed_to_formula": "before an update"} {
		if !strings.Contains(got[name], want) {
			t.Errorf("%s: %q, want %q", name, got[name], want)
		}
		delete(got, name)
	}
	if len(got) != 0 {
		t.Errorf("listed without need: %v", got)
	}
}

// An input of an Apex action that Glade cannot give is named with its flow and element.
// The method gets null for it, and the save goes through.
func TestListNamesInputsOfApexActionsWithoutAValue(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	write("sfdx-project.json", `{"packageDirectories":[{"path":"app","default":true}],"sourceApiVersion":"62.0"}`)
	write("app/objects/Widget__c/Widget__c.object-meta.xml", `<CustomObject`+ns+`<label>Widget</label><pluralLabel>Widgets</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	write("app/objects/Conf__c/Conf__c.object-meta.xml", `<CustomObject`+ns+`<customSettingsType>Hierarchy</customSettingsType><label>Conf</label><visibility>Public</visibility></CustomObject>`)
	write("app/objects/Conf__c/fields/Text__c.field-meta.xml", `<CustomField`+ns+`<fullName>Text__c</fullName><label>Text</label><length>80</length><type>Text</type></CustomField>`)
	write("app/labels/CustomLabels.labels-meta.xml", `<CustomLabels`+ns+`<labels><fullName>Here</fullName><language>en_US</language><protected>false</protected><shortDescription>Here</shortDescription><value>q</value></labels></CustomLabels>`)
	want := map[string]string{}
	for i, c := range []struct{ reference, formula, named string }{
		{"$Api.Session_ID", "", ""},
		{"$Flow.InterviewGuid", "", ""},
		{"$System.OriginDateTime", "", ""},
		{"$Setup.Conf__c.Text__c", "", ""},
		{"$Label.Here", "", ""},
		{"$Organization.Id", "", ""},
		{"$Profile.Name", "", ""},
		{"$User.Email", "", ""},
		{"$Record.Name", "", ""},
		{"f", `{!$Label.Here} &amp; {!$Record.Name} &amp; {!v}`, ""},
		{"f", `TEXT(VALUE({!$Record.Name}))`, ""},
		{"$Setup.Conf__c.Other__c", "", "$Setup.Conf__c.Other__c"},
		{"$Setup.Nowhere__c.Text__c", "", "$Setup.Nowhere__c.Text__c"},
		{"$Label.Nowhere", "", "$Label.Nowhere"},
		{"$Api.Enterprise_Server_URL_620", "", "$Api.Enterprise_Server_URL_620"},
		{"$Profile.UserType", "", "$Profile.UserType"},
		{"d", "", "$Label.Nowhere (the default of d)"},
		{"u", "", "the default of u"},
		{"f", `{!$Record.Name} &amp; {!$Label.Nowhere}`, "$Label.Nowhere"},
		{"f", `BLANKVALUE({!d}, "x")`, "$Label.Nowhere (the default of d)"},
		{"f", `NOSUCHFUNCTION({!$Record.Name})`, "the formula "},
	} {
		name := "Calls_" + string(rune('a'+i))
		if c.named != "" {
			want[name] = c.named
		}
		if c.formula == "" {
			c.formula = `"x"`
		}
		write("app/flows/"+name+".flow-meta.xml", `<Flow`+ns+`<apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>Widget__c</object><triggerType>RecordAfterSave</triggerType><recordTriggerType>Create</recordTriggerType><connector><targetReference>Send</targetReference></connector></start>
<actionCalls><name>Send</name><actionName>Sender</actionName><actionType>apex</actionType><inputParameters><name>text</name><value><elementReference>`+c.reference+`</elementReference></value></inputParameters></actionCalls>
<formulas><name>f</name><dataType>String</dataType><expression>`+c.formula+`</expression></formulas>
<variables><name>v</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables>
<variables><name>u</name><dataType>Number</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><value><elementReference>v</elementReference></value></variables>
<variables><name>d</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><value><elementReference>$Label.Nowhere</elementReference></value></variables></Flow>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := automation.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range List(idx) {
		named, wanted := want[part.Flow]
		if !wanted || part.Element != "Send" || part.Effect != automation.DropValue || !strings.Contains(part.Reason, `input "text"`) || !strings.Contains(part.Reason, named) {
			t.Errorf("%#v, want %q", part, named)
		}
		delete(want, part.Flow)
	}
	if len(want) != 0 {
		t.Errorf("not named: %v", want)
	}
}
