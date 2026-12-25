public class OvSubFirst extends OvSubFirstBase {
    public override String told(Object what) { return 'sub object'; }
    public String viaThis() { return this.told('x'); }
    public String plain() { return told('x'); }
}
