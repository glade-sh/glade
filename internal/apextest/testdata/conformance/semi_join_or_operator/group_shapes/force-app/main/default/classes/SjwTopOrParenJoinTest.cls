@IsTest private class SjwTopOrParenJoinTest { @IsTest static void run() {
List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole)) OR Name = 'x'];
System.assertEquals(0, rows.size());
} }
