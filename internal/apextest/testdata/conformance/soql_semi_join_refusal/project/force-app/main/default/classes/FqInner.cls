public class FqInner {
    public class In1 {
        public List<Account> x() { return [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') FROM Account]; }
    }
    public virtual class In2 { { List<Contact> z = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a']; } }
}
