public class HolTypedListAccount {
    public static HolTypedListAccount kept;
    public static List<Account> common;
    public List<Account> typed;
    public Object loosely;
    public static void start() { common = new List<Account>{ new Account() }; kept = new HolTypedListAccount(); kept.loosely = common; }
    public static void viaObject() { ((List<Account>) kept.loosely).add(new Account()); }
    public static void viaStatic() { common.add(new Account()); }
}
