public class UsaPI {
    UsaOther level;
    UsaOther usaOther { get; set; }
    public enum Level { LOW }
    public void run() {
        Object a = Level.LOW;
        Level b = Level.LOW;
        // open: Object c = Level.values();
        // open: Object d = Level.LOW.name();
        // open: Object e = Level.valueOf('LOW');
        // open: Object f = Level.LOW.ordinal();
        // open: Object h = UsaOther.FOO;
        // open: Object i = UsaOther.bar();
        // open: Object j = UsaOther.Kind.K1;
        // open: Object k = UsaOther.FOO.length();
        // open: Object l = UsaOther.Kind.values();
    }
}
