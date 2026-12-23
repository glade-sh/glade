public class UsaStat {
    static String level;
    static String usaOther;
    public enum Level { LOW }
    static void st() {
        Object a = Level.LOW;
        Object b = UsaOther.FOO;
        Object c = UsaOther.bar();
    }
    void ins() {
        Object a = Level.LOW;
        Object b = UsaOther.FOO;
    }
    static void loc() {
        String usaPar;
        Object b = UsaPar.class;
        Integer usaOther;
        Object c = UsaOther.FOO;
    }
}
