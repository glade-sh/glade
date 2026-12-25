public class OvtDec {
    public String got;
    public Integer made;
    public static String m(Decimal given) { return 'narrow'; }
    public String i(Decimal given) { return 'narrow'; }
    public static String m(Object given) { return 'wide'; }
    public String i(Object given) { return 'wide'; }
    public OvtDec(Integer mark, Decimal given) { this.made = mark; this.got = 'narrow'; }
    public OvtDec(Integer mark, Object given) { this.made = mark; this.got = 'wide'; }
}
