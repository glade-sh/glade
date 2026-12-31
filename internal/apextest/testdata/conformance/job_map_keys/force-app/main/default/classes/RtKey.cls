public class RtKey {
    public static Integer h = 0; public static Integer e = 0; public static List<String> log = new List<String>();
    public String k; public RtKey(String k) { this.k = k; }
    public Integer hashCode() { h++; log.add('h' + k); return k.hashCode(); }
    public Boolean equals(Object o) { e++; log.add('e' + k + ((RtKey) o).k); return ((RtKey) o).k == k; }
    public static String now() { String s = 'hash=' + h + ' equals=' + e + ' [' + String.join(log, ' ') + ']'; h = 0; e = 0; log.clear(); return s; }
}
