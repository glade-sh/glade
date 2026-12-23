public inherited sharing class SjNestInner {
    public class Loader {
        public List<Account> load() { return [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole WHERE OpportunityId IN (SELECT Id FROM Opportunity))) FROM Account]; }
    }
}
