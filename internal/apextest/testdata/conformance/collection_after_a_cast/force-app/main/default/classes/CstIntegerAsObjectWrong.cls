public class CstIntegerAsObjectWrong {
    public static String run() { Map<String, Integer> a = new Map<String, Integer>{ 'a' => 1 }; Object o = a; Map<String, Object> b = (Map<String, Object>) o; b.put('b', 'text'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
