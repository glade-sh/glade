@IsTest private class SjNestBindAfter { @IsTest static void rejected() {
String n = 'x'; List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity WHERE Name = :n))) FROM Account];
} }
