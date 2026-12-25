public class HolAsObjectsText {
    public static String run() { List<Integer> a = new List<Integer>{ 1, 2 }; List<Object> b = a; b.add('text'); return a + ' ' + b; }
}
