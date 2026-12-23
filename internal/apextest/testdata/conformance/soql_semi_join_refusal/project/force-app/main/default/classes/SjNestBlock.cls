@IsTest private class SjNestBlock { @IsTest static void rejected() { if (true) {
List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account];
} } }
