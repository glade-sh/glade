public class OvtDecInt {
    public String got;
    public Integer made;
    public static String m(Integer given) { return 'narrow'; }
    public String i(Integer given) { return 'narrow'; }
    public static String m(Decimal given) { return 'wide'; }
    public String i(Decimal given) { return 'wide'; }
    public OvtDecInt(Integer mark, Integer given) { this.made = mark; this.got = 'narrow'; }
    public OvtDecInt(Integer mark, Decimal given) { this.made = mark; this.got = 'wide'; }
}
