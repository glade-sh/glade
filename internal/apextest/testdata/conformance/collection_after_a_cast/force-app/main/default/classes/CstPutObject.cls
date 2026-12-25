public class CstPutObject {
    public static String run() { Map<String, Integer> a = new Map<String, Integer>{ 'a' => 1 }; Map<String, Object> b = a; b.put('b', 2); return a.size() + ' ' + b.size(); }
}
