@IsTest private class SjNestAssign { @IsTest static void rejected() { List<Account> rows;
rows = [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account];
} }
