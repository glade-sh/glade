public class HolMapObjects {
    public static String run() { Map<String, Integer> a = new Map<String, Integer>{ 'a' => 1 }; Object o = a; Map<String, Object> b = (Map<String, Object>) o; a.put('b', 9); return a + ' ' + b; }
}
