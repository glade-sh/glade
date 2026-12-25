public class HolAsObjects {
    public static String run() { List<Integer> a = new List<Integer>{ 1, 2 }; List<Object> b = a; b.add(9); return a + ' ' + b; }
}
