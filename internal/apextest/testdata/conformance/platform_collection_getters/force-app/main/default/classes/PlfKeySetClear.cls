public class PlfKeySetClear {
    public static String run() { List<String> t = new List<String>(); Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1, 'b' => 2 }; Set<String> k = m.keySet(); List<Integer> v = m.values(); k.clear(); t.add('map=' + (m)); t.add('keys=' + (k)); return String.join(t, ' '); }
}
