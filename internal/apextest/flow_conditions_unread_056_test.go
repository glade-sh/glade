package apextest

import "testing"

const unreadFlowHead = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>`

func unreadCondition(left, operator, right string) string {
	return `<conditions><leftValueReference>` + left + `</leftValueReference><operator>` + operator + `</operator><rightValue>` + right + `</rightValue></conditions>`
}

func unreadSaveFlow(label, trigger, resources, logic, conditions, field string) string {
	return unreadFlowHead + `<label>` + label + `</label>` + resources + `
<decisions><name>Choose</name><label>Choose</label><defaultConnectorLabel>Other</defaultConnectorLabel><rules><name>Fits</name><label>Fits</label><conditionLogic>` + logic + `</conditionLogic>` + conditions + `<connector><targetReference>Write</targetReference></connector></rules></decisions>
<recordUpdates><name>Write</name><label>Write</label><inputAssignments><field>` + field + `</field><value><stringValue>taken</stringValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>
<start><connector><targetReference>Choose</targetReference></connector><object>Account</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>` + trigger + `</triggerType></start></Flow>`
}

// A decision with a condition that Glade cannot answer does not fail the save: the flow
// goes on without the outcome (its name: TestDroppedNamesOutcomesThatNoRecordCanTake). The conditions beside it that
// have a reader are answered.
func TestFlowConditionsWithoutAnswerLetTheSaveThrough(t *testing.T) {
	const yes, no = `<booleanValue>true</booleanValue>`, `<booleanValue>false</booleanValue>`
	const created = `<formulas><name>Fresh</name><dataType>Boolean</dataType><expression>ISNEW()</expression></formulas>`
	const code = `<formulas><name>Code</name><dataType>String</dataType><expression>IF(ISBLANK({!$Record.AccountNumber}), "", {!$Record.AccountNumber})</expression></formulas>`
	mixed := unreadCondition("Fresh", "EqualTo", yes) + unreadCondition("Fresh", "EqualTo", no) +
		unreadCondition("$Record.Parent.Id", "IsChanged", yes) + unreadCondition("$Record.Sic", "IsNull", yes)
	files := map[string]string{
		"force-app/main/default/flows/Before_Parent.flow-meta.xml": unreadSaveFlow("Before Parent", "RecordBeforeSave", created, "(1 AND 4) OR (2 AND 3)", mixed, "Site"),
		"force-app/main/default/flows/After_Parent.flow-meta.xml":  unreadSaveFlow("After Parent", "RecordAfterSave", created, "(1 AND 4) OR (2 AND 3)", mixed, "TickerSymbol"),
		"force-app/main/default/flows/Blank_Code.flow-meta.xml": unreadSaveFlow("Blank Code", "RecordBeforeSave", code, "and",
			unreadCondition("Code", "IsBlank", yes)+unreadCondition("$Record.Sic", "IsNull", yes), "Fax"),
		"force-app/main/default/flows/Role_Name.flow-meta.xml": unreadSaveFlow("Role Name", "RecordBeforeSave", "", "1 AND NOT(2)",
			unreadCondition("$UserRole.Name", "Contains", `<stringValue>Cedar</stringValue>`)+unreadCondition("$Record.Sic", "IsNull", no), "Phone"),
	}
	classes := map[string]string{"UnreadConditionTest": `@IsTest private class UnreadConditionTest {
static Account read(Id id) { return [SELECT Site, TickerSymbol, Fax, Phone FROM Account WHERE Id = :id]; }
@IsTest static void createTakesTheOutcomeOfANewRecord() {
    Account a = new Account(Name='Example'); insert a; a = read(a.Id);
    System.assertEquals('taken taken taken', a.Site + ' ' + a.TickerSymbol + ' ' + a.Fax);
    System.assertEquals(null, a.Phone);
}
@IsTest static void updateGoesThrough() {
    Account p = new Account(Name='Parent', Sic='1'); insert p;
    Account a = new Account(Name='Example', Sic='1', AccountNumber='7'); insert a;
    a.ParentId = p.Id; a.Sic = null; update a; a = read(a.Id);
    System.assertEquals(null, a.Site); System.assertEquals(null, a.TickerSymbol); System.assertEquals(null, a.Fax);
}
@IsTest static void roleIsRead() {
    UserRole r = new UserRole(Name='North Cedar Desk'); insert r;
    User u = new User(LastName='Example', Alias='exam', Email='a@example.test', Username='unread-role@example.test', ProfileId=UserInfo.getProfileId(), UserRoleId=r.Id,
        TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US'); insert u;
    System.runAs(u) { Account a = new Account(Name='Example'); insert a; System.assertEquals('taken', read(a.Id).Phone); }
}}`}
	index := flowRefsIndex(t, "62.0", classes, files)
	result := Run(index, Options{SelectedClasses: []string{"UnreadConditionTest"}, NoDiskCache: true, Parallelism: 1})
	if result.Summary().Total != 3 || result.Summary().Failed != 0 {
		t.Fatalf("%s", firstRunProblem(result))
	}
}

// Post to Chatter in an old flow without a start element reads a text template and the
// user name of a user.
func TestFlowChatterPostReadsTemplateAndUserName(t *testing.T) {
	flow := unreadFlowHead + `<label>Announce</label>
<actionCalls><name>Post</name><label>Post</label><actionName>chatterPost</actionName><actionType>chatterPost</actionType>
<inputParameters><name>text</name><value><elementReference>message</elementReference></value></inputParameters>
<inputParameters><name>subjectNameOrId</name><value><elementReference>me</elementReference></value></inputParameters>
<inputParameters><name>type</name><value><stringValue>User</stringValue></value></inputParameters></actionCalls>
<formulas><name>me</name><dataType>String</dataType><expression>{!$User.Username}</expression></formulas>
<startElementReference>Post</startElementReference>
<textTemplates><name>message</name><text>Colour: {!colour}</text></textTemplates>
<variables><name>colour</name><dataType>String</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>false</isOutput></variables></Flow>`
	classes := map[string]string{"AnnounceTest": `@IsTest private class AnnounceTest { @IsTest static void posts() {
    Flow.Interview.createInterview('Announce', new Map<String, Object>{'colour' => 'green'}).start();
    List<FeedItem> items = [SELECT ParentId, Body FROM FeedItem WHERE ParentId = :UserInfo.getUserId()];
    System.assertEquals(1, items.size()); System.assert(items[0].Body.contains('Colour: green'), items[0].Body);
}}`}
	index := flowRefsIndex(t, "62.0", classes, map[string]string{"force-app/main/default/flows/Announce.flow-meta.xml": flow})
	result := Run(index, Options{SelectedClasses: []string{"AnnounceTest"}, NoDiskCache: true, Parallelism: 1})
	if result.Summary().Total != 1 || result.Summary().Failed != 0 {
		t.Fatalf("%s", firstRunProblem(result))
	}
}
