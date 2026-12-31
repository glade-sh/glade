public class XqBoth50 {
    public static List<String> log = new List<String>(); public String k; public XqBoth50(String k) { this.k = k; }
    public Boolean equals(XqBoth50 o) { log.add('typed'); return true; }
    public Boolean equals(Object o) { log.add('object'); return false; }
    public Integer hashCode() { log.add('hash'); return 1; }
}
