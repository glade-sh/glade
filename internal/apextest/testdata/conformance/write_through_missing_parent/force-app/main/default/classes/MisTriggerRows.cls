public class MisTriggerRows {
    public static String place;
    public static String what;
    public static String seen;
    public static void fire(String now, Account a) {
        if (now == place) {
            seen = MisRun.op(what, a);
        }
    }
}
