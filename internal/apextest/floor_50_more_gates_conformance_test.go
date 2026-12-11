package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	diagnosticpkg "github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

// Native rows for the floor-50 census extension's remaining captures
// (round 9c, pairs 50->51 refto and 51->52 through 60->61): one probe
// class per gate, istest route, the class saved at the API the row names
// (org-reported class_api on every row).
//
// Real boundaries pinned by these rows, each at B exactly:
// G-52-53-06 (B=53.0: a failed update's SaveResult.getId() is null at
// 52.0 and the record Id at 53.0), G-53-54-06 (B=54.0 twice: Date.valueOf
// (Datetime) prints the GMT hour at 53.0 and no time at 54.0, and a
// permission-less user's DescribeSObjectResult.isAccessible() flips
// true,true to false,false at 54.0 for a list custom setting and a
// custom metadata type), G-54-55-01/07 (B=55.0: @AuraEnabled overloads
// rejected at 55.0), G-54-55-05 (B=55.0: the scope='global' annotation
// property rejected below 55.0), G-59-60-07 (B=60.0: List<Sub> instanceof
// Iterable<Base> compiles to true at 59.0 and is rejected as always-true
// at 60.0) and G-59-60-08 (B=60.0: after savepoint + insert + rollback a
// callout throws the uncommitted-work message at 59.0 and the
// savepoints-released message at 60.0). Every other row pins IDENTICAL
// sides (release availability with no saved-class cutoff, or an org
// guard that fires first at both captured APIs).

type floor50CProbe struct {
	class   string
	source  string
	expects []string
	files   map[string]string
}

var floor50CProbes = map[string]floor50CProbe{
	"refto_filter": {class: "RefToFilter", source: `@IsTest
private class RefToFilter {
    // G-50-51-05/09: the guide's 51.0 getReferenceTo() filtering statement
    // observed as the admin and as a permission-less Standard User.
    @IsTest
    static void probe() {
        List<String> adminTargets = new List<String>();
        for (Schema.SObjectType t : Schema.sObjectType.Account.fields.getMap()
                .get('Gl_Lookup__c').getDescribe().getReferenceTo()) {
            adminTargets.add(t.getDescribe().getName());
        }
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        User u = new User(
            Alias = 'glade01',
            Email = 'glade@example.com',
            EmailEncodingKey = 'UTF-8',
            LastName = 'Capture',
            LanguageLocaleKey = 'en_US',
            LocaleSidKey = 'en_US',
            ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'glade-' + UserInfo.getUserName() + '.cap');
        insert u;
        System.runAs(u) {
            String userObs;
            Schema.DescribeFieldResult fdr = Schema.sObjectType.Account.fields.getMap().get('Gl_Lookup__c').getDescribe();
            List<Schema.SObjectType> refs = fdr.getReferenceTo();
            if (refs == null) {
                userObs = 'refs=null';
            } else {
                List<String> names = new List<String>();
                for (Schema.SObjectType t : refs) {
                    names.add(t.getDescribe().getName());
                }
                userObs = 'targets=' + String.join(names, ',');
            }
            System.assert(false, 'REFTO_OBS|admin=[' + String.join(adminTargets, ',')
                + ']|fieldVisible=' + fdr.isAccessible() + '|user=[' + userObs + ']');
        }
    }
}
`, expects: []string{"REFTO_OBS|admin=[Gl_Target__c]|fieldVisible=false|user=[targets=Gl_Target__c]"},
		files: map[string]string{
			"force-app/main/default/objects/Gl_Target__c/Gl_Target__c.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Gl Target</label><nameField><label>Gl Target Name</label><type>Text</type></nameField><pluralLabel>Gl Targets</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>` + "\n",
			"force-app/main/default/objects/Account/fields/Gl_Lookup__c.field-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="urn:metadata.soap.sforce.com/2006/04/metadata">
    <fullName>Gl_Lookup__c</fullName>
    <externalId>false</externalId>
    <label>Gl Lookup</label>
    <referenceTo>Gl_Target__c</referenceTo>
    <relationshipName>Gl_Lookup</relationshipName>
    <required>false</required>
    <type>Lookup</type>
</CustomField>
`,
		}},
	"fin_ga": {class: "FinGA", source: `@IsTest
private class FinGA {
    // G-51-52-01: Transaction Finalizers GA.
    public class FinProbe implements Finalizer {
        public void execute(FinalizerContext fc) {
            System.debug('FIN_EXEC|context=' + (fc != null));
        }
    }
    public class FinQueue implements Queueable {
        public void execute(QueueableContext ctx) {
            System.attachFinalizer(new FinProbe());
        }
    }
    @IsTest
    static void probe() {
        Test.startTest();
        Id jobId = System.enqueueJob(new FinQueue());
        Test.stopTest();
        System.assert(false, 'FIN_OBS|jobEnqueued=' + (jobId != null));
    }
}
`, expects: []string{"FIN_OBS|jobEnqueued=true"}},
	"flex_lock": {class: "FlexLock", source: `@IsTest
private class FlexLock {
    // G-51-52-06: the executeBatch flex-queue lock failure needs a full
    // org-level queue; the probe records the reachable neighbor.
    public class Q implements Queueable {
        public void execute(QueueableContext c) {}
    }
    @IsTest
    static void probe() {
        String obs = 'ENQ=';
        Integer enqueued = 0;
        try {
            Test.startTest();
            for (Integer i = 0; i < 50; i++) {
                System.enqueueJob(new Q());
                enqueued = i + 1;
            }
            obs += enqueued;
            try {
                Database.executeBatch(new FlexBatch());
                obs += '|BATCH_OK';
            } catch (Exception e) {
                obs += '|BATCH_EX=' + e.getTypeName() + ':' + e.getMessage().left(90);
            }
            Test.stopTest();
            obs += '|STOP_OK';
        } catch (Exception e) {
            obs += '|OUT_EX=' + e.getTypeName() + ':' + e.getMessage().left(90);
        }
        System.assert(false, 'FLEX_OBS|' + obs);
    }
}
`, expects: []string{"FLEX_OBS|ENQ=50|BATCH_OK|STOP_OK"},
		files: map[string]string{
			"force-app/main/default/classes/FlexBatch.cls": `public class FlexBatch implements Database.Batchable<sObject> {
    public Database.QueryLocator start(Database.BatchableContext c) {
        return Database.getQueryLocator('SELECT Id FROM Account LIMIT 1');
    }
    public void execute(Database.BatchableContext c, List<sObject> s) {}
    public void finish(Database.BatchableContext c) {}
}
`,
		}},
	"dt_format": {class: "DtFormat", source: `@IsTest
private class DtFormat {
    // G-52-53-05: "DateTime format and processing has been updated".
    @IsTest
    static void probe() {
        Datetime d = Datetime.newInstance(2022, 6, 15, 12, 0, 0);
        Datetime spring;
        String springObs;
        try {
            spring = Datetime.parse('2022-03-13 02:30:00');
            springObs = spring == null ? 'null' : spring.format('yyyy-MM-dd HH:mm:ss');
        } catch (Exception e) {
            springObs = 'EX=' + e.getTypeName() + ':' + e.getMessage().left(60);
        }
        System.assert(false, 'DT_OBS|fmt=[' + d.format() + ']|fmtS=[' + d.format('yyyy-MM-dd HH:mm:ss')
            + ']|fmtGmt=[' + d.formatGmt('yyyy-MM-dd HH:mm:ss') + ']|parseDst=[' + springObs + ']');
    }
}
`, expects: []string{"DT_OBS|fmt=[6/15/2022, 12:00 PM]|fmtS=[2022-06-15 12:00:00]|fmtGmt=[2022-06-15 19:00:00]|parseDst=[EX=System.TypeException:Invalid date/time: 2022-03-13 02:30:00]"}},
	"getid_fail": {class: "GetIdFail", source: `@IsTest
private class GetIdFail {
    // G-52-53-06: SaveResult/UpsertResult getId() versioned statements.
    @IsTest
    static void probe() {
        String longName = 'x'.repeat(300);
        List<Database.SaveResult> save = Database.insert(
            new List<Account>{new Account(Name = longName)}, false);
        String failedInsert = save.get(0).isSuccess()
            ? 'SUCCESS' : (save.get(0).getId() == null ? 'null' : String.valueOf(save.get(0).getId()));
        Account a = new Account(Name = 'glade-getid');
        insert a;
        a.Name = longName;
        List<Database.SaveResult> up = Database.update(new List<Account>{a}, false);
        String failedUpdate = up.get(0).isSuccess()
            ? 'SUCCESS' : (up.get(0).getId() == null ? 'null' : String.valueOf(up.get(0).getId()));
        Database.UpsertResult[] ur = Database.upsert(
            new List<Account>{new Account(Id = a.Id, Name = 'glade-ok')}, false);
        String ctl = ur.get(0).isSuccess()
            ? (ur.get(0).getId() == null ? 'null' : String.valueOf(ur.get(0).getId())) : 'FAILED';
        System.assert(false, 'GETID_OBS|failedInsert=' + failedInsert
            + '|failedUpdate=' + failedUpdate + '|ctl=' + ctl);
    }
}
`},
	"date_valueof": {class: "DateValueOf", source: `@IsTest
private class DateValueOf {
    // G-53-54-06 (Date.valueOf leg): at 54.0 the Datetime converts to a
    // valid Date without the time information.
    @IsTest
    static void probe() {
        Datetime fromString = Datetime.valueOf('2022-06-15 23:45:00');
        Datetime fromParts = Datetime.newInstance(2022, 6, 15, 23, 45, 0);
        Date a = Date.valueOf(fromString);
        Date b = Date.valueOf(fromParts);
        System.assert(false, 'DVO_OBS|fromString=[' + a + ']|fromParts=[' + b + ']');
    }
}
`},
	"id_assign": {class: "IdAssign", source: `@IsTest
private class IdAssign {
    // G-53-54-06 (invalid Id leg): invalid 15/18-character Ids.
    @IsTest
    static void probe() {
        String obs = '';
        try {
            Id fifteen = 'abc0000000000xyz';
            obs += 'fifteen=' + (fifteen == null ? 'null' : String.valueOf(fifteen));
        } catch (Exception e) {
            obs += 'fifteen_EX=' + e.getTypeName() + ':' + e.getMessage().left(70);
        }
        try {
            Id eighteen = 'abc0000000000xyzZZZ';
            obs += '|eighteen=' + (eighteen == null ? 'null' : String.valueOf(eighteen));
        } catch (Exception e) {
            obs += '|eighteen_EX=' + e.getTypeName() + ':' + e.getMessage().left(70);
        }
        System.assert(false, 'IDASSIGN_OBS|' + obs);
    }
}
`, expects: []string{"IDASSIGN_OBS|fifteen_EX=System.StringException:Invalid id: abc0000000000xyz|eighteen_EX=System.StringException:Invalid id: abc0000000000xyzZZZ"}},
	"describe_access": {class: "DescribeAccess", source: `@IsTest
private class DescribeAccess {
    // G-53-54-06 (describe leg): isAccessible() for custom settings and
    // custom metadata types turns permission-checked at 54.0.
    @IsTest
    static void probe() {
        String adminObs = String.valueOf(Schema.sObjectType.Gl_Cset__c.isAccessible())
            + ',' + String.valueOf(Schema.sObjectType.Gl_Cmdt__mdt.isAccessible());
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        User u = new User(
            Alias = 'glade02',
            Email = 'glade@example.com',
            EmailEncodingKey = 'UTF-8',
            LastName = 'Capture',
            LanguageLocaleKey = 'en_US',
            LocaleSidKey = 'en_US',
            ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'glade2-' + UserInfo.getUserName() + '.cap');
        insert u;
        System.runAs(u) {
            String userObs;
            try {
                userObs = String.valueOf(Schema.sObjectType.Gl_Cset__c.isAccessible())
                    + ',' + String.valueOf(Schema.sObjectType.Gl_Cmdt__mdt.isAccessible());
            } catch (Exception e) {
                userObs = 'EX=' + e.getTypeName() + ':' + e.getMessage().left(90);
            }
            System.assert(false, 'DESC_OBS|admin=[' + adminObs + ']|user=[' + userObs + ']');
        }
    }
}
`,
		files: map[string]string{
			"force-app/main/default/objects/Gl_Cset__c/Gl_Cset__c.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="urn:metadata.soap.sforce.com/2006/04/metadata">
    <customSettingsType>List</customSettingsType>
    <label>Gl Cset</label>
    <visibility>Public</visibility>
</CustomObject>
`,
			"force-app/main/default/objects/Gl_Cmdt__mdt/Gl_Cmdt__mdt.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="urn:metadata.soap.sforce.com/2006/04/metadata">
    <label>Gl Cmdt</label>
    <pluralLabel>Gl Cmdts</pluralLabel>
    <visibility>Public</visibility>
</CustomObject>
`,
		}},
	"email_null": {class: "EmailNull", source: `@IsTest
private class EmailNull {
    // G-53-54-06 (emailMessageIds leg): a null emailMessageIds parameter
    // behind the org's Draft Email guard.
    @IsTest
    static void probe() {
        String obs = '';
        try {
            Messaging.SendEmailResult[] r = Messaging.sendEmailMessage(null, false);
            obs = 'OK results=' + r.size();
        } catch (Exception e) {
            obs = 'EX=' + e.getTypeName() + ':' + e.getMessage().left(100);
        }
        System.assert(false, 'EMAILNULL_OBS|' + obs);
    }
}
`, expects: []string{"Draft Email not enabled"}},
	"aura_overloads": {class: "AuraOverloads", source: `@IsTest
private class AuraOverloads {
    // G-54-55-01/07: overloads aren't allowed on @AuraEnabled methods
    // from 55.0.
    @AuraEnabled
    public static String ping(String s) { return 'str:' + s; }
    @AuraEnabled
    public static String ping(Integer i) { return 'int:' + i; }
    @IsTest
    static void probe() {
        System.assert(false, 'AURA_OB_OBS|ping=' + ping('x'));
    }
}
`, expects: []string{"AURA_OB_OBS|ping=str:x"}},
	"aura_scope": {class: "AuraScope", source: `@IsTest
private class AuraScope {
    // G-54-55-05: the scope='global' cache-scope annotation from 55.0.
    @AuraEnabled(cacheable=true scope='global')
    public static String scoped() { return 'SCOPED'; }
    @IsTest
    static void probe() {
        System.assert(false, 'AURA_SCOPE_OBS|' + scoped());
    }
}
`, expects: []string{"AURA_SCOPE_OBS|SCOPED"}},
	"usermode_beta": {class: "UserModeBeta", source: `@IsTest
private class UserModeBeta {
    // G-54-55-06: the USER_MODE query surface (Beta).
    @IsTest
    static void probe() {
        String obs = '';
        try {
            List<Account> rows = Database.query('SELECT Id FROM Account LIMIT 1', AccessLevel.USER_MODE);
            obs = 'QUERY_OK rows=' + rows.size();
        } catch (Exception e) {
            obs = 'EX=' + e.getTypeName() + ':' + e.getMessage().left(90);
        }
        System.assert(false, 'UMB_OBS|' + obs);
    }
}
`, expects: []string{"UMB_OBS|QUERY_OK rows=0"}},
	"assert_pilot": {class: "AssertPilot", source: `@IsTest
private class AssertPilot {
    // G-55-56-01: the Assert class surface.
    @IsTest
    static void probe() {
        Integer x = 1;
        Assert.areEqual(x, 1);
        Assert.isTrue(x == 1);
        Assert.isNull(null);
        Assert.isNotNull(x);
        System.assert(false, 'ASSERT_OBS|all_ran');
    }
}
`, expects: []string{"ASSERT_OBS|all_ran"}},
	"depth_two": {class: "DepthTwo", source: `@IsTest
private class DepthTwo {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH2_OBS|levels=2 rows=' + rows.size());
    }
}
`, expects: []string{"DEPTH2_OBS|levels=2 rows=0"}},
	"depth_three": {class: "DepthThree", source: `@IsTest
private class DepthThree {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel FROM Assets) FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH3_OBS|levels=3 rows=' + rows.size());
    }
}`},
	"depth_four": {class: "DepthFour", source: `@IsTest
private class DepthFour {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH4_OBS|levels=4 rows=' + rows.size());
    }
}`},
	"depth_five": {class: "DepthFive", source: `@IsTest
private class DepthFive {
    // G-57-58-01/04/05: parent-to-child depth on the Apex route.
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
        System.assert(false, 'DEPTH5_OBS|levels=5 rows=' + rows.size());
    }
}`},
	"sp_release": {class: "SpRelease", source: `@IsTest
private class SpRelease {
    // G-59-60-06: savepoints released by Test.startTest()/stopTest().
    @IsTest
    static void probe() {
        Savepoint sp = Database.setSavepoint();
        insert new Account(Name = 'glade-sp');
        Test.startTest();
        Test.stopTest();
        String obs = '';
        try {
            Database.rollback(sp);
            obs = 'ROLLBACK_OK';
        } catch (Exception e) {
            obs = 'ROLLBACK_EX=' + e.getTypeName() + ':' + e.getMessage().left(90);
        }
        System.assert(false, 'SPREL_OBS|' + obs);
    }
}
`, expects: []string{"SPREL_OBS|ROLLBACK_EX=System.TypeException:Savepoint does not exist in this context"}},
	"callout_rollback": {class: "CalloutRollback", source: `@IsTest
private class CalloutRollback {
    // G-59-60-08: a callout after savepoint + rollback.
    public class Mock implements HttpCalloutMock {
        public HTTPResponse respond(HTTPRequest req) {
            HTTPResponse r = new HTTPResponse();
            r.setStatusCode(200);
            r.setBody('MOCK');
            return r;
        }
    }
    @IsTest
    static void probe() {
        Test.setMock(HttpCalloutMock.class, new Mock());
        Integer dmlBefore = Limits.getDmlRows();
        Savepoint sp = Database.setSavepoint();
        insert new Account(Name = 'glade-callout');
        Database.rollback(sp);
        String obs = '';
        try {
            HttpRequest req = new HttpRequest();
            req.setEndpoint('http://glade.example/mock');
            req.setMethod('GET');
            HttpResponse r = new Http().send(req);
            obs = 'CALLOUT_OK status=' + r.getStatusCode() + ' body=' + r.getBody();
        } catch (Exception e) {
            obs = 'CALLOUT_EX=' + e.getTypeName() + ':' + e.getMessage().left(140);
        }
        System.assert(false, 'CORB_OBS|dmlRows=[' + dmlBefore + '->' + Limits.getDmlRows() + ']|' + obs);
    }
}`},
	"iterable_list": {class: "IterableList", source: `@IsTest
private class IterableList {
    // G-59-60-07: a List data type implementing Iterable fails to
    // compile from 60.0.
    public virtual class BaseClass {}
    public class SubClass extends BaseClass {}
    @IsTest
    static void probe() {
        List<SubClass> subClasses = new List<SubClass>();
        Boolean b = subClasses instanceof Iterable<BaseClass>;
        System.assert(false, 'ITER_OBS|instanceof=' + b);
    }
}
`, expects: []string{"ITER_OBS|instanceof=true"}},
	"private_override": {class: "PrivateOverride", source: `@IsTest
private class PrivateOverride {
    // G-60-61-05: a subclass method with a private superclass method's
    // signature is rejected on a current org at both captured APIs.
    public virtual class Parent {
        private String who() { return 'PARENT'; }
        public String callIt() { return who(); }
    }
    public class Child extends Parent {
        public String who() { return 'CHILD'; }
    }
    @IsTest
    static void probe() {
        Parent p = new Child();
        System.assert(false, 'PRIV_OBS|callIt=' + p.callIt());
    }
}`},
	"priv_ctl": {class: "PrivCtl", source: `@IsTest
private class PrivCtl {
    @IsTest
    static void probe() {
        System.assert(false, 'PRIVCTL_OBS|ran');
    }
}
`, expects: []string{"PRIVCTL_OBS|ran"}},
}

// floor50CCompileExpectations names the compile answer each rejected
// native row carries (the row's wrapper is platform formatting; the
// message text is the contract).
var floor50CCompileExpectations = map[string]string{
	"depth_three":      "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.",
	"depth_four":       "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.",
	"depth_five":       "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.",
	"private_override": "Non-virtual, non-abstract methods cannot be overridden: String PrivateOverride.Child.who()",
}

func TestAPI5051ReftoNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50CFixture(t, filepath.Join("testdata", "conformance", "api50_51_refto"), "50.0,51.0", nil)
}

func TestAPI5152GatesNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50CFixture(t, filepath.Join("testdata", "conformance", "api51_52_gates"), "51.0,52.0", nil)
}

func TestAPI5253GatesNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50CFixture(t, filepath.Join("testdata", "conformance", "api52_53_gates"), strings.Join(conformanceAPIs50Through68(), ","), func(id, api string) []string {
		// G-52-53-06, B=53.0 (getid_fail rows): a failed update's
		// SaveResult.getId() is null at 52.0 and the record Id at 53.0;
		// the generated Id text is org state, the null/Id flip is the
		// version key.
		if id == "getid_fail" && api < "53.0" {
			return []string{"GETID_OBS|failedInsert=null", "failedUpdate=null|ctl=001"}
		}
		if id == "getid_fail" && api >= "53.0" {
			return []string{"GETID_OBS|failedInsert=null", "failedUpdate=001", "ctl=001"}
		}
		return nil
	})
}

func TestAPI5354ChangesNativeConformance(t *testing.T) {
	replayReleaseGateMatrix(t, "api53_54_changes", "date_valueof", "id_assign", "describe_access", "email_null")
}

func TestAPI5455GatesNativeConformance(t *testing.T) {
	replayReleaseGateMatrix(t, "api54_55_gates", "aura_overloads", "aura_scope", "usermode_beta")
}

func TestAPI5556GatesNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50CFixture(t, filepath.Join("testdata", "conformance", "api55_56_gates"), "55.0,56.0", nil)
}

func TestAPI5758DepthNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50CFixture(t, filepath.Join("testdata", "conformance", "api57_58_depth"), "57.0,58.0", nil)
}

func TestAPI5960GatesNativeConformance(t *testing.T) {
	replayReleaseGateMatrix(t, "api59_60_gates", "sp_release", "callout_rollback", "iterable_list")
}

func TestAPI6061PrivateNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50CFixture(t, filepath.Join("testdata", "conformance", "api60_61_private"), "50.0,51.0,52.0,53.0,54.0,55.0,56.0,57.0,58.0,59.0,60.0,61.0,62.0,63.0,64.0,65.0,66.0,67.0,68.0", nil)
}

// Rows that cannot yet be replayed remain recorded here.
var floor50CParkedRows = map[string]string{}

// replayFloor50CFixture replays every native row of one capture: the
// probe class (and any staged companion sources) is saved at the row's
// saved-class API and the row's recorded side is asserted — the compile
// answer for rows the platform rejected, the probe's observation line
// for rows it ran.
func replayFloor50CFixture(t *testing.T, dir, apis string, expectsFor func(id, api string) []string) {
	t.Helper()
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) == 0 {
		t.Fatalf("%s: no native rows", dir)
	}
	for _, row := range rows {
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		if route != "istest" || row[6] != api || row[8] != "n/a" {
			t.Fatalf("unexpected native row %q", row)
		}
		if !strings.Contains(apis, api) {
			t.Fatalf("row %s@%s outside this capture", id, api)
		}
		probe, ok := floor50CProbes[id]
		if !ok {
			t.Fatalf("no probe for native row %s", id)
		}
		expects := probe.expects
		if expectsFor != nil {
			if extra := expectsFor(id, api); extra != nil {
				expects = extra
			}
		}
		if len(expects) == 0 && compiled == "false" {
			expects = []string{floor50CCompileExpectations[id]}
		}
		if len(expects) == 0 {
			t.Fatalf("no expectation for native row %s@%s (%s)", id, api, outcome)
		}
		t.Run(id+"@"+api, func(t *testing.T) {
			t.Cleanup(InvalidateRuntimeCaches)
			index, messages := analyzeFloor50CProbe(t, probe, api)
			if compiled == "false" {
				if reason, parked := floor50CParkedRows[id+"@"+api]; parked {
					for _, expect := range expects {
						for _, message := range messages {
							if strings.Contains(message, expect) {
								t.Errorf("stale parked row %s@%s: %s", id, api, reason)
							}
						}
					}
					t.Logf("parked %s@%s: %s", id, api, reason)
					return
				}
				// The platform rejected the class at compile; the row's
				// wrapper (class name, caret, Row/Column) is platform
				// formatting, the message text is the contract.
				for _, expect := range expects {
					found := false
					for _, message := range messages {
						if strings.Contains(message, expect) {
							found = true
							break
						}
					}
					if !found {
						t.Fatalf("native rejects %s@%s with %q; Glade diagnostics=%q (native %q)", id, api, expect, messages, outcome)
					}
				}
				return
			}
			if len(messages) != 0 {
				t.Fatalf("native compiled %s@%s; Glade diagnostics=%q", id, api, messages)
			}
			run := Run(index, Options{SelectedClasses: []string{probe.class}, NoDiskCache: true, Parallelism: 1})
			observed := ""
			observedType := ""
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil {
						continue
					}
					observed = c.Problem.Message
					observedType = c.Problem.Type
				}
			}
			if reason, parked := floor50CParkedRows[id+"@"+api]; parked {
				matches := observed != ""
				if wantType := floor50CProblemTypes[id]; wantType != "" && observedType != wantType {
					matches = false
				}
				for _, expect := range expects {
					if !strings.Contains(observed, expect) {
						matches = false
					}
				}
				if matches {
					t.Errorf("stale parked row %s@%s: %s", id, api, reason)
				}
				t.Logf("parked %s@%s: %s", id, api, reason)
				return
			}
			if observed == "" {
				t.Fatalf("native %s@%s records %q; Glade produced no observation", id, api, outcome)
			}
			// The runner's problem message keeps the platform's text without
			// the exception-type prefix; the type is pinned separately where
			// the native outcome names it.
			if wantType := floor50CProblemTypes[id]; wantType != "" && observedType != wantType {
				t.Fatalf("native %s@%s records %q; Glade problem type %q", id, api, outcome, observedType)
			}
			for _, expect := range expects {
				if !strings.Contains(observed, expect) {
					t.Fatalf("native %s@%s records %q; Glade observed %q", id, api, outcome, observed)
				}
			}
		})
	}
}

// floor50CProblemTypes pins the exception type of an escaped-problem row
// whose native outcome names it (the runner's message text alone keeps no
// type prefix).
var floor50CProblemTypes = map[string]string{
	"email_null": "System.UnexpectedException",
}

func analyzeFloor50CProbe(t *testing.T, probe floor50CProbe, api string) (typesys.Index, []string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%s"}`, api))
	rel := filepath.Join("force-app", "main", "default", "classes", probe.class+".cls")
	writeFile(t, filepath.Join(root, rel), probe.source)
	writeFile(t, filepath.Join(root, rel+"-meta.xml"), fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", api))
	for path, source := range probe.files {
		writeFile(t, filepath.Join(root, path), source)
		if strings.HasSuffix(path, ".cls") {
			writeFile(t, filepath.Join(root, path+"-meta.xml"), fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", api))
		}
	}
	index := loadTestIndex(t, root)
	analysis := sema.Analyze(index)
	messages := make([]string, 0, 2)
	for _, d := range append(append([]diagnosticpkg.Diagnostic(nil), index.Diagnostics...), analysis.Diagnostics...) {
		if d.Severity == diagnosticpkg.Error {
			// Native-row replays assert the platform's own text when
			// a diagnostic carries it (annotations_conformance and
			// abstract_override follow the same convention).
			message := d.Message
			if d.NativeMessage != "" {
				message = d.NativeMessage
			}
			messages = append(messages, message)
		}
	}
	return index, messages
}

func releaseGateAPIs() []string {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, strconv.Itoa(major)+".0")
	}
	return apis
}

// Replay the complete diagnostic or named test result for each saved-class API.
func replayReleaseGateMatrix(t *testing.T, family string, ids ...string) {
	t.Helper()
	t.Cleanup(InvalidateRuntimeCaches)
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", family, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	remaining := make(map[string]bool)
	for _, api := range releaseGateAPIs() {
		for _, id := range ids {
			remaining[id+"@"+api] = true
		}
	}
	for _, row := range rows {
		id, api, outcome := row[0], row[1], row[5]
		key := id + "@" + api
		if !remaining[key] {
			t.Fatalf("unexpected or duplicate native row %s", key)
		}
		delete(remaining, key)
		t.Run(key, func(t *testing.T) {
			t.Cleanup(InvalidateRuntimeCaches)
			probe, ok := floor50CProbes[id]
			if !ok || row[2] != "istest" || row[6] != api || row[7] != "n/a" || row[8] != "n/a" {
				t.Fatalf("invalid native row: %q", row)
			}
			index, messages := analyzeFloor50CProbe(t, probe, api)
			if row[3] == "false" {
				want, ok := strings.CutPrefix(outcome, probe.class+": ")
				if !ok || row[4] != "false" || !slices.Equal(slices.Compact(messages), []string{want}) {
					t.Fatalf("native rejection %q; Glade diagnostics %q", outcome, messages)
				}
				return
			}
			if row[3] != "true" || row[4] != "Failed" || len(messages) != 0 {
				t.Fatalf("native row %q; Glade diagnostics %q", row, messages)
			}
			run := Run(index, Options{SelectedClasses: []string{probe.class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one probe result: %+v", run.Summary())
			}
			c := run.Suites[0].Cases[0]
			if c.MethodName != "probe" || c.Status != testreport.StatusFail || c.Problem == nil {
				t.Fatalf("expected a failing probe: %+v", c)
			}
			got := "probe=Fail " + c.Problem.Type + ": " + c.Problem.NativeResultMessage()
			if got != outcome {
				t.Fatalf("native %q; Glade %q", outcome, got)
			}
		})
	}
	if len(remaining) != 0 {
		t.Fatalf("missing native rows: %v", slices.Sorted(maps.Keys(remaining)))
	}
}
