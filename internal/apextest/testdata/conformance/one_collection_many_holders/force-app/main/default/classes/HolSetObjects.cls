public class HolSetObjects {
    public static String run() { Set<Integer> a = new Set<Integer>{ 1, 2 }; Object o = a; Set<Object> b = (Set<Object>) o; a.add(9); return a + ' ' + b; }
}
