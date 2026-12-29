package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// Update and Delete Records with a filter value that Glade cannot read fail before
// they change a record, whether the resource exists or not. Up to 0.5.4 the value
// counted as empty, so Not Equal To and Contains found every record with a value.
// Uncaptured: Salesforce reads these resources.
func TestUnreadFilterValuesChangeNothing(t *testing.T) {
	files := unreadFilterFiles()
	body := ""
	n := 0
	for i, reference := range []string{"$Label.Here", "$Label.Nowhere", "$Organization.Id", "$Profile.Name", "$Setup.Conf__c.Text__c", "$Api.Session_ID", "$Flow.InterviewGuid"} {
		calls := ""
		for _, kind := range []string{"Delete", "Update"} {
			// No row has such a value: release 0.5.4 answers, which took it for an empty
			// text. Where it found a record by that, the element fails with the value
			// named. Starts With had no comparison there, and Less Than found nothing.
			for _, op := range []string{"NotEqualTo", "Contains", "StartsWith", "LessThan", "IsNull"} {
				mode := fmt.Sprintf("%s%s%d", kind, op, i)
				unreadFilterFlow(files, mode, kind, "Note__c", op, `<elementReference>`+reference+`</elementReference>`)
				switch op {
				case "StartsWith":
					calls += fmt.Sprintf("unsupported('%s'); ", mode)
				case "LessThan":
					calls += fmt.Sprintf("System.assertEquals('ax by c', save('%s'), '%s'); System.assertEquals(null, fault); ", mode, reference)
				default:
					calls += fmt.Sprintf("refused('%s', '%s'); ", mode, reference)
				}
			}
			// An empty text equals a checkbox that is off, and nothing else.
			mode := fmt.Sprintf("%sBox%d", kind, i)
			unreadFilterFlow(files, mode, kind, "Box__c", "EqualTo", `<elementReference>`+reference+`</elementReference>`)
			calls += fmt.Sprintf("refused('%s', '%s'); ", mode, reference)
			mode = fmt.Sprintf("%sEqual%d", kind, i)
			unreadFilterFlow(files, mode, kind, "Note__c", "EqualTo", `<elementReference>`+reference+`</elementReference>`)
			calls += fmt.Sprintf("System.assertEquals('ax by c', save('%s'), '%s'); System.assertEquals(null, fault); ", mode, reference)
		}
		// Get Records would hand the records to the Delete Records after it. Equal To
		// finds no record through the empty text, as in 0.5.4, and the flow goes on.
		for _, op := range []string{"NotEqualTo", "EqualTo"} {
			mode := fmt.Sprintf("Get%s%d", op, i)
			unreadFilterFlow(files, mode, "Get", "Note__c", op, `<elementReference>`+reference+`</elementReference>`)
			if op == "EqualTo" {
				calls += fmt.Sprintf("System.assertEquals('ax by c', save('%s'), '%s'); System.assertEquals(null, fault); ", mode, reference)
				continue
			}
			calls += fmt.Sprintf("refused('%s', '%s'); ", mode, reference)
		}
		body += fmt.Sprintf("    @IsTest static void unread%d() { %s}\n", i, calls)
		n++
	}
	// The controls find what they found before.
	calls := ""
	for _, c := range [][4]string{
		{"literal", `<stringValue>x</stringValue>`, "by c", "anew by c"},
		{"record", `<elementReference>$Record.Name</elementReference>`, "by c", "anew by c"},
		{"variable", `<elementReference>given</elementReference>`, "by c", "anew by c"},
		{"constant", `<elementReference>fixed</elementReference>`, "by c", "anew by c"},
	} {
		unreadFilterFlow(files, c[0]+"Delete", "Delete", "Note__c", "Contains", c[1])
		unreadFilterFlow(files, c[0]+"Update", "Update", "Note__c", "Contains", c[1])
		calls += fmt.Sprintf("System.assertEquals('%s', save('%sDelete')); System.assertEquals('%s', save('%sUpdate')); ", c[2], c[0], c[3], c[0])
	}
	// The value of a variable that is really empty is known. Equal To finds the empty
	// records with it, every other operator those with a value, in Delete Records as in
	// Update Records.
	//
	// NATIVE flow-filter-operators, null or empty value, Apex 50.0 to 68.0.
	for _, c := range [][3]string{{"NotEqualTo", "c", "anew bnew c"}, {"EqualTo", "ax by", "ax by cnew"}} {
		unreadFilterFlow(files, "none"+c[0]+"Delete", "Delete", "Note__c", c[0], `<elementReference>none</elementReference>`)
		unreadFilterFlow(files, "none"+c[0]+"Update", "Update", "Note__c", c[0], `<elementReference>none</elementReference>`)
		calls += fmt.Sprintf("System.assertEquals('%s', save('none%sDelete')); System.assertEquals('%s', save('none%sUpdate')); ", c[1], c[0], c[2], c[0])
	}
	body += "    @IsTest static void controls() { " + calls + "}\n"
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    // The records after a save that starts the flow, and the text of its fault path.
    static String fault;
    static String save(String mode) {
        Savepoint p = Database.setSavepoint(); insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x', Box__c=true), new Rp__c(Name='b', Note__c='y'), new Rp__c(Name='c') };
        insert new Rb__c(Name='x', Mode__c=mode); List<String> left = new List<String>(); fault = null;
        for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c));
        for (Rg__c l : [SELECT Name, Text__c FROM Rg__c]) fault = l.Text__c; Database.rollback(p); return String.join(left, ' ');
    }
    static void unsupported(String mode) {
        System.assertEquals('ax by c', save(mode), mode + ' ' + fault);
        System.assert(fault != null && fault.contains('unsupported criteria'), mode + ' ' + fault);
    }
    static void refused(String mode, String resource) {
        System.assertEquals('ax by c', save(mode), mode + ' ' + resource + ' ' + fault);
        System.assert(fault != null && fault.contains('F' + mode) && fault.contains('element Do ') && fault.contains(resource + ', which Glade cannot read'), mode + ' ' + fault);
    }
`+body+`}`)
	checkSummaryCases(t, files, n+1)
}

// Without a fault path the save fails with the same text. A flow that Apex starts
// refuses the filter too, and both do for Apex saved at 49.0.
func TestUnreadFilterValuesFailTheSave(t *testing.T) {
	for _, api := range []string{"62.0", "49.0"} {
		files := unreadFilterFiles()
		for _, kind := range []string{"Delete", "Update"} {
			unreadFilterFlow(files, "Plain"+kind, kind, "Note__c", "NotEqualTo", `<elementReference>$Label.Here</elementReference>`)
			path := summaryRoot + "flows/FPlain" + kind + ".flow-meta.xml"
			files[path] = strings.Replace(files[path], `<faultConnector><targetReference>Tell</targetReference></faultConnector>`, "", 1)
			started := files[path][:strings.Index(files[path], "<start>")] + `<start>` + flowAt + `<connector><targetReference>Do</targetReference></connector></start><status>Active</status></Flow>`
			started = strings.Replace(started, `<elementReference>$Record.Name</elementReference>`, `<stringValue>s</stringValue>`, 1)
			files[summaryRoot+"flows/Start"+kind+".flow-meta.xml"] = strings.ReplaceAll(started, "FPlain"+kind, "Start"+kind)
		}
		saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void PlainDelete() { insert new Rp__c(Name='a', Note__c='x'); insert new Rb__c(Name='x', Mode__c='PlainDelete'); }
    @IsTest static void PlainUpdate() { insert new Rp__c(Name='a', Note__c='x'); insert new Rb__c(Name='x', Mode__c='PlainUpdate'); }
    @IsTest static void StartDelete() { insert new Rp__c(Name='a', Note__c='x'); Flow.Interview.createInterview('StartDelete', new Map<String, Object>()).start(); }
    @IsTest static void StartUpdate() { insert new Rp__c(Name='a', Note__c='x'); Flow.Interview.createInterview('StartUpdate', new Map<String, Object>()).start(); }
}`)
		meta := summaryRoot + "classes/RpTest.cls-meta.xml"
		files[meta] = strings.Replace(files[meta], "62.0", api, 1)
		index := newConformanceProjectCache(t).index(t, "62.0", files)
		seen := 0
		for _, suite := range Run(index, Options{NoDiskCache: true}).Suites {
			for _, row := range suite.Cases {
				seen++
				if row.Problem == nil || !strings.Contains(row.Problem.Message, "$Label.Here, which Glade cannot read") || !strings.Contains(row.Problem.Message, row.MethodName) {
					t.Errorf("%s %s: %+v", api, row.MethodName, row.Problem)
				}
			}
		}
		if seen != 4 {
			t.Errorf("%s: %d cases", api, seen)
		}
	}
}

// $User.Id has 15 characters and a stored owner 18. Both are the same user for Equal To
// and Not Equal To, in a flow that Apex starts and through a variable after a save, for
// Apex of every version. Uncaptured.
func TestFlowFiltersCompareBothFormsOfAnId(t *testing.T) {
	for _, api := range []string{"62.0", "49.0"} {
		files := unreadFilterFiles()
		calls := ""
		for _, kind := range []string{"Delete", "Update", "Get"} {
			for _, op := range []string{"NotEqualTo", "EqualTo"} {
				mode := "Own" + kind + op
				unreadFilterFlow(files, mode, kind, "OwnerId", op, `<elementReference>given</elementReference>`)
				path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
				files[path] = strings.Replace(files[path], `<elementReference>$Record.Name</elementReference>`, `<elementReference>$User.Id</elementReference>`, 1)
				started := files[path][:strings.Index(files[path], "<start>")] + `<start>` + flowAt + `<connector><targetReference>Do</targetReference></connector></start><status>Active</status></Flow>`
				started = strings.Replace(started, `<value><elementReference>given</elementReference></value></filters>`, `<value><elementReference>$User.Id</elementReference></value></filters>`, 1)
				files[summaryRoot+"flows/S"+mode+".flow-meta.xml"] = strings.ReplaceAll(started, "F"+mode, "S"+mode)
				want := map[string]string{"DeleteNotEqualTo": "mine", "DeleteEqualTo": "other", "UpdateNotEqualTo": "mine othernew", "UpdateEqualTo": "minenew other", "GetNotEqualTo": "mine", "GetEqualTo": "other"}[kind+op]
				calls += fmt.Sprintf("System.assertEquals('%s', own('%s', false), '%s'); System.assertEquals('%s', own('%s', true), 'started %s'); ", want, mode, mode, want, mode, mode)
			}
		}
		// Every record was created by the running user.
		for _, kind := range []string{"Delete", "Update", "Get"} {
			mode := "Made" + kind
			unreadFilterFlow(files, mode, kind, "CreatedById", "NotEqualTo", `<elementReference>given</elementReference>`)
			path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
			files[path] = strings.Replace(files[path], `<elementReference>$Record.Name</elementReference>`, `<elementReference>$User.Id</elementReference>`, 1)
			calls += fmt.Sprintf("System.assertEquals('mine other', own('%s', false), '%s'); ", mode, mode)
		}
		for _, kind := range []string{"Delete", "Update", "Get"} {
			mode := "Rec" + kind
			unreadFilterFlow(files, mode, kind, "OwnerId", "NotEqualTo", `<elementReference>$Record.OwnerId</elementReference>`)
			calls += fmt.Sprintf("System.assertEquals('%s', own('%s', false), '%s'); ", map[string]string{"Delete": "mine", "Update": "mine othernew", "Get": "mine"}[kind], mode, mode)
		}
		saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static String own(String mode, Boolean started) {
        Savepoint p = Database.setSavepoint(); insert new List<Rp__c>{ new Rp__c(Name='mine'), new Rp__c(Name='other', OwnerId=[SELECT Id FROM User WHERE LastName = 'Second'].Id) };
        if (started) Flow.Interview.createInterview('S' + mode, new Map<String, Object>()).start(); else insert new Rb__c(Name='x', Mode__c=mode);
        List<String> left = new List<String>(); for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c));
        Database.rollback(p); return String.join(left, ' ');
    }
    @TestSetup static void users() { insert new User(LastName='Second', Alias='second', Email='second@example.com', Username='second@example.com.flowfilter', ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US'); }
    @IsTest static void both() { `+calls+`}
}`)
		meta := summaryRoot + "classes/RpTest.cls-meta.xml"
		files[meta] = strings.Replace(files[meta], "62.0", api, 1)
		t.Run(api, func(t *testing.T) { checkSummaryCases(t, files, 1) })
	}
}

// Each place where a flow uses a value, with one that Glade reads and with some that it
// does not. A new place belongs in this table.
func TestEachUseOfAnUnreadValueFails(t *testing.T) {
	files := unreadFilterFiles()
	summaryField(files, "Rb__c", "Mine__c", `<length>80</length><type>Text</type>`)
	target := func(name string) string {
		return `<connector><targetReference>` + name + `</targetReference></connector>`
	}
	element := func(tag, name, body string) string {
		return `<` + tag + `><name>` + name + `</name><label>` + name + `</label>` + flowAt + body + `</` + tag + `>`
	}
	filter := func(field, op, value string) string {
		return `<filterLogic>and</filterLogic><filters><field>` + field + `</field><operator>` + op + `</operator><value>` + value + `</value></filters>`
	}
	write := func(field, value string) string {
		return `<inputAssignments><field>` + field + `</field><value>` + value + `</value></inputAssignments>`
	}
	text := func(name, input, value string) string {
		return `<variables><name>` + name + `</name><dataType>String</dataType><isCollection>false</isCollection><isInput>` + input + `</isInput><isOutput>false</isOutput>` + value + `</variables>`
	}
	drop := element("recordDeletes", "Drop", filter("Note__c", "Contains", `<elementReference>key</elementReference>`)+`<object>Rp__c</object>`)
	files[summaryRoot+"flows/Child.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>Child</label><processType>AutoLaunchedFlow</processType>` + drop + text("key", "true", "") + `<start>` + flowAt + target("Drop") + `</start><status>Active</status></Flow>`
	places := []struct {
		name, want string
		body       func(value string) string
	}{
		{"GetFilter", "ax|old", func(v string) string {
			return element("recordLookups", "Do", target("Out")+filter("Note__c", "NotEqualTo", v)+`<getFirstRecordOnly>false</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) + element("recordDeletes", "Out", `<inputReference>Do</inputReference>`)
		}},
		{"UpdateFilter", "anew by c|old", func(v string) string {
			return element("recordUpdates", "Do", filter("Note__c", "Contains", v)+write("Note__c", `<stringValue>new</stringValue>`)+`<object>Rp__c</object>`)
		}},
		{"DeleteFilter", "by c|old", func(v string) string {
			return element("recordDeletes", "Do", filter("Note__c", "Contains", v)+`<object>Rp__c</object>`)
		}},
		{"SubflowInput", "by c|old", func(v string) string {
			return element("subflows", "Do", `<flowName>Child</flowName><inputAssignments><name>key</name><value>`+v+`</value></inputAssignments>`)
		}},
		{"UpdateValue", "ax bx c|old", func(v string) string {
			return element("recordUpdates", "Do", filter("Name", "EqualTo", `<stringValue>b</stringValue>`)+write("Note__c", v)+`<object>Rp__c</object>`)
		}},
		{"RecordValue", "ax by c|x", func(v string) string {
			return element("recordUpdates", "Do", write("Mine__c", v)+`<inputReference>$Record</inputReference>`)
		}},
		{"RecordFilter", "ax by c|new", func(v string) string {
			return element("recordUpdates", "Do", filter("Mine__c", "NotEqualTo", v)+write("Mine__c", `<stringValue>new</stringValue>`)+`<inputReference>$Record</inputReference>`)
		}},
		{"RecordAssignment", "ax by c|x", func(v string) string {
			return element("assignments", "Do", `<assignmentItems><assignToReference>$Record.Mine__c</assignToReference><operator>Assign</operator><value>`+v+`</value></assignmentItems>`)
		}},
		{"VariableDefault", "by c|old", func(v string) string {
			return element("recordDeletes", "Do", filter("Note__c", "Contains", `<elementReference>key</elementReference>`)+`<object>Rp__c</object>`) + text("key", "false", `<value>`+v+`</value>`)
		}},
		{"VariableCopy", "by c|old", func(v string) string {
			return element("assignments", "Do", `<assignmentItems><assignToReference>key</assignToReference><operator>Assign</operator><value><elementReference>first</elementReference></value></assignmentItems>`+target("Drop")) + drop + text("key", "false", "") + text("first", "false", `<value>`+v+`</value>`)
		}},
	}
	want := map[string]string{}
	body := ""
	for _, place := range places {
		for form, value := range map[string]string{"Read": `<stringValue>x</stringValue>`, "Label": `<elementReference>$Label.Here</elementReference>`, "Profile": `<elementReference>$Profile.Name</elementReference>`} {
			mode := place.name + form
			orderedFlow(files, "F"+mode, "Rb__c", "RecordAfterSave", "Do", place.body(value), 1)
			path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
			files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+mode+`</stringValue></value></filters><object>Rb__c</object><recordTriggerType>`, 1)
			if place.name == "RecordAssignment" {
				files[path] = strings.Replace(files[path], "RecordAfterSave", "RecordBeforeSave", 1)
			}
			want[mode] = map[string]string{"Read": "", "Label": "$Label.Here", "Profile": "$Profile.Name"}[form]
			body += "    @IsTest static void " + mode + "() { save('" + mode + "', '" + place.want + "'); }\n"
		}
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void save(String mode, String want) {
        insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b', Note__c='y'), new Rp__c(Name='c') };
        insert new Rb__c(Name='x', Mode__c=mode, Mine__c='old'); List<String> left = new List<String>();
        for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c));
        System.assertEquals(want, String.join(left, ' ') + '|' + [SELECT Mine__c FROM Rb__c].Mine__c);
    }
`+body+`}`)
	inBothTiers(t, func(t *testing.T) {
		seen := 0
		for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
			for _, row := range suite.Cases {
				seen++
				text := ""
				if row.Problem != nil {
					text = row.Problem.Message
				}
				resource := want[row.MethodName]
				switch {
				case strings.HasPrefix(row.MethodName, "RecordFilter"):
					// The condition of an update of $Record with a value that Glade cannot
					// read has no row: it counts as met, as in 0.5.4, and the element writes.
					resource = ""
				case strings.HasPrefix(row.MethodName, "VariableDefault") && resource != "":
					// 0.5.4 had no value for a variable with such a default, and refused
					// the criteria. It still does.
					if !strings.Contains(text, "unsupported criteria") {
						t.Errorf("%s: %q", row.MethodName, text)
					}
					continue
				}
				if resource == "" && text != "" || resource != "" && !(strings.Contains(text, resource) && strings.Contains(text, "which Glade cannot read") && strings.Contains(text, "of flow F"+row.MethodName+" ")) {
					t.Errorf("%s: %q", row.MethodName, text)
				}
			}
		}
		if seen != len(want) {
			t.Errorf("%d cases", seen)
		}
	})
}

// A flow before a save that fills an empty field with an unread value goes on, as
// before. Nothing stored is lost.
func TestUnreadValueLeavesAnEmptyField(t *testing.T) {
	files := unreadFilterFiles()
	orderedFlow(files, "Fill", "Rp__c", "RecordAfterSave", "Set", `<assignments><name>Set</name><label>Set</label>`+flowAt+`<assignmentItems><assignToReference>$Record.Note__c</assignToReference><operator>Assign</operator><value><elementReference>$Profile.Name</elementReference></value></assignmentItems></assignments>`, 1)
	path := summaryRoot + "flows/Fill.flow-meta.xml"
	files[path] = strings.Replace(files[path], "RecordAfterSave", "RecordBeforeSave", 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void empty() { insert new Rp__c(Name='a'); System.assertEquals(null, [SELECT Note__c FROM Rp__c].Note__c); }
}`)
	checkSummaryCases(t, files, 1)
}

// Get, Update and Delete Records read the same value from the record that starts the flow
// and compare Ids alike. Not Equal To its own Id spares the record itself. A field of a
// user that is really empty is an empty value, and one that is filled is compared.
func TestFlowFiltersReadTheRecordAlike(t *testing.T) {
	files := unreadFilterFiles()
	summaryField(files, "Rp__c", "Who__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>User</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><type>Lookup</type>`)
	summaryField(files, "Rp__c", "Group__c", `<length>80</length><type>Text</type>`)
	methods := ""
	for _, kind := range []string{"Delete", "Update", "Get"} {
		calls := ""
		for _, c := range []struct{ name, filters, gone string }{
			{"OtherId", `<filters><field>Id</field><operator>NotEqualTo</operator><value><elementReference>$Record.Id</elementReference></value></filters>`, "abc"},
			{"OwnId", `<filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.Id</elementReference></value></filters>`, "s"},
			{"Maker", `<filters><field>CreatedById</field><operator>NotEqualTo</operator><value><elementReference>$Record.CreatedById</elementReference></value></filters>`, ""},
			{"Changer", `<filters><field>LastModifiedById</field><operator>EqualTo</operator><value><elementReference>$Record.LastModifiedById</elementReference></value></filters>`, "abcs"},
			{"SameDay", `<filters><field>Day__c</field><operator>NotEqualTo</operator><value><elementReference>$Record.CreatedDate</elementReference></value></filters>`, "bcs"},
			{"OnTheDay", `<filters><field>Day__c</field><operator>EqualTo</operator><value><elementReference>$Record.CreatedDate</elementReference></value></filters>`, "a"},
			// Not Equal To finds the empty fields too (flow-record-filters/run2/system-org.tsv).
			{"OtherTime", `<filters><field>At__c</field><operator>NotEqualTo</operator><value><elementReference>$Record.CreatedDate</elementReference></value></filters>`, "abcs"},
			{"OtherUser", `<filters><field>Who__c</field><operator>NotEqualTo</operator><value><elementReference>$Record.CreatedById</elementReference></value></filters>`, "abcs"},
			{"Later", `<filters><field>At__c</field><operator>EqualTo</operator><value><elementReference>$Record.At__c</elementReference></value></filters>`, "bs"},
			{"Filled", `<filters><field>Note__c</field><operator>EqualTo</operator><value><elementReference>$Record.Who__r.LastName</elementReference></value></filters>`, "b"},
			{"Empty", `<filters><field>Note__c</field><operator>NotEqualTo</operator><value><elementReference>$Record.Who__r.Department</elementReference></value></filters>`, "ab"},
		} {
			mode := kind + c.name
			unreadFilterFlow(files, mode, kind, "Name", "EqualTo", `<stringValue>none</stringValue>`)
			path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
			files[path] = strings.NewReplacer(`<filters><field>Name</field><operator>EqualTo</operator><value><stringValue>none</stringValue></value></filters>`, `<filters><field>Group__c</field><operator>EqualTo</operator><value><stringValue>g</stringValue></value></filters>`+c.filters,
				`<object>Rb__c</object><recordTriggerType>`, `<object>Rp__c</object><recordTriggerType>`).Replace(files[path])
			if kind == "Delete" && (c.name == "Filled" || c.name == "Empty") {
				// A field of a parent as the value has no certain origin: 0.5.4 answers, and
				// its Delete Records had no comparison for it.
				calls += fmt.Sprintf("System.assertEquals('', gone('%s'), '%s ' + fault); System.assert(fault != null && fault.contains('unsupported criteria'), '%s ' + fault); ", mode, mode, mode)
				continue
			}
			calls += fmt.Sprintf("System.assertEquals('%s', gone('%s'), '%s ' + fault); ", c.gone, mode, mode)
		}
		methods += "    @IsTest static void alike" + kind + "() { " + calls + "}\n"
	}
	summaryField(files, "Rp__c", "Mode__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rp__c", "Day__c", `<type>Date</type>`)
	summaryField(files, "Rp__c", "At__c", `<type>DateTime</type>`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static String fault;
    static String gone(String mode) {
        Savepoint p = Database.setSavepoint(); Id who = [SELECT Id FROM User WHERE LastName = 'Second'].Id;
        insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x', Group__c='g', Day__c=System.now().dateGmt()), new Rp__c(Name='b', Note__c='Second', Group__c='g', Day__c=Date.newInstance(2020, 1, 1), At__c=Datetime.newInstanceGmt(2020, 1, 1, 10, 0, 0)), new Rp__c(Name='c', Group__c='g'), new Rp__c(Name='far', Note__c='x') };
        insert new Rp__c(Name='s', Group__c='g', Who__c=who, Mode__c=mode, At__c=Datetime.newInstanceGmt(2020, 1, 1, 10, 0, 0)); fault = null; for (Rg__c l : [SELECT Text__c FROM Rg__c]) fault = l.Text__c;
        Set<String> left = new Set<String>(); for (Rp__c r : [SELECT Name, Note__c FROM Rp__c]) if (r.Note__c != 'new') left.add(r.Name);
        String gone = ''; for (String n : new List<String>{ 'a', 'b', 'c', 's', 'far' }) if (!left.contains(n)) gone += n; Database.rollback(p); return gone;
    }
    @TestSetup static void users() { insert new User(LastName='Second', Alias='second', Email='second@example.com', Username='second@example.com.flowfilter', ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US'); }
`+methods+`}`)
	checkSummaryCases(t, files, 3)
}

// The refusal holds at each moment at which a flow runs: before and after a save, before
// a delete, and for an event. A value that Glade reads works at the same moments.
func TestUnreadFilterValuesFailAtEachMoment(t *testing.T) {
	files := unreadFilterFiles()
	files[summaryRoot+"objects/Ev__e/Ev__e.object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Ev</label><pluralLabel>Evs</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`
	summaryField(files, "Ev__e", "Mode__c", `<length>80</length><type>Text</type>`)
	body, want := "", map[string]string{}
	for moment, start := range map[string]string{
		"Before": `<object>Rb__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordBeforeSave</triggerType>`,
		"After":  `<object>Rb__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType>`,
		"Gone":   `<object>Rb__c</object><recordTriggerType>Delete</recordTriggerType><triggerType>RecordBeforeDelete</triggerType>`,
		"Event":  `<object>Ev__e</object><triggerType>PlatformEvent</triggerType>`,
	} {
		for form, value := range map[string]string{"Read": `<stringValue>x</stringValue>`, "Label": `<elementReference>$Label.Here</elementReference>`} {
			mode := moment + form
			tag, extra := "recordUpdates", `<inputAssignments><field>Note__c</field><value><stringValue>new</stringValue></value></inputAssignments>`
			if moment == "Before" {
				tag, extra = "recordLookups", `<getFirstRecordOnly>false</getFirstRecordOnly><storeOutputAutomatically>true</storeOutputAutomatically>`
			}
			files[summaryRoot+"flows/F"+mode+".flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>F` + mode + `</label><processType>AutoLaunchedFlow</processType><` + tag + `><name>Do</name><label>Do</label>` + flowAt +
				`<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>Contains</operator><value>` + value + `</value></filters>` + extra + `<object>Rp__c</object></` + tag + `><start>` + flowAt + `<connector><targetReference>Do</targetReference></connector><filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>` + mode + `</stringValue></value></filters>` + start + `</start><status>Active</status></Flow>`
			run := map[string]string{
				"Before": "insert new Rb__c(Name='x', Mode__c='" + mode + "');",
				"After":  "Rb__c r = new Rb__c(Name='x'); insert r; r.Mode__c = '" + mode + "'; update r;",
				"Gone":   "Rb__c r = new Rb__c(Name='x', Mode__c='" + mode + "'); insert r; delete r;",
				"Event":  "Test.startTest(); EventBus.publish(new Ev__e(Mode__c='" + mode + "')); Test.stopTest();",
			}[moment]
			note := "new"
			if moment == "Before" {
				note = "x"
			}
			body += "    @IsTest static void " + mode + "() { insert new Rp__c(Name='a', Note__c='x'); " + run + " System.assertEquals('" + note + "', [SELECT Note__c FROM Rp__c].Note__c); }\n"
			want[mode] = map[string]string{"Read": "", "Label": "of flow F" + mode + " filters by $Label.Here, which Glade cannot read"}[form]
		}
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", "@IsTest private class RpTest {\n"+body+"}")
	seen := 0
	for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
		for _, row := range suite.Cases {
			seen++
			text := ""
			if row.Problem != nil {
				text = row.Problem.Message
			}
			if expected := want[row.MethodName]; expected == "" && text != "" || !strings.Contains(text, expected) {
				t.Errorf("%s: %q", row.MethodName, text)
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d cases", seen)
	}
}

// The filter of an update of $Record with a value from the record or a variable, for each
// operator. The answers for a null and for text are captured with other elements
// (NATIVE flow-filter-operators istest 50.0 62.0 67.0 68.0).
func TestRecordUpdateFilterReadsEachOperator(t *testing.T) {
	files := unreadFilterFiles()
	for _, field := range []string{"Amount__c", "Minimum__c"} {
		summaryField(files, "Rb__c", field, `<precision>8</precision><scale>1</scale><type>Number</type>`)
	}
	for _, field := range []string{"Mine__c", "Part__c", "Done__c"} {
		summaryField(files, "Rb__c", field, `<length>80</length><type>Text</type>`)
	}
	flag := func(name, value string) string {
		return `<variables><name>` + name + `</name><dataType>Boolean</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput>` + value + `</variables>`
	}
	calls := ""
	for _, c := range []struct{ name, field, op, value, row, want string }{
		{"More", "Amount__c", "GreaterThan", "$Record.Minimum__c", "Amount__c=10, Minimum__c=5", "yes"},
		{"NotMore", "Amount__c", "GreaterThan", "$Record.Minimum__c", "Amount__c=5, Minimum__c=5", "null"},
		{"AtLeast", "Amount__c", "GreaterThanOrEqualTo", "$Record.Minimum__c", "Amount__c=5, Minimum__c=5", "yes"},
		{"Less", "Amount__c", "LessThan", "$Record.Minimum__c", "Amount__c=-1, Minimum__c=5", "yes"},
		{"LessNone", "Amount__c", "LessThan", "$Record.Minimum__c", "Minimum__c=5", "yes"}, // No row on the list: the condition counts as met, as in 0.5.4.
		{"Starts", "Mine__c", "StartsWith", "$Record.Part__c", "Mine__c='abc', Part__c='AB'", "yes"},
		{"StartsNot", "Mine__c", "StartsWith", "$Record.Part__c", "Mine__c='abc', Part__c='b'", "null"},
		{"Ends", "Mine__c", "EndsWith", "$Record.Part__c", "Mine__c='abc', Part__c='bc'", "yes"},
		{"NullOff", "Mine__c", "IsNull", "off", "Mine__c='abc'", "yes"},
		{"NullOffEmpty", "Mine__c", "IsNull", "off", "Part__c='x'", "yes"}, // No row on the list for Is Null with a variable: as in 0.5.4.
		{"NullOn", "Mine__c", "IsNull", "on", "Part__c='x'", "yes"},
		{"NullOnFull", "Mine__c", "IsNull", "on", "Mine__c='abc'", "yes"}, // The same.
	} {
		orderedFlow(files, "F"+c.name, "Rb__c", "RecordAfterSave", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+`<filterLogic>and</filterLogic><filters><field>`+c.field+`</field><operator>`+c.op+`</operator><value><elementReference>`+c.value+`</elementReference></value></filters><inputAssignments><field>Done__c</field><value><stringValue>yes</stringValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`+flag("off", `<value><booleanValue>false</booleanValue></value>`)+flag("on", `<value><booleanValue>true</booleanValue></value>`), 1)
		path := summaryRoot + "flows/F" + c.name + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+c.name+`</stringValue></value></filters><object>Rb__c</object><recordTriggerType>`, 1)
		calls += fmt.Sprintf("    @IsTest static void %s() { insert new Rb__c(Name='x', Mode__c='%s', %s); System.assertEquals('%s', '' + [SELECT Done__c FROM Rb__c].Done__c); }\n", c.name, c.name, c.row, c.want)
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", "@IsTest private class RpTest {\n"+calls+"}")
	checkSummaryCases(t, files, 12)
}

// A review of the first repair: a value that Glade reads must not be refused or mistaken,
// and the refusal comes before the first write.
func TestUnreadValuesReviewCases(t *testing.T) {
	files := unreadFilterFiles()
	summaryField(files, "Rb__c", "Who__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>User</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><type>Lookup</type>`)
	summaryField(files, "Rb__c", "Mine__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rb__c", "Mine__c", `<length>255</length><type>Text</type>`)
	summaryField(files, "Rb__c", "Other__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rb__c", "Size__c", `<precision>8</precision><scale>1</scale><type>Number</type>`)
	summaryField(files, "Rp__c", "Size__c", `<precision>8</precision><scale>1</scale><type>Number</type>`)
	mode := func(name, first, body string) {
		orderedFlow(files, "F"+name, "Rb__c", "RecordAfterSave", first, body, 1)
		path := summaryRoot + "flows/F" + name + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+name+`</stringValue></value></filters><object>Rb__c</object><recordTriggerType>`, 1)
	}
	text := func(name, value string) string {
		return `<variables><name>` + name + `</name><dataType>String</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>false</isOutput>` + value + `</variables>`
	}
	filter := func(field, op, value string) string {
		return `<filterLogic>and</filterLogic><filters><field>` + field + `</field><operator>` + op + `</operator><value><elementReference>` + value + `</elementReference></value></filters>`
	}
	write := func(field, value string) string {
		return `<inputAssignments><field>` + field + `</field><value>` + value + `</value></inputAssignments>`
	}
	label, given := `<elementReference>$Label.Here</elementReference>`, `<stringValue>new</stringValue>`
	mode("Manager", "Do", `<recordLookups><name>Do</name><label>Do</label>`+flowAt+`<connector><targetReference>Note</targetReference></connector>`+filter("Id", "EqualTo", "$Record.Who__r.ManagerId")+`<getFirstRecordOnly>true</getFirstRecordOnly><object>User</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><recordUpdates><name>Note</name><label>Note</label>`+flowAt+write("Mine__c", `<elementReference>Do.LastName</elementReference>`)+`<inputReference>$Record</inputReference></recordUpdates>`)
	for _, object := range []string{"Rb__c", "Rp__c"} {
		summaryField(files, object, "Key__c", `<precision>18</precision><scale>0</scale><type>Number</type>`)
	}
	mode("Large", "Do", `<recordDeletes><name>Do</name><label>Do</label>`+flowAt+filter("Key__c", "EqualTo", "$Record.Key__c")+`<object>Rp__c</object></recordDeletes>`)
	mode("Given", "Do", `<subflows><name>Do</name><label>Do</label>`+flowAt+`<flowName>Blank</flowName><inputAssignments><name>key</name><value><elementReference>$Record.Mine__c</elementReference></value></inputAssignments></subflows>`)
	mode("Deep", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Note__c", "NotEqualTo", "$Record.Who__r.Manager.Department")+write("Note__c", given)+`<object>Rp__c</object></recordUpdates>`)
	mode("Equals", "Do", `<recordDeletes><name>Do</name><label>Do</label>`+flowAt+filter("Size__c", "NotEqualTo", "$Record.Size__c")+`<object>Rp__c</object></recordDeletes>`)
	mode("Fault", "Do", `<recordDeletes><name>Do</name><label>Do</label>`+flowAt+`<faultConnector><targetReference>Log</targetReference></faultConnector>`+filter("Note__c", "Contains", "$Label.Here")+`<object>Rp__c</object></recordDeletes><subflows><name>Log</name><label>Log</label>`+flowAt+`<connector><targetReference>Note</targetReference></connector><flowName>LogError</flowName><inputAssignments><name>key</name><value><elementReference>$Flow.FaultMessage</elementReference></value></inputAssignments></subflows><recordUpdates><name>Note</name><label>Note</label>`+flowAt+write("Mine__c", `<elementReference>$Flow.FaultMessage</elementReference>`)+`<inputReference>$Record</inputReference></recordUpdates>`)
	mode("Formula", "Do", `<subflows><name>Do</name><label>Do</label>`+flowAt+`<flowName>Child</flowName><inputAssignments><name>key</name><value><elementReference>made</elementReference></value></inputAssignments></subflows><formulas><name>made</name><dataType>String</dataType><expression>{!$Record.Mine__c} &amp; "y"</expression></formulas>`)
	summaryField(files, "Rb__c", "Calc__c", `<formula>Size__c * 2</formula><precision>8</precision><scale>1</scale><type>Number</type>`)
	summaryField(files, "Rp__c", "Calc__c", `<formula>Size__c * 2</formula><precision>8</precision><scale>1</scale><type>Number</type>`)
	mode("ParentCalc", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Size__c", "NotEqualTo", "$Record.Parent__r.Calc__c")+write("Note__c", given)+`<object>Rp__c</object></recordUpdates>`)
	mode("OwnCalc", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Size__c", "GreaterThan", "$Record.Calc__c")+write("Note__c", given)+`<object>Rp__c</object></recordUpdates>`)
	mode("CopiedCalc", "Set", `<assignments><name>Set</name><label>Set</label>`+flowAt+`<connector><targetReference>Do</targetReference></connector><assignmentItems><assignToReference>copy</assignToReference><operator>Assign</operator><value><elementReference>$Record.Calc__c</elementReference></value></assignmentItems></assignments><recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Size__c", "GreaterThan", "copy")+write("Note__c", given)+`<object>Rp__c</object></recordUpdates><variables><name>copy</name><dataType>Number</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><scale>1</scale></variables>`)
	mode("Person", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Name", "EqualTo", "$User.LastName")+write("Note__c", `<elementReference>$User.Department</elementReference>`)+`<object>Rp__c</object></recordUpdates>`)
	mode("Cleared", "Get", `<recordLookups><name>Get</name><label>Get</label>`+flowAt+`<assignNullValuesIfNoRecordsFound>true</assignNullValuesIfNoRecordsFound><connector><targetReference>Do</targetReference></connector>`+filter("Name", "EqualTo", "$Record.Mine__c")+`<object>Rp__c</object><outputAssignments><assignToReference>key</assignToReference><field>Note__c</field></outputAssignments></recordLookups><recordDeletes><name>Do</name><label>Do</label>`+flowAt+filter("OwnerId", "EqualTo", "key")+`<object>Rp__c</object></recordDeletes>`+text("key", `<value><elementReference>$User.Id</elementReference></value>`))
	mode("Copied", "Set", `<assignments><name>Set</name><label>Set</label>`+flowAt+`<connector><targetReference>Do</targetReference></connector><assignmentItems><assignToReference>copy</assignToReference><operator>Assign</operator><value><elementReference>$Record.Calc__c</elementReference></value></assignmentItems></assignments><recordUpdates><name>Do</name><label>Do</label>`+flowAt+write("Size__c", `<elementReference>copy</elementReference>`)+`<inputReference>$Record</inputReference></recordUpdates><variables><name>copy</name><dataType>Number</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><scale>1</scale></variables>`)
	mode("SameTime", "Do", `<recordDeletes><name>Do</name><label>Do</label>`+flowAt+filter("CreatedDate", "NotEqualTo", "$Record.CreatedDate")+`<object>Rb__c</object></recordDeletes>`)
	mode("OwnName", "Do", `<recordDeletes><name>Do</name><label>Do</label>`+flowAt+filter("OwnerId", "EqualTo", "CreatedById")+`<object>Rp__c</object></recordDeletes>`+text("CreatedById", ""))
	mode("WriteOwner", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Name", "EqualTo", "$Record.Name")+write("Note__c", `<elementReference>$Record.Owner.Name</elementReference>`)+`<object>Rp__c</object></recordUpdates>`)
	mode("Second", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+`<faultConnector><targetReference>Copy</targetReference></faultConnector>`+write("Mine__c", given)+write("Other__c", label)+`<inputReference>$Record</inputReference></recordUpdates><recordCreates><name>Copy</name><label>Copy</label>`+flowAt+write("Name", `<stringValue>copy</stringValue>`)+write("Text__c", `<elementReference>$Record.Mine__c</elementReference>`)+`<object>Rg__c</object></recordCreates>`)
	started := func(name, first, body string) {
		files[summaryRoot+"flows/"+name+".flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>` + body + `<start>` + flowAt + `<connector><targetReference>` + first + `</targetReference></connector></start><status>Active</status></Flow>`
	}
	started("Blank", "Do", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+filter("Note__c", "EqualTo", "key")+write("Note__c", given)+`<object>Rp__c</object></recordUpdates>`+text("key", `<value>`+label+`</value>`))
	started("Child", "Do", `<recordDeletes><name>Do</name><label>Do</label>`+flowAt+filter("Note__c", "Contains", "key")+`<object>Rp__c</object></recordDeletes>`+text("key", ""))
	started("LogError", "Do", `<recordCreates><name>Do</name><label>Do</label>`+flowAt+write("Name", `<stringValue>log</stringValue>`)+write("Text__c", `<elementReference>key</elementReference>`)+`<object>Rg__c</object></recordCreates>`+text("key", ""))
	started("Passes", "Do", `<subflows><name>Do</name><label>Do</label>`+flowAt+`<flowName>Child</flowName><inputAssignments><name>key</name><value><elementReference>$User.Email</elementReference></value></inputAssignments></subflows>`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static User person(String name, Id manager) { return new User(LastName=name, ManagerId=manager, Alias=name.left(8), Email=name + '@example.com', Username=name + '@example.com.flowfilter', ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US'); }
    @IsTest static void Manager() { User chief = person('Chief', null); insert chief; User who = person('Second', chief.Id); insert who; System.runAs(new User(Id=UserInfo.getUserId())) { insert new Rb__c(Name='x', Mode__c='Manager', Who__c=who.Id); } System.assertEquals('Chief', [SELECT Mine__c FROM Rb__c].Mine__c); }
    @IsTest static void OwnCalc() { insert new List<Rp__c>{ new Rp__c(Name='a', Size__c=6), new Rp__c(Name='b', Size__c=20), new Rp__c(Name='c') }; insert new Rb__c(Name='x', Mode__c='OwnCalc', Size__c=5); System.assertEquals('b', [SELECT Name FROM Rp__c WHERE Note__c = 'new'].Name); }
    @IsTest static void CopiedCalc() { insert new List<Rp__c>{ new Rp__c(Name='a', Size__c=6), new Rp__c(Name='b', Size__c=20), new Rp__c(Name='c') }; insert new Rb__c(Name='x', Mode__c='CopiedCalc', Size__c=5); System.assertEquals('b', [SELECT Name FROM Rp__c WHERE Note__c = 'new'].Name); }
    @IsTest static void Person() { User who = person('Second', null); who.Department = 'Sales'; insert who; System.runAs(who) { insert new List<Rp__c>{ new Rp__c(Name='Second', Note__c='old'), new Rp__c(Name='b', Note__c='old') }; insert new Rb__c(Name='x', Mode__c='Person'); System.assertEquals('Sales', [SELECT Note__c FROM Rp__c WHERE Name = 'Second'].Note__c); System.assertEquals('old', [SELECT Note__c FROM Rp__c WHERE Name = 'b'].Note__c); } }
    @IsTest static void Cleared() { insert new Rp__c(Name='a'); insert new Rb__c(Name='x', Mode__c='Cleared', Mine__c='nobody'); System.assertEquals(1, [SELECT COUNT() FROM Rp__c]); }
    @IsTest static void ParentCalc() { Rp__c up = new Rp__c(Name='up', Size__c=5); insert up; insert new Rp__c(Name='a', Size__c=10); insert new Rb__c(Name='x', Mode__c='ParentCalc', Parent__c=up.Id); System.assertEquals(null, [SELECT Note__c FROM Rp__c WHERE Name = 'a'].Note__c); System.assertEquals('new', [SELECT Note__c FROM Rp__c WHERE Name = 'up'].Note__c); }
    // The value or an error, never an empty field.
    @IsTest static void Copied() { insert new Rb__c(Name='x', Mode__c='Copied', Size__c=5); System.assertNotEquals(null, [SELECT Size__c FROM Rb__c].Size__c); }
    @IsTest static void Deep() { User who = person('Second', null); insert who; System.runAs(new User(Id=UserInfo.getUserId())) { insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b') }; insert new Rb__c(Name='x', Mode__c='Deep', Who__c=who.Id); } System.assertEquals('new', [SELECT Note__c FROM Rp__c WHERE Name = 'a'].Note__c); System.assertEquals(null, [SELECT Note__c FROM Rp__c WHERE Name = 'b'].Note__c); }
    @IsTest static void Equals() { insert new List<Rp__c>{ new Rp__c(Name='a', Size__c=5), new Rp__c(Name='b', Size__c=5.5) }; insert new Rb__c(Name='x', Mode__c='Equals', Size__c=5); System.assertEquals('a', [SELECT Name FROM Rp__c].Name); }
    @IsTest static void Fault() { insert new Rp__c(Name='a', Note__c='x'); insert new Rb__c(Name='x', Mode__c='Fault', Mine__c='old'); System.assert([SELECT Text__c FROM Rg__c].Text__c.contains('$Label.Here')); System.assert([SELECT Mine__c FROM Rb__c].Mine__c.contains('$Label.Here')); System.assertEquals(1, [SELECT COUNT() FROM Rp__c]); }
    @IsTest static void Formula() { insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='xy'), new Rp__c(Name='b', Note__c='z') }; insert new Rb__c(Name='x', Mode__c='Formula', Mine__c='x'); System.assertEquals('b', [SELECT Name FROM Rp__c].Name); }
    @IsTest static void SameTime() { Rb__c old = new Rb__c(Name='old'); insert old; Test.setCreatedDate(old.Id, Datetime.newInstance(2020, 1, 1)); insert new Rb__c(Name='x', Mode__c='SameTime'); System.assertEquals('x', [SELECT Name FROM Rb__c].Name); }
    @IsTest static void OwnName() { insert new Rp__c(Name='a'); insert new Rb__c(Name='x', Mode__c='OwnName'); System.assertEquals(1, [SELECT COUNT() FROM Rp__c]); }
    @IsTest static void Second() { insert new Rb__c(Name='x', Mode__c='Second', Mine__c='old', Other__c='old'); System.assertEquals('old', [SELECT Text__c FROM Rg__c].Text__c); }
    @IsTest static void WriteOwner() { User who = person('Second', null); insert who; System.runAs(new User(Id=UserInfo.getUserId())) { insert new Rp__c(Name='x', Note__c='old'); insert new Rb__c(Name='x', Mode__c='WriteOwner', OwnerId=who.Id); } System.assertEquals('Second', [SELECT Note__c FROM Rp__c].Note__c); }
    @IsTest static void Given() { insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b') }; insert new Rb__c(Name='x', Mode__c='Given'); System.assertEquals('new', [SELECT Note__c FROM Rp__c WHERE Name = 'b'].Note__c); System.assertEquals('x', [SELECT Note__c FROM Rp__c WHERE Name = 'a'].Note__c); }
    @IsTest static void Large() { insert new List<Rp__c>{ new Rp__c(Name='a', Key__c=9007199254740992L), new Rp__c(Name='b', Key__c=9007199254740993L) }; insert new Rb__c(Name='x', Mode__c='Large', Key__c=9007199254740992L); System.assertEquals('b', [SELECT Name FROM Rp__c].Name); }
    @IsTest static void Blank() { insert new Rp__c(Name='a'); Flow.Interview.createInterview('Blank', new Map<String, Object>()).start(); }
    @IsTest static void Passes() { String mail = UserInfo.getUserEmail(); insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b', Note__c=mail) }; Flow.Interview.createInterview('Passes', new Map<String, Object>()).start(); if (mail != null) System.assertEquals('a', [SELECT Name FROM Rp__c].Name); }
}`)
	// CopiedCalc and ParentCalc compare with a calculated field behind an Assignment and
	// with a field of a parent: no certain origin, so 0.5.4 answers, and its Update
	// Records had no such comparison.
	want := map[string]string{"OwnCalc": "", "CopiedCalc": "unsupported criteria", "Person": "", "Cleared": "", "Copied": "", "ParentCalc": "unsupported criteria", "Deep": "", "Equals": "", "Fault": "", "Formula": "", "Manager": "", "SameTime": "", "OwnName": "", "Second": "", "WriteOwner": "", "Given": "", "Large": "", "Blank": "$Label.Here (the default of key), which Glade cannot read", "Passes": ""}
	seen := 0
	for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
		for _, row := range suite.Cases {
			seen++
			text := ""
			if row.Problem != nil {
				text = row.Problem.Message
			}
			if expected := want[row.MethodName]; expected == "" && text != "" && !(row.MethodName == "Copied" && strings.Contains(text, "unsupported")) || !strings.Contains(text, expected) {
				t.Errorf("%s: %q", row.MethodName, text)
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d cases", seen)
	}
}

// Ordinary flows on insert, update and delete and on a fault path, with references that
// are empty or absent there. The save must succeed: only a value that Glade never reads
// is refused.
func TestOrdinaryFlowsWithEmptyReferencesSave(t *testing.T) {
	files := unreadFilterFiles()
	summaryField(files, "Rb__c", "Who__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>User</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><type>Lookup</type>`)
	summaryField(files, "Rb__c", "Mine__c", `<length>80</length><type>Text</type>`)
	for _, field := range [][2]string{{"Rb__c", "Set__c"}, {"Rg__c", "Text__c"}} {
		summaryField(files, field[0], field[1], `<length>32768</length><type>LongTextArea</type><visibleLines>3</visibleLines>`)
	}
	summaryField(files, "Rp__c", "Size__c", `<precision>8</precision><scale>1</scale><type>Number</type>`)
	element := func(tag, name, next, body string) string {
		return `<` + tag + `><name>` + name + `</name><label>` + name + `</label>` + flowAt + `<connector><targetReference>` + next + `</targetReference></connector>` + body + `</` + tag + `>`
	}
	filter := func(field, op, value string) string {
		return `<filterLogic>and</filterLogic><filters><field>` + field + `</field><operator>` + op + `</operator><value><elementReference>` + value + `</elementReference></value></filters>`
	}
	write := func(field, value string) string {
		return `<inputAssignments><field>` + field + `</field><value>` + value + `</value></inputAssignments>`
	}
	text := `<variables><name>none</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables>`
	files[summaryRoot+"flows/Child.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>Child</label><processType>AutoLaunchedFlow</processType><recordCreates><name>Make</name><label>Make</label>` + flowAt + write("Name", `<stringValue>log</stringValue>`) + write("Text__c", `<elementReference>key</elementReference>`) + `<object>Rg__c</object></recordCreates><variables><name>key</name><dataType>String</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>false</isOutput></variables><start>` + flowAt + `<connector><targetReference>Make</targetReference></connector></start><status>Active</status></Flow>`
	methods, n := "", 0
	refusedAsBefore := map[string]bool{"PlainDelete4": true, "PlainCreate5": true, "PlainUpdate5": true, "PlainDelete5": true, "PlainDelete6": true, "PlainCreate7": true, "PlainUpdate7": true,
		"PlainDelete7": true, "PlainDelete8": true, "PlainCreate9": true, "PlainUpdate9": true, "PlainDelete9": true, "PlainCreate11": true, "PlainUpdate11": true}
	for i, reference := range []string{"$Record__Prior.Mine__c", "$Record__Prior.Who__c", "$Flow.FaultMessage", "$Record.Mine__c", "$Record.Who__r.Department", "$Record.Who__r.ManagerId", "$Record.Who__r.Manager.Department", "$Record.Owner.Department", "$Record.Parent__r.Note__c", "$Record.Parent__r.Size__c", "Got.Note__c", "Got.Owner.Department", "Each.Mine__c", "none"} {
		for _, moment := range []string{"Create", "Update", "Delete"} {
			name := fmt.Sprintf("Plain%s%d", moment, i)
			value := `<elementReference>` + reference + `</elementReference>`
			all := `<getFirstRecordOnly>false</getFirstRecordOnly>`
			body := element("recordLookups", "Got", "All", filter("Name", "EqualTo", "none")+`<getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) +
				element("recordLookups", "All", "Each", filter("Id", "EqualTo", "$Record.Id")+all+`<object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) +
				`<loops><name>Each</name><label>Each</label>` + flowAt + `<collectionReference>All</collectionReference><iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>Find</targetReference></nextValueConnector></loops>` +
				element("recordLookups", "Find", "Same", filter("Note__c", "NotEqualTo", reference)+all+`<object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) +
				element("recordLookups", "Same", "Mark", filter("Note__c", "EqualTo", reference)+all+`<object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) +
				element("recordUpdates", "Mark", "Tell", filter("Note__c", "NotEqualTo", reference)+write("Note__c", value)+`<object>Rp__c</object>`) +
				element("subflows", "Tell", "Bad", `<flowName>Child</flowName><inputAssignments><name>key</name><value>`+value+`</value></inputAssignments>`)
			if moment == "Delete" {
				// A flow before a delete has updates only in this release.
				if strings.HasPrefix(reference, "Got.") || strings.HasPrefix(reference, "Each.") {
					continue
				}
				body = element("recordUpdates", "Mark", "Bad", filter("Note__c", "NotEqualTo", reference)+write("Note__c", value)+`<object>Rp__c</object>`) +
					`<recordUpdates><name>Bad</name><label>Bad</label>` + flowAt + filter("Name", "NotEqualTo", reference) + write("Note__c", `<stringValue>new</stringValue>`) + `<object>Rp__c</object></recordUpdates>` + text
				orderedFlow(files, "F"+name, "Rb__c", "RecordBeforeDelete", "Mark", body, 1)
			} else {
				// The element before this one fails, and its fault path uses the reference.
				body += element("recordCreates", "Bad", "Each", `<faultConnector><targetReference>Log</targetReference></faultConnector>`+write("Name", `<stringValue>bad</stringValue>`)+write("Text__c", `<stringValue>refused</stringValue>`)+`<object>Rg__c</object>`) +
					element("subflows", "Log", "Own", `<flowName>Child</flowName><inputAssignments><name>key</name><value>`+value+`</value></inputAssignments>`) +
					element("recordUpdates", "Own", "Each", filter("Name", "NotEqualTo", reference)+write("Set__c", value)+`<inputReference>$Record</inputReference>`) + text
				orderedFlow(files, "F"+name, "Rb__c", "RecordAfterSave", "Got", body, 1)
			}
			path := summaryRoot + "flows/F" + name + ".flow-meta.xml"
			files[path] = strings.Replace(files[path], `<recordTriggerType>Create</recordTriggerType>`, `<recordTriggerType>CreateAndUpdate</recordTriggerType>`, 1)
			files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+name+`</stringValue></value></filters><object>Rb__c</object><recordTriggerType>`, 1)
			run := map[string]string{"Create": "", "Update": " r.Mine__c = null; update r;", "Delete": " delete r;"}[moment]
			mode := name
			if moment == "Update" {
				mode, run = "none", " r.Mode__c = '"+name+"'; update r;"
			}
			call := "insert new Rp__c(Name='a', Note__c='x'); Rb__c r = new Rb__c(Name='x', Mode__c='" + mode + "'); insert r;" + run + " System.assertEquals(1, [SELECT COUNT() FROM Rp__c]);"
			if refusedAsBefore[name] && moment == "Delete" {
				// A field of a parent as the value of a filter has no certain origin: 0.5.4
				// answers, and it had no comparison for this filter. On create and update
				// the error ends the test method; it is checked below.
				call = "try { " + call + " System.assert(false, 'saved'); } catch (Exception e) { System.assert(e.getMessage().contains('unsupported criteria'), e.getMessage()); }"
			}
			methods += "    @IsTest static void " + name + "() { " + call + " }\n"
			n++
		}
	}
	saveRepairSource(files, "triggers/RgStop.trigger", "ApexTrigger", `trigger RgStop on Rg__c (before insert) { for (Rg__c l : Trigger.new) if (l.Name == 'bad') l.addError('refused'); }`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", "@IsTest private class RpTest {\n"+methods+"}")
	inBothTiers(t, func(t *testing.T) {
		index := newConformanceProjectCache(t).index(t, "62.0", files)
		seen := 0
		for _, suite := range Run(index, Options{NoDiskCache: true}).Suites {
			for _, row := range suite.Cases {
				seen++
				text := ""
				if row.Problem != nil {
					text = row.Problem.Message
				}
				if refused := refusedAsBefore[row.MethodName] && !strings.HasPrefix(row.MethodName, "PlainDelete"); refused != strings.Contains(text, "unsupported criteria") || !refused && text != "" {
					t.Errorf("%s: %q", row.MethodName, text)
				}
			}
		}
		if seen != n {
			t.Errorf("%d of %d cases", seen, n)
		}
	})
}

// What an Apex action returned is read when the flow stores it automatically. A value of a
// type that Glade does not keep is refused: it is not empty.
func TestFlowsReadTheFieldsThatAnActionReturns(t *testing.T) {
	files := unreadFilterFiles()
	saveRepairSource(files, "classes/RpInner.cls", "ApexClass", `public class RpInner { @AuraEnabled public String x; }`)
	saveRepairSource(files, "classes/RpAct.cls", "ApexClass", `public class RpAct {
    public class Res { @InvocableVariable public String out; @InvocableVariable public String none; @InvocableVariable public RpInner own; }
    @InvocableMethod public static List<Res> go(List<String> x) { if (x[0] == 'fail') throw new IllegalArgumentException('fail'); if (x[0] == 'null') return new List<Res>{ null }; List<Res> all = new List<Res>(); for (String s : x) { Res r = new Res(); r.out = s; r.own = new RpInner(); all.add(r); } return all; }
}`)
	methods := ""
	for _, c := range []struct{ kind, op, field, want, given string }{
		// Contains with a value that is read has no row on the list: 0.5.4 answers, and
		// finds no record.
		// The output of an action has no certain origin either.
		{"Delete", "Contains", "out", "ax by c", ""}, {"Delete", "NotEqualTo", "out", "ax by c", ""}, {"Update", "Contains", "out", "ax by c", ""}, {"Get", "NotEqualTo", "out", "ax by c", ""},
		{"Delete", "NotEqualTo", "none", "c", ""}, {"Delete", "NotEqualTo", "own", "ax by c", ""},
		// Without a result the value is empty: the action did not run. The same holds
		// for the item of a loop after it. An action that threw or returned no result
		// is in flow_value_review_test.go.
		//
		// NATIVE save-ends/action-null, flow 62.0.
		{"Update", "NotEqualTo", "out", "anew bnew c", "skip"}, {"Update", "NotEqualTo", "Name", "anew bnew c", "loop"},
		{"Update", "Contains", "out", "anew bnew c", "skip"}, {"Update", "Contains", "Name", "anew bnew c", "loop"},
	} {
		mode := "Act" + c.kind + c.op + c.field + c.given
		unreadFilterFlow(files, mode, c.kind, "Note__c", c.op, `<elementReference>Act.`+c.field+`</elementReference>`)
		path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], `<connector><targetReference>Do</targetReference></connector></assignments>`, `<connector><targetReference>Act</targetReference></connector></assignments><actionCalls><name>Act</name><label>Act</label>`+flowAt+`<connector><targetReference>Do</targetReference></connector><actionName>RpAct</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>x</name><value><elementReference>given</elementReference></value></inputParameters><nameSegment>RpAct</nameSegment><storeOutputAutomatically>true</storeOutputAutomatically></actionCalls>`, 1)
		switch c.given {
		case "fail", "null":
			files[path] = strings.Replace(files[path], `<name>x</name><value><elementReference>given</elementReference></value>`, `<name>x</name><value><stringValue>`+c.given+`</stringValue></value>`, 1)
			files[path] = strings.Replace(files[path], `<connector><targetReference>Do</targetReference></connector><actionName>`, `<connector><targetReference>Do</targetReference></connector><faultConnector><targetReference>Do</targetReference></faultConnector><actionName>`, 1)
		case "skip":
			files[path] = strings.Replace(files[path], `<connector><targetReference>Act</targetReference></connector></assignments>`, `<connector><targetReference>Do</targetReference></connector></assignments>`, 1)
		case "loop":
			files[path] = strings.NewReplacer(`<connector><targetReference>Act</targetReference></connector></assignments>`, `<connector><targetReference>All</targetReference></connector></assignments><recordLookups><name>All</name><label>All</label>`+flowAt+`<connector><targetReference>Each</targetReference></connector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>x</stringValue></value></filters><getFirstRecordOnly>false</getFirstRecordOnly><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><loops><name>Each</name><label>Each</label>`+flowAt+`<collectionReference>All</collectionReference><iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>In</targetReference></nextValueConnector><noMoreValuesConnector><targetReference>Do</targetReference></noMoreValuesConnector></loops><assignments><name>In</name><label>In</label>`+flowAt+`<assignmentItems><assignToReference>given</assignToReference><operator>Assign</operator><value><stringValue>i</stringValue></value></assignmentItems><connector><targetReference>Each</targetReference></connector></assignments>`, `<elementReference>Act.Name</elementReference>`, `<elementReference>Each.Name</elementReference>`).Replace(files[path])
		}
		methods += "    @IsTest static void " + mode + "() { System.assertEquals('" + c.want + "', save('" + mode + "')); }\n"
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static String save(String mode) {
        insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b', Note__c='y'), new Rp__c(Name='c') }; insert new Rb__c(Name='x', Mode__c=mode); List<String> left = new List<String>();
        for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c)); return String.join(left, ' ');
    }
`+methods+`}`)
	checkSummaryCases(t, files, 10)
}

// A path may end in the Id of its last record. Here it passes the contact of a person
// account, whose lookup is a standard field.
func TestFlowFiltersFollowAPathToThePersonContact(t *testing.T) {
	files := unreadFilterFiles()
	files[summaryRoot+"objects/PersonAccount/recordTypes/Individual.recordType-meta.xml"] = `<RecordType` + summaryNS + `<fullName>Individual</fullName><label>Individual</label><active>true</active></RecordType>`
	summaryField(files, "Rb__c", "Acct__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>Account</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><type>Lookup</type>`)
	summaryField(files, "Rp__c", "Cont__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>Contact</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><type>Lookup</type>`)
	methods := ""
	for _, c := range []struct{ kind, reference, want string }{
		// A path over two parents has no certain origin: 0.5.4 answers, and it found no
		// record by it.
		{"Get", "$Record.Acct__r.PersonContact.Id", "a b"}, {"Update", "$Record.Acct__r.PersonContact.Id", "a b"}, {"Delete", "$Record.Acct__r.PersonContact.Id", "a b"}, {"Get", "$Record.Acct__r.PersonContactId", "b"},
	} {
		mode := c.kind + map[bool]string{true: "Path", false: "Field"}[strings.HasSuffix(c.reference, ".Id")]
		unreadFilterFlow(files, mode, c.kind, "Cont__c", "EqualTo", `<elementReference>`+c.reference+`</elementReference>`)
		methods += "    @IsTest static void " + mode + "() { System.assertEquals('" + c.want + "', save('" + mode + "')); }\n"
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static String save(String mode) {
        Id person = [SELECT Id FROM RecordType WHERE SobjectType = 'Account' AND DeveloperName = 'Individual'].Id;
        Account a = new Account(FirstName='Ada', LastName='First', RecordTypeId=person); insert a;
        Id c = [SELECT PersonContactId FROM Account WHERE Id = :a.Id].PersonContactId; System.assertNotEquals(null, c);
        insert new List<Rp__c>{ new Rp__c(Name='a', Cont__c=c), new Rp__c(Name='b') }; insert new Rb__c(Name='x', Mode__c=mode, Acct__c=a.Id);
        List<String> left = new List<String>(); for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c)); return String.join(left, ' ');
    }
`+methods+`}`)
	checkSummaryCases(t, files, 4)
}

func unreadFilterFiles() map[string]string {
	files := saveRepairFiles()
	delete(files, summaryRoot+"objects/Rg__c/fields/P__c.field-meta.xml")
	delete(files, summaryRoot+"objects/Rb__c/fields/Line__c.field-meta.xml")
	files[summaryRoot+"objects/Rg__c/Rg__c.object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", "Rg__c")
	summaryField(files, "Rg__c", "Text__c", `<length>255</length><type>Text</type>`)
	summaryField(files, "Rb__c", "Mode__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rp__c", "Note__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rp__c", "Box__c", `<defaultValue>false</defaultValue><type>Checkbox</type>`)
	files[summaryRoot+"labels/CustomLabels.labels-meta.xml"] = `<CustomLabels` + summaryNS + `<labels><fullName>Here</fullName><language>en_US</language><protected>false</protected><shortDescription>Here</shortDescription><value>q</value></labels></CustomLabels>`
	files[summaryRoot+"objects/Conf__c/Conf__c.object-meta.xml"] = `<CustomObject` + summaryNS + `<customSettingsType>Hierarchy</customSettingsType><label>Conf</label><visibility>Public</visibility></CustomObject>`
	summaryField(files, "Conf__c", "Text__c", `<length>80</length><type>Text</type>`)
	return files
}

// unreadFilterFlow adds a flow after the insert of an Rb__c with this Mode__c. Its
// element has one filter, and a fault path that stores the error.
func unreadFilterFlow(files map[string]string, mode, kind, field, op, value string) {
	tag, set := "recordDeletes", ""
	if kind == "Update" {
		tag, set = "recordUpdates", `<inputAssignments><field>Note__c</field><value><stringValue>new</stringValue></value></inputAssignments>`
	}
	then := ""
	if kind == "Get" {
		tag, set = "recordLookups", `<getFirstRecordOnly>false</getFirstRecordOnly><storeOutputAutomatically>true</storeOutputAutomatically><connector><targetReference>Drop</targetReference></connector>`
		then = `<recordDeletes><name>Drop</name><label>Drop</label>` + flowAt + `<inputReference>Do</inputReference></recordDeletes>`
	}
	text := func(name string) string {
		return `<variables><name>` + name + `</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables>`
	}
	body := `<assignments><name>Set</name><label>Set</label>` + flowAt + `<assignmentItems><assignToReference>given</assignToReference><operator>Assign</operator><value><elementReference>$Record.Name</elementReference></value></assignmentItems><connector><targetReference>Do</targetReference></connector></assignments>` +
		`<` + tag + `><name>Do</name><label>Do</label>` + flowAt + `<faultConnector><targetReference>Tell</targetReference></faultConnector><filterLogic>and</filterLogic><filters><field>` + field + `</field><operator>` + op + `</operator><value>` + value + `</value></filters>` + set + `<object>Rp__c</object></` + tag + `>` + then +
		`<recordCreates><name>Tell</name><label>Tell</label>` + flowAt + `<inputAssignments><field>Name</field><value><stringValue>fault</stringValue></value></inputAssignments><inputAssignments><field>Text__c</field><value><elementReference>$Flow.FaultMessage</elementReference></value></inputAssignments><object>Rg__c</object></recordCreates>` +
		`<constants><name>fixed</name><dataType>String</dataType><value><stringValue>x</stringValue></value></constants>` + text("given") + text("none")
	orderedFlow(files, "F"+mode, "Rb__c", "RecordAfterSave", "Set", body, 1)
	path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
	files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+mode+`</stringValue></value></filters><object>Rb__c</object><recordTriggerType>`, 1)
}
