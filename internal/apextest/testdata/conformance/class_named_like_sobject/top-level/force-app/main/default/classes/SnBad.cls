public class SnBad {
    void run(Schema.Contact c, List<Schema.Contact> xs) {
        Object o;
        o = c.Account?.foo;
        o = xs[0].Account.foo;
        o = c.Account?.NoSuchField;
        c.Account.run();
    }
}
