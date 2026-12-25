public class OvtLCls {
    public String got;
    public Integer made;
    public static String m(List<OvtChild> given) { return 'narrow'; }
    public String i(List<OvtChild> given) { return 'narrow'; }
    public static String m(List<OvtParent> given) { return 'wide'; }
    public String i(List<OvtParent> given) { return 'wide'; }
    public OvtLCls(Integer mark, List<OvtChild> given) { this.made = mark; this.got = 'narrow'; }
    public OvtLCls(Integer mark, List<OvtParent> given) { this.made = mark; this.got = 'wide'; }
}
