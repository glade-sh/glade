public class OvPriSub extends OvPriBase {
    public String told(Object what) { return 'sub object'; }
    public String viaThisObject() { Object x = 'x'; return this.told(x); }
}
