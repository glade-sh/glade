@IsTest private class SjNestShort { @IsTest static void rejected() {
List<Account> rows = [SELECT (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account];
} }
