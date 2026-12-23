public class FqSpace {
    void a() {
        List<Contact> r = [   SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
        List<Contact> q = [
            SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'
        ];
        List<Contact> p = [ /* c */
            // d
            SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') AND FirstName != null];
    }
}
