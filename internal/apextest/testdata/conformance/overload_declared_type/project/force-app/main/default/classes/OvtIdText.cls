public class OvtIdText {
    public String got;
    public Integer made;
    public static String m(Id given) { return 'narrow'; }
    public String i(Id given) { return 'narrow'; }
    public static String m(String given) { return 'wide'; }
    public String i(String given) { return 'wide'; }
    public OvtIdText(Integer mark, Id given) { this.made = mark; this.got = 'narrow'; }
    public OvtIdText(Integer mark, String given) { this.made = mark; this.got = 'wide'; }
}
