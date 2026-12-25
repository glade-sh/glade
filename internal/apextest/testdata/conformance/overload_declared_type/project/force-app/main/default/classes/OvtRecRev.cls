public class OvtRecRev {
    public String got;
    public Integer made;
    public static String m(SObject given) { return 'wide'; }
    public String i(SObject given) { return 'wide'; }
    public static String m(Account given) { return 'narrow'; }
    public String i(Account given) { return 'narrow'; }
    public OvtRecRev(Integer mark, SObject given) { this.made = mark; this.got = 'wide'; }
    public OvtRecRev(Integer mark, Account given) { this.made = mark; this.got = 'narrow'; }
}
