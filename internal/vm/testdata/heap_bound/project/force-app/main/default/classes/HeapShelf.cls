public class HeapShelf {
    public static HeapShelf kept;
    public Object rows;
    public static void grow(Integer i) { List<String> all = (List<String>) kept.rows; all.add(HeapHolder.big(i)); }
    public static void empty() { List<String> all = (List<String>) kept.rows; all.clear(); }
    public static Integer count(HeapShelf shelf) { return ((List<String>) shelf.rows).size(); }
}
