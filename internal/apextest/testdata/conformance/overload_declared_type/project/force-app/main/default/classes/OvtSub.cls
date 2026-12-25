public class OvtSub {
    public String got;
    public Integer made;
    public static String m(OvtChild given) { return 'narrow'; }
    public String i(OvtChild given) { return 'narrow'; }
    public static String m(OvtParent given) { return 'wide'; }
    public String i(OvtParent given) { return 'wide'; }
    public OvtSub(Integer mark, OvtChild given) { this.made = mark; this.got = 'narrow'; }
    public OvtSub(Integer mark, OvtParent given) { this.made = mark; this.got = 'wide'; }
}
