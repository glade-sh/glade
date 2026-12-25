public class OvAbsSub extends OvAbsBase {
    public override String told(Object what) { return 'sub object'; }
    public String viaThis() { return this.told('x'); }
}
