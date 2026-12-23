@IsTest private class SjDynChildOrGroupAndTest { @IsTest static void run() {
Account a = new Account(Name='Example'); insert a;
Contact c = new Contact(LastName='Contact', AccountId=a.Id); insert c;
Opportunity o1 = new Opportunity(Name='Selected', StageName='Prospecting', CloseDate=Date.today(), AccountId=a.Id);
Opportunity o2 = new Opportunity(Name='Other', StageName='Closed Won', CloseDate=Date.today(), AccountId=a.Id);
insert new List<Opportunity>{o1,o2};
insert new OpportunityContactRole(OpportunityId=o1.Id, ContactId=c.Id, Role='Decision Maker');
Id accountId = a.Id;
String outcome;
try { List<SObject> rows = Database.query('SELECT Id, (SELECT Id FROM Opportunities WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = \'Closed Won\') AND Name != null) FROM Account WHERE Id = :accountId'); outcome = 'rows=' + rows.size(); }
catch (QueryException e) { outcome = 'QueryException: ' + e.getMessage(); }
System.assertEquals('expected-failure', outcome);
} }
