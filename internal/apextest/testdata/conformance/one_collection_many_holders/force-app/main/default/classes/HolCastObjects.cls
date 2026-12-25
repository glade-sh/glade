public class HolCastObjects {
    public static String run() { List<Integer> a = new List<Integer>{ 1, 2 }; Object o = a; List<Object> b = (List<Object>) o; a.add(9); return a + ' ' + b; }
}
