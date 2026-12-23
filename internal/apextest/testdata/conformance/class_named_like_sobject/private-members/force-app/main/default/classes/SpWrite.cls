public class SpWrite {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        xs[0].Account.Name = 'x';
        c.Account.Name = 'x';
        c.Account.Phone = '1';
    }
}
