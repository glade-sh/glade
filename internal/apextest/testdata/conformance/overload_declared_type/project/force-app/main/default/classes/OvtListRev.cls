public class OvtListRev {
    public String got;
    public Integer made;
    public static String m(List<SObject> given) { return 'wide'; }
    public String i(List<SObject> given) { return 'wide'; }
    public static String m(List<Account> given) { return 'narrow'; }
    public String i(List<Account> given) { return 'narrow'; }
    public OvtListRev(Integer mark, List<SObject> given) { this.made = mark; this.got = 'wide'; }
    public OvtListRev(Integer mark, List<Account> given) { this.made = mark; this.got = 'narrow'; }
}
