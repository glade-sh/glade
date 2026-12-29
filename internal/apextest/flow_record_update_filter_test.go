package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// An Update Records element on $Record writes only if its filter holds, before and
// after a save, and the flow goes on either way.
func TestFlowUpdateOfTheRecordHonorsItsFilter(t *testing.T) {
	const ns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	text := func(v string) string { return "<stringValue>" + v + "</stringValue>" }
	number := func(v string) string { return "<numberValue>" + v + "</numberValue>" }
	at := func(v string) string { return "<dateTimeValue>" + v + "</dateTimeValue>" }
	day := func(v string) string { return "<dateValue>" + v + "</dateValue>" }
	user := storage.DefaultUserID[:15]
	yes, no := "<booleanValue>true</booleanValue>", "<booleanValue>false</booleanValue>"
	ref := func(v string) string { return "<elementReference>" + v + "</elementReference>" }
	filter := func(field, operator, value string) string {
		return "<filters><field>" + field + "</field><operator>" + operator + "</operator><value>" + value + "</value></filters>"
	}
	logic := func(logic string, filters ...string) string {
		return "<filterLogic>" + logic + "</filterLogic>" + strings.Join(filters, "")
	}
	type element struct {
		filters string
		holds   bool // For Txt__c = value, Num__c = 5, Blank__c = null.
	}
	elements := map[string]element{
		"none":        {"", true},
		"equal":       {logic("and", filter("Txt__c", "EqualTo", text("value"))), true},
		"equalNot":    {logic("and", filter("Txt__c", "EqualTo", text("other"))), false},
		"unequal":     {logic("and", filter("Txt__c", "NotEqualTo", text("other"))), true},
		"unequalNot":  {logic("and", filter("Txt__c", "NotEqualTo", text("value"))), false},
		"contains":    {logic("and", filter("Txt__c", "Contains", text("alu"))), true},
		"containsNot": {logic("and", filter("Txt__c", "Contains", text("xyz"))), false},
		"greater":     {logic("and", filter("Num__c", "GreaterThan", number("4.0"))), true},
		"greaterNot":  {logic("and", filter("Num__c", "GreaterThan", number("5.0"))), false},
		"null":        {logic("and", filter("Blank__c", "IsNull", yes)), true},
		"nullNot":     {logic("and", filter("Txt__c", "IsNull", yes)), false},
		"filled":      {logic("and", filter("Txt__c", "IsNull", no)), true},
		"filledNot":   {logic("and", filter("Blank__c", "IsNull", no)), false},
		"variable":    {logic("and", filter("Txt__c", "EqualTo", ref("known"))), true},
		"variableNot": {logic("and", filter("Txt__c", "NotEqualTo", ref("known"))), false},
		"record":      {logic("and", filter("Txt__c", "EqualTo", ref("$Record.Same__c"))), true},
		"recordNot":   {logic("and", filter("Txt__c", "NotEqualTo", ref("$Record.Same__c"))), false},
		"both":        {logic("and", filter("Txt__c", "EqualTo", text("value")), filter("Num__c", "EqualTo", number("5.0"))), true},
		"oneOfTwo":    {logic("and", filter("Txt__c", "EqualTo", text("value")), filter("Num__c", "EqualTo", number("6.0"))), false},
		"or":          {logic("or", filter("Txt__c", "EqualTo", text("other")), filter("Num__c", "EqualTo", number("5.0"))), true},
		"orNot":       {logic("or", filter("Txt__c", "EqualTo", text("other")), filter("Num__c", "EqualTo", number("6.0"))), false},
		"custom":      {logic("1 AND (2 OR 3)", filter("Txt__c", "EqualTo", text("value")), filter("Num__c", "EqualTo", number("6.0")), filter("Blank__c", "IsNull", yes)), true},
		"customNot":   {logic("1 AND (2 OR 3)", filter("Txt__c", "EqualTo", text("other")), filter("Num__c", "EqualTo", number("5.0")), filter("Blank__c", "IsNull", yes)), false},
	}
	for name, e := range map[string]element{
		"case":          {logic("and", filter("Txt__c", "EqualTo", text("VALUE"))), true},
		"caseNot":       {logic("and", filter("Txt__c", "NotEqualTo", text("Value"))), false},
		"caseContains":  {logic("and", filter("Txt__c", "Contains", text("ALU"))), true},
		"starts":        {logic("and", filter("Txt__c", "StartsWith", text("val"))), true},
		"startsNot":     {logic("and", filter("Txt__c", "StartsWith", text("alu"))), false},
		"ends":          {logic("and", filter("Txt__c", "EndsWith", ref("tail"))), true},
		"endsNot":       {logic("and", filter("Txt__c", "EndsWith", text("alu"))), false},
		"less":          {logic("and", filter("Num__c", "LessThan", number("6.0"))), true},
		"lessNot":       {logic("and", filter("Num__c", "LessThan", number("5.0"))), false},
		"atLeast":       {logic("and", filter("Num__c", "GreaterThanOrEqualTo", number("5.0"))), true},
		"atMostNot":     {logic("and", filter("Num__c", "LessThanOrEqualTo", number("4.0"))), false},
		"aboveField":    {logic("and", filter("Num__c", "GreaterThan", ref("$Record.Low__c"))), true},
		"belowFieldNot": {logic("and", filter("Num__c", "LessThan", ref("$Record.Low__c"))), false},
		"aboveEmpty":    {logic("and", filter("Num__c", "GreaterThan", ref("$Record.None__c"))), true},
		"emptyAboveNot": {logic("and", filter("None__c", "GreaterThan", ref("$Record.Low__c"))), false},
		"aboveVar":      {logic("and", filter("Num__c", "GreaterThan", ref("four"))), true},
		"nullVar":       {logic("and", filter("Blank__c", "IsNull", ref("yes"))), true},
		"nullVarNot":    {logic("and", filter("Txt__c", "IsNull", ref("yes"))), false},
		"filledVar":     {logic("and", filter("Txt__c", "IsNull", ref("no"))), true},
		"filledVarNot":  {logic("and", filter("Blank__c", "IsNull", ref("no"))), false},
		"unsetVarNot":   {logic("and", filter("Txt__c", "IsNull", ref("unset"))), false},
		"unsetBlankNot": {logic("and", filter("Blank__c", "IsNull", ref("unset"))), false},
		"aboveUnset":    {logic("and", filter("Num__c", "GreaterThan", ref("unsetNumber"))), true},
		"noneUnsetNot":  {logic("and", filter("None__c", "GreaterThan", ref("unsetNumber"))), false},
		"equalUnsetNot": {logic("and", filter("Num__c", "EqualTo", ref("unsetNumber"))), false},
		"decimal":       {logic("and", filter("Half__c", "GreaterThan", number("5.0"))), true},
		"decimalNot":    {logic("and", filter("Half__c", "LessThan", ref("$Record.Num__c"))), false},
		"decimalEqual":  {logic("and", filter("Half__c", "EqualTo", number("5.5"))), true},
		"wholeEqual":    {logic("and", filter("Num__c", "EqualTo", number("5"))), true},
		"emptyEqual":    {logic("and", filter("Blank__c", "EqualTo", ref("nothing"))), true},
		"emptyUnequal":  {logic("and", filter("Txt__c", "NotEqualTo", ref("nothing"))), true},
		"blankUnequal":  {logic("and", filter("Blank__c", "NotEqualTo", text("x"))), true},
		// Fields that are not stored, and literals of another form.
		"formula":        {logic("and", filter("Big__c", "EqualTo", yes)), true},
		"formulaNot":     {logic("and", filter("Big__c", "EqualTo", no)), false},
		"long":           {logic("and", filter("Long__c", "NotEqualTo", number("9007199254740993"))), true},
		"longNot":        {logic("and", filter("Long__c", "GreaterThan", number("9007199254740992"))), false},
		"formulaNum":     {logic("and", filter("Calc__c", "GreaterThan", number("9.0"))), true},
		"formulaNumNot":  {logic("and", filter("Calc__c", "GreaterThan", number("10.0"))), false},
		"formulaNull":    {logic("and", filter("Calc__c", "IsNull", no)), true},
		"formulaSide":    {logic("and", filter("Num__c", "LessThan", ref("$Record.Calc__c"))), true},
		"formulaSideNot": {logic("and", filter("Num__c", "GreaterThan", ref("$Record.Calc__c"))), false},
		"assigned":       {logic("and", filter("Num__c", "LessThan", ref("calc"))), true},
		"assignedNot":    {logic("and", filter("Num__c", "GreaterThan", ref("calc"))), false},
		"assignedOwner":  {logic("and", filter("OwnerId", "EqualTo", ref("owner"))), true},
		"named":          {logic("and", filter("Txt__c", "EqualTo", ref("$Record.Name"))), false},
		"namedNot":       {logic("and", filter("Name", "NotEqualTo", ref("$Record.Name"))), false},
		"namedSame":      {logic("and", filter("Name", "EqualTo", ref("$Record.Name"))), true},
		"quoted":         {logic("and", filter("Quote__c", "EqualTo", text(`"VIP"`))), true},
		"quotedNot":      {logic("and", filter("Quote__c", "EqualTo", text("VIP"))), false},
		"now":            {logic("and", filter("Txt__c", "EqualTo", ref("now"))), true},
		"nowNot":         {logic("and", filter("Txt__c", "NotEqualTo", ref("now"))), false},
		"unchecked":      {logic("and", filter("Flag__c", "EqualTo", no)), true},
		"uncheckedNo":    {logic("and", filter("Flag__c", "EqualTo", yes)), false},
		"checked":        {logic("and", filter("Big__c", "NotEqualTo", ref("no"))), true},
		"checkedNot":     {logic("and", filter("Big__c", "NotEqualTo", ref("yes"))), false},
		"uncheckedNot":   {logic("and", filter("Flag__c", "IsNull", yes)), false},
		"created":        {logic("and", filter("CreatedDate", "GreaterThan", at("2020-01-01T00:00:00.000Z"))), true},
		"createdNot":     {logic("and", filter("CreatedDate", "LessThan", at("2020-01-01T00:00:00.000Z"))), false},
		"dayAt":          {logic("and", filter("Day__c", "EqualTo", at("2026-03-05T23:30:00.000Z"))), true},
		"dayAtNot":       {logic("and", filter("Day__c", "NotEqualTo", at("2026-03-05T23:30:00.000Z"))), false},
		"timeOnDay":      {logic("and", filter("At__c", "EqualTo", day("2026-03-05"))), true},
		"timeOnDayNot":   {logic("and", filter("At__c", "GreaterThan", day("2026-03-05"))), false},
		"owner":          {logic("and", filter("OwnerId", "EqualTo", text(user))), true},
		"ownerNot":       {logic("and", filter("OwnerId", "NotEqualTo", text(user))), false},
	} {
		elements[name] = e
	}
	root := t.TempDir()
	src := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(src, "objects/Src__c/Src__c.object-meta.xml"), `<CustomObject `+ns+`><label>Src</label><pluralLabel>Srcs</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	for name, kind := range map[string]string{"Txt__c": "Text", "Same__c": "Text", "Blank__c": "Text", "Quote__c": "Text", "Hit__c": "Text", "Next__c": "Text", "Num__c": "Number", "Low__c": "Number", "None__c": "Number", "Half__c": "Number"} {
		size := "<length>80</length>"
		if kind == "Number" {
			size = "<precision>10</precision><scale>2</scale>"
		}
		writeFile(t, filepath.Join(src, "objects/Src__c/fields", name+".field-meta.xml"), `<CustomField `+ns+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label><type>`+kind+`</type>`+size+`</CustomField>`)
	}
	for name, body := range map[string]string{
		"Big__c": "<type>Checkbox</type><formula>Num__c &gt; 4</formula>", "Calc__c": "<type>Number</type><precision>18</precision><scale>2</scale><formula>Num__c * 2</formula>",
		"Long__c": "<type>Number</type><precision>18</precision><scale>0</scale>",
		"Flag__c": "<type>Checkbox</type><defaultValue>false</defaultValue>", "Day__c": "<type>Date</type>", "At__c": "<type>DateTime</type>",
	} {
		writeFile(t, filepath.Join(src, "objects/Src__c/fields", name+".field-meta.xml"), `<CustomField `+ns+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label>`+body+`</CustomField>`)
	}
	update := func(name, next, filters, field, value string) string {
		if next != "" {
			next = "<connector><targetReference>" + next + "</targetReference></connector>"
		}
		return `<recordUpdates><name>` + name + `</name><label>` + name + `</label>` + next + filters + `<inputAssignments><field>` + field + `</field><value>` + text(value) + `</value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`
	}
	variable := func(name, kind, rest string) string {
		return `<variables><name>` + name + `</name><dataType>` + kind + `</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput>` + rest + `</variables>`
	}
	var methods strings.Builder
	want := map[string]string{}
	for _, moment := range []struct{ name, trigger, event string }{
		{"beforeCreate", "RecordBeforeSave", "Create"},
		{"beforeUpdate", "RecordBeforeSave", "Update"},
		{"beforeBoth", "RecordBeforeSave", "CreateAndUpdate"},
		{"beforeBothUpdate", "RecordBeforeSave", "CreateAndUpdate"},
		{"afterCreate", "RecordAfterSave", "Create"},
		{"afterUpdate", "RecordAfterSave", "Update"},
	} {
		for name, e := range elements {
			flow, first, assignments := moment.name+"_"+name, "Hit", ""
			set := func(to, value string) string {
				return `<assignmentItems><assignToReference>` + to + `</assignToReference><operator>Assign</operator><value>` + value + `</value></assignmentItems>`
			}
			switch {
			case strings.HasPrefix(name, "now"):
				assignments = set("$Record.Txt__c", text("later")) + set("now", ref("$Record.Txt__c"))
			case strings.HasPrefix(name, "assigned"):
				if moment.trigger == "RecordBeforeSave" {
					continue // Glade refuses these assignments before a save.
				}
				assignments = set("calc", ref("$Record.Calc__c")) + set("owner", ref("$Record.OwnerId"))
			}
			if assignments != "" {
				first, assignments = "Set", `<assignments><name>Set</name><label>Set</label>`+assignments+`<connector><targetReference>Hit</targetReference></connector></assignments>`
			}
			writeFile(t, filepath.Join(src, "flows", flow+".flow-meta.xml"), `<Flow `+ns+`><apiVersion>62.0</apiVersion><interviewLabel>`+flow+`</interviewLabel><label>`+flow+`</label><processType>AutoLaunchedFlow</processType>`+assignments+
				update("Hit", "Next", e.filters, "Hit__c", "hit")+update("Next", "", "", "Next__c", "next")+
				`<start><connector><targetReference>`+first+`</targetReference></connector>`+logic("and", filter("Name", "EqualTo", text(flow)))+`<object>Src__c</object><recordTriggerType>`+moment.event+`</recordTriggerType><triggerType>`+moment.trigger+`</triggerType></start><status>Active</status>`+
				variable("known", "String", "<value>"+text("value")+"</value>")+variable("tail", "String", "<value>"+text("lue")+"</value>")+variable("nothing", "String", "")+
				variable("four", "Number", "<scale>0</scale><value>"+number("4.0")+"</value>")+variable("yes", "Boolean", "<value>"+yes+"</value>")+variable("no", "Boolean", "<value>"+no+"</value>")+variable("unset", "Boolean", "")+variable("Name", "String", "<value>"+text("value")+"</value>")+variable("now", "String", "")+variable("calc", "Number", "<scale>2</scale>")+variable("owner", "String", "")+variable("unsetNumber", "Number", "<scale>0</scale>")+`</Flow>`)
			fmt.Fprintf(&methods, "    @IsTest static void %s() { go('%s'); }\n", flow, flow)
			want[flow] = "OBS null next"
			if e.holds && flow != "beforeCreate_created" && flow != "beforeBoth_created" { // It has no date yet.
				want[flow] = "OBS hit next"
			}
			// No row on the list proves these conditions: less than a number, Is Null with
			// a variable, a date against a date and time, the dates and the owner of the
			// record, a calculated field. Each counts as met, as in 0.5.4, which always
			// wrote the record.
			switch name {
			case "lessNot", "atMostNot", "belowFieldNot", "decimalNot", "nullVarNot", "filledVarNot", "unsetVarNot", "unsetBlankNot",
				"formulaNot", "formulaNumNot", "checkedNot", "created", "createdNot", "dayAtNot", "timeOnDayNot", "ownerNot":
				want[flow] = "OBS hit next"
			// The origin of these values is not certain: a field of $Record whose name a
			// variable of the flow has, a field that an Assignment of the flow fills, and
			// a variable that an Assignment fills from a formula field.
			case "named", "namedNot", "nowNot", "assignedNot":
				want[flow] = "OBS hit next"
			}
		}
	}
	writeFile(t, filepath.Join(src, "classes/FilterTest.cls"), `@IsTest private class FilterTest {
    static void go(String name) {
        Src__c s = new Src__c(Name = name, Txt__c = 'value', Same__c = 'value', Quote__c = '"VIP"', Num__c = 5, Low__c = 4, Half__c = 5.5, Long__c = 9007199254740992L, Day__c = Date.newInstance(2026, 3, 5), At__c = DateTime.newInstanceGmt(2026, 3, 5, 0, 0, 0));
        if (name.contains('Update_')) {
            // The filters see the new values, not these.
            Src__c old = new Src__c(Name = name, Same__c = 'x', Blank__c = 'filled', Num__c = 0, Low__c = 9, None__c = 9);
            insert old;
            s.Id = old.Id; s.Blank__c = null; s.None__c = null; s.Hit__c = null; s.Next__c = null;
            update s;
        } else insert s;
        s = [SELECT Hit__c, Next__c FROM Src__c WHERE Id = :s.Id];
        System.assert(false, 'OBS ' + s.Hit__c + ' ' + s.Next__c);
    }
`+methods.String()+`}`)
	writeFile(t, filepath.Join(src, "classes/FilterTest.cls-meta.xml"), `<ApexClass `+ns+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	seen := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			seen++
			got := "no answer"
			if c.Problem != nil {
				got = strings.TrimPrefix(c.Problem.ResultMessage(), "Assertion Failed: ")
			}
			if got != want[c.MethodName] {
				t.Errorf("%s: %s, want %s", c.MethodName, got, want[c.MethodName])
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d of %d cases answered", seen, len(want))
	}
}

// Two updates of $Record, each with a filter, are two statements with a trigger run each
// for the records that pass, as without filters. A record that passes the first and not
// the second is not stored again, so what the first one's trigger wrote stays.
func TestFlowUpdatesOfTheRecordKeepTheirBatches(t *testing.T) {
	const ns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	root := t.TempDir()
	src := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(src, "objects/Src__c/Src__c.object-meta.xml"), `<CustomObject `+ns+`><label>Src</label><pluralLabel>Srcs</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	for _, name := range []string{"Kind__c", "One__c", "Two__c", "Seen__c"} {
		writeFile(t, filepath.Join(src, "objects/Src__c/fields", name+".field-meta.xml"), `<CustomField `+ns+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label><type>Text</type><length>80</length></CustomField>`)
	}
	element := func(name, next, kind, field string) string {
		return `<recordUpdates><name>` + name + `</name><label>` + name + `</label>` + next + `<filterLogic>and</filterLogic><filters><field>Kind__c</field><operator>Contains</operator><value><stringValue>` + kind + `</stringValue></value></filters><inputAssignments><field>` + field + `</field><value><stringValue>` + name + `</stringValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`
	}
	writeFile(t, filepath.Join(src, "flows/Pair.flow-meta.xml"), `<Flow `+ns+`><apiVersion>62.0</apiVersion><interviewLabel>Pair</interviewLabel><label>Pair</label><processType>AutoLaunchedFlow</processType>`+
		element("One", "<connector><targetReference>Two</targetReference></connector>", "1", "One__c")+element("Two", "", "2", "Two__c")+
		`<start><connector><targetReference>One</targetReference></connector><object>Src__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`)
	writeFile(t, filepath.Join(src, "classes/Runs.cls"), `public class Runs { public static List<Integer> sizes = new List<Integer>(); }`)
	writeFile(t, filepath.Join(src, "triggers/SrcRun.trigger"), `trigger SrcRun on Src__c (before update) { Runs.sizes.add(Trigger.new.size()); for (Src__c s : Trigger.new) s.Seen__c = 'run ' + Runs.sizes.size(); }`)
	want := map[string]string{
		"apart":     "statements 3 rows 4 runs (1, 1) | 1/One/null/run 1 2/null/Two/run 2",
		"reversed":  "statements 3 rows 4 runs (1, 1) | 1/One/null/run 1 2/null/Two/run 2",
		"both":      "statements 3 rows 6 runs (2, 2) | 12/One/Two/run 2 12/One/Two/run 2",
		"mixed":     "statements 3 rows 7 runs (2, 2) | 1/One/null/run 1 12/One/Two/run 2 2/null/Two/run 2",
		"onlyFirst": "statements 2 rows 2 runs (1) | 1/One/null/run 1",
		"neither":   "statements 1 rows 1 runs () | 0/null/null/null",
	}
	writeFile(t, filepath.Join(src, "classes/PairTest.cls"), `@IsTest private class PairTest {
    static void go(List<String> kinds) {
        List<Src__c> l = new List<Src__c>(); for (String k : kinds) l.add(new Src__c(Name = 'r', Kind__c = k));
        insert l;
        String o = 'statements ' + Limits.getDmlStatements() + ' rows ' + Limits.getDmlRows() + ' runs ' + Runs.sizes + ' |';
        for (Src__c s : [SELECT Kind__c, One__c, Two__c, Seen__c FROM Src__c ORDER BY Kind__c]) o += ' ' + s.Kind__c + '/' + s.One__c + '/' + s.Two__c + '/' + s.Seen__c;
        System.assert(false, o);
    }
    @IsTest static void apart() { go(new List<String>{ '1', '2' }); }
    @IsTest static void reversed() { go(new List<String>{ '2', '1' }); }
    @IsTest static void both() { go(new List<String>{ '12', '12' }); }
    @IsTest static void mixed() { go(new List<String>{ '2', '12', '1' }); }
    @IsTest static void onlyFirst() { go(new List<String>{ '1' }); }
    @IsTest static void neither() { go(new List<String>{ '0' }); }
}`)
	for file, kind := range map[string]string{"classes/Runs.cls": "ApexClass", "classes/PairTest.cls": "ApexClass", "triggers/SrcRun.trigger": "ApexTrigger"} {
		writeFile(t, filepath.Join(src, file+"-meta.xml"), `<`+kind+` `+ns+`><apiVersion>62.0</apiVersion><status>Active</status></`+kind+`>`)
	}
	seen := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			seen++
			got := "no answer"
			if c.Problem != nil {
				got = strings.TrimPrefix(c.Problem.ResultMessage(), "Assertion Failed: ")
			}
			if got != want[c.MethodName] {
				t.Errorf("%s\n now %s\nwant %s", c.MethodName, got, want[c.MethodName])
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d of %d cases answered", seen, len(want))
	}
}
