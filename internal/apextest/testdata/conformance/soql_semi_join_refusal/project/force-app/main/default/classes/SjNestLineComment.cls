@IsTest private class SjNestLineComment { @IsTest static void rejected() {
List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole // c
 WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account];
} }
