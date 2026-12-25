public class CstListIntegerAsDecimal {
    public static String run() { List<Integer> a = new List<Integer>{ 1 }; Object o = a; List<Decimal> b = (List<Decimal>) o; b.add(2.5); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
