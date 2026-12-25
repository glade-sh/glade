public abstract class OvAbsBase {
    public abstract String told(Object what);
    public String told(String what) { return 'base text'; }
    public String inBase() { return told('x'); }
    public String inBaseObject() { Object x = 'x'; return told(x); }
}
