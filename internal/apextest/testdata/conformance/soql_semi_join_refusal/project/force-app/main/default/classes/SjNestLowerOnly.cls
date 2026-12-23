@IsTest private class SjNestLowerOnly { @IsTest static void rejected() {
List<Account> rows = [select Id, (select Id from Contacts where Id in (select ContactId from OpportunityContactRole where OpportunityId in (select Id from Opportunity))) from Account];
} }
