public class CstIntegerKeyAsLong {
    public static String run() { Map<Integer, String> a = new Map<Integer, String>{ 1 => 'x' }; Object o = a; Map<Long, String> b = (Map<Long, String>) o; b.put(2L, 'y'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
