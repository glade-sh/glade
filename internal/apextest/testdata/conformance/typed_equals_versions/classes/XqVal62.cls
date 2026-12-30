public class XqVal62 {
    public static List<String> log = new List<String>(); public String k; public XqVal62(String k) { this.k = k; }
    public Boolean equals(XqVal62 o) { log.add('typed'); return true; }
    public Integer hashCode() { log.add('hash'); return 1; }
}
