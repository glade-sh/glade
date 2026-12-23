@IsTest private class SjNestTwoFields { @IsTest static void rejected() {
List<Account> rows = [SELECT Id, Name, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account];
} }
