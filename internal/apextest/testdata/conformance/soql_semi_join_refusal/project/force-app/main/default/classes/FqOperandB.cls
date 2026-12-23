public class FqOperandB {
    void a() {
        List<Contact> r = [SELECT Id FROM Contact WHERE Id IN (SELECT Id, ContactId FROM Case)];
        List<Contact> s = [SELECT Id FROM Contact WHERE LastName IN (SELECT ContactId FROM Case)];
        List<Contact> t = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM Case) AND Id IN (SELECT WhoId FROM Task) AND Id IN (SELECT ContactId FROM OpportunityContactRole)];
    }
}
