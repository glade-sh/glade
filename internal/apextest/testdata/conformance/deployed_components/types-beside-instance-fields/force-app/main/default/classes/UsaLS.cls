public class UsaLS {
    List<String> level;
    List<String> usaOther { get; set; }
    public enum Level { LOW }
    public static void run() {
        Object a = Level.LOW;
        Level b = Level.LOW;
        Object c = Level.values();
        Object d = Level.LOW.name();
        Object e = Level.valueOf('LOW');
        Object f = Level.LOW.ordinal();
        Object h = UsaOther.FOO;
        Object i = UsaOther.bar();
        Object j = UsaOther.Kind.K1;
        Object k = UsaOther.FOO.length();
        Object l = UsaOther.Kind.values();
    }
}
