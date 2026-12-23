@IsTest private class SjNestMain { @IsTest static void rejected() {
List<Account> rows = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE AccountId IN (SELECT Id FROM Account))];
} }
