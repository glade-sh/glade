public class CstListOfListsAsObjects {
    public static String run() { List<List<String>> a = new List<List<String>>{ new List<String>() }; Object o = a; List<Object> b = (List<Object>) o; b.add(new List<String>()); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
