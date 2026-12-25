public class OvtDblInt {
    public String got;
    public Integer made;
    public static String m(Integer given) { return 'narrow'; }
    public String i(Integer given) { return 'narrow'; }
    public static String m(Double given) { return 'wide'; }
    public String i(Double given) { return 'wide'; }
    public OvtDblInt(Integer mark, Integer given) { this.made = mark; this.got = 'narrow'; }
    public OvtDblInt(Integer mark, Double given) { this.made = mark; this.got = 'wide'; }
}
