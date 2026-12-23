public class FqCount {
    void a() {
        Integer n = [SELECT COUNT() FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
        List<AggregateResult> g = [SELECT LastName, COUNT(Id) FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a' GROUP BY LastName];
    }
}
