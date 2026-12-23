public class UsaBlk {
    String level;
    String usaOther;
    enum Level { LOW }
    static Object a = Level.LOW;
    static Object b = UsaOther.FOO;
    // open: Object c = Level.LOW;
    // open: Object d = UsaOther.FOO;
    static { Object x = Level.LOW; Object y = UsaOther.FOO; }
    static Object p { get { Object z = UsaOther.FOO; return Level.LOW; } set; }
    Object q { get { return Level.LOW; } set; }
    { Object x = Level.LOW; }
    public UsaBlk() { Object x = Level.LOW; }
}
