public class OvtORec {
    public String got;
    public Integer made;
    public static String m(SObject given) { return 'narrow'; }
    public String i(SObject given) { return 'narrow'; }
    public static String m(Object given) { return 'wide'; }
    public String i(Object given) { return 'wide'; }
    public OvtORec(Integer mark, SObject given) { this.made = mark; this.got = 'narrow'; }
    public OvtORec(Integer mark, Object given) { this.made = mark; this.got = 'wide'; }
}
