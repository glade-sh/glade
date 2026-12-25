public class CstSetIntegerAsLong {
    public static String run() { Set<Integer> a = new Set<Integer>{ 1 }; Object o = a; Set<Long> b = (Set<Long>) o; b.add(2L); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
