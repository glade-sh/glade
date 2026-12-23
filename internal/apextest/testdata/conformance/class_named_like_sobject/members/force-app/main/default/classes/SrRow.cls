public class SrRow {
    void f(Object z) {
        Object o = [SELECT Owner.Name FROM Account][0].Owner.Name;
        o = [SELECT Owner.Name FROM Account].Owner?.Name;
        o = [SELECT Phone FROM Account][0].Phone.length();
        o = [SELECT Id, (SELECT LastName FROM Contacts) FROM Account][0].Contacts[0].LastName;
    }
}
