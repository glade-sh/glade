public class CstIntegerKeyAsObject {
    public static String run() { Map<Integer, String> a = new Map<Integer, String>{ 1 => 'x' }; Object o = a; Map<Object, Object> b = (Map<Object, Object>) o; b.put('k', 'y'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
