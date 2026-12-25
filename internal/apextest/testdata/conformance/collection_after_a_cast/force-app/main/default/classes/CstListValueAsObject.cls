public class CstListValueAsObject {
    public static String run() { Map<String, List<String>> a = new Map<String, List<String>>{ 'a' => new List<String>() }; Object o = a; Map<String, Object> b = (Map<String, Object>) o; b.put('b', new List<String>()); ((List<String>) b.get('a')).add('x'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b) + ' ' + a.get('a').size(); }
}
