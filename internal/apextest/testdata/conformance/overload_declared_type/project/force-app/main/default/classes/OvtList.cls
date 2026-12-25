public class OvtList {
    public String got;
    public Integer made;
    public static String m(List<Account> given) { return 'narrow'; }
    public String i(List<Account> given) { return 'narrow'; }
    public static String m(List<SObject> given) { return 'wide'; }
    public String i(List<SObject> given) { return 'wide'; }
    public OvtList(Integer mark, List<Account> given) { this.made = mark; this.got = 'narrow'; }
    public OvtList(Integer mark, List<SObject> given) { this.made = mark; this.got = 'wide'; }
}
