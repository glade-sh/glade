public class OvtInt {
    public String got;
    public Integer made;
    public static String m(Integer given) { return 'narrow'; }
    public String i(Integer given) { return 'narrow'; }
    public static String m(Object given) { return 'wide'; }
    public String i(Object given) { return 'wide'; }
    public OvtInt(Integer mark, Integer given) { this.made = mark; this.got = 'narrow'; }
    public OvtInt(Integer mark, Object given) { this.made = mark; this.got = 'wide'; }
}
