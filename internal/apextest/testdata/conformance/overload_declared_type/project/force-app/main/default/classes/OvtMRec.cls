public class OvtMRec {
    public String got;
    public Integer made;
    public static String m(Map<Id, Account> given) { return 'narrow'; }
    public String i(Map<Id, Account> given) { return 'narrow'; }
    public static String m(Map<Id, SObject> given) { return 'wide'; }
    public String i(Map<Id, SObject> given) { return 'wide'; }
    public OvtMRec(Integer mark, Map<Id, Account> given) { this.made = mark; this.got = 'narrow'; }
    public OvtMRec(Integer mark, Map<Id, SObject> given) { this.made = mark; this.got = 'wide'; }
}
