@IsTest private class SjNestObjects { @IsTest static void rejected() {
List<Account> rows = [SELECT Id, Name, (SELECT Id FROM Opportunities WHERE Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE ContactId IN (SELECT Id FROM Contact))) FROM Account];
} }
