public class FqDyn {
    void a() { List<SObject> r = Database.query('SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = \'a\''.replace('x', 'y')); }
}
