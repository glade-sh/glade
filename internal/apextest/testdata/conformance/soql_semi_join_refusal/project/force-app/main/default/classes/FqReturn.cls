public class FqReturn {
    public List<Contact> a() {
        return [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
    }
    public Integer b() {
        return [SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') AND FirstName != null].size();
    }
}
