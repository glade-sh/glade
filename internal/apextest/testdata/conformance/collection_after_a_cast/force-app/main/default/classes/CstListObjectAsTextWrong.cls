public class CstListObjectAsTextWrong {
    public static String run() { List<Object> a = new List<Object>{ 1 }; Object o = a; List<String> b = (List<String>) o; b.add('b'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
