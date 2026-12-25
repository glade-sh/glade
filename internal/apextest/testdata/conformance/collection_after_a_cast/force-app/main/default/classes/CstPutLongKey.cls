public class CstPutLongKey {
    public static String run() { Map<Integer, String> a = new Map<Integer, String>{ 1 => 'x' }; Map<Long, String> b = a; b.put(2L, 'y'); return a.size() + ' ' + b.size(); }
}
