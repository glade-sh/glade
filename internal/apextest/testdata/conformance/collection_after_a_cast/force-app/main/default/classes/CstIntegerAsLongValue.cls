public class CstIntegerAsLongValue {
    public static String run() { Map<String, Integer> a = new Map<String, Integer>{ 'a' => 1 }; Object o = a; Map<String, Long> b = (Map<String, Long>) o; b.put('b', 2L); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
