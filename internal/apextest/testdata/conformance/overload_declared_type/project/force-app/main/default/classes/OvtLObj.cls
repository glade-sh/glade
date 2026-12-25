public class OvtLObj {
    public String got;
    public Integer made;
    public static String m(List<String> given) { return 'narrow'; }
    public String i(List<String> given) { return 'narrow'; }
    public static String m(List<Object> given) { return 'wide'; }
    public String i(List<Object> given) { return 'wide'; }
    public OvtLObj(Integer mark, List<String> given) { this.made = mark; this.got = 'narrow'; }
    public OvtLObj(Integer mark, List<Object> given) { this.made = mark; this.got = 'wide'; }
}
