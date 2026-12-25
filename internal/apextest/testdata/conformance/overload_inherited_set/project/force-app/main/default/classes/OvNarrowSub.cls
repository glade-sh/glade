public class OvNarrowSub extends OvWideBase {
    public String told(String what) { return 'sub text'; }
    public String viaThis(Object x) { return this.told(x); }
    public String plain(Object x) { return told(x); }
    public String viaThisText() { return this.told('x'); }
}
