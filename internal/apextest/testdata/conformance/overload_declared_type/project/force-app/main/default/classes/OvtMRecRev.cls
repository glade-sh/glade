public class OvtMRecRev {
    public String got;
    public Integer made;
    public static String m(Map<Id, SObject> given) { return 'wide'; }
    public String i(Map<Id, SObject> given) { return 'wide'; }
    public static String m(Map<Id, Account> given) { return 'narrow'; }
    public String i(Map<Id, Account> given) { return 'narrow'; }
    public OvtMRecRev(Integer mark, Map<Id, SObject> given) { this.made = mark; this.got = 'wide'; }
    public OvtMRecRev(Integer mark, Map<Id, Account> given) { this.made = mark; this.got = 'narrow'; }
}
