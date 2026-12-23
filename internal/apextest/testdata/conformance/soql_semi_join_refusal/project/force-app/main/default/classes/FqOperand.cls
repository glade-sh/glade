public class FqOperand {
    void a() {
        List<Contact> r = [SELECT Id FROM Contact WHERE Id IN (SELECT Id FROM Contact)];
        List<Contact> s = [SELECT Id FROM Contact WHERE Account.Owner.Id IN (SELECT OwnerId FROM Opportunity)];
        List<Contact> t = [SELECT Id FROM Contact WHERE Id IN (SELECT Name FROM Account)];
    }
}
