public class OvSub extends OvBase {
    public override String told(Object what) { return 'sub object'; }
    public String viaThis() { return this.told('x'); }
    public String plain() { return told('x'); }
    public String viaSuper() { return super.told('x'); }
    public String viaThisObject() { Object x = 'x'; return this.told(x); }
    public String plainObject() { Object x = 'x'; return told(x); }
    public String viaSuperObject() { Object x = 'x'; return super.told(x); }
}
