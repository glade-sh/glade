public class SrWrite {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        xs[0].Account.Owner.LastName = 'x';
        xs[0].Account.Name = 'x';
        c.Account.Name = 'x';
        xs[0].Account.Phone = '1';
    }
}
