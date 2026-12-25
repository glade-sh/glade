public class CstListOfListsAsLists {
    public static String run() { List<List<String>> a = new List<List<String>>{ new List<String>() }; Object o = a; List<List<Object>> b = (List<List<Object>>) o; b[0].add('x'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b) + ' ' + a[0].size(); }
}
