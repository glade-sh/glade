package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const flowActionInputs = "testdata/conformance/flow_action_inputs/"

// flowActionInputGaps are the captured rows that Glade answers differently for a
// reason outside the inputs of an action, by the names of the tests. A group
// without a difference fails the test, so that its line goes.
var flowActionInputGaps = map[string]string{
	"the fields that a record has loaded":                                  `_?(Account|AccountList)_(rec|coll)|Record_rec`,
	"the decimal places of a number from a field, a variable or a formula": `Decimal_(rec|var)|(Decimal|String)_(formula|formulaNumber|varNumber)(_n3)?$`,
	"a formula with an empty number":                                       `(Decimal|Double|Integer|Long)_formula_mix$`,
	"the default value of a DateTime variable in a started interview":      `auto\.w?(Datetime_var|String_varDateTime)$`,
	"$Flow.FaultMessage of an action that throws":                          `^FiTestfault\.fault_Id_(blank.*|litBad|number|text|varBad)$`,
	"the 15 characters of an Id before its first typed read":               `^Fk.*Id_(lit15|var15)|^FcInvoke\.c11$`,
	"the number of attempts of a partial save":                             `wId_idText_mix$`,
	"instanceof Id for any text of 18 characters":                          `String_(litDatetime|varDateTime)(_n3)?$`,
	"a wrong Id in a list of lists of Id":                                  `^FcInvoke\.c46$`,
	"the Java text of a value":                                             `^FcInvoke\.c(8|17|35)$`,
}

func flowActionInputGap(name string) string {
	for reason, pattern := range flowActionInputGaps {
		if regexp.MustCompile(pattern).MatchString(name) {
			return reason
		}
	}
	return ""
}

// The captures ran with four sets of classes, which name their flows apart.
var (
	flowActionInputKind    = map[string]string{"Fi": "", "Fj": "j", "Fk": "k", "Fq": "q"}
	flowActionInputStarted = map[string]string{"Fi": "Fa_", "Fj": "Fb_", "Fk": "Fx_", "Fq": "Fw_"}
)

func flowActionInputRows(t *testing.T, name string) [][]string {
	t.Helper()
	data, err := os.ReadFile(flowActionInputs + name)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for line := range strings.Lines(string(data)) {
		rows = append(rows, strings.Split(strings.TrimRight(line, "\r\n"), "\t"))
	}
	return rows[1:]
}

func flowActionInputFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	files[summaryRoot+"objects/FiTrig__c/FiTrig__c.object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><label>FiTrig</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>FiTrigs</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`
	for body, names := range map[string]string{
		`<length>100</length><type>Text</type>`:                        "Kind__c Txt__c IdTxt__c NumTxt__c NoTxt__c",
		`<precision>16</precision><scale>2</scale><type>Number</type>`: "Num__c NoNum__c",
		`<precision>16</precision><scale>0</scale><type>Number</type>`: "Whole__c Big__c",
		`<type>Date</type>`:     "Day__c NoDay__c",
		`<type>DateTime</type>`: "At__c NoAt__c",
		`<defaultValue>false</defaultValue><type>Checkbox</type>`: "Box__c",
	} {
		for _, name := range strings.Fields(names) {
			summaryField(files, "FiTrig__c", name, body)
		}
	}
	classes, err := filepath.Glob(flowActionInputs + "classes/*.cls")
	if err != nil || len(classes) == 0 {
		t.Fatal("no captured classes", err)
	}
	for _, path := range classes {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		saveRepairSource(files, "classes/"+filepath.Base(path), "ApexClass", string(data))
	}
	return files
}

// flowActionInputFlow is the captured flow of one case, record-triggered or
// started from Apex with the record as its input.
func flowActionInputFlow(files map[string]string, row []string, route, api, mark string) {
	capture, name, _ := strings.Cut(row[0], ".")
	class, first, input, declarations := row[1], row[2], row[3], row[4]
	kind, fault, say := flowActionInputKind[capture]+name+mark, "", ""
	flow := capture + "_" + name + mark
	if route == "fault" {
		kind = flowActionInputKind[capture] + "fault_" + name
		fault = `<faultConnector><targetReference>Say</targetReference></faultConnector>`
		flow = capture + "fault_" + name
		say = `<actionCalls><name>Say</name><label>Say</label>` + flowAt + `<actionName>` + capture + `Say</actionName><actionType>apex</actionType><inputParameters><name>vals</name><value><elementReference>$Flow.FaultMessage</elementReference></value></inputParameters></actionCalls>`
	}
	start := `<filterLogic>and</filterLogic><filters><field>Kind__c</field><operator>EqualTo</operator><value><stringValue>` + kind + `</stringValue></value></filters><object>FiTrig__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType>`
	if strings.HasSuffix(route, "auto") {
		start, flow = "", flowActionInputStarted[capture]+name+mark
		declarations += `<variables><name>rec</name><dataType>SObject</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>false</isOutput><objectType>FiTrig__c</objectType></variables>`
		replace := strings.NewReplacer("$Record.", "rec.", "$Record", "rec").Replace
		input, declarations = replace(input), replace(declarations)
	}
	if api != "" {
		api = `<apiVersion>` + api + `</apiVersion>`
	}
	files[summaryRoot+"flows/"+flow+".flow-meta.xml"] = `<Flow` + summaryNS + api + `<label>` + flow + `</label><processType>AutoLaunchedFlow</processType><status>Active</status><start>` + flowAt + `<connector><targetReference>` + first + `</targetReference></connector>` + start + `</start><actionCalls><name>Call</name><label>Call</label>` + flowAt + `<actionName>` + class + `</actionName><actionType>apex</actionType>` + fault + input + `</actionCalls>` + say + declarations + `</Flow>`
}

// TestFlowActionInputsMatchSalesforce runs the captured flows with the captured
// classes: every type of a parameter and of a request field, by the source of its
// value, with three records in one save, with one empty among them, and from Apex.
// NATIVE flow_action_inputs/org.tsv istest 62.0, versions.tsv istest 50.0 to 68.0.
func TestFlowActionInputsMatchSalesforce(t *testing.T) {
	files := flowActionInputFiles(t)
	flows := make(map[string][]string)
	for _, row := range flowActionInputRows(t, "flows.tsv") {
		flows[row[0]] = row
	}
	want, tests := make(map[string]string), make(map[string]*strings.Builder)
	suffix := regexp.MustCompile(`_(n3|mix)$`)
	for _, row := range flowActionInputRows(t, "org.tsv") {
		capture, route, name := row[0], row[1], row[2]
		if route == "invoke" {
			// Apex that calls the action itself, a captured class of its own.
			want["FcInvoke."+name] = row[3]
			continue
		}
		base := strings.TrimPrefix(suffix.ReplaceAllString(name, ""), "fault_")
		flow, found := flows[capture+"."+base]
		if !found {
			t.Fatalf("no flow for %v", row)
		}
		flowActionInputFlow(files, flow, route, "62.0", "")
		call := capture + "Kit.auto('" + base + "');"
		switch {
		case route == "fault":
			call = capture + "Kit.go('" + name + "', 1, false);"
		case !strings.HasSuffix(route, "auto"):
			call = capture + "Kit.go('" + base + "', 3, " + map[bool]string{true: "true", false: "false"}[strings.HasSuffix(name, "_mix")] + ");"
		}
		class, method := capture+"Test"+route, name
		if tests[class] == nil {
			tests[class] = new(strings.Builder)
		}
		tests[class].WriteString("    @IsTest static void " + method + "() { " + call + " }\n")
		want[class+"."+method] = row[3]
	}
	// The answers that depend on the version of the flow, at both ends of each span. A
	// flow without the element runs at 49.0 (NATIVE flow_without_api_version/org.tsv
	// istest 62.0): early-versions.tsv has its own rows below.
	tests["FiTestversion"] = new(strings.Builder)
	for _, row := range flowActionInputRows(t, "versions.tsv") {
		versions := slices.Compact([]string{row[2], row[3]})
		if row[2] == "50" {
			versions = append(versions, "")
		}
		for _, version := range versions {
			mark, api := "_v"+version, version+".0"
			if version == "" {
				mark, api = "_vNone", ""
			}
			flowActionInputFlow(files, flows["Fi."+row[1]], row[0], api, mark)
			call := "FiKit.go('" + row[1] + mark + "', 1, false);"
			if row[0] == "auto" {
				call = "FiKit.auto('" + row[1] + mark + "');"
			}
			tests["FiTestversion"].WriteString("    @IsTest static void " + row[0] + "_" + row[1] + mark + "() { " + call + " }\n")
			want["FiTestversion."+row[0]+"_"+row[1]+mark] = row[4]
		}
	}
	// NATIVE flow_action_inputs/early-versions.tsv istest 62.0: no element, 49.0 and 50.0,
	// two orgs with the same answers.
	tests["FiTestearly"] = new(strings.Builder)
	for _, row := range flowActionInputRows(t, "early-versions.tsv") {
		parts := strings.Split(row[0], ".")
		route, name := parts[1], parts[2]
		cut := strings.LastIndex(name, "_")
		base, api := name[:cut], map[string]string{"none": "", "v49": "49.0", "v50": "50.0"}[name[cut+1:]]
		mark := "_e" + name[cut+1:]
		flow, found := flows["Fi."+base]
		if !found {
			t.Fatalf("no flow for %v", row)
		}
		flowActionInputFlow(files, flow, route, api, mark)
		call := "FiKit.go('" + base + mark + "', 1, false);"
		if route == "auto" {
			call = "FiKit.auto('" + base + mark + "');"
		}
		tests["FiTestearly"].WriteString("    @IsTest static void " + route + "_" + name + "() { " + call + " }\n")
		answer := regexp.MustCompile(`“.*?”`).ReplaceAllString(strings.TrimPrefix(row[5], "OBS "), "“F”")
		want["FiTestearly."+route+"_"+name] = strings.Join(strings.Fields(strings.ReplaceAll(answer, `\n`, " ")), " ")
	}
	for class, body := range tests {
		saveRepairSource(files, "classes/"+class+".cls", "ApexClass", "@IsTest private class "+class+" {\n"+body.String()+"}\n")
	}
	run := Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true})
	errorID, spaces := regexp.MustCompile(`error ID: [-\d]+ \(-?\d+\)`), regexp.MustCompile(`\s+`)
	flowName := regexp.MustCompile(`“.*?”`)
	seen, different := 0, make(map[string]bool)
	for _, suite := range run.Suites {
		for _, row := range suite.Cases {
			name := suite.Name + "." + row.MethodName
			expected, found := want[name]
			if !found || row.Problem == nil {
				t.Errorf("%s: no answer", name)
				continue
			}
			seen++
			got := strings.TrimPrefix(strings.TrimPrefix(row.Problem.Message, "System.AssertException: "), "Assertion Failed: OBS ")
			got = strings.TrimSpace(spaces.ReplaceAllString(errorID.ReplaceAllString(got, "error ID: N"), " "))
			got = strings.ReplaceAll(got, "'001000000000001AAA'", "'LIT'")
			if suite.Name == "FiTestversion" || suite.Name == "FiTestearly" {
				got = flowName.ReplaceAllString(got, "“F”")
			}
			if got == expected {
				continue
			}
			gap := flowActionInputGap(name)
			if gap == "" {
				t.Errorf("%s\n got %s\nwant %s", name, got, expected)
			}
			different[gap] = true
		}
	}
	for reason := range flowActionInputGaps {
		if !different[reason] {
			t.Errorf("no row differs any more by %s: remove the gap", reason)
		}
	}
	if seen != len(want) {
		t.Errorf("%d of %d answers", seen, len(want))
	}
}

// TestFlowActionInputRefusalsOnEverySave has each refusal of an input as the error
// of its row on every kind of save, for one record and for two of which the
// second is right. A number that does not fit refuses both. The inserts are
// captured (wId_idText_mix, Id_wrongName, Integer_oneFraction istest 62.0), the updates
// and upserts are not.
func TestFlowActionInputRefusalsOnEverySave(t *testing.T) {
	files := flowActionInputFiles(t)
	// The captured test class belongs to the table above.
	delete(files, summaryRoot+"classes/FcInvoke.cls")
	delete(files, summaryRoot+"classes/FcInvoke.cls-meta.xml")
	for _, row := range flowActionInputRows(t, "flows.tsv") {
		if row[0] == "Fi.wId_idText" || row[0] == "Fi.Id_wrongName" || row[0] == "Fi.Integer_fraction" {
			flowActionInputFlow(files, row, "rt", "62.0", "")
			path := summaryRoot + "flows/" + strings.Replace(row[0], ".", "_", 1) + ".flow-meta.xml"
			files[path] = strings.Replace(files[path], "<recordTriggerType>Create</recordTriggerType>", "<recordTriggerType>CreateAndUpdate</recordTriggerType>", 1)
		}
	}
	saveRepairSource(files, "classes/RefusalTest.cls", "ApexClass", `@IsTest private class RefusalTest {
    static final List<String> HOWS = new List<String>{ 'insert', 'update', 'upsertNew', 'upsertOld' };
    static void check(String kind, StatusCode code, Boolean both) {
        for (String how : HOWS) for (Integer n = 1; n <= 2; n++) for (Boolean atomic : new List<Boolean>{ true, false }) {
            String at = how + ' ' + n + ' ' + atomic;
            List<FiTrig__c> rows = new List<FiTrig__c>{ new FiTrig__c(Name = at, IdTxt__c = 'bad', Num__c = 1.5) };
            if (n == 2) rows.add(new FiTrig__c(Name = at, IdTxt__c = '001000000000001AAA', Num__c = 2));
            Boolean old = how == 'update' || how == 'upsertOld';
            if (old) insert rows;
            for (FiTrig__c r : rows) r.Kind__c = kind;
            if (atomic) {
                DmlException caught;
                try { if (how == 'insert') insert rows; else if (how == 'update') update rows; else upsert rows; } catch (DmlException e) { caught = e; }
                System.assertNotEquals(null, caught, at);
                System.assertEquals(code, caught.getDmlType(0), at + ' ' + caught.getMessage());
                System.assertEquals(0, caught.getDmlIndex(0), at);
            } else {
                List<Boolean> saved = new List<Boolean>(); List<Database.Error> errors = new List<Database.Error>();
                if (how == 'insert' || how == 'update') for (Database.SaveResult r : how == 'insert' ? Database.insert(rows, false) : Database.update(rows, false)) { saved.add(r.isSuccess()); errors.addAll(r.getErrors()); }
                else for (Database.UpsertResult r : Database.upsert(rows, false)) { saved.add(r.isSuccess()); errors.addAll(r.getErrors()); }
                System.assertEquals(false, saved[0], at);
                if (n == 2) System.assertEquals(!both, saved[1], at);
                for (Database.Error e : errors) System.assertEquals(code, e.getStatusCode(), at + ' ' + e.getMessage());
            }
            System.assertEquals(n == 2 && !atomic && !both ? 1 : 0, [SELECT COUNT() FROM FiTrig__c WHERE Name = :at AND Kind__c = :kind], at);
        }
    }
    @IsTest static void wrongId() { check('wId_idText', StatusCode.INVALID_INPUT, false); }
    @IsTest static void wrongName() { check('Id_wrongName', StatusCode.INVALID_INPUT, true); }
    @IsTest static void fraction() { check('Integer_fraction', StatusCode.CANNOT_EXECUTE_FLOW_TRIGGER, true); }
}`)
	checkSummaryCases(t, files, 3)
}
