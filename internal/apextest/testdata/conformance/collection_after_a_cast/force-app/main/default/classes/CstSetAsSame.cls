public class CstSetAsSame {
    public static String run() { Set<Integer> a = new Set<Integer>{ 1 }; Object o = a; Set<Integer> b = (Set<Integer>) o; b.add(2); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
