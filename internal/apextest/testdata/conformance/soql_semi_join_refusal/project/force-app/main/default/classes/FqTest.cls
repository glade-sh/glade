@IsTest
private class FqTest {
    @TestSetup static void s() { insert [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a']; }
    @IsTest static void t() { Contact c = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a']; }
}
