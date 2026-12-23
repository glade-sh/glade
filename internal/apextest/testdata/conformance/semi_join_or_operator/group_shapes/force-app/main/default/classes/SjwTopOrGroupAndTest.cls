@IsTest private class SjwTopOrGroupAndTest { @IsTest static void run() {
List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) AND Amount > 0) OR Name = 'x'];
System.assertEquals(0, rows.size());
} }
