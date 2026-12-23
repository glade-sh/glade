public class UsaSub extends UsaPar {
    public enum Mode { LOW }
    static void st() {
        Object a = Mode.LOW;
        Object b = UsaOther.FOO;
        Object c = UsaOther.bar();
    }
    void ins() {
        Object a = Mode.LOW;
        Object b = UsaOther.FOO;
        Object c = UsaOther.bar();
    }
}
