public class OvtDecLong {
    public String got;
    public Integer made;
    public static String m(Long given) { return 'narrow'; }
    public String i(Long given) { return 'narrow'; }
    public static String m(Decimal given) { return 'wide'; }
    public String i(Decimal given) { return 'wide'; }
    public OvtDecLong(Integer mark, Long given) { this.made = mark; this.got = 'narrow'; }
    public OvtDecLong(Integer mark, Decimal given) { this.made = mark; this.got = 'wide'; }
}
