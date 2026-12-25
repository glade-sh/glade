public class HeapPutBack implements Comparator<String> {
    // Every helper takes something away, has the heap counted afresh, and
    // returns. The caller holds an older, larger value while it runs.
    public static List<String> rows = new List<String>();
    public static Map<String, List<String>> byKey = new Map<String, List<String>>();
    public static Set<String> names = new Set<String>();
    public static HeapPutBack one = new HeapPutBack();
    public List<String> items = new List<String>();
    public String text;
    public String shown { get { items.clear(); again(); return text; } set { items.clear(); again(); text = value; } }
    public static List<String> cleared { get { rows.clear(); again(); return rows; } set; }

    public static void again() { Integer seen = Limits.getHeapSize(); seen++; }
    public static void fill(Integer n) {
        for (Integer i = 0; i < n; i++) { rows.add(HeapHolder.big(i)); names.add(HeapHolder.big(1000 + i)); one.items.add(HeapHolder.big(2000 + i)); }
        byKey.put('a', new List<String>(rows));
        one.text = HeapHolder.big(3000);
    }
    public static String clearRows() { rows.clear(); again(); return HeapHolder.big(1); }
    public static String keepOneRow() { while (rows.size() > 1) { rows.remove(0); } again(); return HeapHolder.big(2); }
    public static String clearNames() { names.clear(); again(); return HeapHolder.big(3); }
    public static String clearKeys() { byKey.clear(); again(); return HeapHolder.big(4); }
    public static String clearInner() { byKey.get('a').clear(); again(); return HeapHolder.big(5); }
    public static void clearGiven(List<String> given) { given.clear(); again(); }
    public static void clearGivenAndFail(List<String> given) { given.clear(); again(); throw new HeapErrException('stopped'); }
    public String clearItems() { items.clear(); again(); return HeapHolder.big(6); }
    public String dropText() { text = null; again(); return HeapHolder.big(7); }
    public Integer compare(String a, String b) { if (!rows.isEmpty()) { rows.clear(); again(); } return a.compareTo(b); }
}
