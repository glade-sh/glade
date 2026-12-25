public class CstListIntegerAsLong {
    public static String run() { List<Integer> a = new List<Integer>{ 1 }; Object o = a; List<Long> b = (List<Long>) o; b.add(2L); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
