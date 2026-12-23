public class UsaTI {
    Datetime level;
    Datetime usaOther { get; set; }
    public enum Level { LOW }
    public void run() {
        Object a = Level.LOW;
        Level b = Level.LOW;
        // open: Object c = Level.values();
        Object d = Level.LOW.name();
        // open: Object e = Level.valueOf('LOW');
        Object f = Level.LOW.ordinal();
        Object h = UsaOther.FOO;
        // open: Object i = UsaOther.bar();
        Object j = UsaOther.Kind.K1;
        Object k = UsaOther.FOO.length();
        Object l = UsaOther.Kind.values();
    }
}
