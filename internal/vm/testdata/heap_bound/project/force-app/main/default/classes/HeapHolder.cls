public class HeapHolder {
    public String text;
    public List<String> items = new List<String>();
    public Map<String, String> byKey = new Map<String, String>();
    public HeapHolder child;
    public static List<String> cache = new List<String>();
    public static Map<Integer, HeapHolder> registry = new Map<Integer, HeapHolder>();
    public static String bigText;
    public HeapHolder() {}
    public HeapHolder(String text) { this.text = text; }
    public void push(String s) { items.add(s); }
    public void keep(String k, String s) { byKey.put(k, s); }
    public static Integer unit = 300;
    public static String big(Integer i) { return 'x'.repeat(unit) + i; }
    public static String mid(Integer i) { return 'y'.repeat(900) + i; }
    public static void grow(List<String> target, Integer i) { target.add(big(i)); }
    public static List<String> fresh(Integer n, Integer seed) {
        List<String> out = new List<String>();
        for (Integer i = 0; i < n; i++) { out.add(big(seed * 100 + i)); }
        return out;
    }
}
