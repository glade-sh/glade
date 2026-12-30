public class XqVal49 {
    public static List<String> log = new List<String>(); public String k; public XqVal49(String k) { this.k = k; }
    public Boolean equals(XqVal49 o) { log.add('typed'); return true; }
    public Integer hashCode() { log.add('hash'); return 1; }
}
