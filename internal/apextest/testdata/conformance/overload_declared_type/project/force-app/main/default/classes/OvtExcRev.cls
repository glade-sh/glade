public class OvtExcRev {
    public String got;
    public Integer made;
    public static String m(Exception given) { return 'wide'; }
    public String i(Exception given) { return 'wide'; }
    public static String m(DmlException given) { return 'narrow'; }
    public String i(DmlException given) { return 'narrow'; }
    public OvtExcRev(Integer mark, Exception given) { this.made = mark; this.got = 'wide'; }
    public OvtExcRev(Integer mark, DmlException given) { this.made = mark; this.got = 'narrow'; }
}
