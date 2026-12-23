public class FqArg {
    void a() {
        System.debug([SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a']);
        Set<Id> s = new Map<Id, Contact>([SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') AND FirstName != null]).keySet();
    }
}
