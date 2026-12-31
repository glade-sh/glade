package apextest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const statusFlagNS = `xmlns="http://soap.sforce.com/2006/04/metadata"`

// statusFlagFlow is a flow on Account that runs after an update which names the
// account as given, with one first element.
func statusFlagFlow(name, first, elements string) string {
	return `<Flow ` + statusFlagNS + `><apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>Account</object><triggerType>RecordAfterSave</triggerType><recordTriggerType>Update</recordTriggerType>
<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>` + name + `</stringValue></value></filters>
<connector><targetReference>` + first + `</targetReference></connector></start>` + elements + `</Flow>`
}

func statusFlagFilter(field, value string) string {
	return "<filters><field>" + field + "</field><operator>EqualTo</operator><value>" + value + "</value></filters>"
}

func runStatusFlagTest(t *testing.T, flows map[string]string, body string) {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for name, flow := range flows {
		writeFile(t, filepath.Join(src, "flows", name+".flow-meta.xml"), flow)
	}
	writeFile(t, filepath.Join(src, "classes/StatusFlagTest.cls"), `@IsTest private class StatusFlagTest {
  @IsTest static void run() {
`+body+`
  }
}
`)
	writeFile(t, filepath.Join(src, "classes/StatusFlagTest.cls-meta.xml"), `<ApexClass `+statusFlagNS+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		data, _ := json.Marshal(run)
		t.Fatalf("status flags: %s", data)
	}
}

// Simulate an old database with IsClosed still false on a closed case. Get, Update and Delete Records with IsClosed Equal To False leave it alone and
// take the open one, in a flow that runs on such a save of the account.
func TestRunStatusFlagElements(t *testing.T) {
	account := statusFlagFilter("AccountId", "<elementReference>$Record.Id</elementReference>")
	open := account + statusFlagFilter("IsClosed", "<booleanValue>false</booleanValue>")
	touch := "<inputAssignments><field>Description</field><value><stringValue>touched</stringValue></value></inputAssignments>"
	for name, c := range map[string]struct{ first, elements, want string }{
		"get": {"Find", `<recordLookups><name>Find</name><object>Case</object><filterLogic>and</filterLogic>` + open +
			`<getFirstRecordOnly>true</getFirstRecordOnly><sortField>Subject</sortField><sortOrder>Asc</sortOrder><storeOutputAutomatically>true</storeOutputAutomatically><connector><targetReference>Write</targetReference></connector></recordLookups>
<recordUpdates><name>Write</name><object>Case</object><filterLogic>and</filterLogic>` + statusFlagFilter("Id", "<elementReference>Find.Id</elementReference>") + touch + `</recordUpdates>`, "a shut=; b open=touched"},
		"update": {"Write", "<recordUpdates><name>Write</name><object>Case</object><filterLogic>and</filterLogic>" + open + touch + "</recordUpdates>", "a shut=; b open=touched"},
		"delete": {"Remove", "<recordDeletes><name>Remove</name><object>Case</object><filterLogic>and</filterLogic>" + open + "</recordDeletes>", "a shut="},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/flows/Act.flow-meta.xml"), statusFlagFlow("act", c.first, c.elements))
			org, err := orgFromIndexWithError(loadTestIndex(t, root))
			if err != nil {
				t.Fatal(err)
			}
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Case")
			engine := dml.NewEngine(&org)
			save := func(results []dml.Result) storage.ID {
				for _, result := range results {
					if !result.Success {
						t.Fatal(result.Error)
					}
				}
				return results[0].ID
			}
			text := storage.StringValue
			accountID := save(engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": text("start")}}}))
			for subject, status := range map[string]string{"a shut": "Closed", "b open": "New"} {
				save(engine.Insert([]storage.Record{{Object: "Case", Fields: map[string]storage.Value{"AccountId": storage.IDValue(accountID), "Subject": text(subject), "Status": text(status)}}}))
			}
			for _, record := range org.Objects["Case"].Records {
				if record.Fields["Status"].String == "Closed" {
					if !record.Fields["IsClosed"].Boolean {
						t.Fatal("closed case saved as open")
					}
					record.Fields["IsClosed"] = storage.BooleanValue(false)
				}
				if flag := record.Fields["IsClosed"]; flag.Boolean {
					t.Fatal("the stored flag is not stale")
				}
			}
			save(engine.Update([]storage.Record{{Object: "Account", ID: accountID, Fields: map[string]storage.Value{"Name": text("act")}}}))
			var got []string
			for _, record := range org.Objects["Case"].Records {
				if !record.System.IsDeleted {
					got = append(got, record.Fields["Subject"].String+"="+record.Fields["Description"].String)
				}
			}
			slices.Sort(got)
			if joined := strings.Join(got, "; "); joined != c.want {
				t.Errorf("cases after the flow: %s, want %s", joined, c.want)
			}
		})
	}
}

// statusFlagTableFlows are three flows on an object for one moment of a save: a start
// condition with IsClosed Equal To True, one with Equal To False, and one with a
// decision for each condition on $Record and $Record__Prior. Before the save they write
// into fields of the record, after it they create a Log__c.
func statusFlagTableFlows(flows map[string]string, object, moment string) {
	trigger := map[string]string{"before": "RecordBeforeSave", "after": "RecordAfterSave"}[moment]
	text := func(v string) string { return "<value><stringValue>" + v + "</stringValue></value>" }
	ref := func(v string) string { return "<value><elementReference>" + v + "</elementReference></value>" }
	head := func(extra string) string {
		return `<Flow ` + statusFlagNS + `><apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>` + object + `</object><triggerType>` + trigger + `</triggerType><recordTriggerType>CreateAndUpdate</recordTriggerType>` + extra + `</start>`
	}
	// write records a result under the field name before the save, under the tag after it.
	write := func(field, tag, value string) string {
		if moment == "before" {
			return "<assignments><name>Write</name><assignmentItems><assignToReference>$Record." + field + "</assignToReference><operator>Assign</operator>" + value + "</assignmentItems></assignments>"
		}
		return "<recordCreates><name>Write</name><object>Log__c</object><inputAssignments><field>Tag__c</field>" + text(tag) + "</inputAssignments><inputAssignments><field>Dec__c</field>" + value + "</inputAssignments></recordCreates>"
	}
	for _, c := range []struct{ kind, want, field string }{{"T", "true", "T__c"}, {"F", "false", "F__c"}} {
		filter := "<filterLogic>and</filterLogic>" + statusFlagFilter("IsClosed", "<booleanValue>"+c.want+"</booleanValue>") + "<connector><targetReference>Write</targetReference></connector>"
		flows[object+"_"+moment+"_start"+c.kind] = head(filter) + write(c.field, "start"+c.kind, text("ran")) + "</Flow>"
	}
	type condition struct{ tag, field, operator, value string }
	conditions := []condition{
		{"recT", "$Record.IsClosed", "EqualTo", "true"}, {"recF", "$Record.IsClosed", "EqualTo", "false"}, {"recNull", "$Record.IsClosed", "IsNull", "true"},
		{"priT", "$Record__Prior.IsClosed", "EqualTo", "true"}, {"priF", "$Record__Prior.IsClosed", "EqualTo", "false"}, {"priNull", "$Record__Prior.IsClosed", "IsNull", "true"},
	}
	if object == "Opportunity" {
		conditions = append(conditions, condition{"won", "$Record.IsWon", "EqualTo", "true"})
	}
	var body strings.Builder
	body.WriteString(head("<connector><targetReference>D0</targetReference></connector>"))
	for i, c := range conditions {
		n := string(rune('0' + i))
		next := "Write"
		if i+1 < len(conditions) {
			next = "D" + string(rune('1'+i))
		}
		body.WriteString("<decisions><name>D" + n + "</name><defaultConnector><targetReference>" + next + "</targetReference></defaultConnector><rules><name>R" + n + "</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>" + c.field + "</leftValueReference><operator>" + c.operator + "</operator><rightValue><booleanValue>" + c.value + "</booleanValue></rightValue></conditions><connector><targetReference>A" + n + "</targetReference></connector></rules></decisions>")
		body.WriteString("<assignments><name>A" + n + "</name><assignmentItems><assignToReference>fits</assignToReference><operator>Add</operator>" + text(c.tag+";") + "</assignmentItems><connector><targetReference>" + next + "</targetReference></connector></assignments>")
	}
	body.WriteString(write("D__c", "dec", ref("fits")))
	body.WriteString("<variables><name>fits</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput>" + text("") + "</variables></Flow>")
	flows[object+"_"+moment+"_decision"] = body.String()
}

// $Record.IsClosed and $Record__Prior.IsClosed in start conditions and decisions, before
// and after a save, for each way a record is created and updated.
//
// NATIVE flow-is-closed run1 and run2, flow 62.0, the rows <object>_<before|after>_
// createClosed, createOpen, openToClosed, closedToOpen, closedSame and openSame. Before
// the save a case and a task still have the value from before it (false on create), an
// opportunity that of the new stage. After the save all three have the new value. The
// prior value is the old one, and empty on create. IsWon follows IsClosed of an
// opportunity with these stages.
func TestRunStatusFlagTableOfSaves(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	field := func(object, name string) {
		writeFile(t, filepath.Join(src, "objects", object, "fields", name+".field-meta.xml"), `<CustomField `+statusFlagNS+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label><type>Text</type><length>120</length></CustomField>`)
	}
	writeFile(t, filepath.Join(src, "objects/Log__c/Log__c.object-meta.xml"), `<CustomObject `+statusFlagNS+`><label>Log</label><pluralLabel>Logs</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	field("Log__c", "Tag__c")
	field("Log__c", "Dec__c")
	for _, object := range []string{"Case", "Activity", "Opportunity"} {
		for _, name := range []string{"T__c", "F__c", "D__c"} {
			field(object, name)
		}
	}
	flows := map[string]string{}
	for _, object := range []string{"Case", "Task", "Opportunity"} {
		for _, moment := range []string{"before", "after"} {
			statusFlagTableFlows(flows, object, moment)
		}
	}
	for name, flow := range flows {
		writeFile(t, filepath.Join(src, "flows", name+".flow-meta.xml"), flow)
	}
	writeFile(t, filepath.Join(src, "classes/StatusFlagTableTest.cls"), `@IsTest private class StatusFlagTableTest {
  private static List<String> wrong = new List<String>();
  private static void expect(String label, String want, String got) {
    if (want != got) wrong.add(label + ' got ' + got + ' want ' + want);
  }
  private static String flag(Boolean value, String name) { return name + (value ? 'T;' : 'F;'); }
  // rec is $Record.IsClosed, prior is null on create, now is the value after the save.
  private static void check(String label, String moment, SObject saved, Boolean rec, Boolean prior, Boolean won) {
    String fits = flag(rec, 'rec') + (prior == null ? 'priNull;' : flag(prior, 'pri')) + (won == true ? 'won;' : '');
    String startT;
    String startF;
    String decision;
    if (moment == 'before') {
      SObject stored = Database.query('SELECT T__c, F__c, D__c FROM ' + saved.getSObjectType() + ' WHERE Id = \'' + saved.Id + '\'');
      startT = (String) stored.get('T__c');
      startF = (String) stored.get('F__c');
      decision = (String) stored.get('D__c');
    } else {
      for (Log__c log : [SELECT Tag__c, Dec__c FROM Log__c]) {
        if (log.Tag__c == 'startT') startT = log.Dec__c;
        if (log.Tag__c == 'startF') startF = log.Dec__c;
        if (log.Tag__c == 'dec') decision = log.Dec__c;
      }
    }
    expect(label + ' ' + moment + ' start True', rec ? 'ran' : null, startT);
    expect(label + ' ' + moment + ' start False', rec ? null : 'ran', startF);
    expect(label + ' ' + moment + ' decision', fits, decision);
  }
  private static void table(SObject proto, String statusField, String open, String closed, Boolean opportunity) {
    String kind = String.valueOf(proto.getSObjectType());
    for (String name : new List<String>{'createClosed', 'createOpen', 'openToClosed', 'closedToOpen', 'closedSame', 'openSame'}) {
      Boolean creating = name.startsWith('create');
      Boolean wasClosed = name.startsWith('closed');
      Boolean isClosed = name == 'createClosed' || name == 'openToClosed' || name == 'closedSame';
      SObject record = proto.clone(false, true);
      record.put(statusField, (creating ? isClosed : wasClosed) ? closed : open);
      if (!creating) insert record;
      delete [SELECT Id FROM Log__c];
      if (creating) {
        insert record;
      } else {
        SObject change = proto.getSObjectType().newSObject(record.Id);
        change.put('T__c', null);
        change.put('F__c', null);
        change.put('D__c', null);
        if (!name.endsWith('Same')) change.put(statusField, isClosed ? closed : open);
        update change;
      }
      Boolean prior = creating ? null : wasClosed;
      // Before the save a case and a task have the old value.
      Boolean before = opportunity ? isClosed : (creating ? false : wasClosed);
      check(kind + ' ' + name, 'before', record, before, prior, opportunity && before);
      check(kind + ' ' + name, 'after', record, isClosed, prior, opportunity && isClosed);
    }
    System.assertEquals('', String.join(wrong, '\n'));
  }
  @IsTest static void cases() {
    table(new Case(), 'Status', 'New', 'Closed', false);
  }
  @IsTest static void tasks() {
    table(new Task(Subject = 'call'), 'Status', 'Not Started', 'Completed', false);
  }
  @IsTest static void opportunities() {
    table(new Opportunity(Name = 'deal', CloseDate = Date.today()), 'StageName', 'Prospecting', 'Closed Won', true);
  }
}
`)
	writeFile(t, filepath.Join(src, "classes/StatusFlagTableTest.cls-meta.xml"), `<ApexClass `+statusFlagNS+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{})
	if got := run.Summary(); got.Total != 3 || got.Passed != 3 {
		data, _ := json.Marshal(run)
		t.Fatalf("status flags: %s", data)
	}
}
