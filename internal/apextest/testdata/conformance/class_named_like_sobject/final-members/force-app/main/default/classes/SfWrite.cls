public class SfWrite {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        c.Account.Name = 'x';
        xs[0].Account.Name = 'x';
        c.Account.Phone = '2';
        xs[0].Account.Phone = '2';
        c.Account.Site = 's';
        xs[0].Account.Site = 's';
    }
}
