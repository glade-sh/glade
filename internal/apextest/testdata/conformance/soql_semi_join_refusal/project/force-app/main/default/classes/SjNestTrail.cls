@IsTest private class SjNestTrail { @IsTest static void rejected() {
List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account WHERE Name != null ORDER BY Name LIMIT 10];
} }
