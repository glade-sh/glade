@IsTest private class SjRootAndOrGroupTest { @IsTest static void run() {
Account a = new Account(Name='Example'); insert a;
Contact c = new Contact(LastName='Contact', AccountId=a.Id); insert c;
Opportunity o1 = new Opportunity(Name='Selected', StageName='Prospecting', CloseDate=Date.today(), AccountId=a.Id);
Opportunity o2 = new Opportunity(Name='Other', StageName='Closed Won', CloseDate=Date.today(), AccountId=a.Id);
insert new List<Opportunity>{o1,o2};
insert new OpportunityContactRole(OpportunityId=o1.Id, ContactId=c.Id, Role='Decision Maker');
List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE Name != null AND (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'Closed Won')];
System.assertEquals(2, rows.size());
} }
