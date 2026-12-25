public class OvtLng {
    public String got;
    public Integer made;
    public static String m(Long given) { return 'narrow'; }
    public String i(Long given) { return 'narrow'; }
    public static String m(Object given) { return 'wide'; }
    public String i(Object given) { return 'wide'; }
    public OvtLng(Integer mark, Long given) { this.made = mark; this.got = 'narrow'; }
    public OvtLng(Integer mark, Object given) { this.made = mark; this.got = 'wide'; }
}
