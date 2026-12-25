public class OvtFace {
    public String got;
    public Integer made;
    public static String m(OvtChild given) { return 'narrow'; }
    public String i(OvtChild given) { return 'narrow'; }
    public static String m(OvtShape given) { return 'wide'; }
    public String i(OvtShape given) { return 'wide'; }
    public OvtFace(Integer mark, OvtChild given) { this.made = mark; this.got = 'narrow'; }
    public OvtFace(Integer mark, OvtShape given) { this.made = mark; this.got = 'wide'; }
}
