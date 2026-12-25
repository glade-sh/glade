public class OvtLongInt {
    public String got;
    public Integer made;
    public static String m(Integer given) { return 'narrow'; }
    public String i(Integer given) { return 'narrow'; }
    public static String m(Long given) { return 'wide'; }
    public String i(Long given) { return 'wide'; }
    public OvtLongInt(Integer mark, Integer given) { this.made = mark; this.got = 'narrow'; }
    public OvtLongInt(Integer mark, Long given) { this.made = mark; this.got = 'wide'; }
}
