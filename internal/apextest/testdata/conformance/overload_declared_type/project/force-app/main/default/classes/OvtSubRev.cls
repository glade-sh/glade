public class OvtSubRev {
    public String got;
    public Integer made;
    public static String m(OvtParent given) { return 'wide'; }
    public String i(OvtParent given) { return 'wide'; }
    public static String m(OvtChild given) { return 'narrow'; }
    public String i(OvtChild given) { return 'narrow'; }
    public OvtSubRev(Integer mark, OvtParent given) { this.made = mark; this.got = 'wide'; }
    public OvtSubRev(Integer mark, OvtChild given) { this.made = mark; this.got = 'narrow'; }
}
