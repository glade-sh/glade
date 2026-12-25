public class OvtFaceRev {
    public String got;
    public Integer made;
    public static String m(OvtShape given) { return 'wide'; }
    public String i(OvtShape given) { return 'wide'; }
    public static String m(OvtChild given) { return 'narrow'; }
    public String i(OvtChild given) { return 'narrow'; }
    public OvtFaceRev(Integer mark, OvtShape given) { this.made = mark; this.got = 'wide'; }
    public OvtFaceRev(Integer mark, OvtChild given) { this.made = mark; this.got = 'narrow'; }
}
