public class UqnUse {
    public enum Kind { ONE }
    public void run() {
        Account.SObjectType.none(1, 'x');
        Account.SObjectType.none(null);
        Schema.Account.fields.none(1, 'x');
        Kind.values(1, null);
        Kind.valueOf(1, 'x');
        Kind.ONE.none(1, null);
        UqnUse.Kind.ONE.none(Account.class, 1.5);
    }
}
