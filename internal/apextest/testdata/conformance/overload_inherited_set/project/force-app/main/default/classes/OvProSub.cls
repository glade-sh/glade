public class OvProSub extends OvProBase {
    public String told(Object what) { return 'sub object'; }
    public String viaThis() { return this.told('x'); }
    public String plain() { return told('x'); }
}
