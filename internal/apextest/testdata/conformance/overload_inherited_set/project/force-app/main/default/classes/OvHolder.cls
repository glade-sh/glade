public class OvHolder {
    public virtual class PartBase { public String told(String what) { return 'part base text'; } }
    public class Part extends PartBase {
        public String told(Object what) { return 'part object'; }
        public String viaThis() { return this.told('x'); }
        public String plain() { return told('x'); }
    }
}
