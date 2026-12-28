package apextest

import "testing"

// NATIVE job_sharing/org.tsv:319,323. Only own2 is visible and has no child.
func TestSharingCountAfterAntiJoin(t *testing.T) {
	runSharingCheck(t, `
 Integer n = [SELECT COUNT() FROM JsP__c WHERE Name IN ('adm1','own2')
 AND Id NOT IN (SELECT P__c FROM JsC__c) LIMIT 1];
 System.assertEquals(1,n);
 `)
}

func TestSharingBeforeQueryWindow(t *testing.T) {
	runSharingCheck(t, `
 System.assertEquals(1,Database.countQuery('SELECT COUNT() FROM JsP__c LIMIT 2 OFFSET 3'));
 System.assertEquals(0,[SELECT COUNT() FROM JsP__c LIMIT 1 OFFSET 4]);
 List<JsP__c> rows = [SELECT Name FROM JsP__c ORDER BY Name LIMIT 1 OFFSET 1];
 System.assertEquals('own1',rows[0].Name);
 List<AggregateResult> groups = [SELECT Name,COUNT(Id) total FROM JsP__c
 GROUP BY Name ORDER BY Name LIMIT 1 OFFSET 1];
 System.assertEquals('own1',groups[0].get('Name'));
 System.assertEquals(1,groups[0].get('total'));
 List<AggregateResult> totals = [SELECT COUNT(N__c) n, SUM(N__c) total FROM JsP__c GROUP BY CreatedById LIMIT 1];
 System.assertEquals(4,totals[0].get('n'));
 System.assertEquals(4,totals[0].get('total'));
 `)
}

// NATIVE job_sharing/org.tsv:319,323 acc and con. The owner needs no share.
func TestSharingAccountOwnerJoin(t *testing.T) {
	runSharingCheck(t, `
 List<Account> a = [SELECT Name FROM Account WHERE Id IN (SELECT AccountId FROM Contact)];
 System.assertEquals('aown',JsKit.names(a,'Name'));
 `)
}

func TestSharingControlledContacts(t *testing.T) {
	runSharingCheck(t, `
 System.assertEquals('kown',JsKit.names([SELECT LastName FROM Contact],'LastName'));
 System.assertEquals(1,[SELECT COUNT() FROM Contact]);
 System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Id NOT IN (SELECT AccountId FROM Contact)]);
 `)
}

// NATIVE q3semijoin/org.tsv:4-5 and job_sharing/org.tsv:127,319,323.
// A hidden Case must not contribute to either child predicate.
func TestSharingChildJoin(t *testing.T) {
	runSharingSetup(t, `
 Contact c = [SELECT Id FROM Contact WHERE LastName='kown' WITH SYSTEM_MODE];
 c.OwnerId = JsKit.u().Id;
 update as system c;
 insert as system new Case(Subject='hidden',ContactId=c.Id);
 `, `
 List<Account> yes = [SELECT Id,(SELECT Id FROM Contacts WHERE Id IN
 (SELECT ContactId FROM Case)) FROM Account];
 List<Account> no = Database.query('SELECT Id,(SELECT Id FROM Contacts WHERE Id NOT IN (SELECT ContactId FROM Case)) FROM Account');
 System.assertEquals(0,yes[0].Contacts.size());
 System.assertEquals(1,no[0].Contacts.size());
 `)
}

// NATIVE list_setting_runas_standard_user/org.tsv:3. Record sharing does
// not hide a setting created by someone else. Object grants still apply.
func TestSharingSettingCreatorJoin(t *testing.T) {
	runSharingSetup(t, `
 insert as system new JsS__c(SetupOwnerId=UserInfo.getUserId(),V__c='v');
 `, `
 List<User> creators = [SELECT Id FROM User WHERE Id IN (SELECT CreatedById FROM JsS__c) WITH SYSTEM_MODE];
 System.assertEquals(1,creators.size());
 System.assertNotEquals(UserInfo.getUserId(),creators[0].Id);
 `)
}

// NATIVE owner_rules_more/org.tsv:74-105. Only new records check their
// parent. A failed row does not consume the successful rows on either side.
func TestSharingUpsertCreatesLookup(t *testing.T) {
	runSharingCheck(t, `
 Id hidden = JsKit.id('JsP__c','adm1');
 Id own = JsKit.id('JsP__c','own1');
 String denied = 'INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY';
 List<JsL__c> links = new List<JsL__c>{new JsL__c(Name='x',P__c=own),
    new JsL__c(Name='x',P__c=hidden),new JsL__c(Name='x')};
 List<Database.UpsertResult> results = Database.upsert(links,false);
 System.assertEquals(3,results.size());
 System.assertEquals('ok',JsKit.ur(results[0]));
 System.assert(results[0].isCreated());
 System.assertEquals(denied,JsKit.ur(results[1]));
 System.assertEquals(null,links[1].Id);
 System.assertEquals('ok',JsKit.ur(results[2]));
 System.assertEquals(1,[SELECT COUNT() FROM JsL__c WHERE Name='x' AND P__c=:own]);
 System.assertEquals(0,[SELECT COUNT() FROM JsL__c WHERE Name='x' AND P__c=:hidden]);
 Database.UpsertResult changed=Database.upsert(new JsL__c(Id=links[0].Id,Name='changed'),false);
 System.assertEquals('ok',JsKit.ur(changed));
 System.assert(!changed.isCreated());
 try {
   Database.upsert(new List<JsC__c>{new JsC__c(Name='first',P__c=own),
     new JsC__c(Name='second',P__c=hidden)},true,AccessLevel.SYSTEM_MODE);
   System.assert(false);
 } catch (DmlException e) {
   System.assertEquals(denied,String.valueOf(e.getDmlStatusCode(0)));
 }
 System.assertEquals(0,[SELECT COUNT() FROM JsC__c WHERE Name='first']);
 `)
}

func TestSharingGroupCaseInChildQuery(t *testing.T) {
	runSharingSetup(t, `
 Group readers = new Group(Name='Readers',DeveloperName='Readers',Type='Regular');
 System.runAs(new User(Id=UserInfo.getUserId())) {
   insert as system readers;
   insert as system new GroupMember(GroupId=readers.Id,UserOrGroupId=JsKit.u().Id);
 }
 Case c = new Case(AccountId=JsKit.id('Account','aown'),Subject='shared');
 insert as system c;
 insert as system new CaseShare(CaseId=c.Id,UserOrGroupId=readers.Id,CaseAccessLevel='Read',RowCause='Manual');
 `, `
 Account a = [SELECT Id,(SELECT Subject FROM Cases) FROM Account WHERE Name='aown' WITH SYSTEM_MODE];
 System.assertEquals(1,a.Cases.size());
 System.assertEquals('shared',a.Cases[0].Subject);
 `)
}
