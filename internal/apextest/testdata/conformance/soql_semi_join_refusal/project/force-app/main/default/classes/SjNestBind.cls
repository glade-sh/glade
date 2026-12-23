@IsTest private class SjNestBind { @IsTest static void rejected() {
String role = 'Decision Maker'; List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE Role = :role AND OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account];
} }
