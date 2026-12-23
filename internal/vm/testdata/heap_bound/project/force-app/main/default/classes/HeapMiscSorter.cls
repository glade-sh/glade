public class HeapMiscSorter implements Comparator<String> {
    public static List<String> trail = new List<String>();
    public List<String> mine = new List<String>();
    public Integer compare(String a, String b) {
        trail.add(a + b + 'p'.repeat(200));
        mine.add(b);
        return a.compareTo(b);
    }
}
