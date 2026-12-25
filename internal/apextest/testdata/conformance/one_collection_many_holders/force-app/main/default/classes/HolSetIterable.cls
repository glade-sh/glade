public class HolSetIterable {
    public static String run() { Set<Integer> a = new Set<Integer>{ 1, 2 }; Iterable<Integer> b = a; a.add(9); return a + ' ' + b; }
}
