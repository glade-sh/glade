public class SrArg {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        g(xs[0].Account.Phone);
        h(xs[0].Account.Owner);
        k(xs[0].Account);
        }
    void g(String s) {}
    void h(Schema.User u) {}
    void k(Schema.Account a) {
    }
}
