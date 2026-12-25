public class OvPlainSub extends OvPlainBase {
    public String told(Object what) { return 'sub object'; }
    public String viaThis() { return this.told('x'); }
    public String plain() { return told('x'); }
    public String viaThisObject() { Object x = 'x'; return this.told(x); }
}
