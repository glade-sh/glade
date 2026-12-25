public class OvStaticSub extends OvStaticBase {
    public static String told(Object what) { return 'sub object'; }
    public static String plain() { return told('x'); }
    public static String named() { return OvStaticSub.told('x'); }
    public String fromInstance() { return told('x'); }
}
