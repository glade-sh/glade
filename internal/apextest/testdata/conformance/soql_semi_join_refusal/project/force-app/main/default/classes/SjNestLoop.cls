public without sharing class SjNestLoop {
    public static Integer count() {
        Integer n = 0;
        for (Account a : [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account]) { n++; }
        return n;
    }
}
