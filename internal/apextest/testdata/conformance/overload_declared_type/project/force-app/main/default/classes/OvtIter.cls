public class OvtIter {
    public String got;
    public Integer made;
    public static String m(List<Account> given) { return 'narrow'; }
    public String i(List<Account> given) { return 'narrow'; }
    public static String m(Iterable<Account> given) { return 'wide'; }
    public String i(Iterable<Account> given) { return 'wide'; }
    public OvtIter(Integer mark, List<Account> given) { this.made = mark; this.got = 'narrow'; }
    public OvtIter(Integer mark, Iterable<Account> given) { this.made = mark; this.got = 'wide'; }
}
