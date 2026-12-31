public class XqVal50 {
    public static List<String> log = new List<String>(); public String k; public XqVal50(String k) { this.k = k; }
    public Boolean equals(XqVal50 o) { log.add('typed'); return true; }
    public Integer hashCode() { log.add('hash'); return 1; }
}
