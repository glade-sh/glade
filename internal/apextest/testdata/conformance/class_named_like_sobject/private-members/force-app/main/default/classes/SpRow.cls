public class SpRow {
    void f(Schema.Account a, List<Schema.Account> xs) {
        Object o = [SELECT Name FROM Account][0].Name;
        o = [SELECT Phone FROM Account].Phone;
        o = a.Contacts[0].Email;
        o = xs[0].Contacts[0]?.Email;
    }
}
