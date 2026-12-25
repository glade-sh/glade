public class OvPriThis extends OvPriBase {
    public String told(Object what) { return 'sub object'; }
    public String viaThis() { return this.told('x'); }
}
